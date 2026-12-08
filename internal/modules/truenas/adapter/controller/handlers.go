// Package controller contains the TrueNAS HTTP handler.
//
// Ring: Interface Adapters.
package controller

import (
	"net/http"

	"waylight/internal/modules/truenas/adapter/presenter"
	"waylight/internal/modules/truenas/usecase"
	"waylight/internal/shared/httpapi"
)

// Handlers serves the TrueNAS endpoints.
type Handlers struct{ uc usecase.Systems }

// NewHandlers returns the handlers.
func NewHandlers(uc usecase.Systems) *Handlers { return &Handlers{uc: uc} }

// Overview handles GET /api/truenas/overview[?connection=<id>&connection=<id>…].
func (h *Handlers) Overview(w http.ResponseWriter, r *http.Request) {
	res, err := h.uc.Overview(r.Context(), r.URL.Query()["connection"])
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.Overview(res))
}
