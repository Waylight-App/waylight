package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"waylight/internal/modules/attention/domain"
	"waylight/internal/shared/kernel"
)

type memSnoozes struct {
	byAccount map[string]map[string]domain.Snooze
}

func (m *memSnoozes) List(_ context.Context, account string) ([]domain.Snooze, error) {
	var out []domain.Snooze
	for _, s := range m.byAccount[account] {
		out = append(out, s)
	}
	return out, nil
}

func (m *memSnoozes) Save(_ context.Context, account string, s domain.Snooze) error {
	if m.byAccount[account] == nil {
		m.byAccount[account] = map[string]domain.Snooze{}
	}
	m.byAccount[account][s.EntryID] = s
	return nil
}

func (m *memSnoozes) Delete(_ context.Context, account, entryID string) error {
	delete(m.byAccount[account], entryID)
	return nil
}

func (m *memSnoozes) DeleteEndedBefore(_ context.Context, t time.Time) error {
	for _, entries := range m.byAccount {
		for id, s := range entries {
			if s.Until.Before(t) {
				delete(entries, id)
			}
		}
	}
	return nil
}

func snoozeFixture() (Snoozes, *clock, *memSnoozes) {
	c := &clock{now: time.Date(2026, 12, 13, 20, 0, 0, 0, time.UTC)}
	store := &memSnoozes{byAccount: map[string]map[string]domain.Snooze{}}
	return NewSnoozes(store, c), c, store
}

func as(account string) context.Context {
	return kernel.WithPrincipal(context.Background(), kernel.Principal{AccountID: account, Role: "member"})
}

func TestSnoozeExpiresAndStaysPerAccount(t *testing.T) {
	uc, c, _ := snoozeFixture()
	until := c.now.Add(10 * time.Hour)
	in := SnoozeInput{EntryID: "compact:services", Level: domain.LevelProblem, Count: 1, Until: until}
	if _, err := uc.Set(as("anna"), in); err != nil {
		t.Fatal(err)
	}
	if got, _ := uc.List(as("anna")); len(got) != 1 || got[0].Count != 1 {
		t.Fatalf("anna: %+v", got)
	}
	if got, _ := uc.List(as("ben")); len(got) != 0 {
		t.Fatalf("ben sees anna's snooze: %+v", got)
	}
	c.now = until
	if got, _ := uc.List(as("anna")); len(got) != 0 {
		t.Fatalf("an ended snooze is still listed: %+v", got)
	}
}

func TestSnoozeReplacesAndClears(t *testing.T) {
	uc, c, _ := snoozeFixture()
	until := c.now.Add(time.Hour)
	_, _ = uc.Set(as("anna"), SnoozeInput{EntryID: "e", Level: domain.LevelAttention, Count: 1, Until: until})
	_, _ = uc.Set(as("anna"), SnoozeInput{EntryID: "e", Level: domain.LevelProblem, Count: 2, Until: until})
	got, _ := uc.List(as("anna"))
	if len(got) != 1 || got[0].Count != 2 || got[0].Level != domain.LevelProblem {
		t.Fatalf("a second snooze must replace the first: %+v", got)
	}
	if err := uc.Clear(as("anna"), "e"); err != nil {
		t.Fatal(err)
	}
	if err := uc.Clear(as("anna"), "e"); err != nil {
		t.Fatalf("clearing an entry that is not snoozed: %v", err)
	}
	if got, _ := uc.List(as("anna")); len(got) != 0 {
		t.Fatalf("cleared snooze is still listed: %+v", got)
	}
}

func TestSnoozeRejects(t *testing.T) {
	uc, c, store := snoozeFixture()
	in := SnoozeInput{EntryID: "e", Level: domain.LevelProblem, Until: c.now.Add(time.Hour)}
	for _, ctx := range []context.Context{
		kernel.WithPrincipal(context.Background(), kernel.Principal{AccountID: "g", Role: "guest"}),
		context.Background(),
	} {
		if _, err := uc.Set(ctx, in); !errors.Is(err, kernel.ErrForbidden) {
			t.Fatalf("snooze without own account: %v", err)
		}
	}
	if _, err := uc.Set(as("anna"), SnoozeInput{EntryID: "e", Level: "info", Until: in.Until}); err == nil {
		t.Fatal("an unknown level was accepted")
	}
	for i := range domain.MaxSnoozes {
		_ = store.Save(context.Background(), "anna", domain.Snooze{EntryID: string(rune('a'+i%26)) + string(rune('A'+i/26)), Until: c.now.Add(time.Hour)})
	}
	if _, err := uc.Set(as("anna"), in); err == nil {
		t.Fatal("more than the allowed number of snoozes was accepted")
	}
}

func TestSetDropsEndedSnoozes(t *testing.T) {
	uc, c, store := snoozeFixture()
	_ = store.Save(context.Background(), "ben", domain.Snooze{EntryID: "old", Until: c.now.Add(-time.Minute)})
	if _, err := uc.Set(as("anna"), SnoozeInput{EntryID: "e", Level: domain.LevelProblem, Until: c.now.Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if len(store.byAccount["ben"]) != 0 {
		t.Fatal("an ended snooze was kept")
	}
}
