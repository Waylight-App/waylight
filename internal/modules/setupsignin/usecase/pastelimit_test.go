package usecase

import (
	"fmt"
	"testing"
	"time"
)

func TestMissLimiterGroupsIPv6AndNeverShutsEveryoneOut(t *testing.T) {
	l, now := newMissLimiter(), time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	for i := range missLimit {
		l.fail(fmt.Sprintf("2001:db8::%d", i+1), now)
	}
	if l.allow("2001:db8::ffff", now) {
		t.Fatal("addresses of one /64 share the limit")
	}
	for i := range maxMissClients {
		l.fail(fmt.Sprintf("client-%d", i), now.Add(time.Second))
	}
	if len(l.clients) > maxMissClients || !l.allow("192.0.2.1", now.Add(time.Second)) {
		t.Fatalf("full table must stay bounded and open to others: %d", len(l.clients))
	}
}
