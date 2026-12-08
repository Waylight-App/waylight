package controller

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"waylight/internal/modules/uptimekuma/domain"
)

type fake struct {
	got []string
	err error
}

func (f *fake) Monitors(_ context.Context, ids []string) (domain.Overview, error) {
	f.got = ids
	return domain.Overview{Total: 3}, f.err
}

func TestMonitors(t *testing.T) {
	uc := &fake{}
	rec := httptest.NewRecorder()
	NewHandlers(uc).Monitors(rec, httptest.NewRequest(http.MethodGet, "/api/uptimekuma/monitors?connection=a&connection=b", nil))
	if rec.Code != http.StatusOK || !slices.Equal(uc.got, []string{"a", "b"}) || !strings.Contains(rec.Body.String(), `"total":3`) {
		t.Fatalf("%d %v %s", rec.Code, uc.got, rec.Body)
	}
	rec = httptest.NewRecorder()
	NewHandlers(&fake{err: domain.ErrNotConfigured}).Monitors(rec, httptest.NewRequest(http.MethodGet, "/api/uptimekuma/monitors", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("not configured: %d", rec.Code)
	}
}
