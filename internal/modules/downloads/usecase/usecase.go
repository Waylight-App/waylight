package usecase

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"waylight/internal/modules/downloads/domain"
	"waylight/internal/shared/kernel"
)

// queueTTL bounds how often the clients are asked however many widgets are
// open; the queue is fetched on demand only.
const queueTTL = 5 * time.Second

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
}

type cached struct {
	overview domain.Overview
	fetched  time.Time
}

type downloads struct {
	d  Deps
	mu sync.Mutex
	// cache holds one overview per set of connections, keyed by their IDs.
	cache map[string]cached
}

// New returns the use cases.
func New(d Deps) Downloads { return &downloads{d: d, cache: map[string]cached{}} }

// Queue implements Downloads. Clients are asked in parallel; one that fails
// is marked and does not hide the others.
func (uc *downloads) Queue(ctx context.Context, connectionIDs []string) (domain.Overview, error) {
	sources, key := uc.resolve(ctx, connectionIDs)
	if len(sources) == 0 {
		all, err := uc.d.Connections.IDs(ctx)
		if err != nil {
			return domain.Overview{}, fmt.Errorf("list connections: %w", err)
		}
		sources, key = uc.resolve(ctx, all)
	}
	if len(sources) == 0 {
		return domain.Overview{}, domain.ErrNotConfigured
	}
	uc.mu.Lock()
	defer uc.mu.Unlock()
	now := uc.d.Clock.Now()
	if c, ok := uc.cache[key]; ok && now.Sub(c.fetched) < queueTTL {
		return c.overview, nil
	}
	snaps := make([]domain.Snapshot, len(sources))
	failed := make([]bool, len(sources))
	var wg sync.WaitGroup
	for i, s := range sources {
		wg.Go(func() {
			snap, err := uc.d.Clients[s.Client].Snapshot(ctx, s)
			snaps[i], failed[i] = snap, err != nil
		})
	}
	wg.Wait()
	o := domain.Merge(sources, snaps, failed)
	uc.cache[key] = cached{overview: o, fetched: now}
	return o, nil
}

// resolve returns the usable connections among ids and their cache key.
func (uc *downloads) resolve(ctx context.Context, ids []string) ([]domain.Source, string) {
	var sources []domain.Source
	var used []string
	for _, id := range ids {
		if len(sources) == domain.MaxSources {
			break
		}
		if s, err := uc.d.Connections.Source(ctx, id); err == nil && !slices.Contains(used, id) {
			sources, used = append(sources, s), append(used, id)
		}
	}
	return sources, strings.Join(used, ",")
}
