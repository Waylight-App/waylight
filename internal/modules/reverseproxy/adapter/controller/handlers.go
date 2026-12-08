// Package controller contains the reverse proxy HTTP handler.
//
// Ring: Interface Adapters.
package controller

import (
	"net/http"

	"waylight/internal/modules/reverseproxy/adapter/presenter"
	"waylight/internal/modules/reverseproxy/usecase"
	"waylight/internal/shared/httpapi"
)

// Handlers serves the reverse proxy endpoints.
type Handlers struct{ uc usecase.Proxies }

// NewHandlers returns the handlers.
func NewHandlers(uc usecase.Proxies) *Handlers { return &Handlers{uc: uc} }

// Overview handles GET /api/reverseproxy/overview[?connection=<id>&connection=<id>…].
func (h *Handlers) Overview(w http.ResponseWriter, r *http.Request) {
	res, err := h.uc.Overview(r.Context(), r.URL.Query()["connection"])
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.Overview(res))
}
