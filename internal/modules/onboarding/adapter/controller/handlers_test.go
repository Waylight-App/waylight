package controller

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"waylight/internal/modules/onboarding/usecase"
)

type fakeUC struct {
	completed, restarted bool
	step, language       string
}

func (f *fakeUC) LocalizeSamples(_ context.Context, language string) error {
	f.language = language
	return nil
}

func (f *fakeUC) Status(context.Context) (usecase.StatusResponse, error) {
	return usecase.StatusResponse{}, nil
}
func (f *fakeUC) Complete(context.Context) (usecase.StatusResponse, error) {
	f.completed = true
	return usecase.StatusResponse{Completed: true}, nil
}
func (f *fakeUC) Restart(context.Context) (usecase.StatusResponse, error) {
	f.restarted = true
	return usecase.StatusResponse{}, nil
}

func (f *fakeUC) Resume(_ context.Context, step string) (usecase.StatusResponse, error) {
	f.step = step
	return usecase.StatusResponse{Step: step}, nil
}

func TestUpdate(t *testing.T) {
	uc := &fakeUC{}
	h := NewHandlers(uc)
	for body, want := range map[string]string{`{"completed":true}`: `"completed":true`, `{"completed":false}`: `"completed":false`} {
		rec := httptest.NewRecorder()
		h.Update(rec, httptest.NewRequest(http.MethodPut, "/api/onboarding", strings.NewReader(body)))
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), want) {
			t.Fatalf("%s: %d %s", body, rec.Code, rec.Body)
		}
	}
	if !uc.completed || !uc.restarted {
		t.Fatal("use cases not called")
	}
	rec := httptest.NewRecorder()
	h.Update(rec, httptest.NewRequest(http.MethodPut, "/api/onboarding", strings.NewReader(`{"completed":false,"step":"widgets"}`)))
	if uc.step != "widgets" || !strings.Contains(rec.Body.String(), `"step":"widgets"`) {
		t.Fatalf("step: %q %s", uc.step, rec.Body)
	}
}

func TestUpdateLocalizesSamplesBeforeTheStep(t *testing.T) {
	uc := &fakeUC{}
	rec := httptest.NewRecorder()
	body := `{"completed":false,"step":"done","sampleLanguage":"de"}`
	NewHandlers(uc).Update(rec, httptest.NewRequest(http.MethodPut, "/api/onboarding", strings.NewReader(body)))
	if rec.Code != http.StatusOK || uc.language != "de" || uc.step != "done" {
		t.Fatalf("%d language %q step %q", rec.Code, uc.language, uc.step)
	}
}
