package gateway

import (
	"net/netip"
	"sync"
	"time"

	"waylight/internal/modules/auth/domain"
)

// maxTrackedClients bounds memory if many distinct clients fail to log in.
const maxTrackedClients = 10000

// ipv6ClientPrefixBits groups IPv6 clients by their /64 network: a single
// host usually controls a whole /64, so per-address limits would be useless.
const ipv6ClientPrefixBits = 64

// AttemptLimiter implements usecase.AttemptLimiter in memory with the
// domain.LoginThrottle policy (lockout with exponential backoff).
//
// Failures are counted per client and the account they targeted. A
// successful sign-in clears only the failures against its own account, so a
// client cannot wipe its failures against another account by signing in to
// one it controls. The lockout backoff belongs to the client and is never
// cleared by a success.
type AttemptLimiter struct {
	policy  domain.LoginThrottle
	mu      sync.Mutex
	entries map[string]*attempts
}

type attempts struct {
	// failures counts the failures of the current window per target account.
	failures    map[string]int
	windowStart time.Time
	lockedUntil time.Time
	lockouts    int
	// pending counts reserved attempts whose outcome is not known yet.
	pending  int
	lastSeen time.Time
}

func (e *attempts) total() int {
	n := 0
	for _, c := range e.failures {
		n += c
	}
	return n
}

// NewAttemptLimiter returns a limiter with the given policy.
func NewAttemptLimiter(policy domain.LoginThrottle) *AttemptLimiter {
	return &AttemptLimiter{policy: policy, entries: map[string]*attempts{}}
}

// clientGroup maps a client key to the key it is throttled under: IPv6
// addresses by their /64 network, everything else as it is.
func clientGroup(key string) string {
	addr, err := netip.ParseAddr(key)
	if err != nil {
		return key
	}
	addr = addr.Unmap()
	if !addr.Is6() {
		return addr.String()
	}
	prefix, err := addr.WithZone("").Prefix(ipv6ClientPrefixBits)
	if err != nil {
		return key
	}
	return prefix.String()
}

// Allow implements usecase.AttemptLimiter.
func (l *AttemptLimiter) Allow(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	e, ok := l.entries[clientGroup(key)]
	return !ok || !now.Before(e.lockedUntil)
}

// Begin implements usecase.AttemptLimiter. Pending attempts count like
// failures, so parallel requests cannot run more checks than the client has
// failures left.
func (l *AttemptLimiter) Begin(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	e := l.entry(clientGroup(key), now)
	if now.Before(e.lockedUntil) {
		return false
	}
	l.expireWindow(e, now)
	if e.total()+e.pending >= l.policy.MaxFailures {
		return false
	}
	e.pending++
	return true
}

// End implements usecase.AttemptLimiter.
func (l *AttemptLimiter) End(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if e, ok := l.entries[clientGroup(key)]; ok && e.pending > 0 {
		e.pending--
	}
}

// RecordFailure implements usecase.AttemptLimiter and reports whether this
// failure locked the client out.
func (l *AttemptLimiter) RecordFailure(key, account string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	e := l.entry(clientGroup(key), now)
	l.expireWindow(e, now)
	// A client that stayed out of trouble for the longest lockout starts
	// its backoff afresh.
	if e.lockouts > 0 && now.Sub(e.lockedUntil) >= l.policy.MaxLockout {
		e.lockouts = 0
	}
	e.failures[account]++
	if e.total() < l.policy.MaxFailures {
		return false
	}
	e.lockedUntil = now.Add(l.policy.Lockout(e.lockouts))
	e.lockouts++
	clear(e.failures)
	e.windowStart = now
	return true
}

// Succeeded implements usecase.AttemptLimiter.
func (l *AttemptLimiter) Succeeded(key, account string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if e, ok := l.entries[clientGroup(key)]; ok {
		delete(e.failures, account)
	}
}

// entry returns the client's entry and creates it, making room first when
// the limiter is full.
func (l *AttemptLimiter) entry(group string, now time.Time) *attempts {
	e, ok := l.entries[group]
	if !ok {
		if len(l.entries) >= maxTrackedClients {
			l.makeRoom(now)
		}
		e = &attempts{failures: map[string]int{}, windowStart: now}
		l.entries[group] = e
	}
	e.lastSeen = now
	return e
}

// expireWindow forgets the failures of a window that has passed.
func (l *AttemptLimiter) expireWindow(e *attempts, now time.Time) {
	if now.Sub(e.windowStart) >= l.policy.Window {
		clear(e.failures)
		e.windowStart = now
	}
}

// makeRoom drops clients that are neither locked, waiting nor inside a
// window; when every client is active it drops the one seen longest ago,
// so memory stays bounded.
func (l *AttemptLimiter) makeRoom(now time.Time) {
	for k, e := range l.entries {
		if !now.Before(e.lockedUntil) && e.pending == 0 && now.Sub(e.windowStart) >= l.policy.Window {
			delete(l.entries, k)
		}
	}
	if len(l.entries) < maxTrackedClients {
		return
	}
	oldest, oldestSeen := "", now
	for k, e := range l.entries {
		if oldest == "" || e.lastSeen.Before(oldestSeen) {
			oldest, oldestSeen = k, e.lastSeen
		}
	}
	delete(l.entries, oldest)
}
