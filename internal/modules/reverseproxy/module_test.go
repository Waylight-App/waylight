package reverseproxy

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"

	"waylight/internal/modules"
	"waylight/internal/modules/reverseproxy/domain"
	"waylight/internal/shared/kernel"
)

type directory map[string]modules.ResolvedConnection // by service

func (d directory) ResolveConnection(_ context.Context, service, id string) (modules.ResolvedConnection, error) {
	c, ok := d[service]
	if !ok || id != service {
		return modules.ResolvedConnection{}, modules.ErrNoConnection
	}
	return c, nil
}

func (d directory) ConnectionIDs(_ context.Context, service string) ([]string, error) {
	return []string{service}, nil
}

func TestConnections(t *testing.T) {
	c := connections{directory{"nginxproxymanager": {Name: "Edge", URL: "http://proxy.example.lan:81",
		Credential: map[string]string{"username": "admin@example.lan", "password": "pw"}}}}
	s, err := c.Source(context.Background(), "nginxproxymanager")
	if err != nil || s.Proxy != domain.ProxyNginxManager || s.Password != "pw" || s.Name != "Edge" {
		t.Fatalf("source: %+v, %v", s, err)
	}
	if _, err := c.Source(context.Background(), "x"); !errors.Is(err, modules.ErrNoConnection) {
		t.Fatalf("unknown: %v", err)
	}
	if ids, err := c.IDs(context.Background()); err != nil || !slices.Equal(ids, []string{"traefik", "nginxproxymanager"}) {
		t.Fatalf("ids: %v, %v", ids, err)
	}
}

func TestStatusReportsErrorsCertificatesAndFailures(t *testing.T) {
	hosts := domain.Overview{Errors: 5, Expiring: 1}
	for _, n := range []string{"a", "b", "c", "d", "e"} {
		hosts.Hosts = append(hosts.Hosts, domain.Host{Name: n, State: domain.StateError})
	}
	certificates := domain.Overview{Expiring: 1, Certificates: []domain.Certificate{{Name: "x.example.lan"}, {Name: "fine"}}}
	failing := func(errs ...error) domain.Overview {
		var o domain.Overview
		for _, err := range errs {
			o.Sources = append(o.Sources, domain.SourceStatus{Proxy: domain.ProxyTraefik, Err: err})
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
		"fine":         {failing(nil), modules.StateOK, "", ""},
		"errors":       {hosts, modules.StateFailing, modules.ActionCheck, "Errors on: a, b, c +2."},
		"certificates": {certificates, modules.StateFailing, modules.ActionCheck, "Certificates expired or expiring: x.example.lan."},
		"refused":      {failing(errors.New("dial"), refused), modules.StateFailing, modules.ActionFix, domain.ErrTraefikRefused.Message},
		"large":        {failing(nil, domain.ErrAnswerTooLarge), modules.StateFailing, modules.ActionCheck, domain.ErrAnswerTooLarge.Message},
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
