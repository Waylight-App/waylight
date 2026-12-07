package usecase

import (
	"time"

	"waylight/internal/shared/kernel"
)

// The page of a phone without the app is public and the code is its only
// credential, so wrong codes are limited per client.
const (
	missLimit  = 10
	missWindow = 5 * time.Minute
	// maxMissClients bounds the memory; at the bound the entry that expires
	// first makes room, so strangers cannot shut everyone else out.
	maxMissClients = 10000
)

var errTooManyGuesses = kernel.NewPublicError(kernel.ErrTooManyRequests, "Too many wrong codes. Please wait a few minutes.")

type miss struct {
	count int
	until time.Time
}

// missLimiter counts wrong codes per client (IPv6 per /64) in a fixed
// window. Callers hold the lock of the pastes.
type missLimiter struct{ clients map[string]*miss }

func newMissLimiter() *missLimiter { return &missLimiter{clients: map[string]*miss{}} }

func (l *missLimiter) allow(client string, now time.Time) bool {
	for k, m := range l.clients {
		if !now.Before(m.until) {
			delete(l.clients, k)
		}
	}
	m := l.clients[kernel.ClientGroup(client)]
	return m == nil || m.count < missLimit
}

func (l *missLimiter) fail(client string, now time.Time) {
	key := kernel.ClientGroup(client)
	m := l.clients[key]
	if m == nil {
		if len(l.clients) >= maxMissClients {
			l.evictOldest()
		}
		m = &miss{until: now.Add(missWindow)}
		l.clients[key] = m
	}
	m.count++
}

// evictOldest removes the entry whose window ends first.
func (l *missLimiter) evictOldest() {
	var oldest string
	var until time.Time
	for k, m := range l.clients {
		if oldest == "" || m.until.Before(until) {
			oldest, until = k, m.until
		}
	}
	delete(l.clients, oldest)
}
