package gateway

import (
	"context"
	"testing"
	"time"

	"waylight/internal/modules/calendar/domain"
	"waylight/internal/platform/database/dbtest"
	"waylight/internal/shared/kernel"
)

func TestDeleteOwnedBy(t *testing.T) {
	db := dbtest.Open(t, "calendar", Migrations())
	repo := NewSubscriptionRepository(db, upperCipher{})
	for _, account := range []string{"anna", "ben"} {
		s, err := domain.NewSubscription(account, "Family", "https://example.org/"+account+".ics", "", time.Hour)
		if err != nil {
			t.Fatal(err)
		}
		s.Visibility = "everyone"
		if err := repo.Save(kernel.WithPrincipal(context.Background(), kernel.Principal{AccountID: account, Role: "member"}), s); err != nil {
			t.Fatal(err)
		}
	}
	if err := DeleteOwnedBy(context.Background(), db, "anna"); err != nil {
		t.Fatal(err)
	}
	left, err := repo.ListShared(kernel.WithPrincipal(context.Background(), kernel.Principal{AccountID: "cleo", Role: "member"}))
	if err != nil || len(left) != 1 || left[0].ID != "ben" {
		t.Fatalf("shared after the deletion: %+v %v", left, err)
	}
}
