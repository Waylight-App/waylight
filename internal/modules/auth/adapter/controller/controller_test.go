package controller

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"

	"waylight/internal/modules/auth/adapter/presenter"
	"waylight/internal/modules/auth/domain"
	"waylight/internal/modules/auth/usecase"
	"waylight/internal/shared/kernel"
)

type fakeLogin struct{ err error }

func (f fakeLogin) Execute(context.Context, usecase.LoginRequest) (usecase.SessionResponse, error) {
	return usecase.SessionResponse{SessionToken: "tok", CSRFToken: "csrf", ExpiresAt: time.Now().Add(time.Hour)}, f.err
}

type fakeAuth struct{ err error }

func (f fakeAuth) Execute(_ context.Context, req usecase.AuthenticateRequest) (usecase.AuthenticateResponse, error) {
	switch {
	case f.err != nil:
		return usecase.AuthenticateResponse{}, f.err
	case req.SessionToken == "tok":
		return usecase.AuthenticateResponse{CSRFToken: "csrf", Principal: kernel.Principal{AccountID: "owner", Role: "owner"}}, nil
	case req.SessionToken == "wa_app":
		return usecase.AuthenticateResponse{CSRFToken: "csrf", Refreshed: true, Principal: kernel.Principal{AccountID: "owner", Role: "owner"}}, nil
	case req.SessionToken == "guest":
		return usecase.AuthenticateResponse{CSRFToken: "csrf", Principal: kernel.Principal{AccountID: "g1", Role: "guest"}}, nil
	}
	return usecase.AuthenticateResponse{}, domain.ErrSessionInvalid
}

