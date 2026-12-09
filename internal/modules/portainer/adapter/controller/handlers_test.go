package controller

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"waylight/internal/modules/portainer/domain"
)

type fake struct {
	got []string
	err error
}

func (f *fake) Check(context.Context, domain.Source) error { return f.err }

func (f *fake) Overview(_ context.Context, ids []string) (domain.Overview, error) {
	f.got = ids
	return domain.Overview{Omitted: 3}, f.err
}

func TestOverview(t *testing.T) {
	uc := &fake{}
	rec := httptest.NewRecorder()
	NewHandlers(uc).Overview(rec, httptest.NewRequest(http.MethodGet, "/api/portainer/overview?connection=a&connection=b", nil))
	if rec.Code != http.StatusOK || !slices.Equal(uc.got, []string{"a", "b"}) || !strings.Contains(rec.Body.String(), `"omittedEnvironments":3`) {
		t.Fatalf("%d %v %s", rec.Code, uc.got, rec.Body)
	}
	rec = httptest.NewRecorder()
	NewHandlers(&fake{err: domain.ErrNotConfigured}).Overview(rec, httptest.NewRequest(http.MethodGet, "/api/portainer/overview", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("not configured: %d", rec.Code)
	}
}
