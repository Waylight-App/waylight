package usecase

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"waylight/internal/modules/uptimekuma/domain"
	"waylight/internal/shared/kernel"
	"waylight/internal/shared/readcache"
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

type monitoring struct {
	d     Deps
	cache *readcache.Cache[domain.Source, []domain.Monitor]
}

// New returns the use cases.
func New(d Deps) Monitoring {
	uc := &monitoring{d: d}
	uc.cache = readcache.New(readcache.Config[domain.Source, []domain.Monitor]{
		TTL: cacheTTL, RefusedBackoff: refusedBackoff, Timeout: fetchTimeout, Clock: d.Clock,
		Fetch: d.Reader.Monitors,
		// Logged once per outage; a widget asks every half minute.
		Failed: func(ctx context.Context, s domain.Source, err error) {
			d.Log.WarnContext(ctx, "uptimekuma: instance not readable", "connection", s.Name, "err", err)
		},
	})
	return uc
}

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
	monitors, errs, err := uc.cache.All(ctx, sources)
	if err != nil {
		return domain.Overview{}, err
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
