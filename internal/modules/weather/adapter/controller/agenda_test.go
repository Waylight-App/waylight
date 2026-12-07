package controller

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"waylight/internal/modules/weather/domain"
)

type fixedAgenda struct{ a domain.Agenda }

func (f fixedAgenda) Agenda(context.Context) domain.Agenda { return f.a }

func TestAgendaHandlerWritesTheAgenda(t *testing.T) {
	h := NewAgendaHandlers(fixedAgenda{domain.Agenda{ServicesDown: []string{"NAS"}}})
	rec := httptest.NewRecorder()
	h.Agenda(rec, httptest.NewRequest(http.MethodGet, "/api/weather/tonight/agenda", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"servicesDown":["NAS"]`) {
		t.Fatalf("got %d %s", rec.Code, rec.Body.String())
	}
}
