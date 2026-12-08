package usecase

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"time"

	"waylight/internal/modules/downloads/domain"
	"waylight/internal/shared/kernel"
)

const (
	// queueTTL bounds how often a client is asked however many widgets are
	// open; the queue is fetched on demand only.
	queueTTL = 5 * time.Second
	// refusedBackoff is how long a refused sign-in is not repeated:
	// qBittorrent bans an address after a few failed attempts. A changed
	// connection is tried at once.
	refusedBackoff = 15 * time.Minute
	// fetchTimeout bounds one read, which outlives the request that began it.
	fetchTimeout = 15 * time.Second
)

// Downloads is the input port of the module.
type Downloads interface {
	// Queue merges the connections the widget chose; without any usable
	// one of them it merges every download client connection.
	Queue(ctx context.Context, connectionIDs []string) (domain.Overview, error)
}

// Connections reads the named connections of download clients (output
// port).
type Connections interface {
	IDs(ctx context.Context) ([]string, error)
	// Source resolves one connection; any error means it is skipped.
	Source(ctx context.Context, id string) (domain.Source, error)
}

// Client reads the queue of one kind of download client (output port).
type Client interface {
	Snapshot(ctx context.Context, s domain.Source) (domain.Snapshot, error)
}

// Deps bundles the output ports.
type Deps struct {
	Connections Connections
	Clients     map[domain.Client]Client
	Clock       kernel.Clock
	Log         *slog.Logger
}

// reading is the latest answer of one client, or the one being fetched.
type reading struct {
	// done is closed once the fields below are set.
	done    chan struct{}
	snap    domain.Snapshot
	err     error
	expires time.Time
}

func (r *reading) expired(now time.Time) bool {
	select {
	case <-r.done:
		return !now.Before(r.expires)
	default:
		return false
	}
}

type downloads struct {
	d  Deps
	mu sync.Mutex
	// cache is keyed by the whole source, so a changed address or
	// credential starts afresh.
	cache map[domain.Source]*reading
}

// New returns the use cases.
func New(d Deps) Downloads { return &downloads{d: d, cache: map[domain.Source]*reading{}} }

// Queue implements Downloads. Clients are asked in parallel; one that fails
// is marked and does not hide the others.
func (uc *downloads) Queue(ctx context.Context, connectionIDs []string) (domain.Overview, error) {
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
	snaps := make([]domain.Snapshot, len(sources))
	errs := make([]error, len(sources))
	for i, r := range readings {
		select {
		case <-r.done:
			snaps[i], errs[i] = r.snap, r.err
		case <-ctx.Done():
			return domain.Overview{}, ctx.Err()
		}
	}
	return domain.Merge(sources, snaps, errs), nil
}

// resolve returns the usable connections among the first ids.
func (uc *downloads) resolve(ctx context.Context, ids []string) []domain.Source {
	var sources []domain.Source
	for _, id := range ids[:min(len(ids), domain.MaxSources)] {
		if s, err := uc.d.Connections.Source(ctx, id); err == nil && !slices.Contains(sources, s) {
			sources = append(sources, s)
		}
	}
	return sources
}

// read returns the current reading of s and starts one when there is none.
// Only the cache is locked, so a client that hangs delays nobody else.
func (uc *downloads) read(ctx context.Context, s domain.Source) *reading {
	uc.mu.Lock()
	defer uc.mu.Unlock()
	now := uc.d.Clock.Now()
	last, ok := uc.cache[s]
	if ok && !last.expired(now) {
		return last
	}
	// An expired reading is finished, so its error can be read.
	failedBefore := ok && last.err != nil
	// Changed and removed connections go once nobody asked for them for a
	// while; others keep their last answer, so an outage is logged once.
	for key, r := range uc.cache {
		if r.expired(now.Add(-refusedBackoff)) {
			delete(uc.cache, key)
		}
	}
	r := &reading{done: make(chan struct{})}
	uc.cache[s] = r
	go uc.fetch(context.WithoutCancel(ctx), s, r, failedBefore)
	return r
}

// fetch fills r. The context is detached from the request, so a client that
// gives up does not leave a failure for the others.
func (uc *downloads) fetch(ctx context.Context, s domain.Source, r *reading, failedBefore bool) {
	ctx, cancel := context.WithTimeout(ctx, fetchTimeout)
	defer cancel()
	snap, err := uc.d.Clients[s.Client].Snapshot(ctx, s)
	ttl := queueTTL
	if errors.Is(err, kernel.ErrTargetAuth) {
		ttl = refusedBackoff
	}
	// Logged once per outage; a widget asks every few seconds.
	if err != nil && !failedBefore {
		uc.d.Log.WarnContext(ctx, "downloads: client not readable", "connection", s.Name, "client", string(s.Client), "err", err)
	}
	uc.mu.Lock()
	defer uc.mu.Unlock()
	r.snap, r.err, r.expires = snap, err, uc.d.Clock.Now().Add(ttl)
	close(r.done)
}
