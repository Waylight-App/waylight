package usecase

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"waylight/internal/modules/downloads/domain"
	"waylight/internal/shared/kernel"
	"waylight/internal/shared/readcache"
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

type downloads struct {
	d     Deps
	cache *readcache.Cache[domain.Source, domain.Snapshot]
}

// New returns the use cases.
func New(d Deps) Downloads {
	uc := &downloads{d: d}
	uc.cache = readcache.New(readcache.Config[domain.Source, domain.Snapshot]{
		TTL: queueTTL, RefusedBackoff: refusedBackoff, Timeout: fetchTimeout, Clock: d.Clock,
		Fetch: func(ctx context.Context, s domain.Source) (domain.Snapshot, error) {
			return d.Clients[s.Client].Snapshot(ctx, s)
		},
		// Logged once per outage; a widget asks every few seconds.
		Failed: func(ctx context.Context, s domain.Source, err error) {
			d.Log.WarnContext(ctx, "downloads: client not readable", "connection", s.Name, "client", string(s.Client), "err", err)
		},
	})
	return uc
}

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
	snaps, errs, err := uc.cache.All(ctx, sources)
	if err != nil {
		return domain.Overview{}, err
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
