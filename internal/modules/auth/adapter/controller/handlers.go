package controller

import (
	"encoding/base64"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"

	"waylight/internal/modules/auth/adapter/presenter"
	"waylight/internal/modules/auth/domain"
	"waylight/internal/modules/auth/usecase"
	"waylight/internal/shared/httpapi"
	"waylight/internal/shared/kernel"
)

// UseCases bundles the input ports the auth controller calls.
type UseCases struct {
	Status         usecase.GetStatus
	Setup          usecase.SetupAccount
	Login          usecase.Login
	Logout         usecase.Logout
	Authenticate   usecase.Authenticate
	ChangePassword usecase.ChangePassword
	Sessions       usecase.ManageSessions
	TwoFactor      usecase.TwoFactor
	SecurityLog    usecase.SecurityLog
	Authorizer     usecase.Authorizer
	Guests         usecase.Guests
	Members        usecase.Members
	Groups         usecase.Groups
	Preferences    usecase.Preferences
	Kiosks         usecase.Kiosks
	AccountLinks   usecase.AccountLinks
	PasswordReset  usecase.PasswordReset
	APITokens      usecase.APITokens
	AppSessions    usecase.AppSessions
	// SSO is nil when no single sign-on method is configured.
	SSO      usecase.SSO
	Passkeys usecase.Passkeys
}

// Handlers serves the auth endpoints.
type Handlers struct {
	uc           UseCases
	cookies      CookieConfig
	proxy        ProxyAuth
	demoPassword string
}

// ProxyAuth configures login via a header set by a trusted reverse proxy.
type ProxyAuth struct {
	// Header carries the authenticated user name, e.g. "Remote-User".
	Header string
	// Proxies are the only peers whose header is believed.
	Proxies []netip.Prefix
}

// WithDemoPassword marks a public demo; the status response then carries
// the password so the sign-in page can show it.
func (h *Handlers) WithDemoPassword(password string) *Handlers { h.demoPassword = password; return h }

// WithProxyAuth enables the trusted header login.
func (h *Handlers) WithProxyAuth(p ProxyAuth) *Handlers { h.proxy = p; return h }

// fromTrustedProxy reports whether the TCP peer (not a forwarded address)
// is one of the configured proxies. Headers from anyone else are ignored.
func (h *Handlers) fromTrustedProxy(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	addr, err := netip.ParseAddr(host)
	if err != nil {
		return false
	}
	addr = addr.Unmap()
	for _, p := range h.proxy.Proxies {
		if p.Contains(addr) {
			return true
		}
	}
	return false
}

// NewHandlers returns auth handlers.
func NewHandlers(uc UseCases, cookies CookieConfig) *Handlers {
	return &Handlers{uc: uc, cookies: cookies}
}

// Status handles GET /api/auth/status.
func (h *Handlers) Status(w http.ResponseWriter, r *http.Request) {
	res, err := h.uc.Status.Execute(r.Context(), usecase.StatusRequest{SessionToken: h.sessionToken(r)})
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	dto := presenter.Status(res)
	dto.Demo = h.demoPassword != ""
	dto.DemoPassword = h.demoPassword
	if h.uc.SSO != nil {
		st := h.uc.SSO.Status()
		dto.SSO = presenter.SSOStatusDTO{OIDC: st.OIDC, Header: st.Header && h.proxy.Header != "" && h.fromTrustedProxy(r), LocalLogin: st.LocalLogin,
			ButtonLabel: st.Button.Label, ButtonIcon: st.Button.Icon, AutoRedirect: st.AutoRedirect, Microsoft: st.Microsoft,
			ProviderLogout: st.ProviderLogout}
	} else {
		dto.SSO = presenter.SSOStatusDTO{LocalLogin: true}
	}
	dto.PasswordReset = h.uc.PasswordReset != nil && h.uc.PasswordReset.Available(r.Context())
	httpapi.WriteJSON(w, http.StatusOK, dto)
}

