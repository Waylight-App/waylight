package usecase

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"time"

	"waylight/internal/modules/paperless/domain"
	"waylight/internal/shared/kernel"
	"waylight/internal/shared/readcache"
)

const (
	// cacheTTL bounds how often an instance is asked for its inbox however
	// many widgets are open.
	cacheTTL = time.Minute
	// refusedBackoff is how long a refused token is not repeated. A changed
	// connection is tried at once.
	refusedBackoff = 15 * time.Minute
	// fetchTimeout bounds one inbox read, which outlives the request that
	// began it.
	fetchTimeout = 15 * time.Second
	// searchTimeout is shorter: somebody is waiting at the search field.
	searchTimeout = 8 * time.Second
	// maxChosenIDs bounds the connections looked up for one request.
	maxChosenIDs = 100
)

// Archive is the input port of the module.
type Archive interface {
	// Inbox merges the connections the widget chose; without any usable one
	// of them it merges every Paperless-ngx connection.
	Inbox(ctx context.Context, connectionIDs []string) (domain.Overview, error)
	// Search finds documents in every connection. Without a connection, or
	// with a query too short to search, it finds nothing.
	Search(ctx context.Context, query string) (domain.Found, error)
	// Check reads s now, whatever is cached. Once that works, what was
	// remembered about it is forgotten, so a lifted refusal shows at once.
	Check(ctx context.Context, s domain.Source) error
}

// Connections reads the named Paperless-ngx connections (output port).
type Connections interface {
	IDs(ctx context.Context) ([]string, error)
	// Source resolves one connection; any error means it is skipped.
	Source(ctx context.Context, id string) (domain.Source, error)
}

// Reader reads one Paperless-ngx (output port).
type Reader interface {
	Inbox(ctx context.Context, s domain.Source) (domain.Inbox, error)
	Search(ctx context.Context, s domain.Source, query string) ([]domain.Document, error)
}

// Deps bundles the output ports.
type Deps struct {
	Connections Connections
	Reader      Reader
	Clock       kernel.Clock
	Log         *slog.Logger
}

type archive struct {
	d     Deps
	cache *readcache.Cache[domain.Source, domain.Inbox]
	mu    sync.Mutex
	// searchOutages holds the instances whose search failed, which was
	// logged then, with the time until which a refused one is not asked.
	searchOutages map[domain.Source]time.Time
}

// New returns the use cases.
func New(d Deps) Archive {
	uc := &archive{d: d, searchOutages: map[domain.Source]time.Time{}}
	uc.cache = readcache.New(readcache.Config[domain.Source, domain.Inbox]{
		TTL: cacheTTL, RefusedBackoff: refusedBackoff, Timeout: fetchTimeout, Clock: d.Clock,
		Fetch: d.Reader.Inbox,
		// Logged once per outage; a widget asks every minute.
		Failed: func(ctx context.Context, s domain.Source, err error) {
			d.Log.WarnContext(ctx, "paperless: not readable", "connection", s.Name, "err", err)
		},
	})
	return uc
}

// Inbox implements Archive. Instances are asked in parallel; one that fails
// is marked and does not hide the others.
func (uc *archive) Inbox(ctx context.Context, connectionIDs []string) (domain.Overview, error) {
	sources := uc.resolve(ctx, connectionIDs[:min(len(connectionIDs), maxChosenIDs)])
	if len(sources) == 0 {
		var err error
		if sources, err = uc.all(ctx); err != nil {
			return domain.Overview{}, err
		}
	}
	if len(sources) == 0 {
		return domain.Overview{}, domain.ErrNotConfigured
	}
	inboxes, errs, err := uc.cache.All(ctx, sources)
	if err != nil {
		return domain.Overview{}, err
	}
	return domain.Merge(sources, inboxes, errs), nil
}

// Search implements Archive. Results are not cached: every query differs.
func (uc *archive) Search(ctx context.Context, raw string) (domain.Found, error) {
	query, ok := domain.Query(raw)
	if !ok {
		return domain.Found{}, nil
	}
	sources, err := uc.all(ctx)
	if err != nil {
		return domain.Found{}, err
	}
	documents := make([][]domain.Document, len(sources))
	failed := make([]bool, len(sources))
	var wg sync.WaitGroup
	for i, s := range sources {
		wg.Go(func() {
			var ok bool
			documents[i], ok = uc.search(ctx, s, query)
			failed[i] = !ok
		})
	}
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return domain.Found{}, err
	}
	var found domain.Found
	for i, s := range sources {
		found.Documents = append(found.Documents, documents[i]...)
		if failed[i] {
			found.Failed = append(found.Failed, s.Name)
		}
	}
	return found, nil
}

// search asks one instance unless it refused the token a moment ago.
func (uc *archive) search(ctx context.Context, s domain.Source, query string) ([]domain.Document, bool) {
	uc.mu.Lock()
	until := uc.searchOutages[s]
	uc.mu.Unlock()
	if uc.d.Clock.Now().Before(until) {
		return nil, false
	}
	bounded, cancel := context.WithTimeout(ctx, searchTimeout)
	defer cancel()
	documents, err := uc.d.Reader.Search(bounded, s, query)
	// A search field that moved on says nothing about the instance.
	if ctx.Err() != nil {
		return nil, false
	}
	uc.mu.Lock()
	defer uc.mu.Unlock()
	if err == nil {
		delete(uc.searchOutages, s)
		return documents, true
	}
	if _, known := uc.searchOutages[s]; !known {
		uc.d.Log.WarnContext(ctx, "paperless: not searchable", "connection", s.Name, "err", err)
	}
	until = time.Time{}
	if errors.Is(err, kernel.ErrTargetAuth) {
		until = uc.d.Clock.Now().Add(refusedBackoff)
	}
	uc.searchOutages[s] = until
	return nil, false
}

// Check implements Archive.
func (uc *archive) Check(ctx context.Context, s domain.Source) error {
	if _, err := uc.d.Reader.Inbox(ctx, s); err != nil {
		return err
	}
	// A check does not know the name of the connection.
	same := func(known domain.Source) bool {
		known.Name = s.Name
		return known == s
	}
	uc.cache.Forget(same)
	uc.mu.Lock()
	defer uc.mu.Unlock()
	for known := range uc.searchOutages {
		if same(known) {
			delete(uc.searchOutages, known)
		}
	}
	return nil
}

func (uc *archive) all(ctx context.Context) ([]domain.Source, error) {
	ids, err := uc.d.Connections.IDs(ctx)
	if err != nil {
		return nil, fmt.Errorf("list connections: %w", err)
	}
	return uc.resolve(ctx, ids), nil
}

// resolve returns the connections among ids that can be read, as many as are
// asked at once.
func (uc *archive) resolve(ctx context.Context, ids []string) []domain.Source {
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
