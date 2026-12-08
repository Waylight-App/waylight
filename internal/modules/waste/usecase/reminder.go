package usecase

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"waylight/internal/modules/waste/domain"
	"waylight/internal/shared/kernel"
)

const (
	// reminderLink opens the dashboard on the tab with the waste widget.
	reminderLink = "waylight://?widget=waste"
	// reminderTopic gives the app a notification channel of its own, so the
	// reminder can be turned off in the system settings.
	reminderTopic = "waste"
)

// Reminders is the input port of the evening-before reminder (#866).
type Reminders interface {
	Reminder(ctx context.Context) (domain.Reminder, error)
	SaveReminder(ctx context.Context, enabled bool, at string) (domain.Reminder, error)
	// Send is run by the background job every minute; it sends the
	// reminder once per collection day through the notification channels.
	Send(ctx context.Context) error
}

// ReminderRepository persists the reminder and the day it was last sent
// for (output port). Without a stored row it returns domain.DefaultReminder.
type ReminderRepository interface {
	LoadReminder(ctx context.Context) (r domain.Reminder, sentFor time.Time, err error)
	SaveReminder(ctx context.Context, r domain.Reminder) error
	MarkReminderSent(ctx context.Context, day time.Time) error
}

// emptyRecheck is how long a day without a collection is left alone, so the
// job does not fetch the calendar every minute but a late entry is still
// announced.
const emptyRecheck = time.Hour

type reminders struct {
	repo   ReminderRepository
	waste  Waste
	alerts kernel.AlertSink
	clock  kernel.Clock
	loc    *time.Location

	mu sync.Mutex
	// emptyDay had no collection at the last look; the calendar is not
	// asked about it again before lookAgain.
	emptyDay, lookAgain time.Time
}

// NewReminders returns the reminder use cases; the dates come from waste,
// the message goes to alerts (the existing notification channels).
func NewReminders(repo ReminderRepository, waste Waste, alerts kernel.AlertSink, clock kernel.Clock, loc *time.Location) Reminders {
	return &reminders{repo: repo, waste: waste, alerts: alerts, clock: clock, loc: loc}
}

// Reminder implements Reminders.
func (uc *reminders) Reminder(ctx context.Context) (domain.Reminder, error) {
	r, _, err := uc.repo.LoadReminder(ctx)
	if err != nil {
		return domain.Reminder{}, fmt.Errorf("load reminder: %w", err)
	}
	return r, nil
}

// SaveReminder implements Reminders.
func (uc *reminders) SaveReminder(ctx context.Context, enabled bool, at string) (domain.Reminder, error) {
	r, err := domain.NewReminder(enabled, at)
	if err != nil {
		return domain.Reminder{}, err
	}
	if err := uc.repo.SaveReminder(ctx, r); err != nil {
		return domain.Reminder{}, fmt.Errorf("save reminder: %w", err)
	}
	return r, nil
}

func (uc *reminders) recentlyEmpty(day time.Time) bool {
	uc.mu.Lock()
	defer uc.mu.Unlock()
	return uc.emptyDay.Equal(day) && uc.clock.Now().Before(uc.lookAgain)
}

func (uc *reminders) rememberEmpty(day time.Time) {
	uc.mu.Lock()
	defer uc.mu.Unlock()
	uc.emptyDay, uc.lookAgain = day, uc.clock.Now().Add(emptyRecheck)
}

// Send implements Reminders.
func (uc *reminders) Send(ctx context.Context) error {
	r, sentFor, err := uc.repo.LoadReminder(ctx)
	if err != nil {
		return fmt.Errorf("load reminder: %w", err)
	}
	day, due := r.Due(uc.clock.Now().In(uc.loc), sentFor)
	if !due || uc.recentlyEmpty(day) {
		return nil
	}
	o, err := uc.waste.Upcoming(ctx)
	if errors.Is(err, domain.ErrNotConfigured) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("upcoming collections: %w", err)
	}
	title, body, ok := domain.ReminderText(o.Types, day)
	if !ok {
		// A calendar that did not load says nothing about the day.
		if o.Error == "" {
			uc.rememberEmpty(day)
		}
		return nil
	}
	// Marked first: a failed write must not send the message every minute.
	if err := uc.repo.MarkReminderSent(ctx, day); err != nil {
		return fmt.Errorf("mark reminder sent: %w", err)
	}
	uc.alerts.Alert(ctx, kernel.Alert{Kind: "reminder", Title: title, Body: body, Link: reminderLink, Topic: reminderTopic})
	return nil
}
