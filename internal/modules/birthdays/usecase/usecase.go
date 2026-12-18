// Package usecase holds the birthday use cases (#287).
//
// Ring: Use Cases.
package usecase

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"waylight/internal/modules/birthdays/domain"
	"waylight/internal/shared/kernel"
)

// Settings are the reminder, the optional CardDAV address book and the
// optional birthday calendar; the password is a secret.
type Settings struct {
	Reminder     domain.Reminder
	LastReminded string // date (YYYY-MM-DD) of the last reminder
	CardDAVURL   string
	Username     string
	Password     string
	ICSURL       string
}

// Repository stores birthdays and settings (output port).
type Repository interface {
	List(ctx context.Context) ([]domain.Birthday, error)
	Save(ctx context.Context, b domain.Birthday) error
	Delete(ctx context.Context, id string) error
	// ReplaceSource replaces all entries of a source (sync).
	ReplaceSource(ctx context.Context, source string, list []domain.Birthday) error
	Settings(ctx context.Context) (Settings, error)
	SaveSettings(ctx context.Context, s Settings) error
	// SyncAccounts lists the accounts that have an address book.
	SyncAccounts(ctx context.Context) ([]string, error)
}

// AddressBook reads the vCards of a CardDAV address book (output port).
type AddressBook interface {
	Cards(ctx context.Context, url, username, password string) ([]domain.Card, error)
}

// Calendar reads birthdays from an iCalendar feed or file (output port).
type Calendar interface {
	Fetch(ctx context.Context, url string) ([]domain.Card, error)
	Parse(data string) ([]domain.Card, error)
}

// SettingsView never has the password.
type SettingsView struct {
	Reminder    domain.Reminder
	CardDAVURL  string
	ICSURL      string
	Username    string
	HasPassword bool
}

// SettingsInput changes the settings; an empty password keeps the stored
// one, an empty URL disconnects the address book, an empty ICSURL the calendar.
type SettingsInput struct {
	RemindEnabled bool
	RemindAt      string
	CardDAVURL    string
	ICSURL        string
	Username      string
	Password      string
}

// ImportReport says what a file import did.
type ImportReport struct{ Added, Duplicates int }

// Birthdays is the input port.
type Birthdays interface {
	Upcoming(ctx context.Context, limit int) ([]domain.Upcoming, error)
	All(ctx context.Context) ([]domain.Upcoming, error)
	Add(ctx context.Context, name string, month, day, year int) (domain.Birthday, error)
	Delete(ctx context.Context, id string) error
	// Import reads a vCard or iCalendar file.
	Import(ctx context.Context, data []byte) (ImportReport, error)
	Settings(ctx context.Context) (SettingsView, error)
	SaveSettings(ctx context.Context, in SettingsInput) (SettingsView, error)
	// Sync reads the CardDAV address book and the calendar (job).
	Sync(ctx context.Context) error
	// Remind pushes today's birthdays once a day (job).
	Remind(ctx context.Context) (int, error)
	// Today lists the birthdays of today and tomorrow (for the briefing).
	Soon(ctx context.Context, days int) ([]domain.Upcoming, error)
}

// Deps bundles the output ports.
type Deps struct {
	Repo     Repository
	Book     AddressBook
	Cal      Calendar
	IDs      kernel.IDGenerator
	Clock    kernel.Clock
	Location *time.Location
	Alerts   kernel.AlertSink // nil = no reminders
}

type birthdays struct{ d Deps }

// New returns the use cases.
func New(d Deps) Birthdays {
	if d.Location == nil {
		d.Location = time.Local
	}
	return &birthdays{d: d}
}

// MaxImportBytes limits an imported file.
const MaxImportBytes = 5 << 20

func (uc *birthdays) All(ctx context.Context) ([]domain.Upcoming, error) {
	list, err := uc.d.Repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list birthdays: %w", err)
	}
	return domain.Next(list, uc.d.Clock.Now(), uc.d.Location), nil
}

