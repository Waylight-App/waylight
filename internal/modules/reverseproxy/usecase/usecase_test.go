package usecase

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"waylight/internal/modules/reverseproxy/domain"
	"waylight/internal/shared/kernel"
)

type fakeConns map[string]domain.Source

func (f fakeConns) IDs(context.Context) ([]string, error) { return []string{"a", "b"}, nil }

func (f fakeConns) Source(_ context.Context, id string) (domain.Source, error) {
	s, ok := f[id]
	if !ok {
		return domain.Source{}, errors.New("unknown")
	}
	return s, nil
}

type fakeReader struct {
	mu    sync.Mutex
	calls map[string]int
	errs  map[string]error
	// block, when set for a name, holds its reads until it is closed.
	block map[string]chan struct{}
}

func (f *fakeReader) Snapshot(ctx context.Context, s domain.Source) (domain.Snapshot, error) {
	f.mu.Lock()
	f.calls[s.Name]++
	err, block := f.errs[s.Name], f.block[s.Name]
	f.mu.Unlock()
	if block != nil {
		<-block
	}
	if err := errors.Join(err, ctx.Err()); err != nil {
		return domain.Snapshot{}, err
	}
	return domain.Snapshot{Hosts: []domain.Host{{Source: s.Name, Name: "web", State: domain.StateOK}}}, nil
}

