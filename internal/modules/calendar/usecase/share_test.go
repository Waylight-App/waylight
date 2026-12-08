package usecase

import (
	"context"
	"errors"
	"testing"

	"waylight/internal/shared/kernel"
)

// An API token and a guest may edit a subscription but never decide who sees it.
func TestOnlyAPersonChangesWhoSeesACalendar(t *testing.T) {
	subs := &memSubs{}
	uc := NewCalendar(Deps{Repo: &memRepo{}, Source: &fakeSource{}, Writer: &fakeWriter{}, Subscriptions: subs, Feeds: &fakeFeeds{},
		IDs: &seqIDs{}, Clock: clk{}})
	in := SubscriptionInput{Name: "Family", URL: "https://example.org/family.ics"}
	v, err := uc.AddSubscription(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	token := kernel.WithPrincipal(context.Background(), kernel.Principal{AccountID: "owner", Role: "token"})
	guest := kernel.WithPrincipal(context.Background(), kernel.Principal{AccountID: "g1", Role: "guest"})
	for name, ctx := range map[string]context.Context{"token": token, "guest": guest} {
		if err := uc.CheckShareSubscription(ctx, v.ID, kernel.Visibility("everyone")); !errors.Is(err, kernel.ErrForbidden) {
			t.Errorf("%s check: %v", name, err)
		}
		if err := uc.ShareSubscription(ctx, v.ID, kernel.Visibility("everyone")); !errors.Is(err, kernel.ErrForbidden) {
			t.Errorf("%s share: %v", name, err)
		}
		shared := in
		shared.Visibility = "everyone"
		if _, err := uc.UpdateSubscription(ctx, v.ID, shared); !errors.Is(err, kernel.ErrForbidden) {
			t.Errorf("%s update: %v", name, err)
		}
	}
	if _, err := uc.UpdateSubscription(token, v.ID, in); err != nil {
		t.Fatalf("a token may still edit: %v", err)
	}
	if got := subs.list[0].Visibility; got == "everyone" {
		t.Fatalf("visibility changed to %s", got)
	}
}