// Setup handles POST /api/auth/setup.
func (h *Handlers) Setup(w http.ResponseWriter, r *http.Request) {
	var dto SetupRequestDTO
	if err := httpapi.DecodeJSON(w, r, &dto); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	res, err := h.uc.Setup.Execute(r.Context(), usecase.SetupRequest{
		SetupToken: dto.SetupToken, Password: dto.Password, ClientKey: clientKey(r), UserAgent: r.UserAgent(), Profile: dto.Profile, OnlineExamples: dto.OnlineExamples,
	})
	h.respondWithSession(w, r, res, err)
}

// Login handles POST /api/auth/login.
func (h *Handlers) Login(w http.ResponseWriter, r *http.Request) {
	var dto LoginRequestDTO
	if err := httpapi.DecodeJSON(w, r, &dto); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	res, err := h.uc.Login.Execute(r.Context(), usecase.LoginRequest{Username: dto.Username, Password: dto.Password, TOTPCode: dto.Code, ClientKey: clientKey(r), UserAgent: r.UserAgent()})
	var sf *usecase.SecondFactorRequired
	if errors.As(err, &sf) {
		httpapi.WriteJSON(w, http.StatusAccepted, presenter.SecondFactor(sf))
		return
	}
	h.respondWithSession(w, r, res, err)
}

// CreateAppSession handles POST /api/auth/app-sessions (#559): a device
// signs in with the credentials of a login or a pairing code and gets a
// bearer token.
func (h *Handlers) CreateAppSession(w http.ResponseWriter, r *http.Request) {
	var dto AppSessionRequestDTO
	if err := httpapi.DecodeJSON(w, r, &dto); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	res, err := h.uc.AppSessions.Create(r.Context(), usecase.AppSessionRequest{
		Login:       usecase.LoginRequest{Username: dto.Username, Password: dto.Password, TOTPCode: dto.Code, ClientKey: clientKey(r), UserAgent: r.UserAgent()},
		PairingCode: dto.PairingCode,
		Verifier:    dto.Verifier,
		Device:      dto.Device,
	})
	var sf *usecase.SecondFactorRequired
	if errors.As(err, &sf) {
		httpapi.WriteJSON(w, http.StatusAccepted, presenter.SecondFactor(sf))
		return
	}
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusCreated, presenter.AppSession(res))
}

// NewPairingCode handles POST /api/auth/app-sessions/pairing-code.
func (h *Handlers) NewPairingCode(w http.ResponseWriter, r *http.Request) {
	res, err := h.uc.AppSessions.NewPairingCode(r.Context())
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusCreated, presenter.PairingCode(res))
}

// NewHandoverCode handles POST /api/auth/app-sessions/handover (#560): the
// sign-in page asks for it after the person confirmed signing in the app.
func (h *Handlers) NewHandoverCode(w http.ResponseWriter, r *http.Request) {
	var dto HandoverRequestDTO
	if err := httpapi.DecodeJSON(w, r, &dto); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	res, err := h.uc.AppSessions.NewHandoverCode(r.Context(), dto.Challenge)
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusCreated, presenter.PairingCode(res))
}

// Logout handles POST /api/auth/logout.
func (h *Handlers) Logout(w http.ResponseWriter, r *http.Request) {
	if err := h.uc.Logout.Execute(r.Context(), usecase.LogoutRequest{SessionToken: h.sessionToken(r)}); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	h.cookies.clear(w)
	w.WriteHeader(http.StatusNoContent)
}

// ChangePassword handles PUT /api/auth/password.
func (h *Handlers) ChangePassword(w http.ResponseWriter, r *http.Request) {
	var dto ChangePasswordRequestDTO
	if err := httpapi.DecodeJSON(w, r, &dto); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	res, err := h.uc.ChangePassword.Execute(r.Context(), usecase.ChangePasswordRequest{
		CurrentPassword: dto.CurrentPassword, NewPassword: dto.NewPassword, SessionToken: h.sessionToken(r),
		ClientKey: clientKey(r), UserAgent: r.UserAgent(),
	})
	h.respondWithSession(w, r, res, err)
}

// ListSessions handles GET /api/auth/sessions.
func (h *Handlers) ListSessions(w http.ResponseWriter, r *http.Request) {
	res, err := h.uc.Sessions.List(r.Context(), h.sessionToken(r))
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.Sessions(res))
}

