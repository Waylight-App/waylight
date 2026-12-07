package gateway

import (
	"strconv"
	"sync"
	"testing"
	"time"

	"waylight/internal/modules/auth/domain"
)

var testThrottle = domain.LoginThrottle{MaxFailures: 2, Window: time.Minute, BaseLockout: time.Minute, MaxLockout: time.Hour}

func TestAttemptLimiterBackoff(t *testing.T) {
	l := NewAttemptLimiter(testThrottle)
	now := time.Unix(0, 0)
	if l.RecordFailure("a", "owner", now) || !l.Allow("a", now) {
		t.Fatal("one failure must not lock")
	}
	if !l.RecordFailure("a", "owner", now) || l.Allow("a", now.Add(59*time.Second)) || l.Begin("a", now) {
		t.Fatal("second failure must lock for a minute")
	}
	now = now.Add(time.Minute)
	if !l.Allow("a", now) {
		t.Fatal("lock must expire")
	}
	l.RecordFailure("a", "owner", now)
	l.RecordFailure("a", "owner", now)
	if l.Allow("a", now.Add(119*time.Second)) || !l.Allow("a", now.Add(2*time.Minute)) {
		t.Fatal("second lockout must last twice as long")
	}
}

func TestAttemptLimiterSuccessClearsOnlyItsAccount(t *testing.T) {
	l := NewAttemptLimiter(testThrottle)
	now := time.Unix(0, 0)
	l.RecordFailure("a", "owner", now)
	// Signing in to another account must not wipe the failure against the owner.
	l.Succeeded("a", "guest")
	if !l.RecordFailure("a", "owner", now) {
		t.Fatal("failures against the owner must add up across a guest sign-in")
	}
	// The backoff stays after a success: the next lockout lasts twice as long.
	now = now.Add(time.Minute)
	l.Succeeded("a", "owner")
	l.RecordFailure("a", "owner", now)
	l.RecordFailure("a", "owner", now)
	if l.Allow("a", now.Add(119*time.Second)) {
		t.Fatal("a success must not reset the backoff")
	}

	l = NewAttemptLimiter(testThrottle)
	l.RecordFailure("b", "owner", now)
	l.Succeeded("b", "owner")
	if l.RecordFailure("b", "owner", now) {
		t.Fatal("a success clears the failures against its own account")
	}
}

func TestAttemptLimiterReservesParallelAttempts(t *testing.T) {
	l := NewAttemptLimiter(testThrottle)
	now := time.Unix(0, 0)
	var wg sync.WaitGroup
	var mu sync.Mutex
	granted := 0
	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if l.Begin("a", now) {
				mu.Lock()
				granted++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if granted != testThrottle.MaxFailures {
		t.Fatalf("granted %d parallel attempts", granted)
	}
	l.End("a")
	if !l.Begin("a", now) {
		t.Fatal("a released reservation must be available again")
	}
}

func TestAttemptLimiterGroupsIPv6Networks(t *testing.T) {
	l := NewAttemptLimiter(testThrottle)
	now := time.Unix(0, 0)
	l.RecordFailure("2001:db8:1:2::1", "owner", now)
	if !l.RecordFailure("2001:db8:1:2:ffff::9", "owner", now) || l.Allow("2001:db8:1:2::abcd", now) {
		t.Fatal("addresses of one /64 must share a limit")
	}
	if !l.Allow("2001:db8:1:3::1", now) || !l.Allow("192.0.2.1", now) {
		t.Fatal("other networks must not be locked")
	}
	if clientGroup("::ffff:192.0.2.1") != "192.0.2.1" || clientGroup("not-an-ip") != "not-an-ip" {
		t.Fatal("mapped IPv4 and other keys must stay as they are")
	}
}

func TestAttemptLimiterStaysBounded(t *testing.T) {
	l := NewAttemptLimiter(testThrottle)
	now := time.Unix(0, 0)
	for i := range maxTrackedClients + 10 {
		l.RecordFailure("10.0."+strconv.Itoa(i/256)+"."+strconv.Itoa(i%256), "owner", now.Add(time.Duration(i)))
	}
	if len(l.entries) > maxTrackedClients {
		t.Fatalf("%d entries tracked", len(l.entries))
	}
	if _, ok := l.entries["10.0.0.0"]; ok {
		t.Fatal("the client seen longest ago must go first")
	}
}
