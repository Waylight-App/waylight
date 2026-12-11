package usecase

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"waylight/internal/modules/auth/domain"
	"waylight/internal/shared/kernel"
)

// ssoStateTTL bounds the time between leaving for the provider and coming back.
const ssoStateTTL = 10 * time.Minute

// maxPendingSSO bounds memory for started but unfinished sign-ins.
const maxPendingSSO = 1000

// maxPendingSSOPerClient bounds the unfinished sign-ins of one client, so a
// single client cannot use up maxPendingSSO for everyone else. A person
// needs one, a few with several tabs.
const maxPendingSSOPerClient = 10

// OIDCProvider is the OpenID Connect relying party (output port).
type OIDCProvider interface {
	AuthCodeURL(ctx context.Context, state, nonce, verifier string) (string, error)
	// Exchange redeems the code and returns the verified identity.
	Exchange(ctx context.Context, code, verifier, nonce string) (domain.ExternalIdentity, error)
	// EndSessionURL is where the browser ends its session at the provider;
	// "" when the provider has no such endpoint.
	EndSessionURL(ctx context.Context) (string, error)
}

// ExternalAccounts decides who besides the owner signs in through OpenID
// Connect (output port, #302). It is set only in builds with the ee/ single
// sign-on; without it, SSO stays the owner's (ADR 0013). Resolve returns the
// account to sign in, creating or updating it as needed, or an error to
// refuse the person.
type ExternalAccounts interface {
	Resolve(ctx context.Context, id domain.ExternalIdentity) (accountID string, err error)
	// Recheck applies the provider's current answer to a linked sign-in
	// (#527) of accountID. For a member the provider provisioned it locks
	// out, syncs groups and takes back the admin role like Resolve, and an
	// error refuses the sign-in; accounts it did not provision pass.
	Recheck(ctx context.Context, id domain.ExternalIdentity, accountID string) error
}

// SSOConfig configures single sign-on for the owner.
type SSOConfig struct {
	// OIDC is nil when OpenID Connect is not configured.
	OIDC    OIDCProvider
	Mapping domain.IdentityMapping
	// HeaderUsers may sign in via the trusted proxy header; empty disables it.
	HeaderUsers []string
	// LocalLogin allows the owner's password login (guests always can).
	LocalLogin bool
	// Require2FA asks for the local TOTP code after SSO when it is enabled.
	Require2FA bool
	// Button names the provider on the sign-in page (#514).
	Button SSOButton
	// AutoRedirect sends the sign-in page straight to the provider when no
	// password form is offered (#514).
	AutoRedirect bool
	// ProviderLogout ends the session at the provider as well on logout
	// (#1061), so an automatic redirect does not sign the person back in.
	ProviderLogout bool
	// Issuer is the provider's issuer URL; linked sign-ins are stored per
	// issuer, so a different provider never matches an old link (#527).
	Issuer string
	// Device signs in with a Microsoft account by code (#535); nil when not
	// available. DeviceIssuer is its issuer URL.
	Device       DeviceProvider
	DeviceIssuer string
}

// SSOButton is how the sign-in page labels the single sign-on button.
type SSOButton struct {
	// Label is the provider's name ("Microsoft"); empty for the generic text.
	Label string
	// Icon is one of the bundled icons ("microsoft", "key") or empty.
	Icon string
}

// SSOStatus tells the login page which methods exist.
type SSOStatus struct {
	// Microsoft: sign in with a Microsoft account by code (#535).
	Microsoft    bool
	OIDC         bool
	Header       bool
	LocalLogin   bool
	Button       SSOButton
	AutoRedirect bool
	// ProviderLogout: after logout the browser goes to LogoutURL (#1061).
	ProviderLogout bool
}