func TestLoginSetsHardenedCookie(t *testing.T) {
	h := NewHandlers(UseCases{Login: fakeLogin{}}, CookieConfig{Secure: false})
	rec := httptest.NewRecorder()
	h.Login(rec, httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(`{"password":"x"}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	cookie := rec.Result().Cookies()[0]
	if cookie.Value != "tok" || !cookie.HttpOnly || cookie.SameSite != http.SameSiteStrictMode {
		t.Fatalf("cookie not hardened: %+v", cookie)
	}
	var dto presenter.SessionDTO
	_ = json.NewDecoder(rec.Body).Decode(&dto)
	if dto.CSRFToken != "csrf" || strings.Contains(rec.Body.String(), "tok\"") {
		t.Fatalf("unexpected body %s", rec.Body)
	}
}

func TestLoginWrongPassword(t *testing.T) {
	h := NewHandlers(UseCases{Login: fakeLogin{err: domain.ErrInvalidCredentials}}, CookieConfig{})
	rec := httptest.NewRecorder()
	h.Login(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"password":"x"}`)))
	if rec.Code != http.StatusUnauthorized || len(rec.Result().Cookies()) != 0 {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestSecureCookieUsesHostPrefix(t *testing.T) {
	h := NewHandlers(UseCases{Login: fakeLogin{}}, CookieConfig{Secure: true})
	rec := httptest.NewRecorder()
	h.Login(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"password":"x"}`)))
	c := rec.Result().Cookies()[0]
	if c.Name != hostCookieName || !c.Secure {
		t.Fatalf("unexpected cookie %+v", c)
	}
}

func TestGuard(t *testing.T) {
	h := NewHandlers(UseCases{Authenticate: fakeAuth{}, Authorizer: usecase.NewAuthorizer(nil)}, CookieConfig{})
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	guarded := h.Guard(next)
	tests := []struct {
		name, method, cookie, csrf string
		want                       int
	}{
		{"no session", http.MethodGet, "", "", http.StatusUnauthorized},
		{"valid get", http.MethodGet, "tok", "", http.StatusNoContent},
		{"post without csrf", http.MethodPost, "tok", "", http.StatusForbidden},
		{"post wrong csrf", http.MethodPost, "tok", "nope", http.StatusForbidden},
		{"post with csrf", http.MethodPost, "tok", "csrf", http.StatusNoContent},
		{"guest write denied", http.MethodPost, "guest", "csrf", http.StatusForbidden},
		{"guest read outside scope denied", http.MethodGet, "guest", "", http.StatusForbidden},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(tt.method, "/api/x", nil)
			if tt.cookie != "" {
				r.AddCookie(&http.Cookie{Name: plainCookieName, Value: tt.cookie})
			}
			if tt.csrf != "" {
				r.Header.Set(CSRFHeader, tt.csrf)
			}
			rec := httptest.NewRecorder()
			guarded.ServeHTTP(rec, r)
			if rec.Code != tt.want {
				t.Fatalf("status %d, want %d", rec.Code, tt.want)
			}
		})
	}
}

func TestGuardAcceptsAppSessionsWithoutCSRF(t *testing.T) {
	h := NewHandlers(UseCases{Authenticate: fakeAuth{}, Authorizer: usecase.NewAuthorizer(nil)}, CookieConfig{})
	guarded := h.Guard(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	for token, want := range map[string]int{"wa_app": http.StatusNoContent, "wa_unknown": http.StatusUnauthorized} {
		r := httptest.NewRequest(http.MethodPost, "/api/x", nil)
		r.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		guarded.ServeHTTP(rec, r)
		if rec.Code != want {
			t.Fatalf("%s: status %d, want %d", token, rec.Code, want)
		}
		if len(rec.Result().Cookies()) != 0 {
			t.Fatalf("%s: app sessions must not set cookies", token)
		}
	}
}

type fakeAppSessions struct{ usecase.AppSessions }

func (fakeAppSessions) Create(_ context.Context, req usecase.AppSessionRequest) (usecase.AppSessionResponse, error) {
	if req.Login.Password != "pw" {
		return usecase.AppSessionResponse{}, domain.ErrInvalidCredentials
	}
	return usecase.AppSessionResponse{Token: "wa_new", Device: req.Device}, nil
}

func TestCreateAppSession(t *testing.T) {
	h := NewHandlers(UseCases{AppSessions: fakeAppSessions{}}, CookieConfig{})
	for body, want := range map[string]int{`{"password":"pw","device":"Pixel"}`: http.StatusCreated, `{"password":"no","device":"Pixel"}`: http.StatusUnauthorized} {
		rec := httptest.NewRecorder()
		h.CreateAppSession(rec, httptest.NewRequest(http.MethodPost, "/api/auth/app-sessions", strings.NewReader(body)))
		if rec.Code != want {
			t.Fatalf("%s: status %d, want %d", body, rec.Code, want)
		}
		if want == http.StatusCreated && (!strings.Contains(rec.Body.String(), `"token":"wa_new"`) || len(rec.Result().Cookies()) != 0) {
			t.Fatalf("unexpected response %s", rec.Body)
		}
	}
}

// logoutSSO answers LogoutURL only.
type logoutSSO struct {
	usecase.SSO
	url string
	err error
}

func (f logoutSSO) LogoutURL(context.Context) (string, error) { return f.url, f.err }

// TestOIDCLogout: the browser goes to the provider's end-session page, or to
// the sign-in page when there is none or the provider is down (#1061).
func TestOIDCLogout(t *testing.T) {
	for name, tc := range map[string]struct {
		sso  usecase.SSO
		want string
	}{
		"no sso":   {nil, "/?signed_out=1"},
		"endpoint": {logoutSSO{url: "https://id.example/end"}, "https://id.example/end"},
		"none":     {logoutSSO{}, "/?signed_out=1"},
		"down":     {logoutSSO{err: errors.New("unreachable")}, "/?signed_out=1"},
	} {
		h := &Handlers{uc: UseCases{SSO: tc.sso}}
		rec := httptest.NewRecorder()
		h.OIDCLogout(rec, httptest.NewRequest(http.MethodGet, "/api/auth/oidc/logout", nil))
		if got := rec.Header().Get("Location"); rec.Code != http.StatusFound || got != tc.want {
			t.Fatalf("%s: %d %q, want %q", name, rec.Code, got, tc.want)
		}
	}
}

type fakeSSO struct{ usecase.SSO }

func (fakeSSO) Status() usecase.SSOStatus { return usecase.SSOStatus{Header: true, LocalLogin: true} }
func (fakeSSO) HeaderLogin(_ context.Context, user string, _ domain.Client) (usecase.SessionResponse, string, error) {
	if user != "me" {
		return usecase.SessionResponse{}, "", domain.ErrSSONotAllowed
	}
	return usecase.SessionResponse{SessionToken: "s", CSRFToken: "c"}, "", nil
}

func TestHeaderLoginOnlyFromTrustedProxy(t *testing.T) {
	h := NewHandlers(UseCases{SSO: fakeSSO{}}, CookieConfig{}).
		WithProxyAuth(ProxyAuth{Header: "Remote-User", Proxies: []netip.Prefix{netip.MustParsePrefix("172.20.0.2/32")}})
	for _, c := range []struct {
		peer, user string
		want       int
	}{
		{"172.20.0.2:5000", "me", http.StatusOK},
		{"172.20.0.2:5000", "eve", http.StatusForbidden},
		{"192.168.1.50:5000", "me", http.StatusNotFound}, // header from a client: ignored
	} {
		r := httptest.NewRequest(http.MethodPost, "/api/auth/sso/header", nil)
		r.RemoteAddr = c.peer
		r.Header.Set("Remote-User", c.user)
		rec := httptest.NewRecorder()
		h.HeaderLogin(rec, r)
		if rec.Code != c.want {
			t.Errorf("%s %s: %d, want %d", c.peer, c.user, rec.Code, c.want)
		}
	}
}

func TestOIDCCallbackChecksStateCookie(t *testing.T) {
	h := NewHandlers(UseCases{SSO: fakeSSO{}}, CookieConfig{})
	r := httptest.NewRequest(http.MethodGet, "/api/auth/oidc/callback?state=abc&code=x", nil)
	r.AddCookie(&http.Cookie{Name: oidcStateCookie, Value: "other"})
	rec := httptest.NewRecorder()
	h.OIDCCallback(rec, r)
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != "/?sso_error=state" {
		t.Fatalf("%d %s", rec.Code, rec.Header().Get("Location"))
	}
}
