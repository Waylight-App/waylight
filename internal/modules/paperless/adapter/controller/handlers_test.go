package controller

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"waylight/internal/modules/paperless/domain"
	"waylight/internal/modules/paperless/usecase"
)

type fake struct {
	usecase.Archive
	ids   []string
	query string
	err   error
}

func (f *fake) Inbox(_ context.Context, ids []string) (domain.Overview, error) {
	f.ids = ids
	return domain.Overview{Count: 3}, f.err
}

func (f *fake) Search(_ context.Context, query string) (domain.Found, error) {
	f.query = query
	return domain.Found{Failed: []string{"Home"}}, f.err
}

func TestHandlers(t *testing.T) {
	f := &fake{}
	h := NewHandlers(f)
	get := func(handler http.HandlerFunc, target string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		handler(w, httptest.NewRequest(http.MethodGet, target, nil))
		return w
	}
	if w := get(h.Inbox, "/api/paperless/inbox?connection=a&connection=b"); w.Code != http.StatusOK ||
		!strings.Contains(w.Body.String(), `"count":3`) || !slices.Equal(f.ids, []string{"a", "b"}) {
		t.Fatalf("inbox: %d %s %v", w.Code, w.Body, f.ids)
	}
	if w := get(h.Search, "/api/paperless/search?q=tax+2026"); w.Code != http.StatusOK ||
		!strings.Contains(w.Body.String(), `"failed":["Home"]`) || f.query != "tax 2026" {
		t.Fatalf("search: %d %s %q", w.Code, w.Body, f.query)
	}
	f.err = domain.ErrNotConfigured
	if w := get(h.Inbox, "/api/paperless/inbox"); w.Code != http.StatusNotFound {
		t.Fatalf("unconfigured: %d", w.Code)
	}
}
