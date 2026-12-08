// Package controller contains the Uptime Kuma HTTP handler.
//
// Ring: Interface Adapters.
package controller

import (
	"net/http"

	"waylight/internal/modules/uptimekuma/adapter/presenter"
	"waylight/internal/modules/uptimekuma/usecase"
	"waylight/internal/shared/httpapi"
)

// Handlers serves the Uptime Kuma endpoints.
type Handlers struct{ uc usecase.Monitoring }

// NewHandlers returns the handlers.
func NewHandlers(uc usecase.Monitoring) *Handlers { return &Handlers{uc: uc} }

// Monitors handles GET /api/uptimekuma/monitors[?connection=<id>&connection=<id>…].
func (h *Handlers) Monitors(w http.ResponseWriter, r *http.Request) {
	res, err := h.uc.Monitors(r.Context(), r.URL.Query()["connection"])
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.Monitors(res))
}
