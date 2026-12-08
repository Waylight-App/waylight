package calendar

import (
	"context"
	"errors"

	"waylight/internal/modules/calendar/adapter/gateway"
	"waylight/internal/shared/kernel"
)

// Sharing connects the team calendar (ee/, #299) to the calendar without
// the core importing ee/, like the dashboard's team tabs: the composition
// root creates it before the modules, hands it to the calendar and, in
// builds with ee/, to the team calendar module, which shares connected
// accounts while the licence allows it. Subscriptions are shared by the
// calendar itself.
type Sharing struct {
	enabled  func(context.Context) bool
	accounts *gateway.AccountRepository
}

// NewSharing returns a Sharing with shared accounts switched off.
func NewSharing() *Sharing { return &Sharing{} }

// Enable decides per request whether accounts shared with the principal
// are added to its agenda.
func (s *Sharing) Enable(on func(context.Context) bool) { s.enabled = on }

func (s *Sharing) on(ctx context.Context) bool { return s != nil && s.enabled != nil && s.enabled(ctx) }

// ErrNotReady is returned while the calendar module is switched off.
var ErrNotReady = errors.New("calendar not available")

// AccountInfo is one of the principal's own connected accounts and who else
// sees it.
type AccountInfo = gateway.SharedInfo

// OwnAccounts lists the principal's own connected accounts (Google,
// Microsoft) with their visibility.
func (s *Sharing) OwnAccounts(ctx context.Context) ([]AccountInfo, error) {
	if s == nil || s.accounts == nil {
		return nil, ErrNotReady
	}
	return s.accounts.Own(ctx)
}

// ShareAccount changes who sees the enabled calendars of one of the
// principal's own connected accounts; v is checked by the caller.
func (s *Sharing) ShareAccount(ctx context.Context, id string, v kernel.Visibility) error {
	if s == nil || s.accounts == nil {
		return ErrNotReady
	}
	return s.accounts.SetVisibility(ctx, id, v)
}