// SSO signs the owner in through an identity provider or a trusted proxy
// (input port). All methods end in the normal session creation.
type SSO interface {
	Status() SSOStatus
	// LogoutURL is the provider's end-session URL to send the browser to
	// after logout; "" when provider logout is off or not offered.
	LogoutURL(ctx context.Context) (string, error)
	// BeginOIDC returns the provider URL and the state to bind to the
	// browser; clientKey identifies the client for the per-client limit.
	BeginOIDC(ctx context.Context, clientKey string) (redirect, state string, err error)
	// CompleteOIDC finishes the code flow. With Require2FA it returns
	// domain.ErrSSOSecondFactorNeed and a ticket for CompleteSecondFactor.
	CompleteOIDC(ctx context.Context, state, code string, client domain.Client) (SessionResponse, string, error)
	// HeaderLogin trusts the user name a trusted proxy authenticated.
	HeaderLogin(ctx context.Context, user string, client domain.Client) (SessionResponse, string, error)
	CompleteSecondFactor(ctx context.Context, ticket, code string, client domain.Client) (SessionResponse, error)
	// BeginLink starts linking a sign-in at the provider to the signed-in
	// account (#527); CompleteOIDC then returns a response with Linked set.
	BeginLink(ctx context.Context, accountID, clientKey string) (redirect, state string, err error)
	// Links lists the sign-ins linked to an account.
	Links(ctx context.Context, accountID string) ([]domain.IdentityLink, error)
	// Unlink removes one of the account's linked sign-ins.
	Unlink(ctx context.Context, accountID, subject string, client domain.Client) error
	// CanSignUp tells whether invitations may be accepted through the
	// provider (#528).
	CanSignUp(ctx context.Context) bool
	// BeginSignUp starts the provider's sign-in to accept an invitation;
	// CompleteOIDC then creates the account, links the sign-in and signs in.
	BeginSignUp(ctx context.Context, token, clientKey string) (redirect, state string, err error)
	// SetInviteSignUp connects the invitations; called once while built.
	SetInviteSignUp(s InviteSignUp)
	// BeginDevice starts signing in with Microsoft by code (#535): to link
	// the sign-in to linkAccount, or to sign in when it is "".
	BeginDevice(ctx context.Context, linkAccount, clientKey string) (DeviceFlow, error)
	// PollDevice tells whether the code was confirmed and finishes the flow.
	PollDevice(ctx context.Context, flowID string, client domain.Client) (DeviceResult, error)
	// SetExternalAccounts lets other people sign in through OpenID Connect
	// (#302). It is called once while the server is built.
	SetExternalAccounts(e ExternalAccounts)
}

type pendingSSO struct {
	nonce, verifier string
	expires         time.Time
	// link is the account that started linking a sign-in (#527), "" for a
	// sign-in.
	link string
	// invite and inviteClient are the invitation accepted through the
	// provider and the client key it was checked for (#528).
	invite, inviteClient string
	// client started the flow; it counts against maxPendingSSOPerClient.
	client string
}

// pendingTicket waits for the local second factor of one account.
type pendingTicket struct {
	account string
	expires time.Time
}

type sso struct {
	deps Deps
	// invites accepts invitations through the provider (#528); set once.
	invites InviteSignUp
	cfg     SSOConfig

	mu       sync.Mutex
	pending  map[string]pendingSSO    // state -> flow data
	tickets  map[string]pendingTicket // second-factor tickets
	devices  map[string]deviceFlow    // device flows by id (#535)
	external ExternalAccounts
}

// NewSSO returns the single sign-on use cases.
func NewSSO(deps Deps, cfg SSOConfig) SSO {
	return &sso{deps: deps, cfg: cfg, pending: map[string]pendingSSO{}, tickets: map[string]pendingTicket{}, devices: map[string]deviceFlow{}}
}

// SetExternalAccounts implements SSO.
func (uc *sso) SetExternalAccounts(e ExternalAccounts) {
	uc.mu.Lock()
	uc.external = e
	uc.mu.Unlock()
}

