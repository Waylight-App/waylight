package usecase

import (
	"context"
	"fmt"
	"time"

	"waylight/internal/modules/auth/domain"
	"waylight/internal/shared/kernel"
)

// GuestView describes a guest for the owner's settings.
type GuestView struct {
	ID        string
	Name      string
	Tabs      []string
	Disabled  bool
	CreatedAt time.Time
}

// NewGuestRequest is the input of Guests.Create.
type NewGuestRequest struct {
	Name     string
	Password string
	Tabs     []string
}

// UpdateGuestRequest is the input of Guests.Update; an empty password keeps it.
type UpdateGuestRequest struct {
	ID       string
	Tabs     []string
	Disabled bool
	Password string
}

// Guests manages read-only guest accounts (input port, owner only).
type Guests interface {
	List(ctx context.Context) ([]GuestView, error)
	Create(ctx context.Context, req NewGuestRequest) (GuestView, error)
	Update(ctx context.Context, req UpdateGuestRequest) (GuestView, error)
	Delete(ctx context.Context, id string) error
}

type guests struct{ deps Deps }

// NewGuests returns the guest management use cases.
func NewGuests(deps Deps) Guests { return &guests{deps: deps} }

// adminOnly lets the owner, admins (ADR 0022) and the system through. It is
// an allow-list on purpose: a new role is refused until someone decides
// otherwise.
func adminOnly(ctx context.Context) error {
	p := kernel.PrincipalFrom(ctx)
	if p.Role != string(domain.RoleOwner) && p.Role != string(domain.RoleAdmin) && !p.IsSystem() {
		return domain.ErrOwnerOnly
	}
	return nil
}

// ownerOnly lets only the owner and the system through, for what acts as
// the owner: API tokens carry the owner's ID, so an admin creating one could
// read the owner's private records with it.
func ownerOnly(ctx context.Context) error {
	if p := kernel.PrincipalFrom(ctx); p.Role != string(domain.RoleOwner) && !p.IsSystem() {
		if p.Role == string(domain.RoleAdmin) {
			return domain.ErrOwnerAlone
		}
		return domain.ErrOwnerOnly
	}
	return nil
}

func guestView(a domain.Account) GuestView {
	return GuestView{ID: a.ID(), Name: a.Name(), Tabs: a.Tabs(), Disabled: a.Disabled(), CreatedAt: a.CreatedAt()}
}

// List implements Guests.
func (uc *guests) List(ctx context.Context) ([]GuestView, error) {
	if err := adminOnly(ctx); err != nil {
		return nil, err
	}
	all, err := uc.deps.Accounts.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list accounts: %w", err)
	}
	out := []GuestView{}
	for _, a := range all {
		if a.Role() == domain.RoleGuest {
			out = append(out, guestView(a))
		}
	}
	return out, nil
}

func (uc *guests) hash(ctx context.Context, raw string) (string, error) {
	password, err := uc.deps.newPassword(ctx, raw)
	if err != nil {
		return "", err
	}
	h, err := uc.deps.Hasher.Hash(password.String())
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return h, nil
}

// Create implements Guests.
func (uc *guests) Create(ctx context.Context, req NewGuestRequest) (GuestView, error) {
	existing, err := uc.List(ctx)
	if err != nil {
		return GuestView{}, err
	}
	if len(existing) >= domain.MaxGuests {
		return GuestView{}, domain.ErrTooManyGuests
	}
	hash, err := uc.hash(ctx, req.Password)
	if err != nil {
		return GuestView{}, err
	}
	g, err := domain.NewGuest(uc.deps.IDs.NewID(), req.Name, hash, req.Tabs, uc.deps.Clock.Now())
	if err != nil {
		return GuestView{}, err
	}
	if err := uc.deps.Accounts.Create(ctx, g); err != nil {
		return GuestView{}, err
	}
	uc.deps.Events.record(ctx, domain.EventGuestChanged, g.ID(), domain.Client{}, "created "+g.Name())
	return guestView(g), nil
}

func (uc *guests) guest(ctx context.Context, id string) (domain.Account, error) {
	if err := adminOnly(ctx); err != nil {
		return domain.Account{}, err
	}
	if id == domain.OwnerID {
		return domain.Account{}, domain.ErrOwnerNotAGuest
	}
	a, err := uc.deps.Accounts.Get(ctx, id)
	if err == nil && a.Role() != domain.RoleGuest {
		return domain.Account{}, domain.ErrGuestNotFound // kiosk displays are managed apart
	}
	return a, err
}

// Update implements Guests. Disabling a guest or changing its password ends
// its sessions.
func (uc *guests) Update(ctx context.Context, req UpdateGuestRequest) (GuestView, error) {
	g, err := uc.guest(ctx, req.ID)
	if err != nil {
		return GuestView{}, err
	}
	now := uc.deps.Clock.Now()
	if err := g.SetGuestAccess(req.Tabs, req.Disabled, now); err != nil {
		return GuestView{}, err
	}
	if req.Password != "" {
		hash, err := uc.hash(ctx, req.Password)
		if err != nil {
			return GuestView{}, err
		}
		if err := g.ChangePasswordHash(hash, now); err != nil {
			return GuestView{}, err
		}
	}
	if err := uc.deps.Accounts.Update(ctx, g); err != nil {
		return GuestView{}, fmt.Errorf("update guest: %w", err)
	}
	if req.Password != "" {
		uc.deps.passwordSet(ctx, g.ID())
	}
	if req.Disabled || req.Password != "" {
		if err := uc.deps.Sessions.DeleteAllFor(ctx, g.ID()); err != nil {
			return GuestView{}, fmt.Errorf("end guest sessions: %w", err)
		}
	}
	uc.deps.Events.record(ctx, domain.EventGuestChanged, g.ID(), domain.Client{}, "updated "+g.Name())
	return guestView(g), nil
}

