package usecase

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"time"
	"unicode/utf8"

	"waylight/internal/modules/auth/domain"
	"waylight/internal/shared/kernel"
)

// Policy holds instance-wide rules that admins set (#304). The zero value is
// the core behaviour: no extra rules.
type Policy struct {
	// RequireSecondFactor makes every account without TOTP or a passkey set
	// one up before it can use anything else.
	RequireSecondFactor bool
	// MinLength raises the minimum length of new passwords above
	// domain.MinPasswordLength. It is a number, not a secret; the name avoids
	// "password" because code scanners treat such fields as secrets.
	MinLength int
	// MaxSessionAge ends a session this long after sign-in, even while it is
	// in use; zero keeps sliding sessions without an upper limit.
	MaxSessionAge time.Duration
	// MemberModules lists the modules members may use; nil allows all.
	MemberModules []string
}

// alwaysForMembers are modules a member cannot work without, so a policy can
// never take them away. "modules" is the core's /api/modules, which tells the
// interface what to show, and "help" its in-app help (#678).
var alwaysForMembers = []string{"auth", "dashboard", "appearance", "onboarding", "search", "licence", "modules", "help"}

// MemberMayUse reports whether members may use a module.
func (p Policy) MemberMayUse(module string) bool {
	return p.MemberModules == nil || slices.Contains(alwaysForMembers, module) || slices.Contains(p.MemberModules, module)
}

// PolicySource provides the current policy (output port). Only the ee/
// admin policies (#304) set one. An error means the policy is unknown, and
// callers refuse what they were asked rather than run without it.
type PolicySource interface {
	Policy(ctx context.Context) (Policy, error)
}

// Policies holds the source once the server is built; Deps keep a pointer to
// it so every use case sees a source set later.
type Policies struct {
	mu  sync.Mutex
	src PolicySource
}

// Set installs the source.
func (p *Policies) Set(src PolicySource) {
	p.mu.Lock()
	p.src = src
	p.mu.Unlock()
}

// Current returns the policy in force; the zero Policy without a source.
func (p *Policies) Current(ctx context.Context) (Policy, error) {
	if p == nil {
		return Policy{}, nil
	}
	p.mu.Lock()
	src := p.src
	p.mu.Unlock()
	if src == nil {
		return Policy{}, nil
	}
	policy, err := src.Policy(ctx)
	if err != nil {
		return Policy{}, fmt.Errorf("load policy: %w", err)
	}
	return policy, nil
}

// newPassword applies the domain's password rules and the policy's minimum.
func (d Deps) newPassword(ctx context.Context, raw string) (domain.Password, error) {
	pw, err := domain.NewPassword(raw)
	if err != nil {
		return domain.Password{}, err
	}
	policy, err := d.Policies.Current(ctx)
	if err != nil {
		return domain.Password{}, err
	}
	if min := policy.MinLength; utf8.RuneCountInString(raw) < min {
		return domain.Password{}, kernel.NewValidationErrorf("password", "The password must be at least {min} characters long.", "min", min)
	}
	return pw, nil
}
