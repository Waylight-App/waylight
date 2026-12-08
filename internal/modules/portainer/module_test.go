package portainer

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"slices"
	"testing"

	"waylight/internal/modules"
	"waylight/internal/modules/portainer/domain"
	"waylight/internal/shared/kernel"
)

type directory map[string]modules.ResolvedConnection // by ID

func (d directory) ResolveConnection(_ context.Context, service, id string) (modules.ResolvedConnection, error) {
	c, ok := d[id]
	if !ok || service != "portainer" {
		return modules.ResolvedConnection{}, modules.ErrNoConnection
	}
	return c, nil
}

func (d directory) ConnectionIDs(context.Context, string) ([]string, error) {
	return []string{"a"}, nil
}

func TestConnections(t *testing.T) {
	c := connections{directory{"a": {Name: "Home", URL: "https://portainer.example.lan:9443",
		Credential: map[string]string{"token": "ptr_x"}}}}
	s, err := c.Source(context.Background(), "a")
	if err != nil || s.Name != "Home" || s.Token != "ptr_x" {
		t.Fatalf("source: %+v, %v", s, err)
	}
	if _, err := c.Source(context.Background(), "x"); !errors.Is(err, modules.ErrNoConnection) {
		t.Fatalf("unknown: %v", err)
	}
	if ids, err := c.IDs(context.Background()); err != nil || !slices.Equal(ids, []string{"a"}) {
		t.Fatalf("ids: %v, %v", ids, err)
	}
}

func TestExplain(t *testing.T) {
	for want, err := range map[*kernel.PublicError]error{
		domain.ErrCertificate: fmt.Errorf("request failed: %w", &tls.CertificateVerificationError{Err: errors.New("unknown")}),
		domain.ErrServer:      fmt.Errorf("%w (502)", domain.ErrServer),
		domain.ErrRefused:     fmt.Errorf("%w: %w", domain.ErrRefused, kernel.ErrTargetAuth),
	} {
		if got := explain(err); !errors.Is(got, want) {
			t.Errorf("%v: %v", err, got)
		}
	}
	if got := explain(&net.DNSError{}); got == nil || explain(nil) != nil {
		t.Errorf("dns: %v", got)
	}
}

func TestStatus(t *testing.T) {
	one := []domain.SourceStatus{{Name: "Home"}}
	two := []domain.SourceStatus{{Name: "Home"}, {Name: "Office"}}
	refused := fmt.Errorf("%w: %w", domain.ErrRefused, kernel.ErrTargetAuth)
	dead := domain.Container{Name: "web", State: "dead"}
	troubled := domain.Environment{Source: "Office", Name: "nas", State: domain.StateOK, Problems: 1, Containers: []domain.Container{dead}}
	many := domain.Environment{Name: "nas", State: domain.StateOK, Problems: 60, Containers: []domain.Container{dead, dead, dead, dead}}
	for name, tc := range map[string]struct {
		o      domain.Overview
		action modules.Action
		reason string
	}{
		"fine": {domain.Overview{Sources: one, Environments: []domain.Environment{{State: domain.StateOK}, {State: domain.StateNoData}, {State: domain.StateUnsupported}}}, "", ""},
		"down": {domain.Overview{Sources: one, Environments: []domain.Environment{{Name: "pi", State: domain.StateDown}, troubled}},
			modules.ActionCheck, "Environments not reachable: pi."},
		"containers": {domain.Overview{Sources: two, Environments: []domain.Environment{troubled}},
			modules.ActionCheck, "Containers with problems: web (nas, Office)."},
		"more": {domain.Overview{Sources: one, Environments: []domain.Environment{many}},
			modules.ActionCheck, "Containers with problems: web (nas); web (nas); web (nas) +57."},
		"edge": {domain.Overview{Sources: one, Environments: []domain.Environment{{Name: "van", State: domain.StateOK, CountsOnly: true, Problems: 2}}},
			modules.ActionCheck, "Unhealthy containers in: van."},
		"unreadable": {domain.Overview{Sources: one, Environments: []domain.Environment{{Name: "pi", State: domain.StateUnreadable}}},
			modules.ActionCheck, "Environments that could not be read: pi."},
		"refused": {domain.Overview{Sources: []domain.SourceStatus{{Name: "Home", Err: refused}}}, modules.ActionFix, domain.ErrRefused.Message},
		"among several": {domain.Overview{Sources: []domain.SourceStatus{{Name: "Home"}, {Name: "Office", Err: refused}}},
			modules.ActionFix, "Office could not be read. Test its connection to see why."},
	} {
		got := modules.StatusOf(trouble(tc.o), domain.ErrNotConfigured)
		reason := ""
		if got.Reason != nil {
			reason = got.Reason.Message
		}
		if got.Action != tc.action || reason != tc.reason {
			t.Errorf("%s: %+v %q", name, got, reason)
		}
	}
}
