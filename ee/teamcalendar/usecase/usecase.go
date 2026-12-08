// Package usecase holds the team calendar use cases (#299): a person shares
// one of their own calendar subscriptions with a group or everyone, and the
// others see its events in their agenda.
//
// Ring: Use Cases.
package usecase

import (
	"context"

	"waylight/internal/shared/kernel"
)

// Account is an own calendar subscription and who else sees it.
type Account struct {
	ID, Name   string
	Visibility kernel.Visibility
}

// Sharing is the calendar's side (output port).
type Sharing interface {
	// OwnAccounts lists the principal's connected Google and Microsoft
	// accounts; sharing one shares its enabled calendars.
	OwnAccounts(ctx context.Context) ([]Account, error)
	ShareAccount(ctx context.Context, id string, v kernel.Visibility) error
}

// Service implements the use cases.
type Service struct{ sharing Sharing }

// New returns the service.
func New(s Sharing) *Service { return &Service{sharing: s} }

// errNoPerson refuses guests, kiosk displays and tokens: they have no
// calendars of their own to share.
var errNoPerson = kernel.NewPublicError(kernel.ErrForbidden, "Only members and admins share calendars.")

func person(ctx context.Context) error {
	p := kernel.PrincipalFrom(ctx)
	if p.TabScoped() || p.IsToken() || p.AccountID == "" {
		return errNoPerson
	}
	return nil
}

// Accounts returns the principal's own connected accounts and who sees them.
func (s *Service) Accounts(ctx context.Context) ([]Account, error) {
	if err := person(ctx); err != nil {
		return nil, err
	}
	return s.sharing.OwnAccounts(ctx)
}

// ShareAccount sets who sees the calendars of one of the principal's own
// connected accounts: private, everyone, or one of the principal's groups
// (admins: any group).
func (s *Service) ShareAccount(ctx context.Context, id, visibility string) error {
	if err := person(ctx); err != nil {
		return err
	}
	v, err := kernel.CheckShare(kernel.PrincipalFrom(ctx), visibility)
	if err != nil {
		return err
	}
	return s.sharing.ShareAccount(ctx, id, v)
}
