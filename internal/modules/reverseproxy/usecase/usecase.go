package usecase

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"waylight/internal/modules/reverseproxy/domain"
	"waylight/internal/shared/kernel"
	"waylight/internal/shared/readcache"
)

const (
	// cacheTTL bounds how often a proxy is asked however many widgets are
	// open; hosts and certificates change rarely.
	cacheTTL = time.Minute
	// refusedBackoff is how long a refused sign-in is not repeated, so a
	// wrong password does not run into the sign-in limit of the proxy. A
	// changed connection is tried at once.
	refusedBackoff = 15 * time.Minute
	// fetchTimeout bounds one read, which outlives the request that began it.
	fetchTimeout = 15 * time.Second
	// maxChosenIDs bounds the connections looked up for one request.
	maxChosenIDs = 100
)

// Proxies is the input port of the module.
type Proxies interface {
	// Overview merges the connections the widget chose; without any usable
	// one of them it merges every reverse proxy connection.
	Overview(ctx context.Context, connectionIDs []string) (domain.Overview, error)
	// Check reads s now, whatever is cached. Once that works, what was
	// cached for it is forgotten, so a lifted refusal shows at once.
	Check(ctx context.Context, s domain.Source) error
}

// Connections reads the named reverse proxy connections (output port).
type Connections interface {
	IDs(ctx context.Context) ([]string, error)
	// Source resolves one connection; any error means it is skipped.
	Source(ctx context.Context, id string) (domain.Source, error)
}

// Reader reads one kind of reverse proxy (output port).
type Reader interface {
	Snapshot(ctx context.Context, s domain.Source) (domain.Snapshot, error)
}

// Deps bundles the output ports.
type Deps struct {
	Connections Connections
	Readers     map[domain.Proxy]Reader
	Clock       kernel.Clock
	Log         *slog.Logger
}

type proxies struct {
	d     Deps
	cache *readcache.Cache[domain.Source, domain.Snapshot]
}

// New returns the use cases.
func New(d Deps) Proxies {
	uc := &proxies{d: d}
	uc.cache = readcache.New(readcache.Config[domain.Source, domain.Snapshot]{
		TTL: cacheTTL, RefusedBackoff: refusedBackoff, Timeout: fetchTimeout, Clock: d.Clock,
		Fetch: uc.snapshot,
		// Logged once per outage; a widget asks every minute.
		Failed: func(ctx context.Context, s domain.Source, err error) {
			d.Log.WarnContext(ctx, "reverseproxy: proxy not readable", "connection", s.Name, "proxy", string(s.Proxy), "err", err)
		},
	})
	return uc
}

// Overview implements Proxies. Proxies are asked in parallel; one that fails
// is marked and does not hide the others.
func (uc *proxies) Overview(ctx context.Context, connectionIDs []string) (domain.Overview, error) {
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
	return domain.Merge(sources, snaps, errs, uc.d.Clock.Now()), nil
}

// Check implements Proxies.
func (uc *proxies) Check(ctx context.Context, s domain.Source) error {
	if _, err := uc.snapshot(ctx, s); err != nil {
		return err
	}
	uc.cache.Forget(func(cached domain.Source) bool {
		// A check does not know the name of the connection.
		cached.Name = s.Name
		return cached == s
	})
	return nil
}

// snapshot asks the proxy unless the sign-in cannot work anyway.
func (uc *proxies) snapshot(ctx context.Context, s domain.Source) (domain.Snapshot, error) {
	if err := s.Problem(); err != nil {
		return domain.Snapshot{}, err
	}
	return uc.d.Readers[s.Proxy].Snapshot(ctx, s)
}

// resolve returns the connections among ids that can be read, as many as are
// asked at once.
func (uc *proxies) resolve(ctx context.Context, ids []string) []domain.Source {
	var sources []domain.Source
	for _, id := range ids {
		if s, err := uc.d.Connections.Source(ctx, id); err == nil && !slices.Contains(sources, s) {
			sources = append(sources, s)
		}
	}
	return domain.Limit(sources)
}