// Delete implements Guests.
func (uc *guests) Delete(ctx context.Context, id string) error {
	g, err := uc.guest(ctx, id)
	if err != nil {
		return err
	}
	if err := uc.deps.Sessions.DeleteAllFor(ctx, g.ID()); err != nil {
		return fmt.Errorf("end guest sessions: %w", err)
	}
	if uc.deps.Passkeys != nil {
		if err := uc.deps.Passkeys.DeleteByAccount(ctx, g.ID()); err != nil {
			return err
		}
	}
	if uc.deps.Groups != nil {
		if err := uc.deps.Groups.RemoveAccount(ctx, g.ID()); err != nil {
			return fmt.Errorf("leave groups: %w", err)
		}
	}
	if err := uc.deps.Accounts.Delete(ctx, g.ID()); err != nil {
		return err
	}
	uc.deps.Hooks.accountDeleted(ctx, g.ID())
	uc.deps.Events.record(ctx, domain.EventGuestChanged, g.ID(), domain.Client{}, "deleted "+g.Name())
	return nil
}

// GuestScope tells what the instance opens up for accounts that are not the
// admin (output port, implemented in the composition root): for a guest, the
// modules serving the widgets on its tabs and the routes that stay closed;
// for a member, the data kind of every module (ADR 0018).
type GuestScope interface {
	ReachForTabs(ctx context.Context, tabs []string) (domain.GuestReach, error)
	// DataKinds maps module names to their data kind.
	DataKinds() map[string]string
	// ModuleOfPath names the module that serves an API path. Data kinds,
	// guest reach and policies are keyed by module name, and a module's
	// routes need not start with it, so every rule asks this one resolver.
	ModuleOfPath(path string) string
}

// Authorizer decides whether the principal may call an endpoint (input
// port used by the request guard).
type Authorizer interface {
	Authorize(ctx context.Context, p kernel.Principal, method, path string) error
}

type authorizer struct {
	scope    GuestScope
	policies *Policies
}

// NewAuthorizer returns the authorization decision; scope may be nil (then
// guests can only use the self-service endpoints).
func NewAuthorizer(scope GuestScope) Authorizer { return &authorizer{scope: scope} }

// NewAuthorizerWithPolicies also applies the admin policies (#304): the
// required second factor and the modules members may use.
func NewAuthorizerWithPolicies(scope GuestScope, policies *Policies) Authorizer {
	return &authorizer{scope: scope, policies: policies}
}

// Authorize implements Authorizer: the owner may do everything, members
// what domain.MemberMayAccess allows, guests what domain.GuestMayAccess
// allows. An unknown role is refused.
func (uc *authorizer) Authorize(ctx context.Context, p kernel.Principal, method, path string) error {
	if p.SecondFactorMissing && !domain.SecondFactorSetupPath(method, path) {
		return domain.ErrSecondFactorRequired
	}
	module := domain.ModuleOfPath(path)
	if uc.scope != nil {
		module = uc.scope.ModuleOfPath(path)
	}
	if p.Role == string(domain.RoleMember) {
		policy, err := uc.policies.Current(ctx)
		if err != nil {
			return err
		}
		if !policy.MemberMayUse(module) {
			return domain.ErrMemberNotAllowed
		}
	}
	switch {
	case p.IsToken():
		if !domain.TokenMayAccess(p.Scopes, method, path) {
			return domain.ErrTokenScope
		}
		return nil
	case p.Role == string(domain.RoleOwner) || p.IsSystem():
		return nil
	case p.Role == string(domain.RoleAdmin):
		if domain.OwnerOnlyPath(path) {
			return domain.ErrOwnerAlone
		}
		return nil
	case p.Role == string(domain.RoleMember):
		var kinds map[string]string
		if uc.scope != nil {
			kinds = uc.scope.DataKinds()
		}
		if !domain.MemberMayAccess(method, path, module, kinds) {
			return domain.ErrMemberNotAllowed
		}
		return nil
	case !p.TabScoped():
		return domain.ErrMemberNotAllowed
	}
	reach := domain.GuestReach{Modules: map[string]bool{}}
	if uc.scope != nil {
		r, err := uc.scope.ReachForTabs(ctx, p.Tabs)
		if err != nil {
			return fmt.Errorf("resolve guest scope: %w", err)
		}
		reach = r
	}
	allowed := domain.GuestMayAccess(method, path, module, reach)
	if p.IsKiosk() {
		allowed = domain.KioskMayAccess(method, path, module, reach)
	}
	if !allowed {
		return domain.ErrReadOnly
	}
	return nil
}
