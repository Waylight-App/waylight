package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"waylight/internal/modules/auth/domain"
	"waylight/internal/shared/kernel"
)

type fakeOIDC struct {
	id    domain.ExternalIdentity
	err   error
	nonce string
	// endSession is the provider's end-session URL; empty for none.
	endSession string
}

func (f *fakeOIDC) EndSessionURL(context.Context) (string, error) { return f.endSession, nil }

func (f *fakeOIDC) AuthCodeURL(_ context.Context, state, nonce, _ string) (string, error) {
	f.nonce = nonce
	return "https://id.example/auth?state=" + state, nil
}

func (f *fakeOIDC) Exchange(_ context.Context, code, _, nonce string) (domain.ExternalIdentity, error) {
	if code != "good" || nonce != f.nonce {
		return domain.ExternalIdentity{}, errors.New("invalid grant")
	}
	return f.id, f.err
}

func TestOIDCLogin(t *testing.T) {
	e := newEnv().withAccount()
	provider := &fakeOIDC{id: domain.ExternalIdentity{Subject: "s1", Email: "me@example.org", EmailVerified: true}}
	uc := NewSSO(e.deps, SSOConfig{OIDC: provider, Mapping: domain.IdentityMapping{Emails: []string{"me@example.org"}}, LocalLogin: true})
	client := domain.Client{IP: "10.0.0.2"}

	_, state, err := uc.BeginOIDC(ctx, "10.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	res, _, err := uc.CompleteOIDC(ctx, state, "good", client)
	if err != nil || res.SessionToken == "" {
		t.Fatalf("%+v %v", res, err)
	}
	if _, _, err := uc.CompleteOIDC(ctx, state, "good", client); !errors.Is(err, domain.ErrSSOStateInvalid) {
		t.Fatalf("state reused: %v", err)
	}
	_, state, _ = uc.BeginOIDC(ctx, "10.0.0.1")
	if _, _, err := uc.CompleteOIDC(ctx, state, "bad", client); !errors.Is(err, kernel.ErrUnauthorized) {
		t.Fatalf("bad code: %v", err)
	}

	provider.id = domain.ExternalIdentity{Subject: "s2", Email: "intruder@example.org", EmailVerified: true}
	_, state, _ = uc.BeginOIDC(ctx, "10.0.0.1")
	if _, _, err := uc.CompleteOIDC(ctx, state, "good", client); !errors.Is(err, domain.ErrSSONotAllowed) {
		t.Fatalf("unlisted user: %v", err)
	}

	_, state, _ = uc.BeginOIDC(ctx, "10.0.0.1")
	e.clock.now = e.clock.now.Add(11 * time.Minute)
	if _, _, err := uc.CompleteOIDC(ctx, state, "good", client); !errors.Is(err, domain.ErrSSOStateInvalid) {
		t.Fatalf("expired state: %v", err)
	}
}

func TestSSORequiresLocalSecondFactor(t *testing.T) {
	e := newEnv().withAccount()
	owner, _ := e.accounts.Get(ctx, domain.OwnerID)
	_ = owner.StartTOTPEnrollment("SECRET")
	_ = owner.ConfirmTOTP(1, []string{"abcd-efgh"})
	_ = e.accounts.Update(ctx, owner)
	uc := NewSSO(e.deps, SSOConfig{HeaderUsers: []string{"me"}, Require2FA: true, LocalLogin: true})
	client := domain.Client{IP: "10.0.0.3"}
	_, ticket, err := uc.HeaderLogin(ctx, "me", client)
	if !errors.Is(err, domain.ErrSSOSecondFactorNeed) || ticket == "" {
		t.Fatalf("expected a ticket: %v", err)
	}
	if _, err := uc.CompleteSecondFactor(ctx, ticket, "000000", client); err == nil {
		t.Fatal("wrong code accepted")
	}
	res, err := uc.CompleteSecondFactor(ctx, ticket, "abcd-efgh", client)
	if err != nil || res.SessionToken == "" {
		t.Fatalf("%+v %v", res, err)
	}
	if _, _, err := uc.HeaderLogin(ctx, "someone-else", client); !errors.Is(err, domain.ErrSSONotAllowed) {
		t.Fatalf("unlisted header user: %v", err)
	}
}

func TestPasswordLoginCanBeDisabled(t *testing.T) {
	e := newEnv().withAccount()
	e.deps.PasswordLoginDisabled = true
	if _, err := NewLogin(e.deps).Execute(ctx, LoginRequest{Password: goodPassword, ClientKey: "x"}); !errors.Is(err, domain.ErrLocalLoginDisabled) {
		t.Fatalf("password login still possible: %v", err)
	}
}

// externalByEmail stands in for the ee/ single sign-on (#302): it maps an
// e-mail address to an account, or refuses.
type externalByEmail map[string]string

func (m externalByEmail) Resolve(_ context.Context, id domain.ExternalIdentity) (string, error) {
	if acc, ok := m[id.Email]; ok {
		return acc, nil
	}
	return "", errors.New("not allowed")
}

func (externalByEmail) Recheck(context.Context, domain.ExternalIdentity, string) error { return nil }

func TestOIDCSignsInMembersThroughExternalAccounts(t *testing.T) {
	e := newEnv().withAccount()
	member, _ := domain.NewMember("m1", "anna", "hash", e.clock.now)
	guest, _ := domain.NewGuest("g1", "kiosk-ish", "hash", nil, e.clock.now)
	e.accounts.guests = map[string]domain.Account{"m1": member, "g1": guest}
	provider := &fakeOIDC{}
	uc := NewSSO(e.deps, SSOConfig{OIDC: provider, Mapping: domain.IdentityMapping{Emails: []string{"me@example.org"}}, LocalLogin: true})
	client := domain.Client{IP: "10.0.0.3"}
	login := func(email string) (SessionResponse, error) {
		provider.id = domain.ExternalIdentity{Subject: email, Email: email, EmailVerified: true}
		_, state, err := uc.BeginOIDC(ctx, "10.0.0.1")
		if err != nil {
			t.Fatal(err)
		}
		res, _, err := uc.CompleteOIDC(ctx, state, "good", client)
		return res, err
	}

	// Without the port (a core build) only the owner signs in.
	if _, err := login("anna@example.org"); !errors.Is(err, domain.ErrSSONotAllowed) {
		t.Fatalf("member without the port: %v", err)
	}
	uc.SetExternalAccounts(externalByEmail{"anna@example.org": "m1", "guest@example.org": "g1", "owner@example.org": domain.OwnerID})
	if res, err := login("anna@example.org"); err != nil || res.SessionToken == "" {
		t.Fatalf("member: %+v %v", res, err)
	}
	if got := e.sessions.lastAccount(); got != "m1" {
		t.Fatalf("session belongs to %q", got)
	}
	// The owner's mapping still wins, and the port is never asked about it.
	if _, err := login("me@example.org"); err != nil || e.sessions.lastAccount() != domain.OwnerID {
		t.Fatalf("owner: %v, %q", err, e.sessions.lastAccount())
	}
	// The port may only hand out members.
	for _, email := range []string{"guest@example.org", "owner@example.org", "stranger@example.org"} {
		if _, err := login(email); !errors.Is(err, domain.ErrSSONotAllowed) {
			t.Errorf("%s: %v", email, err)
		}
	}
	// A disabled member stays out even when the provider lets them in.
	_ = member.SetMemberAccess(true, e.clock.now)
	e.accounts.guests["m1"] = member
	if _, err := login("anna@example.org"); !errors.Is(err, domain.ErrSSONotAllowed) {
		t.Fatalf("disabled member: %v", err)
	}
}

// The sign-in page learns the provider's name, and is skipped only when it
// offers no password form (#514).
func TestSSOStatusButtonAndRedirect(t *testing.T) {
	e := newEnv()
	button := SSOButton{Label: "Microsoft", Icon: "microsoft"}
	st := NewSSO(e.deps, SSOConfig{OIDC: &fakeOIDC{}, Button: button, AutoRedirect: true, LocalLogin: true}).Status()
	if st.Button != button || st.AutoRedirect {
		t.Fatalf("with a password form: %+v", st)
	}
	if st := NewSSO(e.deps, SSOConfig{OIDC: &fakeOIDC{}, AutoRedirect: true}).Status(); !st.AutoRedirect {
		t.Fatalf("without a password form: %+v", st)
	}
	if st := NewSSO(e.deps, SSOConfig{HeaderUsers: []string{"me"}, Button: button, AutoRedirect: true}).Status(); st.AutoRedirect || st.Button.Label != "" {
		t.Fatalf("without OIDC: %+v", st)
	}
}

// TestSSOLogoutURL: provider logout (#1061) is used only when turned on and
// OpenID Connect is configured.
func TestSSOLogoutURL(t *testing.T) {
	e := newEnv()
	ctx := context.Background()
	provider := &fakeOIDC{endSession: "https://id.example/end"}
	on := NewSSO(e.deps, SSOConfig{OIDC: provider, ProviderLogout: true})
	if got, err := on.LogoutURL(ctx); err != nil || got != "https://id.example/end" || !on.Status().ProviderLogout {
		t.Fatalf("on: %q, %v, %+v", got, err, on.Status())
	}
	off := NewSSO(e.deps, SSOConfig{OIDC: provider})
	if got, _ := off.LogoutURL(ctx); got != "" || off.Status().ProviderLogout {
		t.Fatalf("off: %q", got)
	}
	local := NewSSO(e.deps, SSOConfig{OIDC: provider, ProviderLogout: true, LocalLogin: true})
	if got, _ := local.LogoutURL(ctx); got != "" || local.Status().ProviderLogout {
		t.Fatalf("with a password form: %q", got)
	}
	header := NewSSO(e.deps, SSOConfig{HeaderUsers: []string{"me"}, ProviderLogout: true})
	if got, _ := header.LogoutURL(ctx); got != "" || header.Status().ProviderLogout {
		t.Fatalf("without OIDC: %q", got)
	}
}

// fakeDevice starts device flows that never get confirmed.
type fakeDevice struct{ started int }

func (f *fakeDevice) StartDevice(context.Context) (DeviceStart, error) {
	f.started++
	return DeviceStart{DeviceCode: "dc", UserCode: "UC", VerificationURI: "https://login.example/device",
		ExpiresIn: 15 * time.Minute, Interval: 5 * time.Second}, nil
}

func (f *fakeDevice) PollDevice(context.Context, string) (domain.ExternalIdentity, error) {
	return domain.ExternalIdentity{}, ErrDevicePending
}

// One client cannot fill the shared room for started sign-ins.
func TestSSOFlowsAreLimitedPerClient(t *testing.T) {
	e := newEnv().withAccount()
	e.deps.Identities = &fakeIdentities{}
	device := &fakeDevice{}
	uc := NewSSO(e.deps, SSOConfig{OIDC: &fakeOIDC{}, Device: device, LocalLogin: true})
	for range maxPendingSSOPerClient {
		if _, _, err := uc.BeginOIDC(ctx, "10.0.0.66"); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := uc.BeginOIDC(ctx, "10.0.0.66"); !errors.Is(err, domain.ErrTooManyAttempts) {
		t.Fatalf("redirect past the client's limit: %v", err)
	}
	if _, _, err := uc.BeginOIDC(ctx, "10.0.0.7"); err != nil {
		t.Fatalf("another client refused: %v", err)
	}

	for range maxDeviceFlowsPerClient {
		if _, err := uc.BeginDevice(ctx, "", "10.0.0.66"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := uc.BeginDevice(ctx, "", "10.0.0.66"); !errors.Is(err, domain.ErrTooManyAttempts) {
		t.Fatalf("device flow past the client's limit: %v", err)
	}
	if device.started != maxDeviceFlowsPerClient {
		t.Fatalf("the provider was asked %d times", device.started)
	}
	if _, err := uc.BeginDevice(ctx, "", "10.0.0.7"); err != nil {
		t.Fatalf("another client refused: %v", err)
	}
	// Expired flows free the room again.
	e.clock.now = e.clock.now.Add(time.Hour)
	if _, _, err := uc.BeginOIDC(ctx, "10.0.0.66"); err != nil {
		t.Fatalf("after expiry: %v", err)
	}
	if _, err := uc.BeginDevice(ctx, "", "10.0.0.66"); err != nil {
		t.Fatalf("device flow after expiry: %v", err)
	}
}