func (uc *birthdays) Upcoming(ctx context.Context, limit int) ([]domain.Upcoming, error) {
	all, err := uc.All(ctx)
	if err != nil {
		return nil, err
	}
	if limit > 0 && len(all) > limit {
		all = all[:limit]
	}
	return all, nil
}

func (uc *birthdays) Soon(ctx context.Context, days int) ([]domain.Upcoming, error) {
	all, err := uc.All(ctx)
	if err != nil {
		return nil, err
	}
	var out []domain.Upcoming
	for _, u := range all {
		if u.InDays < days {
			out = append(out, u)
		}
	}
	return out, nil
}

func (uc *birthdays) count(ctx context.Context) (int, error) {
	list, err := uc.d.Repo.List(ctx)
	return len(list), err
}

func (uc *birthdays) Add(ctx context.Context, name string, month, day, year int) (domain.Birthday, error) {
	n, err := uc.count(ctx)
	if err != nil {
		return domain.Birthday{}, err
	}
	if n >= domain.MaxEntries {
		return domain.Birthday{}, domain.ErrTooMany
	}
	b, err := domain.NewBirthday(uc.d.IDs.NewID(), name, month, day, year, domain.SourceManual)
	if err != nil {
		return domain.Birthday{}, err
	}
	return b, uc.d.Repo.Save(ctx, b)
}

// errSyncedEntry: the next sync would bring a deleted synced entry
// back, so it has to be removed at its source.
var errSyncedEntry = kernel.NewValidationError("id", "This birthday comes from the connected address book or calendar; change or remove it there.")

func (uc *birthdays) Delete(ctx context.Context, id string) error {
	list, err := uc.d.Repo.List(ctx)
	if err != nil {
		return fmt.Errorf("list birthdays: %w", err)
	}
	for _, b := range list {
		if b.ID == id && (b.Source == domain.SourceCardDAV || b.Source == domain.SourceICSFeed) {
			return errSyncedEntry
		}
	}
	return uc.d.Repo.Delete(ctx, id)
}

func key(name string, m time.Month, d int) string {
	return strings.ToLower(name) + "|" + fmt.Sprint(int(m), "-", d)
}

var errNoBirthdays = kernel.NewValidationError("file", "The file contains no birthdays (vCard .vcf or calendar .ics with all-day events).")

func (uc *birthdays) Import(ctx context.Context, data []byte) (ImportReport, error) {
	if len(data) > MaxImportBytes {
		return ImportReport{}, kernel.NewValidationError("file", "The file must be at most 5 MB.")
	}
	cards, source, err := uc.readFile(string(data))
	if err != nil {
		return ImportReport{}, err
	}
	if len(cards) == 0 {
		return ImportReport{}, errNoBirthdays
	}
	list, err := uc.d.Repo.List(ctx)
	if err != nil {
		return ImportReport{}, err
	}
	known := map[string]bool{}
	for _, b := range list {
		known[key(b.Name, b.Month, b.Day)] = true
	}
	var r ImportReport
	for _, c := range cards {
		b, err := domain.NewBirthday(uc.d.IDs.NewID(), c.Name, c.Month, c.Day, c.Year, source)
		if err != nil || known[key(b.Name, b.Month, b.Day)] {
			r.Duplicates++
			continue
		}
		if len(list)+r.Added >= domain.MaxEntries {
			return r, domain.ErrTooMany
		}
		if err := uc.d.Repo.Save(ctx, b); err != nil {
			return r, err
		}
		known[key(b.Name, b.Month, b.Day)] = true
		r.Added++
	}
	return r, nil
}

