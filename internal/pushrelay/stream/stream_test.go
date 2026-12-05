package stream

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/asn1"
	"errors"
	"math/big"
	"strings"
	"testing"
	"time"

	"waylight/internal/pushrelay"
)

func newKey(t *testing.T, curve elliptic.Curve) *ecdsa.PrivateKey {
	t.Helper()
	k, err := ecdsa.GenerateKey(curve, rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func TestVerify(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	key := newKey(t, elliptic.P256())
	header, err := Authorization(key, now)
	if err != nil {
		t.Fatal(err)
	}
	seen := &Replays{Max: 10}
	id, err := Verify(header, now.Add(30*time.Second), seen)
	spki, _ := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil || id != DeviceID(spki) || !ValidDeviceID(id) {
		t.Fatalf("id = %q, %v", id, err)
	}
	// A captured header opens no second stream, not even with the
	// signature's s replaced by n-s, which verifies as well.
	if _, err := Verify(header, now.Add(40*time.Second), seen); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("replay: err = %v", err)
	}
	if _, err := Verify(malleate(t, header), now.Add(40*time.Second), seen); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("malleated replay: err = %v", err)
	}
	// A fresh signature of the same device in the same second is fine.
	again, _ := Authorization(key, now)
	if _, err := Verify(again, now, seen); err != nil {
		t.Fatalf("new signature: %v", err)
	}

	stale, _ := Authorization(key, now.Add(-2*time.Minute))
	other, _ := Authorization(newKey(t, elliptic.P384()), now)
	tampered := strings.Replace(header, "ts=", "ts=1", 1)
	for name, h := range map[string]string{"stale": stale, "P-384": other, "tampered": tampered, "empty": "", "scheme": "Bearer x"} {
		if _, err := Verify(h, now, seen); !errors.Is(err, ErrUnauthorized) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

// malleate returns header with the signature (r, s) replaced by (r, n-s).
func malleate(t *testing.T, header string) string {
	t.Helper()
	before, sigText, _ := strings.Cut(header, "sig=")
	sig, _ := b64.DecodeString(sigText)
	var rs struct{ R, S *big.Int }
	if _, err := asn1.Unmarshal(sig, &rs); err != nil {
		t.Fatal(err)
	}
	rs.S.Sub(elliptic.P256().Params().N, rs.S)
	out, err := asn1.Marshal(rs)
	if err != nil {
		t.Fatal(err)
	}
	return before + "sig=" + b64.EncodeToString(out)
}

func TestReplaysBounded(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	seen := &Replays{Max: 1}
	key := newKey(t, elliptic.P256())
	first, _ := Authorization(key, now)
	second, _ := Authorization(key, now)
	if _, err := Verify(first, now, seen); err != nil {
		t.Fatal(err)
	}
	if _, err := Verify(second, now, seen); !errors.Is(err, ErrBusy) {
		t.Fatalf("full: err = %v", err)
	}
	// Once the first time stamp is stale, its entry makes room.
	later := now.Add(MaxSkew + time.Second)
	third, _ := Authorization(key, later)
	if _, err := Verify(third, later, seen); err != nil {
		t.Fatalf("after expiry: %v", err)
	}
}

func TestHubReplacesAndWakes(t *testing.T) {
	h := NewHub()
	first, cancelFirst := h.Subscribe("d")
	second, cancelSecond := h.Subscribe("d")
	select {
	case <-first.Replaced:
	default:
		t.Fatal("the older stream must be replaced")
	}
	h.Notify("d")
	h.Notify("d") // a pending signal is enough; this must not block
	select {
	case <-second.Wake:
	default:
		t.Fatal("no wake signal")
	}
	cancelFirst() // removing the replaced stream keeps the newer one
	if h.Open() != 1 {
		t.Fatalf("open = %d", h.Open())
	}
	cancelSecond()
	if h.Open() != 0 {
		t.Fatalf("open = %d", h.Open())
	}
	h.Notify("nobody")
}

func TestGate(t *testing.T) {
	g := &Gate{MaxPerClient: 2, MaxTotal: 3}
	for range 2 {
		if !g.Acquire("a") {
			t.Fatal("a free stream was refused")
		}
	}
	if g.Acquire("a") {
		t.Fatal("per-client limit")
	}
	if !g.Acquire("b") || g.Acquire("c") {
		t.Fatal("total limit")
	}
	g.Release("a")
	if !g.Acquire("c") {
		t.Fatal("released stream not free")
	}
}

type memBox struct {
	put   []string
	limit int
}

func (m *memBox) Put(_ context.Context, device string, _ []byte, _ time.Time, limit int) (int64, error) {
	m.put = append(m.put, device)
	m.limit = limit
	return int64(len(m.put)), nil
}
func (m *memBox) After(context.Context, string, int64) ([]Event, error) { return nil, nil }
func (m *memBox) Sent(context.Context, string, int64) error             { return nil }
func (m *memBox) Ack(context.Context, string, int64) error              { return nil }

func TestSender(t *testing.T) {
	box, hub := &memBox{}, NewHub()
	s := &Sender{Mailbox: box, Hub: hub, Now: time.Now}
	spki, _ := x509.MarshalPKIXPublicKey(&newKey(t, elliptic.P256()).PublicKey)
	id := DeviceID(spki)
	sub, cancel := hub.Subscribe(id)
	defer cancel()
	if err := s.Send(context.Background(), id, []byte{1}); err != nil || box.limit != MaxPerDevice {
		t.Fatalf("send: %v, limit %d", err, box.limit)
	}
	select {
	case <-sub.Wake:
	default:
		t.Fatal("stream not woken")
	}
	if s.ValidToken("not-an-id") || !errors.Is(s.Send(context.Background(), "x", []byte{1}), pushrelay.ErrInvalid) {
		t.Fatal("a malformed token must be invalid")
	}
}
