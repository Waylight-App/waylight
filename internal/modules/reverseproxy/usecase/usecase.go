package usecase

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"time"

	"waylight/internal/modules/reverseproxy/domain"
	"waylight/internal/shared/kernel"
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

// reading is the latest answer of one proxy, or the one being fetched.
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

type proxies struct {
	d  Deps
	mu sync.Mutex
	// cache is keyed by the whole source, so a changed address or
	// credential starts afresh.
	cache map[domain.Source]*reading
}

// New returns the use cases.
func New(d Deps) Proxies { return &proxies{d: d, cache: map[domain.Source]*reading{}} }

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
	return domain.Merge(sources, snaps, errs, uc.d.Clock.Now()), nil
}

// Check implements Proxies.
func (uc *proxies) Check(ctx context.Context, s domain.Source) error {
	if _, err := uc.snapshot(ctx, s); err != nil {
		return err
	}
	uc.mu.Lock()
	defer uc.mu.Unlock()
	for key := range uc.cache {
		// A check does not know the name of the connection.
		same := key
		same.Name = s.Name
		if same == s {
			delete(uc.cache, key)
		}
	}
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

// read returns the current reading of s and starts one when there is none.
// Only the cache is locked, so a proxy that hangs delays nobody else.
func (uc *proxies) read(ctx context.Context, s domain.Source) *reading {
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
func (uc *proxies) fetch(ctx context.Context, s domain.Source, r *reading, failedBefore bool) {
	ctx, cancel := context.WithTimeout(ctx, fetchTimeout)
	defer cancel()
	snap, err := uc.snapshot(ctx, s)
	ttl := cacheTTL
	if errors.Is(err, kernel.ErrTargetAuth) {
		ttl = refusedBackoff
	}
	// Logged once per outage; a widget asks every minute.
	if err != nil && !failedBefore {
		uc.d.Log.WarnContext(ctx, "reverseproxy: proxy not readable", "connection", s.Name, "proxy", string(s.Proxy), "err", err)
	}
	uc.mu.Lock()
	defer uc.mu.Unlock()
	r.snap, r.err, r.expires = snap, err, uc.d.Clock.Now().Add(ttl)
	close(r.done)
}
