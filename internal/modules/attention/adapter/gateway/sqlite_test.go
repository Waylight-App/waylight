package gateway

import (
	"context"
	"testing"
	"time"

	"waylight/internal/modules/attention/domain"
	"waylight/internal/platform/database/dbtest"
)

func TestSnoozeStore(t *testing.T) {
	ctx := context.Background()
	store := NewSnoozeStore(dbtest.Open(t, "attention", Migrations()))
	until := time.Date(2026, 12, 14, 6, 0, 0, 0, time.UTC)
	for _, s := range []domain.Snooze{
		{EntryID: "compact:services", Level: domain.LevelProblem, Count: 1, Until: until},
		{EntryID: "compact:services", Level: domain.LevelProblem, Count: 2, Until: until},
	} {
		if err := store.Save(ctx, "anna", s); err != nil {
			t.Fatal(err)
		}
	}
	got, err := store.List(ctx, "anna")
	if err != nil || len(got) != 1 || got[0].Count != 2 || got[0].Level != domain.LevelProblem || !got[0].Until.Equal(until) {
		t.Fatalf("round trip: %+v %v", got, err)
	}
	if other, _ := store.List(ctx, "ben"); len(other) != 0 {
		t.Fatalf("another account sees the snooze: %+v", other)
	}
}

func TestSnoozeStoreDropsEndedAndForgottenSnoozes(t *testing.T) {
	ctx := context.Background()
	store := NewSnoozeStore(dbtest.Open(t, "attention", Migrations()))
	now := time.Date(2026, 12, 13, 20, 0, 0, 0, time.UTC)
	_ = store.Save(ctx, "anna", domain.Snooze{EntryID: "old", Level: domain.LevelProblem, Until: now.Add(-time.Hour)})
	_ = store.Save(ctx, "anna", domain.Snooze{EntryID: "new", Level: domain.LevelProblem, Until: now.Add(time.Hour)})
	_ = store.Save(ctx, "ben", domain.Snooze{EntryID: "new", Level: domain.LevelProblem, Until: now.Add(time.Hour)})
	if err := store.DeleteEndedBefore(ctx, now); err != nil {
		t.Fatal(err)
	}
	if got, _ := store.List(ctx, "anna"); len(got) != 1 || got[0].EntryID != "new" {
		t.Fatalf("ended snooze kept: %+v", got)
	}
	if err := store.ForgetAccount(ctx, "anna"); err != nil {
		t.Fatal(err)
	}
	if got, _ := store.List(ctx, "anna"); len(got) != 0 {
		t.Fatalf("deleted account keeps snoozes: %+v", got)
	}
	if got, _ := store.List(ctx, "ben"); len(got) != 1 {
		t.Fatalf("forgetting anna touched ben: %+v", got)
	}
	if err := store.Delete(ctx, "ben", "new"); err != nil {
		t.Fatal(err)
	}
	if got, _ := store.List(ctx, "ben"); len(got) != 0 {
		t.Fatal("snooze not deleted")
	}
}