// readFile tells a calendar from a vCard file by its content, so the file
// extension (.ics, .cal, .vcf) does not matter.
func (uc *birthdays) readFile(text string) ([]domain.Card, string, error) {
	if strings.Contains(strings.ToUpper(text), "BEGIN:VCALENDAR") {
		cards, err := uc.d.Cal.Parse(text)
		if err != nil {
			return nil, "", errNoBirthdays
		}
		return cards, domain.SourceICSFile, nil
	}
	return domain.ParseVCards(text), domain.SourceVCard, nil
}

func (uc *birthdays) Settings(ctx context.Context) (SettingsView, error) {
	s, err := uc.d.Repo.Settings(ctx)
	if err != nil {
		return SettingsView{}, err
	}
	return viewOf(s), nil
}

func (uc *birthdays) SaveSettings(ctx context.Context, in SettingsInput) (SettingsView, error) {
	old, err := uc.d.Repo.Settings(ctx)
	if err != nil {
		return SettingsView{}, err
	}
	// The reminder goes to the instance's notification channels; until
	// there are channels per person only an admin switches it on (ADR 0018).
	if in.RemindEnabled && !kernel.PrincipalFrom(ctx).IsAdmin() {
		return SettingsView{}, kernel.ErrAdminOnly
	}
	r, err := domain.NewReminder(in.RemindEnabled, in.RemindAt)
	if err != nil {
		return SettingsView{}, err
	}
	s := Settings{Reminder: r, LastReminded: old.LastReminded}
	if strings.TrimSpace(in.CardDAVURL) != "" {
		u, err := kernel.ParseTarget("cardDavUrl", in.CardDAVURL, kernel.WithTargetPath())
		if err != nil {
			return SettingsView{}, err
		}
		pw := in.Password
		if pw == "" {
			pw = old.Password
		}
		if strings.TrimSpace(in.Username) == "" || pw == "" {
			return SettingsView{}, kernel.NewValidationError("username", "User name and app password are required.")
		}
		s.CardDAVURL, s.Username, s.Password = u.String()+"/", strings.TrimSpace(in.Username), pw
		cards, err := uc.d.Book.Cards(ctx, s.CardDAVURL, s.Username, s.Password)
		if err != nil {
			return SettingsView{}, kernel.TargetFailure(kernel.ErrUnavailable, err)
		}
		if err := uc.replace(ctx, domain.SourceCardDAV, cards); err != nil {
			return SettingsView{}, err
		}
	} else if old.CardDAVURL != "" {
		if err := uc.d.Repo.ReplaceSource(ctx, domain.SourceCardDAV, nil); err != nil {
			return SettingsView{}, err
		}
	}
	if err := uc.connectCalendar(ctx, in.ICSURL, old, &s); err != nil {
		return SettingsView{}, err
	}
	if err := uc.d.Repo.SaveSettings(ctx, s); err != nil {
		return SettingsView{}, err
	}
	return viewOf(s), nil
}

func viewOf(s Settings) SettingsView {
	return SettingsView{Reminder: s.Reminder, CardDAVURL: s.CardDAVURL, ICSURL: s.ICSURL, Username: s.Username, HasPassword: s.Password != ""}
}

// connectCalendar validates the birthday calendar link, reads it once so a
// wrong link is reported right away and stores its entries; an empty link
// removes the calendar and its entries.
func (uc *birthdays) connectCalendar(ctx context.Context, raw string, old Settings, s *Settings) error {
	raw = strings.TrimSpace(raw)
	if rest, ok := strings.CutPrefix(raw, "webcal://"); ok { // the usual form of a subscription link
		raw = "https://" + rest
	}
	if raw == "" {
		if old.ICSURL == "" {
			return nil
		}
		return uc.d.Repo.ReplaceSource(ctx, domain.SourceICSFeed, nil)
	}
	u, err := kernel.ParseTarget("icsUrl", raw, kernel.WithTargetQuery())
	if err != nil {
		return err
	}
	s.ICSURL = u.String()
	cards, err := uc.d.Cal.Fetch(ctx, s.ICSURL)
	if err != nil {
		return kernel.TargetFailure(kernel.ErrUnavailable, err)
	}
	return uc.replace(ctx, domain.SourceICSFeed, cards)
}