// RevokeSession handles DELETE /api/auth/sessions/{id}.
func (h *Handlers) RevokeSession(w http.ResponseWriter, r *http.Request) {
	if err := h.uc.Sessions.Revoke(r.Context(), h.sessionToken(r), r.PathValue("id")); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// RevokeOtherSessions handles POST /api/auth/sessions/revoke-others.
func (h *Handlers) RevokeOtherSessions(w http.ResponseWriter, r *http.Request) {
	n, err := h.uc.Sessions.RevokeOthers(r.Context(), h.sessionToken(r))
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.RevokedDTO{Revoked: n})
}

// TwoFactorStatus handles GET /api/auth/totp.
func (h *Handlers) TwoFactorStatus(w http.ResponseWriter, r *http.Request) {
	res, err := h.uc.TwoFactor.Status(r.Context())
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.TwoFactorStatusDTO{Enabled: res.Enabled, RecoveryCodesLeft: res.RecoveryCodesLeft})
}

// StartTwoFactor handles POST /api/auth/totp/setup.
func (h *Handlers) StartTwoFactor(w http.ResponseWriter, r *http.Request) {
	res, err := h.uc.TwoFactor.Start(r.Context())
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpapi.WriteJSON(w, http.StatusOK, presenter.EnrollmentDTO{Secret: res.Secret, URI: res.URI})
}

// ConfirmTwoFactor handles POST /api/auth/totp/confirm.
func (h *Handlers) ConfirmTwoFactor(w http.ResponseWriter, r *http.Request) {
	var dto TwoFactorCodeDTO
	if err := httpapi.DecodeJSON(w, r, &dto); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	codes, err := h.uc.TwoFactor.Confirm(r.Context(), dto.Code)
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpapi.WriteJSON(w, http.StatusOK, presenter.RecoveryCodesDTO{Codes: codes})
}

// DisableTwoFactor handles POST /api/auth/totp/disable.
func (h *Handlers) DisableTwoFactor(w http.ResponseWriter, r *http.Request) {
	var dto DisableTwoFactorDTO
	if err := httpapi.DecodeJSON(w, r, &dto); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	err := h.uc.TwoFactor.Disable(r.Context(), usecase.DisableTwoFactorRequest{Password: dto.Password, Code: dto.Code, ClientKey: clientKey(r)})
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) respondWithSession(w http.ResponseWriter, r *http.Request, res usecase.SessionResponse, err error) {
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	// An app keeping its session gets no token, and so no cookie either.
	if res.SessionToken != "" {
		h.cookies.set(w, res.SessionToken, res.ExpiresAt)
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.Session(res))
}

func clientKey(r *http.Request) string {
	return httpapi.ClientIP(r.Context()).String()
}

// SecurityEvents handles GET /api/auth/events.
func (h *Handlers) SecurityEvents(w http.ResponseWriter, r *http.Request) {
	list, err := h.uc.SecurityLog.List(r.Context(), 200)
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.SecurityEvents(list))
}

// ListGuests handles GET /api/auth/guests.
func (h *Handlers) ListGuests(w http.ResponseWriter, r *http.Request) {
	list, err := h.uc.Guests.List(r.Context())
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.Guests(list))
}

// CreateGuest handles POST /api/auth/guests.
func (h *Handlers) CreateGuest(w http.ResponseWriter, r *http.Request) {
	var dto GuestRequestDTO
	if err := httpapi.DecodeJSON(w, r, &dto); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	g, err := h.uc.Guests.Create(r.Context(), usecase.NewGuestRequest{Name: dto.Name, Password: dto.Password, Tabs: dto.Tabs})
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusCreated, presenter.Guest(g))
}

// UpdateGuest handles PUT /api/auth/guests/{id}.
func (h *Handlers) UpdateGuest(w http.ResponseWriter, r *http.Request) {
	var dto GuestRequestDTO
	if err := httpapi.DecodeJSON(w, r, &dto); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	g, err := h.uc.Guests.Update(r.Context(), usecase.UpdateGuestRequest{ID: r.PathValue("id"), Tabs: dto.Tabs, Disabled: dto.Disabled, Password: dto.Password})
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.Guest(g))
}

