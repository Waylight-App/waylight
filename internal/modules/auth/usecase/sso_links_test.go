package usecase

import (
	"context"
	"errors"
	"slices"
	"testing"

	"waylight/internal/modules/auth/domain"
)

type fakeIdentities struct{ links []domain.IdentityLink }

func (f *fakeIdentities) Add(_ context.Context, l domain.IdentityLink) error {
	for _, x := range f.links {
		if x.Issuer == l.Issuer && x.Subject == l.Subject {
			return domain.ErrIdentityTaken
		}
	}
	f.links = append(f.links, l)
	return nil
}

func (f *fakeIdentities) Find(_ context.Context, issuer, subject string) (string, error) {
	for _, x := range f.links {
		if x.Issuer == issuer && x.Subject == subject {
			return x.AccountID, nil
		}
	}
	return "", domain.ErrIdentityNotFound
}

func (f *fakeIdentities) ListByAccount(_ context.Context, accountID string) ([]domain.IdentityLink, error) {
	var out []domain.IdentityLink
	for _, x := range f.links {
		if x.AccountID == accountID {
			out = append(out, x)
		}
	}
	return out, nil
}

func (f *fakeIdentities) Remove(_ context.Context, accountID, issuer, subject string) error {
	for i, x := range f.links {
		if x.AccountID == accountID && x.Issuer == issuer && x.Subject == subject {
			f.links = append(f.links[:i], f.links[i+1:]...)
			return nil
		}
	}
	return domain.ErrIdentityNotFound
}

func (f *fakeIdentities) PasswordSet(_ context.Context, accountID string) error {
	for i := range f.links {
		if f.links[i].AccountID == accountID {
			f.links[i].OnlySignIn = false
		}
	}
	return nil
}

func (f *fakeIdentities) RemoveAccount(_ context.Context, accountID string) error {
	kept := f.links[:0]
	for _, x := range f.links {
		if x.AccountID != accountID {
			kept = append(kept, x)
		}
	}
	f.links = kept
	return nil
}

// licenceStub answers like the ee/ module: sign in with any licence, link
// with full use only. removed are subjects the provider no longer lets in.
type licenceStub struct {
	signIn, link bool
	removed      []string
}

func (licenceStub) Resolve(context.Context, domain.ExternalIdentity) (string, error) {
	return "", domain.ErrSSONotAllowed
}

func (l licenceStub) Recheck(_ context.Context, id domain.ExternalIdentity, _ string) error {
	if slices.Contains(l.removed, id.Subject) {
		return domain.ErrSSONotAllowed
	}
	return nil
}

func (l licenceStub) SSOLicensed(context.Context) (bool, bool) { return l.signIn, l.link }

// Linking a sign-in (#527): the owner always, others with the licence; an
// expired licence keeps existing links working but allows no new ones.
func TestLinkedSignIns(t *testing.T) {
	e := newEnv().withAccount()
	member, _ := domain.NewMember("m1", "anna", "hash:x", e.clock.now)
	e.accounts.guests = map[string]domain.Account{"m1": member}
	ids := &fakeIdentities{}
	e.deps.Identities = ids
	provider := &fakeOIDC{}
	uc := NewSSO(e.deps, SSOConfig{OIDC: provider, Issuer: "https://login.example", LocalLogin: true})
	client := domain.Client{IP: "10.0.0.7"}

	link := func(account, subject string) error {
		_, state, err := uc.BeginLink(ctx, account, "10.0.0.1")
		if err != nil {
			return err
		}
		provider.id = domain.ExternalIdentity{Subject: subject, Email: subject + "@outlook.com"}
		res, _, err := uc.CompleteOIDC(ctx, state, "good", client)
		if err == nil && !res.Linked {
			t.Fatalf("%s: no link reported", account)
		}
		return err
	}
	signIn := func(subject string) (SessionResponse, error) {
		_, state, err := uc.BeginOIDC(ctx, "10.0.0.1")
		if err != nil {
			t.Fatal(err)
		}
		provider.id = domain.ExternalIdentity{Subject: subject}
		res, _, err := uc.CompleteOIDC(ctx, state, "good", client)
		return res, err
	}

	if err := link(domain.OwnerID, "owner-sub"); err != nil {
		t.Fatal(err)
	}
	if res, err := signIn("owner-sub"); err != nil || res.SessionToken == "" {
		t.Fatalf("owner: %+v %v", res, err)
	}
	if err := link("m1", "anna-sub"); !errors.Is(err, domain.ErrLinkNeedsLicence) {
		t.Fatalf("member without a licence: %v", err)
	}

	uc.SetExternalAccounts(licenceStub{signIn: true, link: true})
	if err := link("m1", "anna-sub"); err != nil {
		t.Fatal(err)
	}
	if err := link("m1", "owner-sub"); !errors.Is(err, domain.ErrIdentityTaken) {
		t.Fatalf("taken: %v", err)
	}
	if _, err := signIn("anna-sub"); err != nil {
		t.Fatalf("member: %v", err)
	}

	// Expired: the existing link still counts, a new one does not.
	uc.SetExternalAccounts(licenceStub{signIn: true, link: false})
	if _, err := signIn("anna-sub"); err != nil {
		t.Fatalf("member, expired licence: %v", err)
	}
	if _, _, err := uc.BeginLink(ctx, "m1", "10.0.0.1"); !errors.Is(err, domain.ErrLinkNeedsLicence) {
		t.Fatalf("new link, expired licence: %v", err)
	}
	// The provider took the member out of its groups: the link does not
	// bypass that, while the owner's link is never rechecked.
	uc.SetExternalAccounts(licenceStub{signIn: true, link: true, removed: []string{"anna-sub", "owner-sub"}})
	if _, err := signIn("anna-sub"); !errors.Is(err, domain.ErrSSONotAllowed) {
		t.Fatalf("member removed at the provider: %v", err)
	}
	if _, err := signIn("owner-sub"); err != nil {
		t.Fatalf("owner rechecked: %v", err)
	}
	// No licence at all: the member's link no longer signs in.
	uc.SetExternalAccounts(nil)
	if _, err := signIn("anna-sub"); !errors.Is(err, domain.ErrSSONotAllowed) {
		t.Fatalf("member, no licence: %v", err)
	}

	if err := uc.Unlink(ctx, domain.OwnerID, "owner-sub", client); err != nil {
		t.Fatal(err)
	}
	if links, _ := uc.Links(ctx, domain.OwnerID); len(links) != 0 {
		t.Fatalf("after unlink: %v", links)
	}
}

// An account created through its sign-in (#528) cannot lose it until a
// password is set.
func TestOnlySignInCannotBeDisconnected(t *testing.T) {
	e := newEnv().withAccount()
	ids := &fakeIdentities{links: []domain.IdentityLink{{AccountID: "m1", Issuer: "https://login.example", Subject: "s", OnlySignIn: true}}}
	e.deps.Identities = ids
	uc := NewSSO(e.deps, SSOConfig{OIDC: &fakeOIDC{}, Issuer: "https://login.example"})
	if err := uc.Unlink(ctx, "m1", "s", domain.Client{}); !errors.Is(err, domain.ErrIdentityOnlySignIn) {
		t.Fatalf("only sign-in removed: %v", err)
	}
	e.deps.passwordSet(ctx, "m1")
	if err := uc.Unlink(ctx, "m1", "s", domain.Client{}); err != nil {
		t.Fatalf("after a password was set: %v", err)
	}
}
