package usecase

import (
	"testing"
	"time"

	"waylight/internal/shared/kernel"
)

func TestCompactState(t *testing.T) {
	now := time.Date(2026, 11, 21, 10, 0, 0, 0, time.UTC)
	up := func(name string) ServiceView { return ServiceView{Name: name, State: "online"} }
	down := func(name string) ServiceView { return ServiceView{Name: name, State: "offline"} }

	if s := CompactState(nil, now); s.Title.String() != "No services yet" || s.Level != kernel.CompactNone || !s.Empty {
		t.Fatalf("empty: %+v", s)
	}
	// Example tiles of the sample data do not count (#854).
	if s := CompactState([]ServiceView{{Name: "DuckDuckGo", State: "online", Example: true}}, now); !s.Empty || s.Title.String() != "Example services only" {
		t.Fatalf("examples only: %+v", s)
	}
	s := CompactState([]ServiceView{up("Wiki"), up("Git"), {Name: "Gone", State: "offline", Hidden: true}, {Name: "Ex", State: "offline", Example: true}}, now)
	if s.Title.String() != "2 of 2 running" || s.Level != kernel.CompactOK || s.Empty || s.Detail.Template != "" || *s.Count != 0 {
		t.Fatalf("all up: %+v", s)
	}
	s = CompactState([]ServiceView{up("Wiki"), down("Nextcloud"), {Name: "New", State: "unknown"}}, now)
	if s.Title.String() != "1 of 3 running" || s.Level != kernel.CompactProblem || s.Detail.String() != "Nextcloud is down" || *s.Count != 1 {
		t.Fatalf("one down: %+v", s)
	}
	seen := now.Add(-4 * time.Minute)
	s = CompactState([]ServiceView{up("Wiki"), {Name: "Nextcloud", State: "offline", LastOnlineAt: seen}}, now)
	if !s.LastOKAt.Equal(seen) {
		t.Fatalf("last reachable of the one service down: %v", s.LastOKAt)
	}
	s = CompactState([]ServiceView{{Name: "A", State: "offline", LastOnlineAt: seen}, down("B")}, now)
	if !s.LastOKAt.IsZero() || s.Detail.String() != "2 services down" || *s.Count != 2 {
		t.Fatalf("two down: %+v", s)
	}
	// Not checked yet: neither good nor bad.
	if s = CompactState([]ServiceView{{Name: "New", State: "unknown"}}, now); s.Level != kernel.CompactNone {
		t.Fatalf("unchecked: %+v", s)
	}
}
