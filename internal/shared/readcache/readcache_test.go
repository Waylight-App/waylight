package readcache

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"waylight/internal/shared/kernel"
)

const (
	ttl     = time.Minute
	backoff = time.Hour
)

type fakeClock struct{ now time.Time }

func (c *fakeClock) Now() time.Time { return c.now }

type source struct {
	mu     sync.Mutex
	calls  map[string]int
	errs   map[string]error
	block  map[string]chan struct{}
	failed []string
}

func setup() (*Cache[string, string], *source, *fakeClock) {
	s := &source{calls: map[string]int{}, errs: map[string]error{}, block: map[string]chan struct{}{}}
	clock := &fakeClock{now: time.Unix(0, 0)}
	c := New(Config[string, string]{
		TTL: ttl, RefusedBackoff: backoff, Timeout: time.Second, Clock: clock,
		Fetch: func(ctx context.Context, k string) (string, error) {
			s.mu.Lock()
			s.calls[k]++
			err, block := s.errs[k], s.block[k]
			s.mu.Unlock()
			if block != nil {
				<-block
			}
			return "value of " + k, errors.Join(err, ctx.Err())
		},
		Failed: func(_ context.Context, k string, _ error) {
			s.mu.Lock()
			defer s.mu.Unlock()
			s.failed = append(s.failed, k)
		},
	})
	return c, s, clock
}

func read(t *testing.T, c *Cache[string, string], keys ...string) ([]string, []error) {
	t.Helper()
	values, errs, err := c.All(context.Background(), keys)
	if err != nil {
		t.Fatal(err)
	}
	return values, errs
}

func TestAnswersAreCachedForTheTTL(t *testing.T) {
	c, s, clock := setup()
	values, errs := read(t, c, "a", "b")
	if values[0] != "value of a" || values[1] != "value of b" || errs[0] != nil {
		t.Fatalf("%v %v", values, errs)
	}
	clock.now = clock.now.Add(ttl - time.Second)
	read(t, c, "a")
	clock.now = clock.now.Add(time.Second)
	read(t, c, "a")
	if s.calls["a"] != 2 {
		t.Fatalf("calls = %d, want 2", s.calls["a"])
	}
}

func TestARefusalWaitsForTheBackoffUnlessForgotten(t *testing.T) {
	c, s, clock := setup()
	s.errs["a"] = kernel.ErrTargetAuth
	read(t, c, "a")
	clock.now = clock.now.Add(backoff - time.Second)
	if _, errs := read(t, c, "a"); !errors.Is(errs[0], kernel.ErrTargetAuth) || s.calls["a"] != 1 {
		t.Fatalf("%v, calls %d", errs, s.calls["a"])
	}
	delete(s.errs, "a")
	c.Forget(func(k string) bool { return k == "a" })
	if _, errs := read(t, c, "a"); errs[0] != nil || s.calls["a"] != 2 {
		t.Fatalf("%v, calls %d", errs, s.calls["a"])
	}
}

func TestAnOutageIsReportedOnce(t *testing.T) {
	c, s, clock := setup()
	s.errs["a"], s.errs["b"] = errors.New("dial"), errors.New("dial")
	read(t, c, "a", "b")
	clock.now = clock.now.Add(ttl)
	// Reading one source first must not forget the other's outage.
	read(t, c, "a", "b")
	if len(s.failed) != 2 {
		t.Fatalf("reported %v", s.failed)
	}
}

func TestAnAbandonedCallerLeavesNoFailureBehind(t *testing.T) {
	c, s, _ := setup()
	block := make(chan struct{})
	s.block["a"] = block
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err := c.All(ctx, []string{"a"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v", err)
	}
	// Another source is not held back by the hanging one.
	read(t, c, "b")
	close(block)
	if _, errs := read(t, c, "a"); errs[0] != nil || s.calls["a"] != 1 {
		t.Fatalf("%v, calls %d", errs, s.calls["a"])
	}
}