// DeleteGuest handles DELETE /api/auth/guests/{id}.
func (h *Handlers) DeleteGuest(w http.ResponseWriter, r *http.Request) {
	if err := h.uc.Guests.Delete(r.Context(), r.PathValue("id")); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ListMembers handles GET /api/auth/members.
func (h *Handlers) ListMembers(w http.ResponseWriter, r *http.Request) {
	list, err := h.uc.Members.List(r.Context())
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.Members(h.uc.Members.Available(), list))
}

// CreateMember handles POST /api/auth/members.
func (h *Handlers) CreateMember(w http.ResponseWriter, r *http.Request) {
	var dto MemberRequestDTO
	if err := httpapi.DecodeJSON(w, r, &dto); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	m, err := h.uc.Members.Create(r.Context(), usecase.NewMemberRequest{Name: dto.Name, Password: dto.Password})
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusCreated, presenter.Member(m))
}

// UpdateMember handles PUT /api/auth/members/{id}.
func (h *Handlers) UpdateMember(w http.ResponseWriter, r *http.Request) {
	var dto MemberRequestDTO
	if err := httpapi.DecodeJSON(w, r, &dto); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	m, err := h.uc.Members.Update(r.Context(), usecase.UpdateMemberRequest{ID: r.PathValue("id"), Disabled: dto.Disabled, Password: dto.Password,
		Role: dto.Role})
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.Member(m))
}

// DeleteMember handles DELETE /api/auth/members/{id}.
func (h *Handlers) DeleteMember(w http.ResponseWriter, r *http.Request) {
	if err := h.uc.Members.Delete(r.Context(), r.PathValue("id")); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ListGroups handles GET /api/auth/groups.
func (h *Handlers) ListGroups(w http.ResponseWriter, r *http.Request) {
	list, err := h.uc.Groups.List(r.Context())
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.Groups(list))
}

// MyGroups handles GET /api/auth/my-groups: the groups the signed-in
// account may share records with (#301). Members of a group are not listed.
func (h *Handlers) MyGroups(w http.ResponseWriter, r *http.Request) {
	list, err := h.uc.Groups.Mine(r.Context())
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.Groups(list))
}

// CreateGroup handles POST /api/auth/groups.
func (h *Handlers) CreateGroup(w http.ResponseWriter, r *http.Request) {
	var dto GroupRequestDTO
	if err := httpapi.DecodeJSON(w, r, &dto); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	g, err := h.uc.Groups.Create(r.Context(), usecase.GroupRequest{Name: dto.Name, Accounts: dto.Accounts})
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusCreated, presenter.Group(g))
}

// UpdateGroup handles PUT /api/auth/groups/{id}.
func (h *Handlers) UpdateGroup(w http.ResponseWriter, r *http.Request) {
	var dto GroupRequestDTO
	if err := httpapi.DecodeJSON(w, r, &dto); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	g, err := h.uc.Groups.Update(r.Context(), usecase.GroupRequest{ID: r.PathValue("id"), Name: dto.Name, Accounts: dto.Accounts})
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.Group(g))
}

// DeleteGroup handles DELETE /api/auth/groups/{id}.
func (h *Handlers) DeleteGroup(w http.ResponseWriter, r *http.Request) {
	if err := h.uc.Groups.Delete(r.Context(), r.PathValue("id")); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// GetPreferences handles GET /api/auth/preferences.
func (h *Handlers) GetPreferences(w http.ResponseWriter, r *http.Request) {
	on, err := h.uc.Preferences.PrivateByDefault(r.Context())
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.PreferencesDTO{PrivateByDefault: on})
}

// SavePreferences handles PUT /api/auth/preferences.
func (h *Handlers) SavePreferences(w http.ResponseWriter, r *http.Request) {
	var dto PreferencesRequestDTO
	if err := httpapi.DecodeJSON(w, r, &dto); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	if err := h.uc.Preferences.SetPrivateByDefault(r.Context(), dto.PrivateByDefault); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.PreferencesDTO(dto))
}

// ListTokens handles GET /api/auth/tokens.
func (h *Handlers) ListTokens(w http.ResponseWriter, r *http.Request) {
	list, err := h.uc.APITokens.List(r.Context())
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.Tokens(list))
}

