// Package controller contains the Portainer HTTP handler.
//
// Ring: Interface Adapters.
package controller

import (
	"net/http"

	"waylight/internal/modules/portainer/adapter/presenter"
	"waylight/internal/modules/portainer/usecase"
	"waylight/internal/shared/httpapi"
)

// Handlers serves the Portainer endpoints.
type Handlers struct{ uc usecase.Portainers }

// NewHandlers returns the handlers.
func NewHandlers(uc usecase.Portainers) *Handlers { return &Handlers{uc: uc} }

// Overview handles GET /api/portainer/overview[?connection=<id>&connection=<id>…].
func (h *Handlers) Overview(w http.ResponseWriter, r *http.Request) {
	res, err := h.uc.Overview(r.Context(), r.URL.Query()["connection"])
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.Overview(res))
}
