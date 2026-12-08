package paperless

import (
	"context"
	"errors"
	"fmt"
	"net"
	"slices"
	"testing"

	"waylight/internal/modules"
	"waylight/internal/modules/paperless/domain"
	"waylight/internal/shared/kernel"
)

type directory map[string]modules.ResolvedConnection // by ID

func (d directory) ResolveConnection(_ context.Context, name, id string) (modules.ResolvedConnection, error) {
	c, ok := d[id]
	if !ok || name != service {
		return modules.ResolvedConnection{}, modules.ErrNoConnection
	}
	return c, nil
}

func (d directory) ConnectionIDs(context.Context, string) ([]string, error) {
	return []string{"a"}, nil
}

func TestConnections(t *testing.T) {
	c := connections{directory{"a": {Name: "Home", URL: "http://paperless.example.lan:8000",
		Credential: map[string]string{"token": "abc"}}}}
	s, err := c.Source(context.Background(), "a")
	if err != nil || s.Name != "Home" || s.Token != "abc" {
		t.Fatalf("source: %+v, %v", s, err)
	}
	if _, err := c.Source(context.Background(), "x"); !errors.Is(err, modules.ErrNoConnection) {
		t.Fatalf("unknown: %v", err)
	}
	if ids, err := c.IDs(context.Background()); err != nil || !slices.Equal(ids, []string{"a"}) {
		t.Fatalf("ids: %v, %v", ids, err)
	}
}

func TestStatus(t *testing.T) {
	refused := fmt.Errorf("%w: %w", domain.ErrRefused, kernel.ErrTargetAuth)
	down := &net.DNSError{}
	for name, tc := range map[string]struct {
		sources []domain.SourceStatus
		action  modules.Action
	}{
		"fine":    {[]domain.SourceStatus{{Name: "Home"}}, ""},
		"refused": {[]domain.SourceStatus{{Name: "Home", Err: down}, {Name: "Office", Err: refused}}, modules.ActionFix},
		"down":    {[]domain.SourceStatus{{Name: "Home", Err: down}}, modules.ActionCheck},
	} {
		got := modules.StatusOf(trouble(domain.Overview{Sources: tc.sources}), domain.ErrNotConfigured)
		if got.Action != tc.action {
			t.Errorf("%s: %+v", name, got)
		}
	}
	if explain(nil) != nil || !errors.Is(explain(refused), domain.ErrRefused) {
		t.Error("explain")
	}
}

func TestGuestsNeverSearch(t *testing.T) {
	m := &Module{}
	kind, gated := m.GuestGatedRoutes()["/api/paperless/search"]
	if !gated || slices.Contains(m.WidgetKinds(), kind) {
		t.Errorf("search: %q %v", kind, gated)
	}
}
