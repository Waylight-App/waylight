package usecase

import (
	"context"
	"fmt"

	"waylight/internal/modules/auth/domain"
	"waylight/internal/shared/kernel"
)

// Deps bundles the output ports shared by the auth use cases.
type Deps struct {
	Accounts AccountRepository
	Sessions SessionRepository
	Hasher   PasswordHasher
	Tokens   TokenGenerator
	Limiter  AttemptLimiter
	Clock    Clock
	TTL      SessionTTL
	IDs      kernel.IDGenerator
	OTP      OneTimePasswords
	// Events records security events; nil disables the log (tests).
	Events *Recorder
	// InstanceName is what the instance is called in authenticator apps and
	// account mail (#305); nil means the product's name.
	InstanceName kernel.InstanceName
	// PasswordLoginDisabled turns off the owner's password login once SSO
	// works (guests keep their passwords; reset-account still recovers).
	PasswordLoginDisabled bool
	// Passkeys, WebAuthn and Challenges enable passkeys; nil disables them.
	Passkeys   PasskeyRepository
	WebAuthn   WebAuthnVerifier
	Challenges *Challenges
	// Groups enables groups (#294); nil disables them.
	Groups GroupRepository
	// Preferences stores per-account preferences; nil disables them.
	Preferences PreferenceRepository
	// MembersEnabled allows creating member accounts. It stays false until
	// the personal-content modules filter by owner (ADR 0018), because a
	// member could otherwise read and change everyone's notes.
	MembersEnabled bool
	// Directory lets members sign in with a directory password (#396); nil or
	// empty checks every name locally.
	Directory *DirectoryLogin
	// Policies holds the admin policies (#304); nil or empty means none.
	Policies *Policies
	// Hooks tell other modules about deleted accounts; nil runs none.
	Hooks *AccountHooks
	// Identities stores sign-ins at the provider linked to accounts (#527);
	// nil disables linking.
	Identities IdentityRepository
}

func (d Deps) issuer() sessionIssuer {
	return sessionIssuer{sessions: d.Sessions, tokens: d.Tokens, ids: d.IDs, clock: d.Clock, ttl: d.TTL.Duration()}
}

type setupAccount struct {
	deps     Deps
	setup    SetupTokenVerifier
	observer SetupObserver
}

// NewSetupAccount returns the SetupAccount use case; observer is notified
// after the account was created.
func NewSetupAccount(deps Deps, setup SetupTokenVerifier, observer SetupObserver) SetupAccount {
	return &setupAccount{deps: deps, setup: setup, observer: observer}
}

// Execute implements SetupAccount. The setup token prevents anyone else in
// the network from claiming a freshly started instance.
func (uc *setupAccount) Execute(ctx context.Context, req SetupRequest) (SessionResponse, error) {
	now := uc.deps.Clock.Now()
	if !uc.deps.Limiter.Begin(req.ClientKey, now) {
		return SessionResponse{}, domain.ErrTooManyAttempts
	}
	defer uc.deps.Limiter.End(req.ClientKey)
	_, exists, err := loadAccount(ctx, uc.deps.Accounts)
	if err != nil {
		return SessionResponse{}, err
	}
	if exists {
		return SessionResponse{}, domain.ErrAlreadySetUp
	}
	if !uc.setup.Verify(req.SetupToken) {
		uc.deps.Limiter.RecordFailure(req.ClientKey, domain.OwnerID, now)
		return SessionResponse{}, domain.ErrInvalidSetupToken
	}
	password, err := uc.deps.newPassword(ctx, req.Password)
	if err != nil {
		return SessionResponse{}, err
	}
	hash, err := uc.deps.Hasher.Hash(password.String())
	if err != nil {
		return SessionResponse{}, fmt.Errorf("hash password: %w", err)
	}
	account, err := domain.NewAccount(hash, now)
	if err != nil {
		return SessionResponse{}, err
	}
	if err := uc.deps.Accounts.Create(ctx, account); err != nil {
		return SessionResponse{}, err
	}
	uc.deps.Limiter.Succeeded(req.ClientKey, domain.OwnerID)
	uc.observer.AccountCreated(ctx, req.Profile, req.OnlineExamples)
	client := domain.NewClient(req.UserAgent, req.ClientKey)
	uc.deps.Events.loginSucceeded(ctx, domain.OwnerID, client, "setup")
	return uc.deps.issuer().issue(ctx, domain.OwnerID, client)
}
