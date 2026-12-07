package usecase

import (
	"context"
	"fmt"
)

// WelcomeNote is the pinned Markdown note created on a fresh installation.
const WelcomeNote = `# Welcome to Waylight

This start page was filled with **sample data** so you can see what it can do.

- **Edit** (top right): drag widgets by their title bar, resize them at the
  bottom-right corner, add widgets and tabs.
- **Gear icon on a widget** (edit mode): configure it, e.g. choose your weather location.
- **Settings**: appearance, search engine & shortcuts, services, feeds,
  bookmark folders, calendar (CalDAV) and AdGuard Home.
- **Search**: DuckDuckGo !bangs work — try ` + "`!w clean architecture`" + ` or the
  custom shortcut ` + "`!maps Berlin`" + `.
- The **Server** tab shows host metrics, Docker containers and service status.

Delete whatever you don't need — this note included.`

// WelcomeNoteDE is WelcomeNote in German (#925).
const WelcomeNoteDE = `# Willkommen bei Waylight

Diese Startseite ist mit **Beispieldaten** gefüllt, damit du siehst, was sie kann.

- **Bearbeiten** (oben rechts): Widgets an der Titelleiste verschieben, an der
  Ecke unten rechts in der Größe ändern, Widgets und Tabs hinzufügen.
- **Zahnrad an einem Widget** (Bearbeiten-Modus): einrichten, z. B. den Ort für das Wetter wählen.
- **Einstellungen**: Darstellung, Suchmaschine und Kürzel, Dienste, Feeds,
  Lesezeichen-Ordner, Kalender (CalDAV) und AdGuard Home.
- **Suche**: DuckDuckGo-!Bangs funktionieren, probier ` + "`!w clean architecture`" + ` oder das
  eigene Kürzel ` + "`!maps Berlin`" + `.
- Der Tab **Server** zeigt Messwerte des Hosts, Docker-Container und den Status der Dienste.

Lösch, was du nicht brauchst, auch diese Notiz.`

// welcomeNotes are the welcome note by language.
var welcomeNotes = map[string]string{"en": WelcomeNote, "de": WelcomeNoteDE}

// SeedSampleData creates the welcome note if there are no notes (input port).
type SeedSampleData interface {
	Execute(ctx context.Context) error
}

type seedSampleData struct{ d Deps }

// NewSeedSampleData returns the SeedSampleData use case.
func NewSeedSampleData(d Deps) SeedSampleData { return &seedSampleData{d: d} }

// Execute implements SeedSampleData.
func (uc *seedSampleData) Execute(ctx context.Context) error {
	existing, err := uc.d.Repo.List(ctx)
	if err != nil {
		return fmt.Errorf("list notes: %w", err)
	}
	if len(existing) > 0 {
		return nil
	}
	_, err = NewSaveNote(uc.d).Execute(ctx, "", NoteInput{Body: WelcomeNote, Pinned: true})
	return err
}

// LocalizeSampleData rewrites the welcome note into language while the
// user has not changed it (#925) (input port).
type LocalizeSampleData interface {
	Execute(ctx context.Context, language string) error
}

type localizeSampleData struct{ d Deps }

// NewLocalizeSampleData returns the LocalizeSampleData use case.
func NewLocalizeSampleData(d Deps) LocalizeSampleData { return &localizeSampleData{d: d} }

// Execute implements LocalizeSampleData.
func (uc *localizeSampleData) Execute(ctx context.Context, language string) error {
	body, ok := welcomeNotes[language]
	if !ok {
		return nil
	}
	notes, err := uc.d.Repo.List(ctx)
	if err != nil {
		return fmt.Errorf("list notes: %w", err)
	}
	for _, n := range notes {
		if n.Body() == body || !isWelcomeNote(n.Body()) {
			continue
		}
		// No title: it follows the heading of the new body.
		in := NoteInput{Body: body, Pinned: n.Pinned()}
		if _, err := NewSaveNote(uc.d).Execute(ctx, n.ID(), in); err != nil {
			return err
		}
	}
	return nil
}

func isWelcomeNote(body string) bool {
	for _, w := range welcomeNotes {
		if body == w {
			return true
		}
	}
	return false
}
