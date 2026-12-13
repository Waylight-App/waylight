package controller

import (
	"net/http"

	"waylight/internal/modules/attention/adapter/presenter"
	"waylight/internal/modules/attention/domain"
	"waylight/internal/modules/attention/usecase"
	"waylight/internal/shared/httpapi"
)

// SnoozeHandlers serve the snoozes of the attention line.
type SnoozeHandlers struct{ uc usecase.Snoozes }

// NewSnoozeHandlers returns the handlers.
func NewSnoozeHandlers(uc usecase.Snoozes) *SnoozeHandlers { return &SnoozeHandlers{uc: uc} }

// List handles GET /api/attention/snoozes.
func (h *SnoozeHandlers) List(w http.ResponseWriter, r *http.Request) {
	list, err := h.uc.List(r.Context())
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.Snoozes(list))
}

// Set handles PUT /api/attention/snoozes.
func (h *SnoozeHandlers) Set(w http.ResponseWriter, r *http.Request) {
	var dto presenter.SnoozeDTO
	if err := httpapi.DecodeJSON(w, r, &dto); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	sn, err := h.uc.Set(r.Context(), usecase.SnoozeInput{EntryID: dto.EntryID, Level: domain.Level(dto.Level), Count: dto.Count, Until: dto.Until})
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.Snooze(sn))
}

// Clear handles DELETE /api/attention/snoozes/{id}.
func (h *SnoozeHandlers) Clear(w http.ResponseWriter, r *http.Request) {
	if err := h.uc.Clear(r.Context(), r.PathValue("id")); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
