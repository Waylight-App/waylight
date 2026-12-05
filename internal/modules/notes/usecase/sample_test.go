package usecase

import (
	"context"
	"testing"
	"time"

	"waylight/internal/modules/notes/domain"
)

func TestSeedSampleData(t *testing.T) {
	ctx := context.Background()
	repo := &memRepo{m: map[string]domain.Note{}}
	d := Deps{Repo: repo, Clock: &clk{t: time.Unix(0, 0)}, IDs: &ids{}}
	for range 2 {
		if err := NewSeedSampleData(d).Execute(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if len(repo.m) != 1 {
		t.Fatalf("expected exactly one welcome note, got %d", len(repo.m))
	}
	for _, n := range repo.m {
		if n.Title() != "Welcome to Waylight" || !n.Pinned() {
			t.Fatalf("unexpected note %q", n.Title())
		}
	}
}

func TestLocalizeSampleData(t *testing.T) {
	ctx := context.Background()
	repo := &memRepo{m: map[string]domain.Note{}}
	d := Deps{Repo: repo, Clock: &clk{t: time.Unix(0, 0)}, IDs: &ids{}}
	if err := NewSeedSampleData(d).Execute(ctx); err != nil {
		t.Fatal(err)
	}
	mine, err := NewSaveNote(d).Execute(ctx, "", NoteInput{Body: "# Shopping\n\nMilk"})
	if err != nil {
		t.Fatal(err)
	}
	if err := NewLocalizeSampleData(d).Execute(ctx, "de"); err != nil {
		t.Fatal(err)
	}
	for _, n := range repo.m {
		switch {
		case n.ID() == mine.ID:
			if n.Body() != "# Shopping\n\nMilk" {
				t.Fatalf("own note changed: %q", n.Body())
			}
		case n.Body() != WelcomeNoteDE || n.Title() != "Willkommen bei Waylight" || !n.Pinned():
			t.Fatalf("welcome note not in German: %q", n.Title())
		}
	}
}
