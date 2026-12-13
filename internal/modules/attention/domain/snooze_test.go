package domain

import (
	"testing"
	"time"
)

func TestNewSnooze(t *testing.T) {
	now := time.Date(2026, 12, 13, 20, 0, 0, 0, time.UTC)
	until := now.Add(10 * time.Hour)
	s, err := NewSnooze("compact:services", LevelProblem, 1, until, now)
	if err != nil || s.EntryID != "compact:services" || !s.Until.Equal(until) || s.Count != 1 {
		t.Fatalf("valid snooze: %+v %v", s, err)
	}
	bad := map[string]func() error{
		"empty entry": func() error { _, err := NewSnooze("", LevelProblem, 0, until, now); return err },
		"long entry": func() error {
			_, err := NewSnooze(string(make([]rune, MaxEntryIDLength+1)), LevelProblem, 0, until, now)
			return err
		},
		"unknown level":  func() error { _, err := NewSnooze("a", "info", 0, until, now); return err },
		"negative count": func() error { _, err := NewSnooze("a", LevelProblem, -1, until, now); return err },
		"in the past":    func() error { _, err := NewSnooze("a", LevelProblem, 0, now.Add(-time.Minute), now); return err },
		"too far ahead": func() error {
			_, err := NewSnooze("a", LevelProblem, 0, now.Add(MaxSnoozeDuration+time.Second), now)
			return err
		},
	}
	for name, f := range bad {
		if f() == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

func TestSnoozeActive(t *testing.T) {
	until := time.Date(2026, 12, 14, 6, 0, 0, 0, time.UTC)
	s := Snooze{Until: until}
	if !s.Active(until.Add(-time.Second)) || s.Active(until) {
		t.Fatal("a snooze ends at its time")
	}
}
