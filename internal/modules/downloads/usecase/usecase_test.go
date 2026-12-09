package usecase

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"testing"
	"time"

	"waylight/internal/modules/downloads/domain"
	"waylight/internal/shared/kernel"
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
	mu    sync.Mutex
	calls int
	err   error
	// block, when set, holds every read until it is closed.
	block chan struct{}
}

func (f *fakeClient) Snapshot(ctx context.Context, s domain.Source) (domain.Snapshot, error) {
	f.mu.Lock()
	f.calls++
	f.mu.Unlock()
	if f.block != nil {
		<-f.block
	}
	if err := errors.Join(f.err, ctx.Err()); err != nil {
		return domain.Snapshot{}, err
	}
	return domain.Snapshot{Downloads: []domain.Download{{Source: s.Name, State: domain.StateDownloading}}}, nil
}

func (f *fakeClient) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

// fakeClock is read by background refreshes while a test advances it.
type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

func setup(conns fakeConns) (Downloads, *fakeClient, *fakeClient, *fakeClock) {
	qb, sab, clock := &fakeClient{}, &fakeClient{err: errors.New("down")}, &fakeClock{now: time.Unix(0, 0)}
	uc := New(Deps{Connections: conns, Clock: clock, Log: slog.New(slog.DiscardHandler), Clients: map[domain.Client]Client{
		domain.ClientQBittorrent: qb, domain.ClientSABnzbd: sab,
	}})
	return uc, qb, sab, clock
}

func conns() fakeConns {
	return fakeConns{
		"qb":  {Client: domain.ClientQBittorrent, Name: "Seedbox"},
		"sab": {Client: domain.ClientSABnzbd, Name: "Usenet"},
	}
}

// queueAfter advances the clock and reads the connections.
func queueAfter(t *testing.T, uc Downloads, clock *fakeClock, step time.Duration, ids ...string) domain.Overview {
	t.Helper()
	clock.advance(step)
	o, err := uc.Queue(context.Background(), ids)
	if err != nil {
		t.Fatal(err)
	}
	return o
}

func TestQueueWithoutAConnection(t *testing.T) {
	uc, _, _, _ := setup(fakeConns{})
	if _, err := uc.Queue(context.Background(), []string{"gone"}); !errors.Is(err, domain.ErrNotConfigured) {
		t.Fatalf("err = %v", err)
	}
}

func TestQueueMergesChosenOrAllConnections(t *testing.T) {
	uc, _, sab, clock := setup(conns())
	o := queueAfter(t, uc, clock, 0, "qb", "qb")
	if len(o.Sources) != 1 || sab.count() != 0 {
		t.Fatalf("chosen: %+v", o)
	}
	// An unusable choice falls back to every connection; a client that
	// fails is marked and keeps the others visible.
	o = queueAfter(t, uc, clock, 0, "gone")
	if len(o.Sources) != 2 || o.Total != 1 || o.Sources[1].Err == nil {
		t.Fatalf("all: %+v", o)
	}
}

func TestQueueReadsNoMoreThanTheMaximum(t *testing.T) {
	uc, _, _, _ := setup(conns())
	ids := append(make([]string, domain.MaxSources), "qb")
	o, err := uc.Queue(context.Background(), ids)
	// The chosen connection lies beyond the limit, so all of them are read.
	if err != nil || len(o.Sources) != 2 {
		t.Fatalf("%+v, %v", o, err)
	}
}

func TestQueueIsCachedBrieflyInAnyOrder(t *testing.T) {
	uc, qb, sab, clock := setup(conns())
	queueAfter(t, uc, clock, 0, "qb", "sab")
	queueAfter(t, uc, clock, queueTTL-time.Second, "sab", "qb")
	if qb.count() != 1 || sab.count() != 1 {
		t.Fatalf("calls = %d, %d", qb.count(), sab.count())
	}
	queueAfter(t, uc, clock, time.Second, "qb")
	if qb.count() != 2 {
		t.Fatalf("calls = %d, want 2", qb.count())
	}
}

func TestARefusedSignInIsNotRepeatedUntilTheConnectionChanges(t *testing.T) {
	c := conns()
	uc, qb, _, clock := setup(c)
	qb.err = kernel.ErrTargetAuth
	queueAfter(t, uc, clock, 0, "qb")
	o := queueAfter(t, uc, clock, refusedBackoff-time.Second, "qb")
	if qb.count() != 1 || !errors.Is(o.Sources[0].Err, kernel.ErrTargetAuth) {
		t.Fatalf("calls = %d, %+v", qb.count(), o)
	}
	c["qb"] = domain.Source{Client: domain.ClientQBittorrent, Name: "Seedbox", Secret: "new"}
	queueAfter(t, uc, clock, 0, "qb")
	queueAfter(t, uc, clock, refusedBackoff, "qb")
	if qb.count() != 3 {
		t.Fatalf("calls = %d, want 3", qb.count())
	}
}

func TestAnAbandonedRequestLeavesNoFailureBehind(t *testing.T) {
	uc, qb, _, _ := setup(conns())
	qb.block = make(chan struct{})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := uc.Queue(ctx, []string{"qb"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v", err)
	}
	close(qb.block)
	o, err := uc.Queue(context.Background(), []string{"qb"})
	if err != nil || o.Sources[0].Err != nil || qb.count() != 1 {
		t.Fatalf("%+v, %v, calls %d", o, err, qb.count())
	}
}

func TestAHangingClientDelaysNobodyElse(t *testing.T) {
	uc, qb, _, _ := setup(conns())
	qb.block = make(chan struct{})
	defer close(qb.block)
	ctx, cancel := context.WithCancel(context.Background())
	waiting := make(chan struct{})
	go func() {
		defer close(waiting)
		_, _ = uc.Queue(ctx, []string{"qb"})
	}()
	if _, err := uc.Queue(context.Background(), []string{"sab"}); err != nil {
		t.Fatal(err)
	}
	cancel()
	<-waiting
}
