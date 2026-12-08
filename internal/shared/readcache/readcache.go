// Package readcache caches what the named connections of an integration
// answer, one entry per connection.
//
// Ring: Use Cases, shared by the integrations that read on demand.
package readcache

import (
	"context"
	"errors"
	"sync"
	"time"

	"waylight/internal/shared/kernel"
)

// Config says how one integration is read. K is the whole source, so a
// changed address or credential starts afresh.
type Config[K comparable, V any] struct {
	// TTL bounds how often a source is asked however many widgets are open.
	TTL time.Duration
	// RefusedBackoff is how long a refused sign-in (kernel.ErrTargetAuth)
	// is not repeated.
	RefusedBackoff time.Duration
	// Timeout bounds one read, which outlives the request that began it.
	Timeout time.Duration
	Clock   kernel.Clock
	Fetch   func(context.Context, K) (V, error)
	// Failed reports a source that stopped answering, once per outage.
	Failed func(context.Context, K, error)
}

// Cache holds the latest answer of every source.
type Cache[K comparable, V any] struct {
	cfg     Config[K, V]
	mu      sync.Mutex
	entries map[K]*reading[V]
}

// reading is the latest answer of one source, or the one being fetched.
type reading[V any] struct {
	// done is closed once the fields below are set.
	done    chan struct{}
	value   V
	err     error
	expires time.Time
}

func (r *reading[V]) expired(now time.Time) bool {
	select {
	case <-r.done:
		return !now.Before(r.expires)
	default:
		return false
	}
}

// New returns an empty cache.
func New[K comparable, V any](cfg Config[K, V]) *Cache[K, V] {
	return &Cache[K, V]{cfg: cfg, entries: map[K]*reading[V]{}}
}

// All returns what every key answers, asking those without a current answer
// in parallel. errs[i] is why keys[i] did not answer; err is only set when
// ctx ends first.
func (c *Cache[K, V]) All(ctx context.Context, keys []K) (values []V, errs []error, err error) {
	readings := make([]*reading[V], len(keys))
	for i, k := range keys {
		readings[i] = c.read(ctx, k)
	}
	values, errs = make([]V, len(keys)), make([]error, len(keys))
	for i, r := range readings {
		select {
		case <-r.done:
			values[i], errs[i] = r.value, r.err
		case <-ctx.Done():
			return nil, nil, ctx.Err()
		}
	}
	return values, errs, nil
}

// Forget drops the answers of every matching key, so they are asked again.
func (c *Cache[K, V]) Forget(match func(K) bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for key := range c.entries {
		if match(key) {
			delete(c.entries, key)
		}
	}
}

// read returns the current reading of key and starts one when there is none.
// Only the cache is locked, so a source that hangs delays nobody else.
func (c *Cache[K, V]) read(ctx context.Context, key K) *reading[V] {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.cfg.Clock.Now()
	last, ok := c.entries[key]
	if ok && !last.expired(now) {
		return last
	}
	// An expired reading is finished, so its error can be read.
	failedBefore := ok && last.err != nil
	for k, r := range c.entries {
		// Kept for a while after expiring, so an outage stays known; then
		// changed and removed connections are dropped.
		if r.expired(now.Add(-c.cfg.RefusedBackoff)) {
			delete(c.entries, k)
		}
	}
	r := &reading[V]{done: make(chan struct{})}
	c.entries[key] = r
	go c.fetch(context.WithoutCancel(ctx), key, r, failedBefore)
	return r
}

// fetch fills r. The context is detached from the request, so a caller that
// gives up does not leave a failure for the others.
func (c *Cache[K, V]) fetch(ctx context.Context, key K, r *reading[V], failedBefore bool) {
	ctx, cancel := context.WithTimeout(ctx, c.cfg.Timeout)
	defer cancel()
	value, err := c.cfg.Fetch(ctx, key)
	ttl := c.cfg.TTL
	if errors.Is(err, kernel.ErrTargetAuth) {
		ttl = c.cfg.RefusedBackoff
	}
	if err != nil && !failedBefore {
		c.cfg.Failed(ctx, key, err)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	r.value, r.err, r.expires = value, err, c.cfg.Clock.Now().Add(ttl)
	close(r.done)
}
