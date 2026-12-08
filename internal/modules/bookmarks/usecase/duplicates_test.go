package usecase

import (
	"context"
	"testing"
	"time"

	"waylight/internal/modules/bookmarks/domain"
	"waylight/internal/shared/kernel"
)

func TestListDuplicatesComparesOwnBookmarksOnly(t *testing.T) {
	repo := newMem()
	add := func(id, owner, url string) {
		b := domain.RestoreBookmark(id, "", id, url, "", nil, time.Time{})
		repo.bookmarks[id] = b.WithAccess(kernel.Access{Owner: owner, Visibility: kernel.Everyone})
	}
	add("mine", "anna", "https://example.org/")
	add("mine-again", "anna", "https://EXAMPLE.org")
	add("single", "anna", "https://other.example")
	add("theirs", "ben", "https://other.example")
	ctx := kernel.WithPrincipal(context.Background(), kernel.Principal{AccountID: "anna", Role: "member"})

	res, err := NewListBookmarks(Deps{Repo: repo}).Execute(ctx, Filter{Duplicates: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Bookmarks) != 2 {
		t.Fatalf("got %v", res.Bookmarks)
	}
	for _, v := range res.Bookmarks {
		if v.ID != "mine" && v.ID != "mine-again" || v.DuplicateGroup != "https://example.org" {
			t.Errorf("unexpected %q in group %q", v.ID, v.DuplicateGroup)
		}
	}
}
