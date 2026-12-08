package demo

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestBlockRefusesEveryCredentialChange(t *testing.T) {
	h := Block(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	status := func(method, path string) int {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(method, path, nil))
		return w.Code
	}
	for _, route := range []struct{ method, path string }{
		{http.MethodPut, "/api/auth/password"},
		{http.MethodPost, "/api/auth/totp/setup"},
		{http.MethodPost, "/api/auth/totp/confirm"},
		{http.MethodPost, "/api/auth/totp/disable"},
		{http.MethodPost, "/api/auth/passkeys/register/begin"},
		{http.MethodPost, "/api/auth/passkeys/register/finish"},
		{http.MethodDelete, "/api/auth/passkeys/p1"},
		{http.MethodPost, "/api/auth/identities/link"},
		{http.MethodDelete, "/api/auth/identities/subject"},
		{http.MethodPost, "/api/auth/microsoft/link"},
		{http.MethodPost, "/api/auth/tokens"},
		{http.MethodDelete, "/api/auth/tokens/t1"},
		{http.MethodPut, "/api/auth/email"},
		{http.MethodPost, "/api/auth/sessions/revoke-others"},
		{http.MethodDelete, "/api/auth/sessions/s1"},
	} {
		if got := status(route.method, route.path); got != http.StatusForbidden {
			t.Errorf("%s %s: %d", route.method, route.path, got)
		}
	}
	// Visitors still sign in and out.
	for _, path := range []string{"/api/auth/login", "/api/auth/logout", "/api/auth/passkeys/login", "/api/auth/app-sessions"} {
		if got := status(http.MethodPost, path); got != http.StatusOK {
			t.Errorf("%s: %d", path, got)
		}
	}
}
