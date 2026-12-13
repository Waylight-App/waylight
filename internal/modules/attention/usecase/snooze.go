package usecase

import (
	"context"
	"fmt"
	"time"

	"waylight/internal/modules/attention/domain"
	"waylight/internal/shared/kernel"
)

// SnoozeInput is a request to snooze one entry of the attention line.
type SnoozeInput struct {
	EntryID string
	Level   domain.Level
	Count   int
	Until   time.Time
}

// Snoozes is the input port for snoozing entries of the attention line
// (#1104). Snoozes belong to the signed-in account; guests, kiosk displays
// and API tokens have none.
type Snoozes interface {
	// List returns the snoozes that are still active.
	List(ctx context.Context) ([]domain.Snooze, error)
	// Set snoozes an entry, replacing an earlier snooze of it.
	Set(ctx context.Context, in SnoozeInput) (domain.Snooze, error)
	// Clear ends the snooze of an entry; an entry that is not snoozed is fine.
	Clear(ctx context.Context, entryID string) error
}

// SnoozeStore keeps the snoozes per account (output port).
type SnoozeStore interface {
	List(ctx context.Context, account string) ([]domain.Snooze, error)
	Save(ctx context.Context, account string, s domain.Snooze) error
	Delete(ctx context.Context, account, entryID string) error
	// DeleteEndedBefore removes the snoozes of every account that ended before t.
	DeleteEndedBefore(ctx context.Context, t time.Time) error
}

type snoozes struct {
	store SnoozeStore
	clock kernel.Clock
}

// NewSnoozes returns the snooze use cases.
func NewSnoozes(store SnoozeStore, clock kernel.Clock) Snoozes {
	return &snoozes{store: store, clock: clock}
}

var errSnoozeNotAllowed = kernel.NewPublicError(kernel.ErrForbidden, "Only your own account can snooze entries.")

// account returns the account whose snoozes apply; guests, kiosk displays,
// API tokens and background work have none.
func account(ctx context.Context) (string, bool) {
	p := kernel.PrincipalFrom(ctx)
	if p.AccountID == "" || p.IsGuest() || p.IsKiosk() || p.IsToken() || p.IsSystem() {
		return "", false
	}
	return p.AccountID, true
}

func (s *snoozes) List(ctx context.Context) ([]domain.Snooze, error) {
	acc, ok := account(ctx)
	if !ok {
		return []domain.Snooze{}, nil
	}
	all, err := s.store.List(ctx, acc)
	if err != nil {
		return nil, fmt.Errorf("list snoozes: %w", err)
	}
	now := s.clock.Now()
	active := make([]domain.Snooze, 0, len(all))
	for _, sn := range all {
		if sn.Active(now) {
			active = append(active, sn)
		}
	}
	return active, nil
}

func (s *snoozes) Set(ctx context.Context, in SnoozeInput) (domain.Snooze, error) {
	acc, ok := account(ctx)
	if !ok {
		return domain.Snooze{}, errSnoozeNotAllowed
	}
	now := s.clock.Now()
	sn, err := domain.NewSnooze(in.EntryID, in.Level, in.Count, in.Until, now)
	if err != nil {
		return domain.Snooze{}, err
	}
	// Ended snoozes are dropped here, so the table needs no job of its own.
	if err := s.store.DeleteEndedBefore(ctx, now); err != nil {
		return domain.Snooze{}, fmt.Errorf("drop ended snoozes: %w", err)
	}
	current, err := s.store.List(ctx, acc)
	if err != nil {
		return domain.Snooze{}, fmt.Errorf("list snoozes: %w", err)
	}
	if len(current) >= domain.MaxSnoozes && !contains(current, sn.EntryID) {
		return domain.Snooze{}, kernel.NewValidationError("entryId", "Too many entries are snoozed.")
	}
	if err := s.store.Save(ctx, acc, sn); err != nil {
		return domain.Snooze{}, fmt.Errorf("save snooze: %w", err)
	}
	return sn, nil
}

func (s *snoozes) Clear(ctx context.Context, entryID string) error {
	acc, ok := account(ctx)
	if !ok {
		return errSnoozeNotAllowed
	}
	if err := s.store.Delete(ctx, acc, entryID); err != nil {
		return fmt.Errorf("delete snooze: %w", err)
	}
	return nil
}

func contains(list []domain.Snooze, entryID string) bool {
	for _, sn := range list {
		if sn.EntryID == entryID {
			return true
		}
	}
	return false
}