// CreateToken handles POST /api/auth/tokens; the token is returned once.
func (h *Handlers) CreateToken(w http.ResponseWriter, r *http.Request) {
	var dto TokenRequestDTO
	if err := httpapi.DecodeJSON(w, r, &dto); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	t, err := h.uc.APITokens.Create(r.Context(), usecase.NewTokenRequest{Name: dto.Name, Scopes: dto.Scopes, ExpiresInDays: dto.ExpiresInDays})
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusCreated, presenter.CreatedToken(t))
}

// RevokeToken handles DELETE /api/auth/tokens/{id}.
func (h *Handlers) RevokeToken(w http.ResponseWriter, r *http.Request) {
	if err := h.uc.APITokens.Revoke(r.Context(), r.PathValue("id")); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

const oidcStateCookie = "waylight_oidc_state"

// OIDCStart handles GET /api/auth/oidc/start: redirect to the provider and
// bind the state to this browser (protects against login CSRF).
func (h *Handlers) OIDCStart(w http.ResponseWriter, r *http.Request) {
	if h.uc.SSO == nil {
		httpapi.WriteDomainError(w, r, domain.ErrSSOUnavailable)
		return
	}
	url, state, err := h.uc.SSO.BeginOIDC(r.Context(), clientKey(r))
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	// SameSite=Lax: the provider redirects back with a top-level GET.
	// Secure follows COOKIE_SECURE like the session cookie (plain HTTP in the LAN by default).
	http.SetCookie(w, &http.Cookie{Name: oidcStateCookie, Value: state, Path: "/api/auth/oidc/", HttpOnly: true, //nolint:gosec // see above
		Secure: h.cookies.Secure, SameSite: http.SameSiteLaxMode, MaxAge: 600})
	// The target is the configured provider's authorization URL; the client
	// key passed above only counts started sign-ins.
	http.Redirect(w, r, url, http.StatusFound) //nolint:gosec // see comment above
}

// OIDCLogout handles GET /api/auth/oidc/logout (#1061): the web app comes
// here after POST /api/auth/logout to end the session at the provider too.
// Without an end-session endpoint, or with the provider down, it goes back
// to the sign-in page, which then does not redirect to the provider again.
func (h *Handlers) OIDCLogout(w http.ResponseWriter, r *http.Request) {
	target := "/?signed_out=1"
	if h.uc.SSO != nil {
		// The person is signed out here already, so an error is no reason
		// to show them one.
		if url, err := h.uc.SSO.LogoutURL(r.Context()); err == nil && url != "" {
			target = url
		}
	}
	// The target is the configured provider's end-session URL from its
	// discovery document, never anything from the request.
	http.Redirect(w, r, target, http.StatusFound) //nolint:gosec // see comment above
}

// OIDCCallback handles GET /api/auth/oidc/callback.
func (h *Handlers) OIDCCallback(w http.ResponseWriter, r *http.Request) {
	clearState := &http.Cookie{Name: oidcStateCookie, Path: "/api/auth/oidc/", MaxAge: -1, HttpOnly: true, //nolint:gosec // Secure follows COOKIE_SECURE
		Secure: h.cookies.Secure, SameSite: http.SameSiteLaxMode}
	state := r.URL.Query().Get("state")
	c, err := r.Cookie(oidcStateCookie)
	if h.uc.SSO == nil || err != nil || state == "" || !validCSRF(c.Value, state) {
		http.SetCookie(w, clearState)
		http.Redirect(w, r, "/?sso_error=state", http.StatusFound)
		return
	}
	http.SetCookie(w, clearState)
	if e := r.URL.Query().Get("error"); e != "" {
		http.Redirect(w, r, "/?sso_error=provider", http.StatusFound)
		return
	}
	client := domain.NewClient(r.UserAgent(), clientKey(r))
	res, ticket, err := h.uc.SSO.CompleteOIDC(r.Context(), state, r.URL.Query().Get("code"), client)
	h.redirectAfterSSO(w, r, res, ticket, err)
}

func (h *Handlers) redirectAfterSSO(w http.ResponseWriter, r *http.Request, res usecase.SessionResponse, ticket string, err error) {
	// Linking a sign-in (#527) ends in the account settings, not in a session.
	const linkResult = "/?settings=account&link="
	switch {
	case err == nil && res.Linked:
		http.Redirect(w, r, linkResult+"ok", http.StatusFound)
	case errors.Is(err, domain.ErrIdentityTaken):
		http.Redirect(w, r, linkResult+"taken", http.StatusFound)
	case errors.Is(err, domain.ErrLinkNeedsLicence):
		http.Redirect(w, r, linkResult+"licence", http.StatusFound)
	// Accepting an invitation through the provider (#528).
	case errors.Is(err, domain.ErrSignUpIdentityTaken):
		http.Redirect(w, r, "/?sso_error=taken", http.StatusFound)
	case errors.Is(err, domain.ErrInvalidAccountLink), errors.Is(err, domain.ErrTooManyGuests), errors.Is(err, domain.ErrTooManyMembers),
		errors.Is(err, domain.ErrMembersUnavailable):
		http.Redirect(w, r, "/?sso_error=invite", http.StatusFound)
	case errors.Is(err, domain.ErrSSOSecondFactorNeed):
		http.Redirect(w, r, "/?sso_ticket="+url.QueryEscape(ticket), http.StatusFound)
	case errors.Is(err, domain.ErrSSONotAllowed):
		http.Redirect(w, r, "/?sso_error=not_allowed", http.StatusFound)
	case err != nil:
		http.Redirect(w, r, "/?sso_error=failed", http.StatusFound)
	default:
		h.cookies.set(w, res.SessionToken, res.ExpiresAt)
		http.Redirect(w, r, "/", http.StatusFound)
	}
}

// HeaderLogin handles POST /api/auth/sso/header: the trusted proxy already
// authenticated the user and passes the name in the configured header.
func (h *Handlers) HeaderLogin(w http.ResponseWriter, r *http.Request) {
	if h.uc.SSO == nil || h.proxy.Header == "" || !h.fromTrustedProxy(r) {
		httpapi.WriteDomainError(w, r, domain.ErrSSOUnavailable)
		return
	}
	client := domain.NewClient(r.UserAgent(), clientKey(r))
	res, ticket, err := h.uc.SSO.HeaderLogin(r.Context(), r.Header.Get(h.proxy.Header), client)
	if errors.Is(err, domain.ErrSSOSecondFactorNeed) {
		httpapi.WriteJSON(w, http.StatusAccepted, presenter.SSOTicketDTO{Ticket: ticket})
		return
	}
	h.respondWithSession(w, r, res, err)
}

// SSOSecondFactor handles POST /api/auth/sso/2fa.
func (h *Handlers) SSOSecondFactor(w http.ResponseWriter, r *http.Request) {
	var dto SSOSecondFactorDTO
	if err := httpapi.DecodeJSON(w, r, &dto); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	if h.uc.SSO == nil {
		httpapi.WriteDomainError(w, r, domain.ErrSSOUnavailable)
		return
	}
	res, err := h.uc.SSO.CompleteSecondFactor(r.Context(), dto.Ticket, dto.Code, domain.NewClient(r.UserAgent(), clientKey(r)))
	h.respondWithSession(w, r, res, err)
}

// ListPasskeys handles GET /api/auth/passkeys.
func (h *Handlers) ListPasskeys(w http.ResponseWriter, r *http.Request) {
	list, err := h.uc.Passkeys.List(r.Context())
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.Passkeys(h.uc.Passkeys.Available(), list))
}

