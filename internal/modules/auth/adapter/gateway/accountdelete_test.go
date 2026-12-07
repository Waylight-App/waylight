package gateway

import (
	"context"
	"testing"
	"time"

	"waylight/internal/modules/auth/domain"
	"waylight/internal/platform/database/dbtest"
)

func TestDeletingAnAccountRemovesItsData(t *testing.T) {
	ctx := context.Background()
	db := dbtest.Open(t, "auth", Migrations())
	accounts := NewAccountRepository(db, nil)
	now := time.Date(2026, 11, 16, 8, 0, 0, 0, time.UTC)
	guest, err := domain.NewGuest("g1", "oma", "hash", []string{"home"}, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := accounts.Create(ctx, guest); err != nil {
		t.Fatal(err)
	}
	if err := NewEmailRepository(db).Set(ctx, "g1", "oma@example.org"); err != nil {
		t.Fatal(err)
	}
	if err := NewPreferenceRepository(db).SetPrivateByDefault(ctx, "g1", true); err != nil {
		t.Fatal(err)
	}
	reset := domain.AccountLink{ID: "r1", TokenHash: domain.HashToken("reset"), Purpose: domain.LinkReset, AccountID: "g1",
		Name: "oma", Role: domain.RoleGuest, CreatedAt: now, ExpiresAt: now.Add(time.Hour)}
	if err := NewAccountLinkRepository(db).Save(ctx, reset); err != nil {
		t.Fatal(err)
	}
	if err := accounts.Delete(ctx, "g1"); err != nil {
		t.Fatal(err)
	}
	for _, query := range []string{
		`SELECT count(*) FROM auth_accounts WHERE id = 'g1'`,
		`SELECT count(*) FROM auth_account_emails WHERE account_id = 'g1'`,
		`SELECT count(*) FROM auth_preferences WHERE account_id = 'g1'`,
		`SELECT count(*) FROM auth_account_links WHERE account_id = 'g1'`,
	} {
		var n int
		if err := db.QueryRowContext(ctx, query).Scan(&n); err != nil || n != 0 {
			t.Errorf("%s: %d %v", query, n, err)
		}
	}
}
