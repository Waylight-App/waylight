package crypto

import (
	"errors"
	"testing"
	"time"

	"waylight/internal/shared/kernel"
)

func TestArgon2idGivesUpWhenNoSlotFrees(t *testing.T) {
	a := NewArgon2id(Argon2idParams{MemoryKiB: 64, Iterations: 1, Parallelism: 1, SaltBytes: 16, KeyBytes: 32})
	a.wait = time.Millisecond
	for range maxConcurrentHashes {
		a.slots <- struct{}{}
	}
	if _, err := a.Hash("secret"); !errors.Is(err, kernel.ErrTooManyRequests) {
		t.Fatalf("Hash = %v, want too many requests", err)
	}
}
