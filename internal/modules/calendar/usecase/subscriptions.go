package usecase

import (
	"context"
	"fmt"
	"time"

	"waylight/internal/modules/calendar/domain"
	"waylight/internal/shared/kernel"
)

// SubscriptionView is an ICS subscription without its full URL, which may
// contain a private token.
type SubscriptionView struct {
	ID, Name, URLHint, Color string
	RefreshMinutes           int
	Visibility               string
}

// SubscriptionInput carries the editable fields; an empty URL keeps the
// stored one when updating, and an empty visibility the stored one (private
// for a new subscription).
type SubscriptionInput struct {
	Name, URL, Color string
	RefreshMinutes   int
	Visibility       string
}

// Subscriptions is the input port for ICS subscriptions (#98).
type Subscriptions interface {
	ListSubscriptions(ctx context.Context) ([]SubscriptionView, error)
	AddSubscription(ctx context.Context, in SubscriptionInput) (SubscriptionView, error)
	UpdateSubscription(ctx context.Context, id string, in SubscriptionInput) (SubscriptionView, error)
	DeleteSubscription(ctx context.Context, id string) error
	// ShareSubscription changes who sees one of the principal's own
	// subscriptions: private, everyone or one of its groups.
	ShareSubscription(ctx context.Context, id string, v kernel.Visibility) error
	// CheckShareSubscription reports whether ShareSubscription would be
	// allowed, without changing anything.
	CheckShareSubscription(ctx context.Context, id string, v kernel.Visibility) error
}

// ListSubscriptions implements Subscriptions.
func (uc *calendar) ListSubscriptions(ctx context.Context) ([]SubscriptionView, error) {
	subs, err := uc.subs.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list subscriptions: %w", err)
	}
	out := make([]SubscriptionView, 0, len(subs))
	for _, s := range subs {
		out = append(out, subscriptionView(s))
	}
	return out, nil
}

// AddSubscription implements Subscriptions; the feed is loaded once so a
// wrong URL is reported immediately.
func (uc *calendar) AddSubscription(ctx context.Context, in SubscriptionInput) (SubscriptionView, error) {
	subs, err := uc.subs.List(ctx)
	if err != nil {
		return SubscriptionView{}, fmt.Errorf("list subscriptions: %w", err)
	}
	if len(subs) >= domain.MaxSubscriptions {
		return SubscriptionView{}, domain.ErrTooManySubscriptions
	}
	s, err := domain.NewSubscription(uc.ids.NewID(), in.Name, in.URL, in.Color, minutes(in.RefreshMinutes))
	if err != nil {
		return SubscriptionView{}, err
	}
	if s.Visibility, err = sharedAs(ctx, in.Visibility, s.Visibility); err != nil {
		return SubscriptionView{}, err
	}
	return uc.saveSubscription(ctx, s, true)
}

// UpdateSubscription implements Subscriptions.
func (uc *calendar) UpdateSubscription(ctx context.Context, id string, in SubscriptionInput) (SubscriptionView, error) {
	old, err := uc.subs.Get(ctx, id)
	if err != nil {
		return SubscriptionView{}, err
	}
	rawURL := in.URL
	if rawURL == "" {
		rawURL = old.URL
	}
	s, err := domain.NewSubscription(id, in.Name, rawURL, in.Color, minutes(in.RefreshMinutes))
	if err != nil {
		return SubscriptionView{}, err
	}
	if s.Visibility, err = sharedAs(ctx, in.Visibility, old.Visibility); err != nil {
		return SubscriptionView{}, err
	}
	return uc.saveSubscription(ctx, s, s.URL != old.URL)
}

// sharedAs checks a submitted visibility; empty or unchanged keeps the
// current one, so editing stays possible after leaving the group. Who sees a
// calendar is decided by a person: API tokens, guests and kiosk displays
// cannot change it.
func sharedAs(ctx context.Context, raw string, current kernel.Visibility) (kernel.Visibility, error) {
	if raw == "" || kernel.Visibility(raw) == current {
		return current, nil
	}
	p := kernel.PrincipalFrom(ctx)
	if p.IsToken() || p.TabScoped() {
		return "", kernel.ErrForbidden
	}
	return kernel.CheckShare(p, raw)
}

// ShareSubscription implements Subscriptions.
func (uc *calendar) ShareSubscription(ctx context.Context, id string, v kernel.Visibility) error {
	s, err := uc.subs.Get(ctx, id)
	if err != nil {
		return err
	}
	if s.Visibility, err = sharedAs(ctx, string(v), s.Visibility); err != nil {
		return err
	}
	return uc.subs.Save(ctx, s)
}

// CheckShareSubscription implements Subscriptions.
func (uc *calendar) CheckShareSubscription(ctx context.Context, id string, v kernel.Visibility) error {
	s, err := uc.subs.Get(ctx, id)
	if err != nil {
		return err
	}
	_, err = sharedAs(ctx, string(v), s.Visibility)
	return err
}

// DeleteSubscription implements Subscriptions.
func (uc *calendar) DeleteSubscription(ctx context.Context, id string) error {
	if _, err := uc.subs.Get(ctx, id); err != nil {
		return err
	}
	if err := uc.subs.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete subscription: %w", err)
	}
	_ = uc.Refresh(ctx) // the agenda no longer shows its events
	return nil
}

func (uc *calendar) saveSubscription(ctx context.Context, s domain.Subscription, test bool) (SubscriptionView, error) {
	if test {
		now := uc.clock.Now()
		if _, err := uc.feeds.Events(ctx, s, now, now.Add(domain.Horizon)); err != nil {
			return SubscriptionView{}, kernel.NewPublicErrorf(kernel.ErrInvalid, "Could not load the ICS calendar: {detail}", "detail", err.Error())
		}
	}
	if err := uc.subs.Save(ctx, s); err != nil {
		return SubscriptionView{}, fmt.Errorf("save subscription: %w", err)
	}
	_ = uc.Refresh(ctx) // errors are reported through AgendaResponse.Error
	return subscriptionView(s), nil
}

func minutes(n int) time.Duration { return time.Duration(n) * time.Minute }

func subscriptionView(s domain.Subscription) SubscriptionView {
	return SubscriptionView{ID: s.ID, Name: s.Name, URLHint: s.URLHint(), Color: s.Color, RefreshMinutes: int(s.RefreshInterval / time.Minute), Visibility: string(s.Visibility)}
}
