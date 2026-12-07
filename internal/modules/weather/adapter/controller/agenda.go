package controller

import (
	"net/http"

	"waylight/internal/modules/weather/adapter/presenter"
	"waylight/internal/modules/weather/usecase"
	"waylight/internal/shared/httpapi"
)

// AgendaHandlers serves the agenda of the Tonight card's outlook (#941).
type AgendaHandlers struct{ uc usecase.Agenda }

// NewAgendaHandlers returns the handlers.
func NewAgendaHandlers(uc usecase.Agenda) *AgendaHandlers { return &AgendaHandlers{uc: uc} }

// Agenda handles GET /api/weather/tonight/agenda.
func (h *AgendaHandlers) Agenda(w http.ResponseWriter, r *http.Request) {
	httpapi.WriteJSON(w, http.StatusOK, presenter.Agenda(h.uc.Agenda(r.Context())))
}
