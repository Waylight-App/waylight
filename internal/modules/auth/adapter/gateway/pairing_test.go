package gateway

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"waylight/internal/modules/auth/domain"
	"waylight/internal/platform/database/dbtest"
)

func TestPairingCodesAreSingleUseAndExpire(t *testing.T) {
	ctx := context.Background()
	repo := NewPairingCodeRepository(dbtest.Open(t, "auth", Migrations()))
	now := time.Date(2026, 5, 1, 10, 0, 0, 0, time.UTC)
	for _, raw := range []string{"used", "late"} {
		c, _ := domain.NewPairingCode(domain.HashToken(raw), "owner", now)
		if err := repo.Create(ctx, c, now); err != nil {
			t.Fatal(err)
		}
	}
	if c, err := repo.Take(ctx, domain.HashToken("used"), now.Add(time.Minute)); err != nil || c.AccountID != "owner" {
		t.Fatalf("take: %+v, %v", c, err)
	}
	if _, err := repo.Take(ctx, domain.HashToken("used"), now.Add(time.Minute)); !errors.Is(err, domain.ErrInvalidPairingCode) {
		t.Fatalf("second take: %v", err)
	}
	if _, err := repo.Take(ctx, domain.HashToken("late"), now.Add(domain.PairingCodeTTL)); !errors.Is(err, domain.ErrInvalidPairingCode) {
		t.Fatalf("expired take: %v", err)
	}
	if _, err := repo.Take(ctx, domain.HashToken("unknown"), now); !errors.Is(err, domain.ErrInvalidPairingCode) {
		t.Fatalf("unknown take: %v", err)
	}
}

func TestSessionKeepsDeviceName(t *testing.T) {
	ctx := context.Background()
	db := dbtest.Open(t, "auth", Migrations())
	accounts := NewAccountRepository(db, prefixCipher{})
	now := time.Date(2026, 5, 1, 10, 0, 0, 0, time.UTC)
	a, _ := domain.NewAccount("hash", now)
	if err := accounts.Create(ctx, a); err != nil {
		t.Fatal(err)
	}
	sessions := NewSessionRepository(db)
	s, _ := domain.NewAppSession(a.ID(), domain.HashToken("wa_t"), "p1", "csrf", domain.Client{}, "Pixel 9", now)
	if err := sessions.Create(ctx, s); err != nil {
		t.Fatal(err)
	}
	got, err := sessions.Find(ctx, domain.HashToken("wa_t"))
	if err != nil || got.Device() != "Pixel 9" || !got.IsApp() {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestHandoverCodeKeepsItsChallenge(t *testing.T) {
	ctx := context.Background()
	repo := NewPairingCodeRepository(dbtest.Open(t, "auth", Migrations()))
	now := time.Date(2026, 5, 1, 10, 0, 0, 0, time.UTC)
	challenge := strings.Repeat("c", 43)
	c, err := domain.NewHandoverCode(domain.HashToken("h"), "owner", challenge, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.Create(ctx, c, now); err != nil {
		t.Fatal(err)
	}
	got, err := repo.Take(ctx, domain.HashToken("h"), now)
	if err != nil || got.Challenge != challenge {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestEndingSessionsDeletesPendingCodes(t *testing.T) {
	ctx := context.Background()
	db := dbtest.Open(t, "auth", Migrations())
	codes, sessions := NewPairingCodeRepository(db), NewSessionRepository(db)
	now := time.Date(2026, 5, 1, 10, 0, 0, 0, time.UTC)
	create := func(raw, account string) {
		c, _ := domain.NewPairingCode(domain.HashToken(raw), account, now)
		if err := codes.Create(ctx, c, now); err != nil {
			t.Fatal(err)
		}
	}
	taken := func(raw string) bool {
		_, err := codes.Take(ctx, domain.HashToken(raw), now)
		return err == nil
	}
	create("a1", "anna")
	create("b1", "ben")
	if err := sessions.DeleteAllFor(ctx, "anna"); err != nil {
		t.Fatal(err)
	}
	if taken("a1") || !taken("b1") {
		t.Fatal("only the codes of the signed-out account must go")
	}
	create("a2", "anna")
	if _, err := sessions.DeleteAllExcept(ctx, "anna", domain.HashToken("keep")); err != nil {
		t.Fatal(err)
	}
	if taken("a2") {
		t.Fatal("signing out other sessions must delete the codes")
	}
	create("b2", "ben")
	if err := sessions.DeleteAll(ctx); err != nil {
		t.Fatal(err)
	}
	if taken("b2") {
		t.Fatal("ending all sessions must delete every code")
	}
}
