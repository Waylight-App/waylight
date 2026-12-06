package stream

import (
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/asn1"
	"encoding/base64"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Scheme is the authorization scheme of the stream request.
const Scheme = "Waylight-Device"

// MaxSkew is how far the time stamp of a stream request may differ from the
// relay's clock.
const MaxSkew = time.Minute

// ErrUnauthorized means the device signature is missing, malformed, stale
// or wrong.
var ErrUnauthorized = errors.New("device not authorized")

var b64 = base64.RawURLEncoding

// DeviceID is the device token instances send to: the base64url SHA-256 of
// the device's public key in SubjectPublicKeyInfo form.
func DeviceID(spki []byte) string {
	sum := sha256.Sum256(spki)
	return b64.EncodeToString(sum[:])
}

// signedText is what the device signs: a fixed context and the time stamp.
func signedText(ts int64) []byte {
	return []byte("waylight-stream-v1\n" + strconv.FormatInt(ts, 10))
}

// Authorization builds the header value for key at now. Devices sign with a
// P-256 key in their secure storage; this function serves tests and tools.
func Authorization(key *ecdsa.PrivateKey, now time.Time) (string, error) {
	spki, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		return "", fmt.Errorf("encode public key: %w", err)
	}
	ts := now.Unix()
	digest := sha256.Sum256(signedText(ts))
	sig, err := ecdsa.SignASN1(rand.Reader, key, digest[:])
	if err != nil {
		return "", fmt.Errorf("sign: %w", err)
	}
	return fmt.Sprintf("%s key=%s, ts=%d, sig=%s", Scheme, b64.EncodeToString(spki), ts, b64.EncodeToString(sig)), nil
}

// Verify checks the header of a stream request and returns the device ID.
// The key must be an ECDSA P-256 key; the signature covers the time stamp,
// which must lie within MaxSkew of now. Each signature opens one stream
// only: seen refuses a header it accepted before.
func Verify(header string, now time.Time, seen *Replays) (string, error) {
	params, ok := strings.CutPrefix(header, Scheme+" ")
	if !ok {
		return "", ErrUnauthorized
	}
	var keyText, tsText, sigText string
	for part := range strings.SplitSeq(params, ",") {
		name, value, _ := strings.Cut(strings.TrimSpace(part), "=")
		switch name {
		case "key":
			keyText = value
		case "ts":
			tsText = value
		case "sig":
			sigText = value
		}
	}
	spki, err1 := b64.DecodeString(keyText)
	sig, err2 := b64.DecodeString(sigText)
	ts, err3 := strconv.ParseInt(tsText, 10, 64)
	if err := errors.Join(err1, err2, err3); err != nil {
		return "", ErrUnauthorized
	}
	if d := now.Sub(time.Unix(ts, 0)); d > MaxSkew || d < -MaxSkew {
		return "", ErrUnauthorized
	}
	parsed, err := x509.ParsePKIXPublicKey(spki)
	if err != nil {
		return "", ErrUnauthorized
	}
	pub, ok := parsed.(*ecdsa.PublicKey)
	if !ok || pub.Curve.Params().Name != "P-256" {
		return "", ErrUnauthorized
	}
	digest := sha256.Sum256(signedText(ts))
	if !ecdsa.VerifyASN1(pub, digest[:], sig) {
		return "", ErrUnauthorized
	}
	device := DeviceID(spki)
	// The replay key uses r, not the whole signature: (r, s) and (r, n-s)
	// both verify, so a captured header could be altered to look new.
	var rs struct{ R, S *big.Int }
	if _, err := asn1.Unmarshal(sig, &rs); err != nil {
		return "", ErrUnauthorized
	}
	key := device + "\n" + tsText + "\n" + rs.R.Text(16)
	if err := seen.first(key, time.Unix(ts, 0).Add(MaxSkew), now); err != nil {
		return "", err
	}
	return device, nil
}

// ErrBusy means the relay remembers as many signatures as it may and
// cannot tell a new one from a replay until some expire.
var ErrBusy = errors.New("too many recent stream requests")

// Replays remembers the device signatures accepted while their time stamp
// is valid, so a captured header cannot be replayed. Max bounds the memory:
// when it is full of signatures that are still valid, requests are refused
// rather than letting a flood push out the ones a replay would reuse.
type Replays struct {
	Max int

	mu sync.Mutex
	// seen maps a replay key to the moment its time stamp goes stale.
	seen map[string]time.Time
}

// first records key until expires and fails if it is known already.
func (r *Replays) first(key string, expires, now time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.seen == nil {
		r.seen = make(map[string]time.Time)
	}
	if _, ok := r.seen[key]; ok {
		return ErrUnauthorized
	}
	if len(r.seen) >= r.Max {
		for k, exp := range r.seen {
			if now.After(exp) {
				delete(r.seen, k)
			}
		}
		if len(r.seen) >= r.Max {
			return ErrBusy
		}
	}
	r.seen[key] = expires
	return nil
}

// ValidDeviceID reports whether s has the form of a device ID.
func ValidDeviceID(s string) bool {
	raw, err := b64.DecodeString(s)
	return err == nil && len(raw) == sha256.Size
}