// BeginPasskeyRegistration handles POST /api/auth/passkeys/register/begin.
func (h *Handlers) BeginPasskeyRegistration(w http.ResponseWriter, r *http.Request) {
	opts, err := h.uc.Passkeys.BeginRegistration(r.Context())
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.RegistrationOptions(opts))
}

func decodeB64(fields map[string]string) (map[string][]byte, error) {
	out := map[string][]byte{}
	for k, v := range fields {
		b, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(v, "="))
		if err != nil {
			return nil, kernel.NewValidationError(k, "must be base64url")
		}
		out[k] = b
	}
	return out, nil
}

// FinishPasskeyRegistration handles POST /api/auth/passkeys/register/finish.
func (h *Handlers) FinishPasskeyRegistration(w http.ResponseWriter, r *http.Request) {
	var dto PasskeyRegistrationDTO
	if err := httpapi.DecodeJSON(w, r, &dto); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	b, err := decodeB64(map[string]string{"clientDataJSON": dto.ClientDataJSON, "attestationObject": dto.AttestationObject})
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	view, codes, err := h.uc.Passkeys.FinishRegistration(r.Context(), dto.Name, b["clientDataJSON"], b["attestationObject"])
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusCreated, presenter.RegisteredPasskey(view, codes))
}

// DeletePasskey handles DELETE /api/auth/passkeys/{id}.
func (h *Handlers) DeletePasskey(w http.ResponseWriter, r *http.Request) {
	var dto DeletePasskeyDTO
	if err := httpapi.DecodeJSON(w, r, &dto); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	req := usecase.DeletePasskeyRequest{ID: r.PathValue("id"), Password: dto.Password, ClientKey: clientKey(r)}
	if err := h.uc.Passkeys.Delete(r.Context(), req); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// PasskeyLogin handles POST /api/auth/passkeys/login (second login step).
func (h *Handlers) PasskeyLogin(w http.ResponseWriter, r *http.Request) {
	var dto PasskeyLoginDTO
	if err := httpapi.DecodeJSON(w, r, &dto); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	b, err := decodeB64(map[string]string{"credentialId": dto.CredentialID, "clientDataJSON": dto.ClientDataJSON,
		"authenticatorData": dto.AuthenticatorData, "signature": dto.Signature})
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	res, err := h.uc.Passkeys.FinishLogin(r.Context(), dto.Ticket, usecase.PasskeyAssertion{CredentialID: b["credentialId"],
		ClientDataJSON: b["clientDataJSON"], AuthenticatorData: b["authenticatorData"], Signature: b["signature"]},
		domain.NewClient(r.UserAgent(), clientKey(r)))
	h.respondWithSession(w, r, res, err)
}

func (dto KioskRequestDTO) input() usecase.KioskInput { return usecase.KioskInput(dto) }

// ListKiosks handles GET /api/auth/kiosks.
func (h *Handlers) ListKiosks(w http.ResponseWriter, r *http.Request) {
	list, err := h.uc.Kiosks.List(r.Context())
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.Kiosks(list))
}

