package uptimekuma

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"waylight/internal/modules"
	"waylight/internal/modules/uptimekuma/domain"
	"waylight/internal/shared/kernel"
)

type directory map[string]modules.ResolvedConnection // by ID

func (d directory) ResolveConnection(_ context.Context, service, id string) (modules.ResolvedConnection, error) {
	c, ok := d[id]
	if !ok || service != serviceName {
		return modules.ResolvedConnection{}, modules.ErrNoConnection
	}
	return c, nil
}

func (d directory) ConnectionIDs(context.Context, string) ([]string, error) {
	return []string{"k"}, nil
}

func TestConnections(t *testing.T) {
	c := connections{directory{"k": {Name: "Home", URL: "http://status.example.lan", Credential: map[string]string{"apiKey": "uk1_x"}}}}
	s, err := c.Source(context.Background(), "k")
	if err != nil || s.APIKey != "uk1_x" || s.Name != "Home" {
		t.Fatalf("source: %+v, %v", s, err)
	}
	if _, err := c.Source(context.Background(), "x"); !errors.Is(err, modules.ErrNoConnection) {
		t.Fatalf("unknown: %v", err)
	}
	if ids, err := c.IDs(context.Background()); err != nil || len(ids) != 1 {
		t.Fatalf("ids: %v, %v", ids, err)
	}
}

func TestStatusReportsDownMonitorsAndFailures(t *testing.T) {
	down := func(names ...string) domain.Overview {
		o := domain.Overview{Down: len(names), Total: len(names) + 1}
		for _, n := range names {
			o.Monitors = append(o.Monitors, domain.Monitor{Name: n, State: domain.StateDown})
		}
		o.Monitors = append(o.Monitors, domain.Monitor{Name: "fine", State: domain.StateUp})
		return o
	}
	failing := func(errs ...error) domain.Overview {
		var o domain.Overview
		for _, err := range errs {
			o.Sources = append(o.Sources, domain.SourceStatus{Err: err})
		}
		return o
	}
	refused := fmt.Errorf("%w (401)", kernel.ErrTargetAuth)
	cases := map[string]struct {
		o      domain.Overview
		state  modules.State
		action modules.Action
		reason string
	}{
		"all up":  {down(), modules.StateOK, "", ""},
		"down":    {down("NAS", "Web"), modules.StateFailing, modules.ActionCheck, "Down: NAS, Web."},
		"many":    {down("a", "b", "c", "d", "e"), modules.StateFailing, modules.ActionCheck, "Down: a, b, c and 2 more."},
		"refused": {failing(errors.New("dial"), refused), modules.StateFailing, modules.ActionFix, domain.ErrKeyRefused.Message},
		"large":   {failing(domain.ErrAnswerTooLarge), modules.StateFailing, modules.ActionCheck, domain.ErrAnswerTooLarge.Message},
	}
	for name, tc := range cases {
		got := modules.StatusOf(trouble(tc.o), domain.ErrNotConfigured)
		reason := ""
		if got.Reason != nil {
			reason = got.Reason.Message
		}
		if got.State != tc.state || got.Action != tc.action || reason != tc.reason {
			t.Errorf("%s: %+v %q", name, got, reason)
		}
	}
}
