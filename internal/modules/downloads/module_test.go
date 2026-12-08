package downloads

import (
	"context"
	"errors"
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
