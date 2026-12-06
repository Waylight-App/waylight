package usecase

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"waylight/internal/modules/auth/domain"
	"waylight/internal/shared/kernel"
)

// fakeOTP accepts "<step>" style codes: the code is the step number padded
// to six digits, which keeps tests independent of real TOTP math.
type fakeOTP struct{ codes int }

func (*fakeOTP) NewSecret() (string, error)                            { return "SECRET", nil }
func (*fakeOTP) ProvisioningURI(secret, account, issuer string) string { return "otpauth://" + secret }
func (*fakeOTP) Verify(secret, code string, now time.Time) (int64, bool) {
	step := now.Unix() / 30
	if code == fmt.Sprintf("%06d", step%1_000_000) && secret != "" {
		return step, true
	}
	return 0, false
}
func (f *fakeOTP) NewRecoveryCode() (string, error) {
	f.codes++
	return fmt.Sprintf("code-%04d", f.codes), nil
}

func currentCode(c *fakeClock) string { return fmt.Sprintf("%06d", (c.now.Unix()/30)%1_000_000) }

func TestTwoFactorLifecycleAndLogin(t *testing.T) {
	e := newEnv().withAccount()
	e.deps.OTP = &fakeOTP{}
	tf := NewTwoFactor(e.deps)

	if _, err := tf.Confirm(ctx, "000000"); !errors.Is(err, domain.ErrTOTPNoEnrollment) {
		t.Fatalf("confirm without start: %v", err)
	}
	enr, err := tf.Start(ctx)
	if err != nil || enr.URI == "" {
		t.Fatalf("start: %v", err)
	}
	if _, err := tf.Confirm(ctx, "999999"); !errors.Is(err, domain.ErrInvalidTOTPCode) {
		t.Fatalf("wrong code confirmed: %v", err)
	}
	codes, err := tf.Confirm(ctx, currentCode(e.clock))
	if err != nil || len(codes) != domain.RecoveryCodeCount {
		t.Fatalf("confirm: %v %d", err, len(codes))
	}

	login := NewLogin(e.deps)
	if _, err := login.Execute(ctx, LoginRequest{Password: goodPassword, ClientKey: "ip"}); !errors.Is(err, kernel.ErrInvalid) {
		t.Fatalf("missing code must be asked for, got %v", err)
	}
	// The code used for confirmation cannot be replayed.
	if _, err := login.Execute(ctx, LoginRequest{Password: goodPassword, TOTPCode: currentCode(e.clock), ClientKey: "ip"}); !errors.Is(err, domain.ErrInvalidTOTPCode) {
		t.Fatalf("replay accepted: %v", err)
	}
	e.clock.now = e.clock.now.Add(30 * time.Second)
	if _, err := login.Execute(ctx, LoginRequest{Password: goodPassword, TOTPCode: currentCode(e.clock), ClientKey: "ip"}); err != nil {
		t.Fatalf("login with code: %v", err)
	}
	if _, err := login.Execute(ctx, LoginRequest{Password: goodPassword, TOTPCode: codes[0], ClientKey: "ip2"}); err != nil {
		t.Fatalf("login with recovery code: %v", err)
	}
	if _, err := login.Execute(ctx, LoginRequest{Password: goodPassword, TOTPCode: codes[0], ClientKey: "ip2"}); !errors.Is(err, domain.ErrInvalidTOTPCode) {
		t.Fatalf("recovery code reused: %v", err)
	}
	st, _ := tf.Status(ctx)
	if !st.Enabled || st.RecoveryCodesLeft != domain.RecoveryCodeCount-1 {
		t.Fatalf("status %+v", st)
	}
	if err := tf.Disable(ctx, DisableTwoFactorRequest{Password: "wrong", Code: codes[1], ClientKey: "ip3"}); !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("disable with wrong password: %v", err)
	}
	if err := tf.Disable(ctx, DisableTwoFactorRequest{Password: goodPassword, Code: codes[1], ClientKey: "ip3"}); err != nil {
		t.Fatal(err)
	}
	if _, err := login.Execute(ctx, LoginRequest{Password: goodPassword, ClientKey: "ip4"}); err != nil {
		t.Fatalf("login without 2FA after disable: %v", err)
	}
}

func TestSecondFactorRejectsACodeUsedMeanwhile(t *testing.T) {
	e := newEnv().withAccount()
	e.deps.OTP = &fakeOTP{}
	tf := NewTwoFactor(e.deps)
	_, _ = tf.Start(ctx)
	codes, _ := tf.Confirm(ctx, currentCode(e.clock))
	// Two requests loaded the account before either used the code.
	stale, _ := e.accounts.Get(ctx, domain.OwnerID)
	first := stale
	if err := e.deps.checkSecondFactor(ctx, &first, codes[0], e.clock.now); err != nil {
		t.Fatal(err)
	}
	if err := e.deps.checkSecondFactor(ctx, &stale, codes[0], e.clock.now); !errors.Is(err, domain.ErrInvalidTOTPCode) {
		t.Fatalf("recovery code used twice: %v", err)
	}
	e.clock.now = e.clock.now.Add(30 * time.Second)
	stale, _ = e.accounts.Get(ctx, domain.OwnerID)
	first = stale
	if err := e.deps.checkSecondFactor(ctx, &first, currentCode(e.clock), e.clock.now); err != nil {
		t.Fatal(err)
	}
	if err := e.deps.checkSecondFactor(ctx, &stale, currentCode(e.clock), e.clock.now); !errors.Is(err, domain.ErrInvalidTOTPCode) {
		t.Fatalf("TOTP code used twice: %v", err)
	}
}

func TestDisableTwoFactorKeepsRecoveryCodesForPasskeys(t *testing.T) {
	e := newEnv().withAccount()
	e.deps.OTP = &fakeOTP{}
	keys := &memPasskeys{}
	_ = keys.Create(ctx, domain.Passkey{ID: "p1", AccountID: domain.OwnerID})
	e.deps.Passkeys = keys
	tf := NewTwoFactor(e.deps)
	_, _ = tf.Start(ctx)
	codes, _ := tf.Confirm(ctx, currentCode(e.clock))
	if err := tf.Disable(ctx, DisableTwoFactorRequest{Password: goodPassword, Code: codes[0], ClientKey: "ip"}); err != nil {
		t.Fatal(err)
	}
	if a, _ := e.accounts.Get(ctx, domain.OwnerID); a.TOTPEnabled() || len(a.TwoFactor().RecoveryCodes) != domain.RecoveryCodeCount-1 {
		t.Fatalf("recovery codes must stay while passkeys remain: %+v", a.TwoFactor())
	}
}
