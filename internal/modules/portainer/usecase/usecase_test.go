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

	"waylight/internal/modules/portainer/domain"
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
}

func (f *fakeReader) Snapshot(_ context.Context, s domain.Source) (domain.Snapshot, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls[s.Name]++
	if err := f.errs[s.Name]; err != nil {
		return domain.Snapshot{}, err
	}
	return domain.Snapshot{Environments: []domain.Environment{{Source: s.Name, Name: "local", State: domain.StateOK, Err: f.errs["environment"]}}}, nil
}

func (f *fakeReader) Check(ctx context.Context, s domain.Source) error {
	// A check knows no name; the fake answers per token.
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.errs[s.Token]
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
	uc     Portainers
	conns  fakeConns
	reader *fakeReader
	clock  *fakeClock
	log    *bytes.Buffer
}

func source(name, token string) domain.Source {
	return domain.Source{Name: name, URL: "https://portainer.example.lan", Token: token}
}

func setup() fixture {
	f := fixture{
		conns:  fakeConns{"a": source("Home", "secret-a"), "b": source("Office", "secret-b")},
		reader: &fakeReader{calls: map[string]int{}, errs: map[string]error{}},
		clock:  &fakeClock{now: time.Unix(0, 0)},
		log:    &bytes.Buffer{},
	}
	f.uc = New(Deps{Connections: f.conns, Reader: f.reader, Clock: f.clock, Log: slog.New(slog.NewTextHandler(f.log, nil))})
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
	f.reader.errs["Office"] = errors.New("down")
	if o := f.after(t, 0, "a", "a"); len(o.Sources) != 1 || f.reader.calls["Office"] != 0 {
		t.Fatalf("chosen: %+v", o)
	}
	if o := f.after(t, 0, "gone"); len(o.Sources) != 2 || len(o.Environments) != 1 || o.Sources[1].Err == nil {
		t.Fatalf("all: %+v", o)
	}
	// Unusable ids do not use up the limit.
	if o := f.after(t, 0, append(make([]string, domain.MaxSources), "a")...); len(o.Sources) != 1 {
		t.Fatalf("%+v", o)
	}
	if got := f.log.String(); !strings.Contains(got, "not readable") || strings.Contains(got, "secret") {
		t.Fatalf("log: %s", got)
	}
}

func TestAFaultyConnectionIsReportedWithoutARequest(t *testing.T) {
	f := setup()
	f.conns["a"] = source("Home", "")
	o := f.after(t, 0, "a")
	if len(o.Sources) != 1 || !errors.Is(o.Sources[0].Err, domain.ErrTokenMissing) || f.reader.calls["Home"] != 0 {
		t.Fatalf("%+v", o)
	}
	if err := f.uc.Check(context.Background(), source("", "")); !errors.Is(err, domain.ErrTokenMissing) {
		t.Fatalf("check: %v", err)
	}
}

func TestARefusalIsKeptUntilACheckSucceeds(t *testing.T) {
	f := setup()
	f.reader.errs["Home"] = kernel.ErrTargetAuth
	f.after(t, 0, "a")
	f.after(t, refusedBackoff-time.Second, "a")
	if f.reader.calls["Home"] != 1 {
		t.Fatalf("calls = %d", f.reader.calls["Home"])
	}
	delete(f.reader.errs, "Home")
	f.reader.errs["secret-a"] = kernel.ErrTargetAuth
	if err := f.uc.Check(context.Background(), source("Portainer", "secret-a")); err == nil {
		t.Fatal("a refused check succeeded")
	}
	delete(f.reader.errs, "secret-a")
	if err := f.uc.Check(context.Background(), source("Portainer", "secret-a")); err != nil {
		t.Fatal(err)
	}
	if o := f.after(t, 0, "a"); o.Sources[0].Err != nil || f.reader.calls["Home"] != 2 {
		t.Fatalf("%+v, calls %d", o, f.reader.calls["Home"])
	}
	f.after(t, cacheTTL, "a")
	if f.reader.calls["Home"] != 3 {
		t.Fatalf("calls = %d, want 3", f.reader.calls["Home"])
	}
}

func TestAnUnreadableEnvironmentIsLoggedOncePerOutage(t *testing.T) {
	f := setup()
	logged := func() int { return strings.Count(f.log.String(), "environment not readable") }
	f.reader.errs["environment"] = errors.New("agent gone")
	f.after(t, 0, "a")
	f.after(t, cacheTTL, "a")
	if logged() != 1 {
		t.Fatalf("logged %d times: %s", logged(), f.log)
	}
	delete(f.reader.errs, "environment")
	f.after(t, cacheTTL, "a")
	f.reader.errs["environment"] = errors.New("gone again")
	f.after(t, cacheTTL, "a")
	if logged() != 2 || strings.Contains(f.log.String(), "secret") {
		t.Fatalf("logged %d times: %s", logged(), f.log)
	}
}