func (f *fakeReader) count(name string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls[name]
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

type fixture struct {
	uc     Proxies
	conns  fakeConns
	reader *fakeReader
	clock  *fakeClock
	log    *bytes.Buffer
}

func setup() fixture {
	f := fixture{
		conns:  fakeConns{"a": {Name: "Home", Username: "u", Password: "secret-a"}, "b": {Name: "Cloud", Username: "u", Password: "secret-b"}},
		reader: &fakeReader{calls: map[string]int{}, errs: map[string]error{}, block: map[string]chan struct{}{}},
		clock:  &fakeClock{now: time.Unix(0, 0)},
		log:    &bytes.Buffer{},
	}
	f.uc = New(Deps{Connections: f.conns, Readers: map[domain.Proxy]Reader{"": f.reader}, Clock: f.clock, Log: slog.New(slog.NewTextHandler(f.log, nil))})
	return f
}

// after advances the clock and reads the connections.
func (f fixture) after(t *testing.T, step time.Duration, ids ...string) domain.Overview {
	t.Helper()
	f.clock.advance(step)
	o, err := f.uc.Overview(context.Background(), ids)
	if err != nil {
		t.Fatal(err)
	}
	return o
}

func TestWithoutAConnection(t *testing.T) {
	f := setup()
	clear(f.conns)
	if _, err := f.uc.Overview(context.Background(), []string{"gone"}); !errors.Is(err, domain.ErrNotConfigured) {
		t.Fatalf("err = %v", err)
	}
}

func TestMergesChosenOrAllConnections(t *testing.T) {
	f := setup()
	f.reader.errs["Cloud"] = errors.New("down")
	if o := f.after(t, 0, "a", "a"); len(o.Sources) != 1 || f.reader.count("Cloud") != 0 {
		t.Fatalf("chosen: %+v", o)
	}
	if o := f.after(t, 0, "gone"); len(o.Sources) != 2 || o.Total != 1 || o.Sources[1].Err == nil {
		t.Fatalf("all: %+v", o)
	}
}

func TestTheMaximumCountsUsableConnections(t *testing.T) {
	f := setup()
	// Unusable ids do not use up the limit.
	if o := f.after(t, 0, append(make([]string, domain.MaxSources), "a")...); len(o.Sources) != 1 {
		t.Fatalf("%+v", o)
	}
	// Nor are more ids looked up than the request bound.
	if o := f.after(t, 0, append(make([]string, maxChosenIDs), "a")...); len(o.Sources) != 2 {
		t.Fatalf("%+v", o)
	}
}

func TestAFaultySignInIsReportedWithoutARequest(t *testing.T) {
	f := setup()
	f.conns["a"] = domain.Source{Name: "Home", Password: "secret"}
	o := f.after(t, 0, "a")
	if len(o.Sources) != 1 || !errors.Is(o.Sources[0].Err, domain.ErrSignInIncomplete) || f.reader.count("Home") != 0 {
		t.Fatalf("%+v", o)
	}
	if err := f.uc.Check(context.Background(), f.conns["a"]); !errors.Is(err, domain.ErrSignInIncomplete) {
		t.Fatalf("check: %v", err)
	}
}

func TestASuccessfulCheckForgetsTheRefusal(t *testing.T) {
	f := setup()
	f.reader.errs["Home"] = kernel.ErrTargetAuth
	f.after(t, 0, "a")
	// A check knows the source but not the connection's name.
	unnamed := f.conns["a"]
	unnamed.Name = "Traefik"
	f.reader.errs["Traefik"] = kernel.ErrTargetAuth
	if err := f.uc.Check(context.Background(), unnamed); err == nil {
		t.Fatal("check succeeded")
	}
	f.after(t, 0, "a")
	delete(f.reader.errs, "Traefik")
	delete(f.reader.errs, "Home")
	if err := f.uc.Check(context.Background(), unnamed); err != nil {
		t.Fatal(err)
	}
	if o := f.after(t, 0, "a"); o.Sources[0].Err != nil || f.reader.count("Home") != 2 {
		t.Fatalf("%+v, calls %d", o, f.reader.count("Home"))
	}
}

func TestReadingsAreCachedBriefly(t *testing.T) {
	f := setup()
	f.after(t, 0, "a")
	f.after(t, cacheTTL-time.Second, "a")
	if f.reader.count("Home") != 1 {
		t.Fatalf("calls = %d", f.reader.count("Home"))
	}
	f.after(t, time.Second, "a")
	if f.reader.count("Home") != 2 {
		t.Fatalf("calls = %d, want 2", f.reader.count("Home"))
	}
}

func TestAnOutageIsLoggedOnceWithoutThePassword(t *testing.T) {
	f := setup()
	f.reader.errs["Home"] = errors.New("dial")
	f.reader.errs["Cloud"] = errors.New("dial")
	f.after(t, 0, "a", "b")
	// Reading one proxy first must not forget the other's outage.
	f.after(t, cacheTTL, "a", "b")
	if got := f.log.String(); strings.Count(got, "not readable") != 2 || strings.Contains(got, "secret") {
		t.Fatalf("log: %s", got)
	}
}

func TestARefusedSignInIsNotRepeatedUntilTheConnectionChanges(t *testing.T) {
	f := setup()
	f.reader.errs["Home"] = kernel.ErrTargetAuth
	f.after(t, 0, "a")
	o := f.after(t, refusedBackoff-time.Second, "a")
	if f.reader.count("Home") != 1 || !errors.Is(o.Sources[0].Err, kernel.ErrTargetAuth) {
		t.Fatalf("calls = %d, %+v", f.reader.count("Home"), o)
	}
	f.conns["a"] = domain.Source{Name: "Home", Username: "u", Password: "new"}
	f.after(t, 0, "a")
	f.after(t, refusedBackoff, "a")
	if f.reader.count("Home") != 3 {
		t.Fatalf("calls = %d, want 3", f.reader.count("Home"))
	}
}

func TestAnAbandonedRequestLeavesNoFailureBehind(t *testing.T) {
	f := setup()
	block := make(chan struct{})
	f.reader.block["Home"] = block
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := f.uc.Overview(ctx, []string{"a"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v", err)
	}
	// Another proxy is not held back by the hanging one.
	f.after(t, 0, "b")
	close(block)
	if o := f.after(t, 0, "a"); o.Sources[0].Err != nil || f.reader.count("Home") != 1 {
		t.Fatalf("%+v, calls %d", o, f.reader.count("Home"))
	}
}