// Status implements SSO.
func (uc *sso) Status() SSOStatus {
	st := SSOStatus{OIDC: uc.cfg.OIDC != nil, Header: len(uc.cfg.HeaderUsers) > 0, LocalLogin: uc.cfg.LocalLogin,
		Microsoft: uc.cfg.Device != nil && uc.deps.Identities != nil}
	if st.OIDC {
		st.Button = uc.cfg.Button
		// Only without a password form: otherwise people could never reach it.
		st.AutoRedirect = uc.cfg.AutoRedirect && !uc.cfg.LocalLogin
		st.ProviderLogout = uc.providerLogout()
	}
	return st
}

// providerLogout tells whether logging out leads to the provider. With a
// password form the session may not come from the provider at all, and
// nothing signs the person back in on its own, so it stays untouched.
func (uc *sso) providerLogout() bool {
	return uc.cfg.OIDC != nil && uc.cfg.ProviderLogout && !uc.cfg.LocalLogin
}

// LogoutURL implements SSO.
func (uc *sso) LogoutURL(ctx context.Context) (string, error) {
	if !uc.providerLogout() {
		return "", nil
	}
	url, err := uc.cfg.OIDC.EndSessionURL(ctx)
	if err != nil {
		return "", errProviderUnreachable(err)
	}
	return url, nil
}

func (uc *sso) token() (string, error) {
	t, err := uc.deps.Tokens.NewToken()
	if err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}
	return t, nil
}

func (uc *sso) prune(now time.Time) {
	for k, p := range uc.pending {
		if now.After(p.expires) {
			delete(uc.pending, k)
		}
	}
	for k, t := range uc.tickets {
		if now.After(t.expires) {
			delete(uc.tickets, k)
		}
	}
}

// BeginOIDC implements SSO.
func (uc *sso) BeginOIDC(ctx context.Context, clientKey string) (string, string, error) {
	if uc.cfg.OIDC == nil {
		return "", "", domain.ErrSSOUnavailable
	}
	return uc.begin(ctx, "", clientKey)
}

// begin starts the code flow; link is the account that links the sign-in,
// or "" to sign in.
func (uc *sso) begin(ctx context.Context, link, clientKey string) (string, string, error) {
	return uc.beginWith(ctx, pendingSSO{link: link, client: clientKey})
}

// beginWith starts the code flow for what p says (sign in, link, sign up).
func (uc *sso) beginWith(ctx context.Context, p pendingSSO) (string, string, error) {
	state, err := uc.token()
	if err != nil {
		return "", "", err
	}
	nonce, err := uc.token()
	if err != nil {
		return "", "", err
	}
	verifier, err := uc.token()
	if err != nil {
		return "", "", err
	}
	url, err := uc.cfg.OIDC.AuthCodeURL(ctx, state, nonce, verifier)
	if err != nil {
		return "", "", errProviderUnreachable(err)
	}
	now := uc.deps.Clock.Now()
	uc.mu.Lock()
	defer uc.mu.Unlock()
	uc.prune(now)
	if len(uc.pending) >= maxPendingSSO || uc.pendingOf(p.client) >= maxPendingSSOPerClient {
		return "", "", domain.ErrTooManyAttempts
	}
	p.nonce, p.verifier, p.expires = nonce, verifier, now.Add(ssoStateTTL)
	uc.pending[state] = p
	return url, state, nil
}

// pendingOf counts the unfinished sign-ins of one client; callers hold mu.
func (uc *sso) pendingOf(client string) int {
	n := 0
	for _, p := range uc.pending {
		if p.client == client {
			n++
		}
	}
	return n
}

