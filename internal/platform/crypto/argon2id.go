package crypto

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/argon2"

	"waylight/internal/shared/kernel"
)

// maxKeyBytes bounds the decoded key length of a stored hash.
const maxKeyBytes = 1024

// maxConcurrentHashes bounds the Argon2id computations running at once on
// the instance. Each takes the configured memory (64 MiB by default), so
// a burst of sign-ins could otherwise exhaust a small server; further
// requests wait for a free slot.
const maxConcurrentHashes = 2

// maxSlotWait bounds the wait for a free slot, so a burst cannot pile up
// requests that nobody waits for any more.
const maxSlotWait = 10 * time.Second

// errHashingBusy answers a request that found no free slot in time.
var errHashingBusy = kernel.NewPublicError(kernel.ErrTooManyRequests, "The server is busy. Please try again in a moment.")

// ErrMalformedHash reports a stored hash that cannot be parsed.
var ErrMalformedHash = errors.New("malformed argon2id hash")

// Argon2idParams are the cost parameters. The defaults follow the OWASP
// recommendation for Argon2id (m=64 MiB, t=3, p=2).
type Argon2idParams struct {
	MemoryKiB   uint32
	Iterations  uint32
	Parallelism uint8
	SaltBytes   uint32
	KeyBytes    uint32
}

// DefaultArgon2idParams are suitable for interactive logins on small servers.
var DefaultArgon2idParams = Argon2idParams{MemoryKiB: 64 * 1024, Iterations: 3, Parallelism: 2, SaltBytes: 16, KeyBytes: 32}

// Argon2id hashes and verifies passwords in the PHC string format.
type Argon2id struct {
	params Argon2idParams
	// slots is a semaphore of maxConcurrentHashes.
	slots chan struct{}
	// wait is how long a computation waits for a slot.
	wait time.Duration
}

// NewArgon2id returns a hasher using params.
func NewArgon2id(params Argon2idParams) *Argon2id {
	return &Argon2id{params: params, slots: make(chan struct{}, maxConcurrentHashes), wait: maxSlotWait}
}

// key derives an Argon2id key while holding a slot of the semaphore.
func (a *Argon2id) key(password, salt []byte, p Argon2idParams, keyBytes uint32) ([]byte, error) {
	timer := time.NewTimer(a.wait)
	defer timer.Stop()
	select {
	case a.slots <- struct{}{}:
	case <-timer.C:
		return nil, errHashingBusy
	}
	defer func() { <-a.slots }()
	return argon2.IDKey(password, salt, p.Iterations, p.MemoryKiB, p.Parallelism, keyBytes), nil
}

// Hash returns the PHC-encoded Argon2id hash of password.
func (a *Argon2id) Hash(password string) (string, error) {
	salt := make([]byte, a.params.SaltBytes)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate salt: %w", err)
	}
	p := a.params
	key, err := a.key([]byte(password), salt, p, p.KeyBytes)
	if err != nil {
		return "", err
	}
	b64 := base64.RawStdEncoding
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, p.MemoryKiB, p.Iterations, p.Parallelism, b64.EncodeToString(salt), b64.EncodeToString(key)), nil
}

// Verify reports whether password matches encoded. The parameters stored in
// the hash are used, so old hashes keep working after a parameter change.
func (a *Argon2id) Verify(password, encoded string) (bool, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false, ErrMalformedHash
	}
	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false, ErrMalformedHash
	}
	var p Argon2idParams
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &p.MemoryKiB, &p.Iterations, &p.Parallelism); err != nil {
		return false, ErrMalformedHash
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, ErrMalformedHash
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(want) == 0 || len(want) > maxKeyBytes {
		return false, ErrMalformedHash
	}
	got, err := a.key([]byte(password), salt, p, uint32(len(want))) //nolint:gosec // bounded by maxKeyBytes above
	if err != nil {
		return false, err
	}
	return subtle.ConstantTimeCompare(got, want) == 1, nil
}
