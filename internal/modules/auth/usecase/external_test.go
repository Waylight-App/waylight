package usecase

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"waylight/internal/modules/auth/domain"
)

func provisioningEnv(t *testing.T) (*env, *memGroups, Provisioning) {
	t.Helper()
	e := newEnv().withAccount()
	groups := newMemGroups()
	e.deps.Groups, e.deps.MembersEnabled = groups, true
	return e, groups, NewProvisioning(e.deps)
}

func groupNamesOf(g *memGroups, account string) []string {
	var out []string
	for _, gr := range g.groups {
		if slices.Contains(gr.Accounts(), account) {
			out = append(out, gr.Name())
		}
	}
	slices.Sort(out)
	return out
}

func TestProvisioningCreatesMembersWithFreeNames(t *testing.T) {
	e, _, p := provisioningEnv(t)
	first, err := p.CreateMember(ctx, "anna")
	if err != nil {
		t.Fatal(err)
	}
	second, err := p.CreateMember(ctx, "anna@example.org")
	if err != nil {
		t.Fatal(err)
	}
	a, _ := e.accounts.Get(ctx, first)
	b, _ := e.accounts.Get(ctx, second)
	if a.Name() != "anna" || b.Name() != "anna-2" || a.Role() != domain.RoleMember {
		t.Fatalf("names %q, %q", a.Name(), b.Name())
	}
}

func TestAccountNameFromProviderNames(t *testing.T) {
	for raw, want := range map[string]string{
		"Anna Weber":             "anna-weber",
		"anna.weber@example.org": "anna.weber",
		"Jörg Ünal":              "j-rg-nal",
		"!":                      "member",
		"a-very-long-name-that-does-not-fit-at-all": "a-very-long-name-that-does-not-f",
	} {
		if got := accountName(raw); got != want {
			t.Errorf("%q: got %q, want %q", raw, got, want)
		}
	}
}

func TestProvisioningNeedsMembersSwitchedOn(t *testing.T) {
	e, _, _ := provisioningEnv(t)
	e.deps.MembersEnabled = false
	if _, err := NewProvisioning(e.deps).CreateMember(ctx, "anna"); !errors.Is(err, domain.ErrMembersUnavailable) {
		t.Fatalf("got %v", err)
	}
}

func TestProvisioningKeepsGroupsInStep(t *testing.T) {
	_, groups, p := provisioningEnv(t)
	id, _ := p.CreateMember(ctx, "anna")
	if _, err := p.UpdateGroups(ctx, id, []string{"Office", "Sales"}, nil); err != nil {
		t.Fatal(err)
	}
	if got := groupNamesOf(groups, id); !slices.Equal(got, []string{"Office", "Sales"}) {
		t.Fatalf("after join: %v", got)
	}
	// Names match without regard to case, so the provider's spelling does not duplicate groups.
	if _, err := p.UpdateGroups(ctx, id, []string{"office"}, []string{"Sales"}); err != nil {
		t.Fatal(err)
	}
	if got := groupNamesOf(groups, id); !slices.Equal(got, []string{"Office"}) {
		t.Fatalf("after leave: %v", got)
	}
	if len(groups.groups) != 2 {
		t.Fatalf("groups: %d", len(groups.groups))
	}
}

func TestProvisioningLocksMembersOutAndEndsSessions(t *testing.T) {
	e, _, p := provisioningEnv(t)
	id, _ := p.CreateMember(ctx, "anna")
	if _, err := e.deps.issuer().issue(ctx, id, domain.Client{IP: "10.0.0.9"}); err != nil {
		t.Fatal(err)
	}
	if err := p.SetDisabled(ctx, id, true); err != nil {
		t.Fatal(err)
	}
	if a, _ := e.accounts.Get(ctx, id); !a.Disabled() {
		t.Fatal("not disabled")
	}
	for _, s := range e.sessions.byHash {
		if s.AccountID() == id {
			t.Fatal("session survived")
		}
	}
}

func TestProvisioningLeavesTheOwnerAlone(t *testing.T) {
	_, _, p := provisioningEnv(t)
	if err := p.SetDisabled(ctx, domain.OwnerID, true); err == nil {
		t.Fatal("owner disabled through the provider")
	}
	if _, err := p.UpdateGroups(ctx, domain.OwnerID, []string{"Office"}, nil); err == nil {
		t.Fatal("owner's groups changed through the provider")
	}
}