// CreateKiosk handles POST /api/auth/kiosks; the link token is returned once.
func (h *Handlers) CreateKiosk(w http.ResponseWriter, r *http.Request) {
	var dto KioskRequestDTO
	if err := httpapi.DecodeJSON(w, r, &dto); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	k, token, err := h.uc.Kiosks.Create(r.Context(), dto.input())
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpapi.WriteJSON(w, http.StatusCreated, presenter.KioskCreatedDTO{Kiosk: presenter.Kiosk(k), Token: token})
}

// UpdateKiosk handles PUT /api/auth/kiosks/{id}.
func (h *Handlers) UpdateKiosk(w http.ResponseWriter, r *http.Request) {
	var dto KioskRequestDTO
	if err := httpapi.DecodeJSON(w, r, &dto); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	k, err := h.uc.Kiosks.Update(r.Context(), r.PathValue("id"), dto.input())
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.Kiosk(k))
}

// RenewKioskLink handles POST /api/auth/kiosks/{id}/link.
func (h *Handlers) RenewKioskLink(w http.ResponseWriter, r *http.Request) {
	token, err := h.uc.Kiosks.RenewLink(r.Context(), r.PathValue("id"))
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpapi.WriteJSON(w, http.StatusOK, presenter.KioskLinkDTO{Token: token})
}

// DeleteKiosk handles DELETE /api/auth/kiosks/{id}.
func (h *Handlers) DeleteKiosk(w http.ResponseWriter, r *http.Request) {
	if err := h.uc.Kiosks.Delete(r.Context(), r.PathValue("id")); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// KioskLogin handles POST /api/auth/kiosk/login: the token of the link
// (sent from the page, never in a URL the server sees) starts a session.
func (h *Handlers) KioskLogin(w http.ResponseWriter, r *http.Request) {
	var dto KioskLoginDTO
	if err := httpapi.DecodeJSON(w, r, &dto); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	res, err := h.uc.Kiosks.Login(r.Context(), dto.Token, clientKey(r), r.UserAgent())
	h.respondWithSession(w, r, res, err)
}

// KioskOptions handles GET /api/auth/kiosk: the options of the signed-in display.
func (h *Handlers) KioskOptions(w http.ResponseWriter, r *http.Request) {
	o, err := h.uc.Kiosks.Options(r.Context())
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.KioskOptions(o))
}