// CompleteOIDC implements SSO.
func (uc *sso) CompleteOIDC(ctx context.Context, state, code string, client domain.Client) (SessionResponse, string, error) {
	if uc.cfg.OIDC == nil {
		return SessionResponse{}, "", domain.ErrSSOUnavailable
	}
	now := uc.deps.Clock.Now()
	uc.mu.Lock()
	p, ok := uc.pending[state]
	delete(uc.pending, state) // single use
	uc.mu.Unlock()
	if !ok || state == "" || now.After(p.expires) {
		return SessionResponse{}, "", domain.ErrSSOStateInvalid
	}
	id, err := uc.cfg.OIDC.Exchange(ctx, code, p.verifier, p.nonce)
	if err != nil {
		uc.deps.Events.loginFailed(ctx, domain.OwnerID, client, uc.deps.Limiter.RecordFailure(client.IP, "", now))
		return SessionResponse{}, "", kernel.NewPublicErrorf(kernel.ErrUnauthorized, "The identity provider did not confirm the sign-in: {detail}", "detail", err.Error())
	}
	id.Provider, id.Issuer = "oidc", uc.cfg.Issuer
	if p.link != "" {
		return uc.completeLink(ctx, p.link, id, client)
	}
	if p.invite != "" {
		res, err := uc.completeSignUp(ctx, p.invite, p.inviteClient, id, client)
		return res, "", err
	}
	return uc.finish(ctx, id, client)
}

// HeaderLogin implements SSO; the caller has checked that the request came
// from a trusted proxy.
func (uc *sso) HeaderLogin(ctx context.Context, user string, client domain.Client) (SessionResponse, string, error) {
	if len(uc.cfg.HeaderUsers) == 0 {
		return SessionResponse{}, "", domain.ErrSSOUnavailable
	}
	id := domain.ExternalIdentity{Provider: "header", Subject: user}
	if user == "" || !(domain.IdentityMapping{Subjects: uc.cfg.HeaderUsers}).Allows(id) {
		uc.deps.Events.loginFailed(ctx, domain.OwnerID, client, false)
		return SessionResponse{}, "", domain.ErrSSONotAllowed
	}
	return uc.finish(ctx, id, client)
}

func (uc *sso) finish(ctx context.Context, id domain.ExternalIdentity, client domain.Client) (SessionResponse, string, error) {
	accountID := domain.OwnerID
	// A sign-in linked to an account (#527) wins over the lists of the
	// configuration: the person proved both sides while signed in.
	linked := ""
	if id.Provider != "header" {
		var err error
		if linked, err = uc.linkedAccount(ctx, id); err != nil {
			uc.deps.Events.record(ctx, domain.EventLoginFailed, domain.OwnerID, client, "sso: linked account not allowed")
			return SessionResponse{}, "", domain.ErrSSONotAllowed
		}
	}
	switch {
	case linked != "":
		if err := uc.recheckLinked(ctx, id, linked); err != nil {
			uc.deps.Events.record(ctx, domain.EventLoginFailed, linked, client, "sso: "+id.Subject+" not allowed")
			return SessionResponse{}, "", domain.ErrSSONotAllowed
		}
		accountID = linked
	case id.Provider == "microsoft":
		// Microsoft accounts only sign in once linked (#535): the address of a
		// personal account is not verified, so no list can let it in.
		uc.deps.Events.record(ctx, domain.EventLoginFailed, domain.OwnerID, client, "microsoft: not linked")
		return SessionResponse{}, "", domain.ErrDeviceNotLinked
	case id.Provider == "oidc" && !uc.cfg.Mapping.Allows(id):
		uc.mu.Lock()
		external := uc.external
		uc.mu.Unlock()
		resolved, err := uc.resolveExternal(ctx, external, id)
		if err != nil {
			uc.deps.Events.record(ctx, domain.EventLoginFailed, domain.OwnerID, client, "sso: "+id.Subject+" not allowed")
			return SessionResponse{}, "", domain.ErrSSONotAllowed
		}
		accountID = resolved
	}
	account, err := uc.deps.Accounts.Get(ctx, accountID)
	if errors.Is(err, domain.ErrAccountNotFound) && accountID == domain.OwnerID {
		return SessionResponse{}, "", domain.ErrSetupRequired
	}
	if err != nil {
		return SessionResponse{}, "", err
	}
	if account.Disabled() {
		uc.deps.Events.record(ctx, domain.EventLoginFailed, accountID, client, "sso: account disabled")
		return SessionResponse{}, "", domain.ErrSSONotAllowed
	}
	if uc.cfg.Require2FA && account.TOTPEnabled() {
		ticket, err := uc.token()
		if err != nil {
			return SessionResponse{}, "", err
		}
		uc.mu.Lock()
		uc.prune(uc.deps.Clock.Now())
		uc.tickets[ticket] = pendingTicket{account: accountID, expires: uc.deps.Clock.Now().Add(ssoStateTTL)}
		uc.mu.Unlock()
		return SessionResponse{}, ticket, domain.ErrSSOSecondFactorNeed
	}
	uc.deps.Limiter.Succeeded(client.IP, accountID)
	uc.deps.Events.loginSucceeded(ctx, accountID, client, id.Provider)
	res, err := uc.deps.issuer().issue(ctx, accountID, client)
	return res, "", err
}

