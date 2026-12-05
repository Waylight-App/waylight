package domain

import "testing"

// servedBy mirrors the composition root's route record for the modules whose
// paths do not start with their name; every other path falls back to
// ModuleOfPath.
var servedBy = map[string]string{"backups": "backup", "checks": "backupmonitor", "backup-status": "backupmonitor",
	"countdowns": "countdown", "setup": "setupsignin", "team-tabs": "teamtabs"}

func moduleOf(path string) string {
	if m, ok := servedBy[ModuleOfPath(path)]; ok {
		return m
	}
	return ModuleOfPath(path)
}

func TestGuestMayAccess(t *testing.T) {
	reach := GuestReach{Modules: map[string]bool{"notes": true, "weather": true, "fritzbox": true, "backup": true,
		"backupmonitor": true, "countdown": true, "setupsignin": true, "teamtabs": true},
		Closed: []string{"/api/fritzbox/calls"}}
	cases := []struct {
		method, path string
		want         bool
	}{
		{"GET", "/api/help/widgets", true},
		{"GET", "/api/help/docs", true},
		{"GET", "/api/dashboard", true},
		{"GET", "/api/notes", true},
		{"GET", "/api/notes/abc", true},
		{"GET", "/api/weather/forecast", true},
		{"PUT", "/api/auth/password", true},
		{"POST", "/api/auth/totp/setup", true},
		{"DELETE", "/api/auth/sessions/x", true},
		{"POST", "/api/auth/logout", true},
		{"POST", "/api/notes", false},
		{"DELETE", "/api/notes/abc", false},
		{"GET", "/api/todos", false},
		{"GET", "/api/weather/settings", false},
		{"GET", "/api/auth/events", false},
		{"GET", "/api/auth/guests", false},
		{"GET", "/api/dashboard/templates", false},
		{"PUT", "/api/dashboard/tabs/1", false},
		{"GET", "/api/transfer/export", false},
		{"GET", "/api/backups", false},
		// The backup widget on a guest's tab does not open the owner's status (#677).
		{"GET", "/api/backup/compact", false},
		{"GET", "/api/", false},
		{"GET", "/healthz", false},
		// A module's personal route stays closed without its widget (#168).
		{"GET", "/api/fritzbox/status", true},
		{"GET", "/api/fritzbox/calls", false},
		{"GET", "/api/fritzbox/calls/x", false},
		{"GET", "/api/fritzbox/callsign", true},
		// The web search of the search field is part of every page (#221).
		{"GET", "/api/search", true},
		{"GET", "/api/search/settings", false},
		{"PUT", "/api/search/bar", false},
		{"POST", "/api/search/shortcuts", false},
		// Modules whose routes do not start with their name.
		{"GET", "/api/countdowns", true},
		{"POST", "/api/countdowns", false},
		{"GET", "/api/team-tabs", true},
		{"GET", "/api/checks/sources", false},
		{"GET", "/api/backup-status/sources", false},
		{"GET", "/api/setup/paste/x", true},
		{"POST", "/api/setup/signin", false},
	}
	for _, c := range cases {
		if got := GuestMayAccess(c.method, c.path, moduleOf(c.path), reach); got != c.want {
			t.Errorf("%s %s: %v, want %v", c.method, c.path, got, c.want)
		}
	}
}

func TestOwnerOnlyPath(t *testing.T) {
	for path, want := range map[string]bool{
		"/api/backups":            true,
		"/api/backups/status":     true,
		"/api/backup/compact":     true,
		"/api/transfer/export":    true,
		"/api/backupmonitor":      false,
		"/api/backup-status/ping": false,
		"/api/notes":              false,
	} {
		if got := OwnerOnlyPath(path); got != want {
			t.Errorf("%s: %v, want %v", path, got, want)
		}
	}
}