func (uc *birthdays) replace(ctx context.Context, source string, cards []domain.Card) error {
	var list []domain.Birthday
	// Two accounts may sync the same contact; members' IDs carry the account
	// so they never collide (the owner keeps the IDs it always had).
	prefix := source + "-"
	if a := kernel.PrincipalFrom(ctx).SettingsAccount(); a != kernel.SystemAccountID {
		prefix += a + "-"
	}
	for _, c := range cards {
		id := prefix + c.UID
		if c.UID == "" {
			id = uc.d.IDs.NewID()
		}
		if b, err := domain.NewBirthday(id, c.Name, c.Month, c.Day, c.Year, source); err == nil {
			list = append(list, b)
		}
	}
	if len(list) > domain.MaxEntries {
		list = list[:domain.MaxEntries]
	}
	return uc.d.Repo.ReplaceSource(ctx, source, list)
}

// Sync implements Birthdays: the job synchronises every account's address
// book and calendar with that account's credentials (ADR 0018).
func (uc *birthdays) Sync(ctx context.Context) error {
	if !kernel.PrincipalFrom(ctx).IsSystem() {
		return uc.syncOne(ctx)
	}
	accounts, err := uc.d.Repo.SyncAccounts(ctx)
	if err != nil {
		return err
	}
	var errs []error
	for _, a := range accounts {
		errs = append(errs, uc.syncOne(kernel.WithPrincipal(ctx, kernel.PrincipalFor(a))))
	}
	return errors.Join(errs...)
}

func (uc *birthdays) syncOne(ctx context.Context) error {
	s, err := uc.d.Repo.Settings(ctx)
	if err != nil {
		return err
	}
	var errs []error
	if s.CardDAVURL != "" {
		if cards, err := uc.d.Book.Cards(ctx, s.CardDAVURL, s.Username, s.Password); err != nil {
			errs = append(errs, fmt.Errorf("read address book: %w", err)) // keeps the last known entries
		} else {
			errs = append(errs, uc.replace(ctx, domain.SourceCardDAV, cards))
		}
	}
	if s.ICSURL != "" {
		if cards, err := uc.d.Cal.Fetch(ctx, s.ICSURL); err != nil {
			errs = append(errs, fmt.Errorf("read birthday calendar: %w", err))
		} else {
			errs = append(errs, uc.replace(ctx, domain.SourceICSFeed, cards))
		}
	}
	return errors.Join(errs...)
}

func (uc *birthdays) Remind(ctx context.Context) (int, error) {
	if uc.d.Alerts == nil {
		return 0, nil
	}
	// The reminder is the admin's and lists the birthdays the admin sees,
	// never members' private ones, although the job runs as the system.
	ctx = kernel.WithPrincipal(ctx, kernel.AdminPrincipal())
	s, err := uc.d.Repo.Settings(ctx)
	if err != nil {
		return 0, err
	}
	now := uc.d.Clock.Now()
	if !s.Reminder.Due(now, s.LastReminded, uc.d.Location) {
		return 0, nil
	}
	today, err := uc.Soon(ctx, 1)
	if err != nil {
		return 0, err
	}
	s.LastReminded = now.In(uc.d.Location).Format(time.DateOnly)
	if err := uc.d.Repo.SaveSettings(ctx, s); err != nil { // first, so a failure never repeats pushes
		return 0, err
	}
	for _, u := range today {
		body := kernel.NewAlertText("Birthday today.")
		if u.Age > 0 {
			body = kernel.NewAlertText("Turns {age} today.", "age", strconv.Itoa(u.Age))
		}
		uc.d.Alerts.Alert(ctx, kernel.Alert{Kind: "reminder", Title: kernel.VerbatimText(u.Name), Body: body, Private: u.Private})
	}
	return len(today), nil
}
