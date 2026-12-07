package main

import (
	"context"
	"io"
	"log/slog"
	"testing"
)

// TestModulesOfPathsFollowTheRegisteredRoutes checks the modules whose API
// paths do not start with their name: the authorization rules, keyed by
// module name, must find them through the registry.
func TestModulesOfPathsFollowTheRegisteredRoutes(t *testing.T) {
	a, err := build(context.Background(), newTestConfig(t, ""), slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = a.db.Close() })
	newHandler(a)
	for path, want := range map[string]string{
		"/api/checks/sources":        "backupmonitor",
		"/api/backup-status/sources": "backupmonitor",
		"/api/countdowns":            "countdown",
		"/api/setup/signin":          "setupsignin",
		"/api/backups":               "backup",
		"/api/notes/n1":              "notes",
	} {
		if got := a.registry.ModuleOfPath(path); got != want {
			t.Errorf("%s: %q, want %q", path, got, want)
		}
	}
}
