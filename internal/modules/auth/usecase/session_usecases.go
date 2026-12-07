package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"waylight/internal/modules/auth/domain"
	"waylight/internal/shared/kernel"
)

type logout struct{ sessions SessionRepository }

// NewLogout returns the Logout use case.
func NewLogout(sessions SessionRepository) Logout { return &logout{sessions: sessions} }

// Execute implements Logout. Logging out an unknown session is not an error.
func (uc *logout) Execute(ctx context.Context, req LogoutRequest) error {
	if req.SessionToken == "" {
		return nil
	}
	if err := uc.sessions.Delete(ctx, domain.HashToken(req.SessionToken)); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

type authenticate struct {
	sessions SessionRepository
	accounts AccountRepository
	groups   GroupRepository
	prefs    PreferenceRepository
	clock    Clock
	ttl      time.Duration
	policies *Policies
	passkeys PasskeyRepository
}

// NewAuthenticate returns the Authenticate use case. groups and prefs may
// be nil; then principals carry no groups and no preferences.
func NewAuthenticate(sessions SessionRepository, accounts AccountRepository, groups GroupRepository, prefs PreferenceRepository, clock Clock, ttl SessionTTL) Authenticate {
	return NewAuthenticateWithPolicies(sessions, accounts, groups, prefs, clock, ttl, nil, nil)
}

// NewAuthenticateWithPolicies also applies the admin policies (#304): the
// maximum session age and the second factor every account must have.
// passkeys may be nil when passkeys are off.
func NewAuthenticateWithPolicies(sessions SessionRepository, accounts AccountRepository, groups GroupRepository,
	prefs PreferenceRepository, clock Clock, ttl SessionTTL, policies *Policies, passkeys PasskeyRepository) Authenticate {
	return &authenticate{sessions: sessions, accounts: accounts, groups: groups, prefs: prefs, clock: clock, ttl: ttl.Duration(),
		policies: policies, passkeys: passkeys}
}

// Execute implements Authenticate and extends sliding sessions.
func (uc *authenticate) Execute(ctx context.Context, req AuthenticateRequest) (AuthenticateResponse, error) {
	now := uc.clock.Now()
	s, err := validSession(ctx, uc.sessions, req.SessionToken, now)
	if err != nil {
		return AuthenticateResponse{}, err
	}
	// The account is loaded on every request so that disabling a guest or
	// changing its tabs takes effect immediately.
	a, err := uc.accounts.Get(ctx, s.AccountID())
	if errors.Is(err, domain.ErrGuestNotFound) || errors.Is(err, domain.ErrAccountNotFound) || (err == nil && a.Disabled()) {
		_ = uc.sessions.Delete(ctx, s.TokenHash())
		return AuthenticateResponse{}, domain.ErrSessionInvalid
	}
	if err != nil {
		return AuthenticateResponse{}, fmt.Errorf("load account: %w", err)
	}
	policy, err := uc.policies.Current(ctx)
	if err != nil {
		return AuthenticateResponse{}, err
	}
	if s.Outlived(now, policy.MaxSessionAge) {
		_ = uc.sessions.Delete(ctx, s.TokenHash())
		return AuthenticateResponse{}, domain.ErrSessionInvalid
	}
	ttl := uc.ttl
	if s.IsApp() {
		ttl = domain.AppSessionTTL
	}
	refreshed := s.Refresh(now, ttl)
	if refreshed {
		if err := uc.sessions.Update(ctx, s); err != nil {
			return AuthenticateResponse{}, fmt.Errorf("refresh session: %w", err)
		}
	}
	p := principalOf(a)
	if s.IsApp() {
		p.AppSession = s.PublicID()
	}
	if policy.RequireSecondFactor && a.Role() != domain.RoleKiosk {
		if p.SecondFactorMissing, err = uc.secondFactorMissing(ctx, a); err != nil {
			return AuthenticateResponse{}, err
		}
	}
	// Groups are read on every request like the account, so a change takes
	// effect at once. The owner is in none (ADR 0018); admins are people and
	// can be in groups like members (ADR 0022).
	if uc.groups != nil && !a.IsOwner() {
		if p.Groups, err = uc.groups.GroupsOf(ctx, a.ID()); err != nil {
			return AuthenticateResponse{}, fmt.Errorf("load groups: %w", err)
		}
	}
	// Only the owner chooses whether new records start private; members and
	// admins always start private (kernel.DefaultVisibility).
	if uc.prefs != nil && a.IsOwner() {
		if p.PrivateByDefault, err = uc.prefs.PrivateByDefault(ctx, a.ID()); err != nil {
			return AuthenticateResponse{}, fmt.Errorf("load preferences: %w", err)
		}
	}
	return AuthenticateResponse{CSRFToken: s.CSRFToken(), ExpiresAt: s.ExpiresAt(), Refreshed: refreshed, Principal: p}, nil
}

type changePassword struct{ deps Deps }

// NewChangePassword returns the ChangePassword use case.
func NewChangePassword(deps Deps) ChangePassword { return &changePassword{deps: deps} }

// Execute implements ChangePassword. All other sessions are revoked so a
// possibly compromised session cannot outlive the password change. A browser
// gets a new session; the app keeps its own, whose token it cannot receive
// again through a cookie (#559).
func (uc *changePassword) Execute(ctx context.Context, req ChangePasswordRequest) (SessionResponse, error) {
	now := uc.deps.Clock.Now()
	if !uc.deps.Limiter.Begin(req.ClientKey, now) {
		return SessionResponse{}, domain.ErrTooManyAttempts
	}
	defer uc.deps.Limiter.End(req.ClientKey)
	account, err := uc.deps.Accounts.Get(ctx, me(ctx))
	if err != nil {
		return SessionResponse{}, err
	}
	ok, err := uc.deps.Hasher.Verify(req.CurrentPassword, account.PasswordHash())
	if err != nil {
		return SessionResponse{}, fmt.Errorf("verify password: %w", err)
	}
	if !ok {
		uc.deps.Events.loginFailed(ctx, account.ID(), domain.NewClient(req.UserAgent, req.ClientKey), uc.deps.Limiter.RecordFailure(req.ClientKey, account.ID(), now))
		return SessionResponse{}, domain.ErrInvalidCredentials
	}
	password, err := uc.deps.newPassword(ctx, req.NewPassword)
	if err != nil {
		return SessionResponse{}, err
	}
	hash, err := uc.deps.Hasher.Hash(password.String())
	if err != nil {
		return SessionResponse{}, fmt.Errorf("hash password: %w", err)
	}
	if err := account.ChangePasswordHash(hash, now); err != nil {
		return SessionResponse{}, err
	}
	if err := uc.deps.Accounts.Update(ctx, account); err != nil {
		return SessionResponse{}, fmt.Errorf("update account: %w", err)
	}
	uc.deps.Limiter.Succeeded(req.ClientKey, account.ID())
	client := domain.NewClient(req.UserAgent, req.ClientKey)
	uc.deps.Events.record(ctx, domain.EventPasswordChanged, account.ID(), client, "")
	if domain.IsAppSessionToken(req.SessionToken) {
		return uc.keepOnly(ctx, account.ID(), req.SessionToken)
	}
	if err := uc.deps.Sessions.DeleteAllFor(ctx, account.ID()); err != nil {
		return SessionResponse{}, fmt.Errorf("revoke sessions: %w", err)
	}
	return uc.deps.issuer().issue(ctx, account.ID(), client)
}

// keepOnly revokes all sessions of the account but the caller's app session.
// The response carries no session token, as the caller keeps the one it has.
func (uc *changePassword) keepOnly(ctx context.Context, accountID, token string) (SessionResponse, error) {
	if _, err := uc.deps.Sessions.DeleteAllExcept(ctx, accountID, domain.HashToken(token)); err != nil {
		return SessionResponse{}, fmt.Errorf("revoke sessions: %w", err)
	}
	s, err := validSession(ctx, uc.deps.Sessions, token, uc.deps.Clock.Now())
	if err != nil {
		return SessionResponse{}, err
	}
	return SessionResponse{CSRFToken: s.CSRFToken(), ExpiresAt: s.ExpiresAt()}, nil
}

type resetAccount struct {
	deps   Deps
	tokens TokenRepository
}

// NewResetAccount returns the ResetAccount use case.
func NewResetAccount(deps Deps, tokens TokenRepository) ResetAccount {
	return &resetAccount{deps: deps, tokens: tokens}
}

// Execute implements ResetAccount. Everything that signs in as the owner
// goes with the account (passkeys, API tokens and linked sign-ins), so
// none of it carries over to whoever sets the instance up again.
func (uc *resetAccount) Execute(ctx context.Context) error {
	if err := uc.deps.Sessions.DeleteAll(ctx); err != nil {
		return fmt.Errorf("delete sessions: %w", err)
	}
	if err := uc.tokens.DeleteAll(ctx); err != nil {
		return fmt.Errorf("delete api tokens: %w", err)
	}
	if uc.deps.Passkeys != nil {
		if err := uc.deps.Passkeys.DeleteByAccount(ctx, domain.OwnerID); err != nil {
			return fmt.Errorf("delete passkeys: %w", err)
		}
	}
	if uc.deps.Identities != nil {
		if err := uc.deps.Identities.RemoveAccount(ctx, domain.OwnerID); err != nil {
			return fmt.Errorf("delete linked sign-ins: %w", err)
		}
	}
	if err := uc.deps.Accounts.Delete(ctx, domain.OwnerID); err != nil && !errors.Is(err, domain.ErrAccountNotFound) {
		return fmt.Errorf("delete account: %w", err)
	}
	return nil
}

type purgeExpiredSessions struct {
	sessions SessionRepository
	clock    Clock
}

// NewPurgeExpiredSessions returns the PurgeExpiredSessions use case.
func NewPurgeExpiredSessions(sessions SessionRepository, clock Clock) PurgeExpiredSessions {
	return &purgeExpiredSessions{sessions: sessions, clock: clock}
}

// Execute implements PurgeExpiredSessions.
func (uc *purgeExpiredSessions) Execute(ctx context.Context) (int64, error) {
	n, err := uc.sessions.DeleteExpired(ctx, uc.clock.Now())
	if err != nil {
		return 0, fmt.Errorf("purge sessions: %w", err)
	}
	return n, nil
}

type manageSessions struct {
	sessions SessionRepository
	clock    Clock
	events   *Recorder
}

// NewManageSessions returns the ManageSessions use cases; events may be nil.
func NewManageSessions(sessions SessionRepository, clock Clock, events *Recorder) ManageSessions {
	return &manageSessions{sessions: sessions, clock: clock, events: events}
}

// List implements ManageSessions; the caller's session is marked as current.
func (uc *manageSessions) List(ctx context.Context, currentToken string) ([]SessionView, error) {
	list, err := uc.sessions.ListActive(ctx, me(ctx), uc.clock.Now())
	if err != nil {
		return nil, fmt.Errorf("list sessions: %w", err)
	}
	current := domain.HashToken(currentToken)
	out := make([]SessionView, 0, len(list))
	for _, s := range list {
		out = append(out, SessionView{
			ID: s.PublicID(), Device: s.Device(), UserAgent: s.Client().UserAgent, ClientIP: s.Client().IP, CreatedAt: s.CreatedAt(),
			LastSeenAt: s.RefreshedAt(), ExpiresAt: s.ExpiresAt(), Current: s.TokenHash() == current,
		})
	}
	return out, nil
}

// Revoke implements ManageSessions.
func (uc *manageSessions) Revoke(ctx context.Context, _ string, sessionID string) error {
	if err := uc.sessions.DeleteByPublicID(ctx, me(ctx), sessionID); err != nil {
		return err
	}
	uc.events.record(ctx, domain.EventSessionRevoked, me(ctx), domain.Client{}, "")
	return nil
}

// RevokeOthers implements ManageSessions: every session except the caller's ends.
func (uc *manageSessions) RevokeOthers(ctx context.Context, currentToken string) (int64, error) {
	n, err := uc.sessions.DeleteAllExcept(ctx, me(ctx), domain.HashToken(currentToken))
	if err != nil {
		return 0, fmt.Errorf("revoke sessions: %w", err)
	}
	uc.events.record(ctx, domain.EventLogoutEverywhere, me(ctx), domain.Client{}, fmt.Sprintf("%d sessions", n))
	return n, nil
}

// AppSessionActive implements kernel.AppSessions.
func (uc *manageSessions) AppSessionActive(ctx context.Context, accountID, publicID string) (bool, error) {
	list, err := uc.sessions.ListActive(ctx, accountID, uc.clock.Now())
	if err != nil {
		return false, fmt.Errorf("list sessions: %w", err)
	}
	for _, s := range list {
		if s.IsApp() && s.PublicID() == publicID {
			return true, nil
		}
	}
	return false, nil
}

func principalOf(a domain.Account) kernel.Principal {
	return kernel.Principal{AccountID: a.ID(), Role: string(a.Role()), Tabs: a.Tabs()}
}

// secondFactorMissing reports an account with neither TOTP nor a passkey.
func (uc *authenticate) secondFactorMissing(ctx context.Context, a domain.Account) (bool, error) {
	if a.TOTPEnabled() {
		return false, nil
	}
	if uc.passkeys == nil {
		return true, nil
	}
	keys, err := uc.passkeys.ListByAccount(ctx, a.ID())
	if err != nil {
		return false, fmt.Errorf("list passkeys: %w", err)
	}
	return len(keys) == 0, nil
}
