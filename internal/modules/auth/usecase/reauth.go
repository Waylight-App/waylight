package usecase

import (
	"context"
	"errors"
	"fmt"

	"waylight/internal/modules/auth/domain"
)

// ConfirmIdentity re-checks the signed-in account's password and, when
// two-factor authentication is enabled, a current code. Other modules use
// it before dangerous operations such as restoring a backup (#46).
type ConfirmIdentity interface {
	Confirm(ctx context.Context, password, code, clientKey string) error
}

// confirmPassword checks the current password of the account accountID
// before a change to how it signs in or recovers. An account whose only way
// in is a linked sign-in has no known password (#528) and is not asked for
// one. Failures count like failed logins.
func (d Deps) confirmPassword(ctx context.Context, accountID, password, clientKey string) error {
	only, err := d.onlySignIn(ctx, accountID)
	if err != nil || only {
		return err
	}
	now := d.Clock.Now()
	if !d.Limiter.Begin(clientKey, now) {
		return domain.ErrTooManyAttempts
	}
	defer d.Limiter.End(clientKey)
	a, err := d.Accounts.Get(ctx, accountID)
	if err != nil {
		return err
	}
	ok, err := d.Hasher.Verify(password, a.PasswordHash())
	if err != nil {
		return fmt.Errorf("verify password: %w", err)
	}
	if !ok {
		d.Events.loginFailed(ctx, accountID, domain.NewClient("", clientKey), d.Limiter.RecordFailure(clientKey, accountID, now))
		return domain.ErrInvalidCredentials
	}
	d.Limiter.Succeeded(clientKey, accountID)
	return nil
}

// onlySignIn reports whether a linked sign-in is the account's only way in.
func (d Deps) onlySignIn(ctx context.Context, accountID string) (bool, error) {
	if d.Identities == nil {
		return false, nil
	}
	links, err := d.Identities.ListByAccount(ctx, accountID)
	if err != nil {
		return false, fmt.Errorf("list linked sign-ins: %w", err)
	}
	for _, l := range links {
		if l.OnlySignIn {
			return true, nil
		}
	}
	return false, nil
}

type confirmIdentity struct{ deps Deps }

// NewConfirmIdentity returns the use case.
func NewConfirmIdentity(deps Deps) ConfirmIdentity { return &confirmIdentity{deps: deps} }

// Confirm implements ConfirmIdentity; failures count towards the login
// rate limit and appear in the security log.
func (uc *confirmIdentity) Confirm(ctx context.Context, password, code, clientKey string) error {
	now := uc.deps.Clock.Now()
	if !uc.deps.Limiter.Begin(clientKey, now) {
		return domain.ErrTooManyAttempts
	}
	defer uc.deps.Limiter.End(clientKey)
	a, err := uc.deps.Accounts.Get(ctx, me(ctx))
	if err != nil {
		return err
	}
	ok, err := uc.deps.Hasher.Verify(password, a.PasswordHash())
	if err != nil {
		return fmt.Errorf("verify password: %w", err)
	}
	if !ok {
		uc.deps.Events.loginFailed(ctx, a.ID(), domain.Client{}, uc.deps.Limiter.RecordFailure(clientKey, a.ID(), now))
		return domain.ErrInvalidCredentials
	}
	if a.TOTPEnabled() {
		if err := uc.deps.checkSecondFactor(ctx, &a, code, now); err != nil {
			if errors.Is(err, domain.ErrInvalidTOTPCode) {
				uc.deps.Events.loginFailed(ctx, a.ID(), domain.Client{}, uc.deps.Limiter.RecordFailure(clientKey, a.ID(), now))
			}
			return err
		}
	}
	uc.deps.Limiter.Succeeded(clientKey, a.ID())
	return nil
}
