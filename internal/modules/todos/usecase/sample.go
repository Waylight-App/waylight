package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// sampleTitles are the example to-dos in every language sample data exists
// in; the first one is created as done.
var sampleTitles = []struct{ en, de string }{
	{"Set up Waylight", "Waylight einrichten"},
	{"Try edit mode: drag and resize a widget", "Bearbeiten-Modus ausprobieren: ein Widget verschieben und in der Größe ändern"},
	{"Add your own services under Settings → Services", "Eigene Dienste unter Einstellungen → Dienste hinzufügen"},
	{"Connect your calendar under Settings → Calendar", "Kalender unter Einstellungen → Kalender verbinden"},
	{"Choose your weather location (settings of the weather widget)", "Ort für das Wetter wählen (Einstellungen des Wetter-Widgets)"},
}

// SeedSampleData creates example to-dos if there are none (input port).
type SeedSampleData interface {
	Execute(ctx context.Context) error
}

type seedSampleData struct{ d Deps }

// NewSeedSampleData returns the SeedSampleData use case.
func NewSeedSampleData(d Deps) SeedSampleData { return &seedSampleData{d: d} }

// Execute implements SeedSampleData. Due dates are relative to today so the
// list always looks current.
func (uc *seedSampleData) Execute(ctx context.Context) error {
	existing, err := uc.d.Repo.List(ctx)
	if err != nil {
		return fmt.Errorf("list todos: %w", err)
	}
	if len(existing) > 0 {
		return nil
	}
	today := uc.d.Clock.Now()
	due := []time.Time{{}, today, today.AddDate(0, 0, 1), today.AddDate(0, 0, 3), {}}
	samples := make([]struct {
		title string
		due   time.Time
		done  bool
	}, len(sampleTitles))
	for i, t := range sampleTitles {
		samples[i].title, samples[i].due, samples[i].done = t.en, due[i], i == 0
	}
	create, update := NewCreateTodo(uc.d), NewUpdateTodo(uc.d)
	for _, s := range samples {
		t, err := create.Execute(ctx, TodoInput{Title: s.title, Due: s.due})
		if err != nil {
			return err
		}
		if s.done {
			if _, err := update.Execute(ctx, t.ID, TodoInput{Title: s.title}, true); err != nil {
				return err
			}
		}
	}
	return nil
}

// LocalizeSampleData rewrites the example to-dos the user has not changed
// into language (#925) (input port).
type LocalizeSampleData interface {
	Execute(ctx context.Context, language string) error
}

type localizeSampleData struct{ d Deps }

// NewLocalizeSampleData returns the LocalizeSampleData use case.
func NewLocalizeSampleData(d Deps) LocalizeSampleData { return &localizeSampleData{d: d} }

// Execute implements LocalizeSampleData. A to-do counts as untouched while
// its title is still one of the sample titles in any language.
func (uc *localizeSampleData) Execute(ctx context.Context, language string) error {
	todos, err := uc.d.Repo.List(ctx)
	if err != nil {
		return fmt.Errorf("list todos: %w", err)
	}
	var errs []error
	for _, t := range todos {
		title, ok := sampleTitle(t.Title(), language)
		if !ok || title == t.Title() {
			continue
		}
		if err := t.Edit(title, t.Due()); err != nil {
			errs = append(errs, err)
			continue
		}
		t.Bump()
		// Another account's samples cannot be saved; the others still are.
		if err := uc.d.Repo.Save(ctx, t); err != nil {
			errs = append(errs, fmt.Errorf("save todo: %w", err))
		}
	}
	return errors.Join(errs...)
}

// sampleTitle returns the sample title in language when title is one.
func sampleTitle(title, language string) (string, bool) {
	for _, t := range sampleTitles {
		if title != t.en && title != t.de {
			continue
		}
		if language == "de" {
			return t.de, true
		}
		return t.en, true
	}
	return "", false
}
