package usecase

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"waylight/internal/modules/portainer/domain"
	"waylight/internal/shared/kernel"
	"waylight/internal/shared/readcache"
)

const (
	// cacheTTL bounds how often a Portainer is asked however many widgets
	// are open; each read takes a request per environment.
	cacheTTL = 30 * time.Second
	// refusedBackoff is how long a refused token is not repeated. A changed
	// connection is tried at once.
	refusedBackoff = 15 * time.Minute
	// fetchTimeout bounds one read, which outlives the request that began it.
	fetchTimeout = 15 * time.Second
	// maxChosenIDs bounds the connections looked up for one request.
	maxChosenIDs = 100
)

// Portainers is the input port of the module.
type Portainers interface {
	// Overview merges the connections the widget chose; without any usable
	// one of them it merges every Portainer connection.
	Overview(ctx context.Context, connectionIDs []string) (domain.Overview, error)
	// Check reads s now, whatever is cached. Once that works, what was
	// cached for it is forgotten, so a lifted refusal shows at once.
	Check(ctx context.Context, s domain.Source) error
}

// Connections reads the named Portainer connections (output port).
type Connections interface {
	IDs(ctx context.Context) ([]string, error)
	// Source resolves one connection; any error means it is skipped.
	Source(ctx context.Context, id string) (domain.Source, error)
}

// Reader reads one Portainer (output port).
type Reader interface {
	// Check lists the environments without reading their containers.
	Check(ctx context.Context, s domain.Source) error
	Snapshot(ctx context.Context, s domain.Source) (domain.Snapshot, error)
}

// Deps bundles the output ports.
type Deps struct {
	Connections Connections
	Reader      Reader
	Clock       kernel.Clock
	Log         *slog.Logger
}

type portainers struct {
	d     Deps
	cache *readcache.Cache[domain.Source, domain.Snapshot]
}

// New returns the use cases.
func New(d Deps) Portainers {
	uc := &portainers{d: d}
	uc.cache = readcache.New(readcache.Config[domain.Source, domain.Snapshot]{
		TTL: cacheTTL, RefusedBackoff: refusedBackoff, Timeout: fetchTimeout, Clock: d.Clock,
		Fetch: uc.snapshot,
		// Logged once per outage; a widget asks every half minute.
		Failed: func(ctx context.Context, s domain.Source, err error) {
			d.Log.WarnContext(ctx, "portainer: not readable", "connection", s.Name, "err", err)
		},
	})
	return uc
}

// Overview implements Portainers. They are asked in parallel; one that fails
// is marked and does not hide the others.
func (uc *portainers) Overview(ctx context.Context, connectionIDs []string) (domain.Overview, error) {
	sources := uc.resolve(ctx, connectionIDs[:min(len(connectionIDs), maxChosenIDs)])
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

// Check implements Portainers.
func (uc *portainers) Check(ctx context.Context, s domain.Source) error {
	if err := s.Problem(); err != nil {
		return err
	}
	if err := uc.d.Reader.Check(ctx, s); err != nil {
		return err
	}
	uc.cache.Forget(func(cached domain.Source) bool {
		// A check does not know the name of the connection.
		cached.Name = s.Name
		return cached == s
	})
	return nil
}

// snapshot asks the Portainer unless it must not be asked.
func (uc *portainers) snapshot(ctx context.Context, s domain.Source) (domain.Snapshot, error) {
	if err := s.Problem(); err != nil {
		return domain.Snapshot{}, err
	}
	return uc.d.Reader.Snapshot(ctx, s)
}

// resolve returns the connections among ids that can be read, as many as are
// asked at once.
func (uc *portainers) resolve(ctx context.Context, ids []string) []domain.Source {
	var sources []domain.Source
	for _, id := range ids {
		if len(sources) == domain.MaxSources {
			break
		}
		if s, err := uc.d.Connections.Source(ctx, id); err == nil && !slices.Contains(sources, s) {
			sources = append(sources, s)
		}
	}
	return sources
}
