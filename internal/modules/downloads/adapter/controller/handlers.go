// Package controller contains the download queue HTTP handler.
//
// Ring: Interface Adapters.
package controller

import (
	"net/http"

	"waylight/internal/modules/downloads/adapter/presenter"
	"waylight/internal/modules/downloads/usecase"
	"waylight/internal/shared/httpapi"
)

// Handlers serves the download endpoints.
type Handlers struct{ uc usecase.Downloads }

// NewHandlers returns the handlers.
func NewHandlers(uc usecase.Downloads) *Handlers { return &Handlers{uc: uc} }

// Queue handles GET /api/downloads/queue[?connection=<id>&connection=<id>…].
func (h *Handlers) Queue(w http.ResponseWriter, r *http.Request) {
	res, err := h.uc.Queue(r.Context(), r.URL.Query()["connection"])
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.Queue(res))
}
