package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"waylight/internal/modules/downloads/domain"
)

type fakeConns map[string]domain.Source

func (f fakeConns) IDs(context.Context) ([]string, error) { return []string{"qb", "sab"}, nil }

func (f fakeConns) Source(_ context.Context, id string) (domain.Source, error) {
	s, ok := f[id]
	if !ok {
		return domain.Source{}, errors.New("unknown")
	}
	return s, nil
}

type fakeClient struct {
	calls int
	err   error
}

func (f *fakeClient) Snapshot(_ context.Context, s domain.Source) (domain.Snapshot, error) {
	f.calls++
	if f.err != nil {
		return domain.Snapshot{}, f.err
	}
	return domain.Snapshot{Downloads: []domain.Download{{Source: s.Name, State: domain.StateDownloading}}}, nil
}

type fakeClock struct{ now time.Time }

func (c *fakeClock) Now() time.Time { return c.now }

func setup(conns fakeConns) (Downloads, *fakeClient, *fakeClient, *fakeClock) {
	qb, sab, clock := &fakeClient{}, &fakeClient{err: errors.New("down")}, &fakeClock{now: time.Unix(0, 0)}
	uc := New(Deps{Connections: conns, Clock: clock, Clients: map[domain.Client]Client{
		domain.ClientQBittorrent: qb, domain.ClientSABnzbd: sab,
	}})
	return uc, qb, sab, clock
}

var both = fakeConns{
	"qb":  {Client: domain.ClientQBittorrent, Name: "Seedbox"},
	"sab": {Client: domain.ClientSABnzbd, Name: "Usenet"},
}

func TestQueueWithoutAConnection(t *testing.T) {
	uc, _, _, _ := setup(fakeConns{})
	if _, err := uc.Queue(context.Background(), []string{"gone"}); !errors.Is(err, domain.ErrNotConfigured) {
		t.Fatalf("err = %v", err)
	}
}

func TestQueueMergesChosenOrAllConnections(t *testing.T) {
	uc, _, sab, _ := setup(both)
	o, err := uc.Queue(context.Background(), []string{"qb", "qb"})
	if err != nil || len(o.Sources) != 1 || sab.calls != 0 {
		t.Fatalf("chosen: %+v, %v", o, err)
	}
	// An unusable choice falls back to every connection; a client that
	// fails is marked and keeps the others visible.
	o, err = uc.Queue(context.Background(), []string{"gone"})
	if err != nil || len(o.Sources) != 2 || o.Total != 1 || !o.Sources[1].Failed {
		t.Fatalf("all: %+v, %v", o, err)
	}
}

func TestQueueIsCachedBriefly(t *testing.T) {
	uc, qb, _, clock := setup(both)
	for _, step := range []time.Duration{0, queueTTL - time.Second, time.Second} {
		clock.now = clock.now.Add(step)
		if _, err := uc.Queue(context.Background(), []string{"qb"}); err != nil {
			t.Fatal(err)
		}
	}
	if qb.calls != 2 {
		t.Fatalf("calls = %d, want 2", qb.calls)
	}
}
