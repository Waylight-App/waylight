package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"waylight/internal/modules/birthdays/domain"
	"waylight/internal/shared/kernel"
)

func newCalendarTest() (Birthdays, *cal, *repo) {
	r := &repo{m: map[string]domain.Birthday{}}
	c := &cal{cards: []domain.Card{{UID: "e1", Name: "Anna", Month: 5, Day: 17, Year: 1990}}}
	uc := New(Deps{Repo: r, Book: &book{}, Cal: c, IDs: &ids{}, Clock: &clk{t: time.Date(2026, 11, 14, 7, 0, 0, 0, time.UTC)}, Location: time.UTC})
	return uc, c, r
}

func TestBirthdayCalendarLink(t *testing.T) {
	ctx := context.Background()
	uc, c, r := newCalendarTest()

	if _, err := uc.SaveSettings(ctx, SettingsInput{ICSURL: "ftp://x/cal.ics"}); !errors.Is(err, kernel.ErrInvalid) {
		t.Fatalf("scheme: %v", err)
	}
	c.fail = true
	if _, err := uc.SaveSettings(ctx, SettingsInput{ICSURL: "https://cal.example/b.ics"}); !errors.Is(err, kernel.ErrUnavailable) {
		t.Fatalf("unreachable link: %v", err)
	}
	c.fail = false
	v, err := uc.SaveSettings(ctx, SettingsInput{ICSURL: "webcal://cal.example/b.ics?token=x"})
	if err != nil || v.ICSURL != "https://cal.example/b.ics?token=x" {
		t.Fatalf("%+v %v", v, err)
	}
	if b := r.m["icsfeed-e1"]; b.Name != "Anna" || b.Source != domain.SourceICSFeed {
		t.Fatalf("%+v", r.m)
	}
	if err := uc.Delete(ctx, "icsfeed-e1"); !errors.Is(err, kernel.ErrInvalid) {
		t.Fatalf("synced entry deleted: %v", err)
	}

	// The job replaces the entries; a failing feed keeps the last ones.
	c.cards = []domain.Card{{UID: "e2", Name: "Bernd", Month: 6, Day: 1}}
	if err := uc.Sync(ctx); err != nil {
		t.Fatal(err)
	}
	if _, ok := r.m["icsfeed-e1"]; ok || r.m["icsfeed-e2"].Name != "Bernd" {
		t.Fatalf("%+v", r.m)
	}
	c.fail = true
	if err := uc.Sync(ctx); err == nil || len(r.m) != 1 {
		t.Fatalf("%v %+v", err, r.m)
	}

	// An empty link disconnects the calendar and removes its entries.
	if _, err := uc.SaveSettings(ctx, SettingsInput{}); err != nil || len(r.m) != 0 {
		t.Fatalf("%v %+v", err, r.m)
	}
}

func TestBirthdayImportCalendarFile(t *testing.T) {
	ctx := context.Background()
	uc, _, r := newCalendarTest()
	_, _ = uc.Add(ctx, "Anna", 5, 17, 1990)

	rep, err := uc.Import(ctx, []byte("BEGIN:VCALENDAR\r\nEND:VCALENDAR\r\n"))
	if err != nil || rep.Added != 0 || rep.Duplicates != 1 {
		t.Fatalf("Anna is already there: %+v %v", rep, err)
	}
	r.m = map[string]domain.Birthday{}
	if rep, err := uc.Import(ctx, []byte("BEGIN:VCALENDAR\r\nEND:VCALENDAR\r\n")); err != nil || rep.Added != 1 {
		t.Fatalf("%+v %v", rep, err)
	}
	for _, b := range r.m {
		if b.Source != domain.SourceICSFile {
			t.Fatalf("an imported file is a one-time import, got %q", b.Source)
		}
		if err := uc.Delete(ctx, b.ID); err != nil {
			t.Fatalf("imported entries can be deleted: %v", err)
		}
	}
}