// ListInvites handles GET /api/auth/invites (#296).
func (h *Handlers) ListInvites(w http.ResponseWriter, r *http.Request) {
	list, err := h.uc.AccountLinks.Invites(r.Context())
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.Invites(list))
}

// CreateInvite handles POST /api/auth/invites; the token is returned once.
func (h *Handlers) CreateInvite(w http.ResponseWriter, r *http.Request) {
	var dto InviteRequestDTO
	if err := httpapi.DecodeJSON(w, r, &dto); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	v, token, err := h.uc.AccountLinks.CreateInvite(r.Context(), usecase.InviteInput(dto))
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusCreated, presenter.InviteCreatedDTO{Invite: presenter.Invite(v), Token: token})
}

// RevokeInvite handles DELETE /api/auth/invites/{id}.
func (h *Handlers) RevokeInvite(w http.ResponseWriter, r *http.Request) {
	if err := h.uc.AccountLinks.RevokeInvite(r.Context(), r.PathValue("id")); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// CreateResetLink handles POST /api/auth/accounts/{id}/reset-link.
func (h *Handlers) CreateResetLink(w http.ResponseWriter, r *http.Request) {
	token, expires, err := h.uc.AccountLinks.CreateResetLink(r.Context(), r.PathValue("id"))
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusCreated, presenter.ResetLinkDTO{Token: token, ExpiresAt: expires})
}

// InspectLink handles POST /api/auth/link/inspect: what an invitation or
// reset link is for. The token comes in the body, never in a URL.
func (h *Handlers) InspectLink(w http.ResponseWriter, r *http.Request) {
	var dto LinkTokenDTO
	if err := httpapi.DecodeJSON(w, r, &dto); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	info, err := h.uc.AccountLinks.Inspect(r.Context(), dto.Token, clientKey(r))
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	info.SSO = info.Purpose == domain.LinkInvite && h.uc.SSO != nil && h.uc.SSO.CanSignUp(r.Context())
	httpapi.WriteJSON(w, http.StatusOK, presenter.LinkInfo(info))
}

// AcceptLink handles POST /api/auth/link/accept: sets the password of the
// invited account or the reset one. It does not sign in.
func (h *Handlers) AcceptLink(w http.ResponseWriter, r *http.Request) {
	var dto AcceptLinkDTO
	if err := httpapi.DecodeJSON(w, r, &dto); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	info, err := h.uc.AccountLinks.Accept(r.Context(), usecase.AcceptLinkRequest{
		Token: dto.Token, Password: dto.Password, ClientKey: clientKey(r), UserAgent: r.UserAgent(),
	})
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.LinkInfo(info))
}

// RequestPasswordReset handles POST /api/auth/password-reset (#296). It
// answers 202 whether or not a mail was sent.
func (h *Handlers) RequestPasswordReset(w http.ResponseWriter, r *http.Request) {
	var dto PasswordResetRequestDTO
	if err := httpapi.DecodeJSON(w, r, &dto); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	if err := h.uc.PasswordReset.Request(r.Context(), dto.Name, clientKey(r)); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusAccepted)
}

// MyEmail handles GET /api/auth/email: the own address for reset links.
func (h *Handlers) MyEmail(w http.ResponseWriter, r *http.Request) {
	email, err := h.uc.PasswordReset.MyEmail(r.Context())
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.EmailDTO{Email: email})
}

// SetMyEmail handles PUT /api/auth/email; an empty address removes it.
func (h *Handlers) SetMyEmail(w http.ResponseWriter, r *http.Request) {
	var dto SetEmailDTO
	if err := httpapi.DecodeJSON(w, r, &dto); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	email, err := h.uc.PasswordReset.SetMyEmail(r.Context(), usecase.SetEmailRequest{Email: dto.Email, Password: dto.Password, ClientKey: clientKey(r)})
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.EmailDTO{Email: email})
}
