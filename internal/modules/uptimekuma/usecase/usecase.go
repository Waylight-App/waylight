package usecase

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"time"

	"waylight/internal/modules/uptimekuma/domain"
	"waylight/internal/shared/kernel"
)

const (
	// cacheTTL bounds how often an instance is asked however many widgets
	// are open: Uptime Kuma allows 60 requests a minute with API keys,
	// shared with anything else that reads its metrics.
	cacheTTL = 30 * time.Second
	// refusedBackoff is how long a refused key is not repeated, so it does
	// not use up that allowance. A changed connection is tried at once.
	refusedBackoff = 5 * time.Minute
	// fetchTimeout bounds one read, which outlives the request that began it.
	fetchTimeout = 15 * time.Second
)

// Monitoring is the input port of the module.
type Monitoring interface {
	// Monitors merges the connections the widget chose; without any usable
	// one of them it merges every Uptime Kuma connection.
	Monitors(ctx context.Context, connectionIDs []string) (domain.Overview, error)
}

// Connections reads the named Uptime Kuma connections (output port).
type Connections interface {
	IDs(ctx context.Context) ([]string, error)
	// Source resolves one connection; any error means it is skipped.
	Source(ctx context.Context, id string) (domain.Source, error)
}

// Reader reads the monitors of one instance (output port).
type Reader interface {
	Monitors(ctx context.Context, s domain.Source) ([]domain.Monitor, error)
}

// Deps bundles the output ports.
type Deps struct {
	Connections Connections
	Reader      Reader
	Clock       kernel.Clock
	Log         *slog.Logger
}

// reading is the latest answer of one instance, or the one being fetched.
type reading struct {
	// done is closed once the fields below are set.
	done     chan struct{}
	monitors []domain.Monitor
	err      error
	expires  time.Time
}

func (r *reading) expired(now time.Time) bool {
	select {
	case <-r.done:
		return !now.Before(r.expires)
	default:
		return false
	}
}

type monitoring struct {
	d  Deps
	mu sync.Mutex
	// cache is keyed by the whole source, so a changed address or key
	// starts afresh.
	cache map[domain.Source]*reading
}

// New returns the use cases.
func New(d Deps) Monitoring { return &monitoring{d: d, cache: map[domain.Source]*reading{}} }

// Monitors implements Monitoring. Instances are asked in parallel; one that
// fails is marked and does not hide the others.
func (uc *monitoring) Monitors(ctx context.Context, connectionIDs []string) (domain.Overview, error) {
	sources := uc.resolve(ctx, connectionIDs)
	if len(sources) == 0 {
		all, err := uc.d.Connections.IDs(ctx)
		if err != nil {
			return domain.Overview{}, fmt.Errorf("list connections: %w", err)
		}
		sources = uc.resolve(ctx, all)
	}
	if len(sources) == 0 {
		return domain.Overview{}, domain.ErrNotConfigured
	}
	readings := make([]*reading, len(sources))
	for i, s := range sources {
		readings[i] = uc.read(ctx, s)
	}
	monitors := make([][]domain.Monitor, len(sources))
	errs := make([]error, len(sources))
	for i, r := range readings {
		select {
		case <-r.done:
			monitors[i], errs[i] = r.monitors, r.err
		case <-ctx.Done():
			return domain.Overview{}, ctx.Err()
		}
	}
	return domain.Merge(sources, monitors, errs), nil
}

// resolve returns the usable connections among the first ids.
func (uc *monitoring) resolve(ctx context.Context, ids []string) []domain.Source {
	var sources []domain.Source
	for _, id := range ids[:min(len(ids), domain.MaxSources)] {
		if s, err := uc.d.Connections.Source(ctx, id); err == nil && !slices.Contains(sources, s) {
			sources = append(sources, s)
		}
	}
	return sources
}

// read returns the current reading of s and starts one when there is none.
// Only the cache is locked, so an instance that hangs delays nobody else.
func (uc *monitoring) read(ctx context.Context, s domain.Source) *reading {
	uc.mu.Lock()
	defer uc.mu.Unlock()
	now := uc.d.Clock.Now()
	last, ok := uc.cache[s]
	if ok && !last.expired(now) {
		return last
	}
	// An expired reading is finished, so its error can be read.
	failedBefore := ok && last.err != nil
	for key, r := range uc.cache {
		// Kept for a while after expiring, so an outage stays known; then
		// changed and removed connections are dropped.
		if r.expired(now.Add(-refusedBackoff)) {
			delete(uc.cache, key)
		}
	}
	r := &reading{done: make(chan struct{})}
	uc.cache[s] = r
	go uc.fetch(context.WithoutCancel(ctx), s, r, failedBefore)
	return r
}

// fetch fills r. The context is detached from the request, so a caller that
// gives up does not leave a failure for the others.
func (uc *monitoring) fetch(ctx context.Context, s domain.Source, r *reading, failedBefore bool) {
	ctx, cancel := context.WithTimeout(ctx, fetchTimeout)
	defer cancel()
	monitors, err := uc.d.Reader.Monitors(ctx, s)
	ttl := cacheTTL
	if errors.Is(err, kernel.ErrTargetAuth) {
		ttl = refusedBackoff
	}
	// Logged once per outage; a widget asks every half minute.
	if err != nil && !failedBefore {
		uc.d.Log.WarnContext(ctx, "uptimekuma: instance not readable", "connection", s.Name, "err", err)
	}
	uc.mu.Lock()
	defer uc.mu.Unlock()
	r.monitors, r.err, r.expires = monitors, err, uc.d.Clock.Now().Add(ttl)
	close(r.done)
}
