package downloads

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"waylight/internal/modules"
	"waylight/internal/modules/downloads/domain"
	"waylight/internal/shared/kernel"
)

type directory map[string]modules.ResolvedConnection // by "service/id"

func (d directory) ResolveConnection(_ context.Context, service, id string) (modules.ResolvedConnection, error) {
	c, ok := d[service+"/"+id]
	if !ok {
		return modules.ResolvedConnection{}, modules.ErrNoConnection
	}
	return c, nil
}

func (d directory) ConnectionIDs(_ context.Context, service string) ([]string, error) {
	return []string{service + "-1"}, nil
}

func TestConnectionsReadEitherClient(t *testing.T) {
	c := connections{directory{"sabnzbd/s": {Name: "Usenet", URL: "http://downloads.example.lan", Credential: map[string]string{"apiKey": "k"}}}}
	s, err := c.Source(context.Background(), "s")
	if err != nil || s.Client != domain.ClientSABnzbd || s.Secret != "k" {
		t.Fatalf("source: %+v, %v", s, err)
	}
	if _, err := c.Source(context.Background(), "x"); !errors.Is(err, modules.ErrNoConnection) {
		t.Fatalf("unknown: %v", err)
	}
	if ids, err := c.IDs(context.Background()); err != nil || len(ids) != 2 {
		t.Fatalf("ids: %v, %v", ids, err)
	}
}

func TestExplain(t *testing.T) {
	if err := explain(domain.ClientQBittorrent, kernel.ErrTargetAuth); !errors.Is(err, domain.ErrLoginRefused) {
		t.Errorf("login: %v", err)
	}
	if err := explain(domain.ClientSABnzbd, domain.ErrHostRefused); !errors.Is(err, domain.ErrHostRefused) {
		t.Errorf("host: %v", err)
	}
	if err := explain(domain.ClientSABnzbd, kernel.ErrTargetAuth); err == nil || errors.Is(err, domain.ErrLoginRefused) {
		t.Errorf("key: %v", err)
	}
}

func TestFailureAsksForAFixWhenTheSignInIsRefused(t *testing.T) {
	refused := fmt.Errorf("%w (401)", kernel.ErrTargetAuth)
	cases := map[string]struct {
		sources []domain.SourceStatus
		state   modules.State
		action  modules.Action
		reason  error
	}{
		"all answer": {[]domain.SourceStatus{{}}, modules.StateOK, "", nil},
		"down":       {[]domain.SourceStatus{{Err: errors.New("dial")}}, modules.StateFailing, modules.ActionCheck, errClientDown},
		"too large":  {[]domain.SourceStatus{{Err: domain.ErrQueueTooLarge}}, modules.StateFailing, modules.ActionCheck, domain.ErrQueueTooLarge},
		"password": {[]domain.SourceStatus{{Err: errors.New("dial")}, {Client: domain.ClientQBittorrent, Err: refused}},
			modules.StateFailing, modules.ActionFix, domain.ErrLoginRefused},
		"banned": {[]domain.SourceStatus{{Client: domain.ClientQBittorrent, Err: fmt.Errorf("%w: %w", domain.ErrBanned, kernel.ErrTargetAuth)}},
			modules.StateFailing, modules.ActionFix, domain.ErrBanned},
	}
	for name, tc := range cases {
		got := modules.StatusOf(failure(tc.sources), domain.ErrNotConfigured)
		if got.State != tc.state || got.Action != tc.action || (tc.reason != nil && !errors.Is(got.Reason, tc.reason)) {
			t.Errorf("%s: %+v", name, got)
		}
	}
}