func TestProvisioningForDirectories(t *testing.T) {
	e, groups, p := provisioningEnv(t)
	anna, _ := p.CreateMember(ctx, "anna")
	ben, _ := p.CreateMember(ctx, "ben")

	g, err := p.SaveGroup(ctx, "", "Office", []string{anna})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.SaveGroup(ctx, g.ID(), "Front office", []string{anna, ben}); err != nil {
		t.Fatal(err)
	}
	m, err := p.Member(ctx, ben)
	if err != nil || m.Name != "ben" || !slices.Equal(m.Groups, []string{g.ID()}) {
		t.Fatalf("member: %+v %v", m, err)
	}
	if list, _ := p.Members(ctx); len(list) != 2 {
		t.Fatalf("members: %v", list)
	}
	// Only members can be put into a group from a directory.
	if _, err := p.SaveGroup(ctx, g.ID(), "Front office", []string{domain.OwnerID}); !errors.Is(err, domain.ErrMemberNotFound) {
		t.Fatalf("owner in a directory group: %v", err)
	}
	if err := p.DeleteMember(ctx, ben); err != nil {
		t.Fatal(err)
	}
	if _, err := e.accounts.Get(ctx, ben); err == nil {
		t.Fatal("member still there")
	}
	if got := groupNamesOf(groups, ben); len(got) != 0 {
		t.Fatalf("deleted member still in %v", got)
	}
	if err := p.DeleteGroup(ctx, g.ID()); err != nil || len(groups.groups) != 0 {
		t.Fatalf("delete group: %v, %d left", err, len(groups.groups))
	}
	if _, err := p.Member(ctx, domain.OwnerID); !errors.Is(err, domain.ErrMemberNotFound) {
		t.Fatalf("owner as member: %v", err)
	}
}

func TestDeletingAnAccountRunsTheHooks(t *testing.T) {
	e, _, _ := provisioningEnv(t)
	var deleted []string
	e.deps.Hooks = &AccountHooks{}
	e.deps.Hooks.OnDeleted(func(_ context.Context, id string) { deleted = append(deleted, id) })
	p := NewProvisioning(e.deps)
	id, _ := p.CreateMember(ctx, "anna")
	if err := p.DeleteMember(ctx, id); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(deleted, []string{id}) {
		t.Fatalf("hooks saw %v", deleted)
	}
}

func TestProvisioningTakesBackOnlyTheAdminRoleItGave(t *testing.T) {
	e, _, p := provisioningEnv(t)
	id, _ := p.CreateMember(ctx, "anna")
	role := func() (domain.Role, string) {
		a, _ := e.accounts.Get(ctx, id)
		return a.Role(), a.RoleSource()
	}
	if changed, err := p.SetAdmin(ctx, id, true, domain.RoleSourceSSO); err != nil || !changed {
		t.Fatalf("grant: %v %v", changed, err)
	}
	if r, src := role(); r != domain.RoleAdmin || src != domain.RoleSourceSSO {
		t.Fatalf("after grant: %s %q", r, src)
	}
	// The directory did not grant it, so it cannot take it back.
	if changed, _ := p.SetAdmin(ctx, id, false, domain.RoleSourceDirectory); changed {
		t.Fatal("another source took the role back")
	}
	// Open browser and app sessions of the admin end with the role.
	now := e.clock.Now()
	web, _ := domain.NewSession(id, domain.HashToken("web"), "p1", "c1", domain.Client{}, now, time.Hour)
	app, _ := domain.NewAppSession(id, domain.HashToken("app"), "p2", "c2", domain.Client{}, "phone", now)
	_ = e.sessions.Create(ctx, web)
	_ = e.sessions.Create(ctx, app)
	if changed, _ := p.SetAdmin(ctx, id, false, domain.RoleSourceSSO); !changed {
		t.Fatal("single sign-on could not take back its own grant")
	}
	if left, _ := e.sessions.ListActive(ctx, id, now); len(left) != 0 {
		t.Fatalf("sessions survived the demotion: %d", len(left))
	}
	// Made admin by hand: no provider takes it back.
	a, _ := e.accounts.Get(ctx, id)
	_ = a.SetRole(domain.RoleAdmin, domain.RoleSourceHand, e.clock.Now())
	_ = e.accounts.Update(ctx, a)
	if changed, _ := p.SetAdmin(ctx, id, false, domain.RoleSourceSSO); changed {
		t.Fatal("a hand-made admin was demoted")
	}
	if _, err := p.SetAdmin(ctx, domain.OwnerID, false, domain.RoleSourceSSO); err == nil {
		t.Fatal("the owner's role was touched")
	}
	if _, err := p.SetAdmin(ctx, id, true, "elsewhere"); err == nil {
		t.Fatal("unknown source accepted")
	}
}

// A provider's group names are not under the instance's control, so none of
// them may fail the sync.
func TestProvisioningSkipsInvalidAndSurplusGroups(t *testing.T) {
	_, groups, p := provisioningEnv(t)
	id, _ := p.CreateMember(ctx, "anna")
	joined, err := p.UpdateGroups(ctx, id, []string{strings.Repeat("x", 41), "Office"}, nil)
	if err != nil || !slices.Equal(joined, []string{"Office"}) {
		t.Fatalf("joined %v: %v", joined, err)
	}
	if got := groupNamesOf(groups, id); !slices.Equal(got, []string{"Office"}) {
		t.Fatalf("groups %v", got)
	}
	many := make([]string, domain.MaxGroups+5)
	for i := range many {
		many[i] = "group-" + strconv.Itoa(i)
	}
	if _, err := p.UpdateGroups(ctx, id, many, nil); err != nil {
		t.Fatal(err)
	}
	if len(groups.groups) != domain.MaxGroups {
		t.Fatalf("created %d groups", len(groups.groups))
	}
}