// recheckLinked lets ExternalAccounts apply the provider's current groups to
// a linked OpenID Connect sign-in of someone other than the owner, so leaving
// the provider's groups has the same effect with and without a link.
func (uc *sso) recheckLinked(ctx context.Context, id domain.ExternalIdentity, accountID string) error {
	uc.mu.Lock()
	external := uc.external
	uc.mu.Unlock()
	if external == nil || id.Provider != "oidc" || accountID == domain.OwnerID {
		return nil
	}
	return external.Recheck(ctx, id, accountID)
}

// resolveExternal asks ExternalAccounts about someone who is not the owner.
// Only members can be signed in this way: the port must not hand out the
// owner's or a guest's account.
func (uc *sso) resolveExternal(ctx context.Context, external ExternalAccounts, id domain.ExternalIdentity) (string, error) {
	if external == nil {
		return "", domain.ErrSSONotAllowed
	}
	accountID, err := external.Resolve(ctx, id)
	if err != nil {
		return "", err
	}
	a, err := uc.deps.Accounts.Get(ctx, accountID)
	if err != nil {
		return "", err
	}
	if !a.IsPerson() {
		return "", domain.ErrSSONotAllowed
	}
	return accountID, nil
}

// CompleteSecondFactor implements SSO.
func (uc *sso) CompleteSecondFactor(ctx context.Context, ticket, code string, client domain.Client) (SessionResponse, error) {
	now := uc.deps.Clock.Now()
	if !uc.deps.Limiter.Begin(client.IP, now) {
		return SessionResponse{}, domain.ErrTooManyAttempts
	}
	defer uc.deps.Limiter.End(client.IP)
	uc.mu.Lock()
	t, ok := uc.tickets[ticket]
	uc.mu.Unlock()
	if !ok || now.After(t.expires) {
		return SessionResponse{}, domain.ErrSSOStateInvalid
	}
	account, err := uc.deps.Accounts.Get(ctx, t.account)
	if err != nil {
		return SessionResponse{}, err
	}
	if err := uc.deps.checkSecondFactor(ctx, &account, code, now); err != nil {
		uc.deps.Events.loginFailed(ctx, t.account, client, uc.deps.Limiter.RecordFailure(client.IP, t.account, now))
		return SessionResponse{}, err
	}
	uc.mu.Lock()
	delete(uc.tickets, ticket)
	uc.mu.Unlock()
	uc.deps.Limiter.Succeeded(client.IP, t.account)
	uc.deps.Events.loginSucceeded(ctx, t.account, client, "sso+totp")
	return uc.deps.issuer().issue(ctx, t.account, client)
}

// errProviderUnreachable is the public error for a provider that did not
// answer as expected.
func errProviderUnreachable(err error) error {
	return kernel.NewPublicErrorf(kernel.ErrUnavailable, "The identity provider could not be reached: {detail}", "detail", err.Error())
}
