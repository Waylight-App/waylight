package controller

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"waylight/internal/modules/attention/domain"
	"waylight/internal/modules/attention/usecase"
)

type fakeSnoozes struct {
	got     usecase.SnoozeInput
	cleared string
}

func (f *fakeSnoozes) List(context.Context) ([]domain.Snooze, error) { return nil, nil }

func (f *fakeSnoozes) Set(_ context.Context, in usecase.SnoozeInput) (domain.Snooze, error) {
	f.got = in
	return domain.Snooze{EntryID: in.EntryID, Level: in.Level, Count: in.Count, Until: in.Until}, nil
}

func (f *fakeSnoozes) Clear(_ context.Context, id string) error { f.cleared = id; return nil }

func TestSnoozeHandlers(t *testing.T) {
	f := &fakeSnoozes{}
	h := NewSnoozeHandlers(f)

	rec := httptest.NewRecorder()
	h.List(rec, httptest.NewRequest(http.MethodGet, "/api/attention/snoozes", nil))
	if rec.Body.String() != "[]\n" {
		t.Fatalf("an empty list stays an array: %q", rec.Body.String())
	}

	body := `{"entryId":"compact:services","level":"problem","count":2,"until":"2026-12-14T06:00:00Z"}`
	rec = httptest.NewRecorder()
	h.Set(rec, httptest.NewRequest(http.MethodPut, "/api/attention/snoozes", strings.NewReader(body)))
	want := time.Date(2026, 12, 14, 6, 0, 0, 0, time.UTC)
	if rec.Code != http.StatusOK || f.got.EntryID != "compact:services" || f.got.Count != 2 || !f.got.Until.Equal(want) ||
		!strings.Contains(rec.Body.String(), `"level":"problem"`) {
		t.Fatalf("%d %s %+v", rec.Code, rec.Body.String(), f.got)
	}

	req := httptest.NewRequest(http.MethodDelete, "/api/attention/snoozes/compact:services", nil)
	req.SetPathValue("id", "compact:services")
	rec = httptest.NewRecorder()
	h.Clear(rec, req)
	if rec.Code != http.StatusNoContent || f.cleared != "compact:services" {
		t.Fatalf("%d %q", rec.Code, f.cleared)
	}
}
