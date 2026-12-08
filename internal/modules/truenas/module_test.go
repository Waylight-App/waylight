package truenas

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"slices"
	"testing"

	"waylight/internal/modules"
	"waylight/internal/modules/truenas/domain"
	"waylight/internal/shared/kernel"
)

type directory map[string]modules.ResolvedConnection // by ID

func (d directory) ResolveConnection(_ context.Context, service, id string) (modules.ResolvedConnection, error) {
	c, ok := d[id]
	if !ok || service != "truenas" {
		return modules.ResolvedConnection{}, modules.ErrNoConnection
	}
	return c, nil
}

func (d directory) ConnectionIDs(context.Context, string) ([]string, error) {
	return []string{"a"}, nil
}

func TestConnections(t *testing.T) {
	c := connections{directory{"a": {Name: "NAS", URL: "https://nas.example.lan",
		Credential: map[string]string{"username": "monitor", "apiKey": "1-key"}}}}
	s, err := c.Source(context.Background(), "a")
	if err != nil || s.Name != "NAS" || s.Username != "monitor" || s.APIKey != "1-key" {
		t.Fatalf("source: %+v, %v", s, err)
	}
	if _, err := c.Source(context.Background(), "x"); !errors.Is(err, modules.ErrNoConnection) {
		t.Fatalf("unknown: %v", err)
	}
	if ids, err := c.IDs(context.Background()); err != nil || !slices.Equal(ids, []string{"a"}) {
		t.Fatalf("ids: %v, %v", ids, err)
	}
}

func TestExplainDoesNotSuggestPlainHTTP(t *testing.T) {
	for want, err := range map[*kernel.PublicError]error{
		domain.ErrCertificate: fmt.Errorf("connect: %w", &tls.CertificateVerificationError{Err: errors.New("unknown")}),
		domain.ErrNoTLS:       fmt.Errorf("connect: %w", tls.RecordHeaderError{}),
		domain.ErrServer:      fmt.Errorf("%w (502)", domain.ErrServer),
	} {
		if got := explain(err); !errors.Is(got, want) {
			t.Errorf("%v: %v", err, got)
		}
	}
	denied := fmt.Errorf("%w (403): %w", domain.ErrAccessDenied, kernel.ErrTargetAuth)
	if got := explain(denied); !errors.Is(got, domain.ErrAccessDenied) {
		t.Errorf("denied: %v", got)
	}
	if got := explain(&net.DNSError{}); got == nil || explain(nil) != nil {
		t.Errorf("dns: %v", got)
	}
}

func TestStatusNamesTheSystemAmongSeveral(t *testing.T) {
	two := []domain.SourceStatus{{Name: "Home"}, {Name: "Office"}}
	refused := fmt.Errorf("%w: %w", domain.ErrRefused, kernel.ErrTargetAuth)
	for want, o := range map[string]domain.Overview{
		"Pools with problems: tank (Office).": {Sources: two, Troubled: 1, Pools: []domain.Pool{{Source: "Office", Name: "tank"}}},
		"TrueNAS alert: Office: Drive failed.": {Sources: two, Urgent: 1,
			Alerts: []domain.Alert{{Source: "Office", Text: "Drive failed."}}},
		"Office could not be read. Test its connection to see why.": {Sources: []domain.SourceStatus{{Name: "Home"}, {Name: "Office", Err: refused}}},
	} {
		got := modules.StatusOf(trouble(o), domain.ErrNotConfigured)
		if got.Reason == nil || got.Reason.Message != want {
			t.Errorf("%q: %+v", want, got.Reason)
		}
	}
	got := modules.StatusOf(trouble(domain.Overview{Sources: []domain.SourceStatus{{Name: "Home"}, {Name: "Office", Err: refused}}}), domain.ErrNotConfigured)
	if got.Action != modules.ActionFix {
		t.Errorf("action: %v", got.Action)
	}
}

func TestStatusReportsPoolsAlertsAndFailures(t *testing.T) {
	pools := domain.Overview{Troubled: 4, Urgent: 1}
	for _, n := range []string{"a", "b", "c", "d"} {
		pools.Pools = append(pools.Pools, domain.Pool{Name: n, State: domain.StateError})
	}
	alerts := domain.Overview{Urgent: 2, Alerts: []domain.Alert{{Text: "Drive sda failed."}, {Text: "second"}}}
	notes := domain.Overview{Alerts: []domain.Alert{{Text: "Update available.", Severity: domain.SeverityInfo}}}
	failing := func(errs ...error) domain.Overview {
		var o domain.Overview
		for _, err := range errs {
			o.Sources = append(o.Sources, domain.SourceStatus{Err: err})
		}
		return o
	}
	cases := map[string]struct {
		o      domain.Overview
		state  modules.State
		action modules.Action
		reason string
	}{
		"fine":    {failing(nil), modules.StateOK, "", ""},
		"notices": {notes, modules.StateOK, "", ""},
		"pools":   {pools, modules.StateFailing, modules.ActionCheck, "Pools with problems: a, b, c +1."},
		"alerts":  {alerts, modules.StateFailing, modules.ActionCheck, "TrueNAS alert: Drive sda failed. +1"},
		"refused": {failing(fmt.Errorf("%w: %w", domain.ErrRefused, kernel.ErrTargetAuth)), modules.StateFailing, modules.ActionFix, domain.ErrRefused.Message},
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
