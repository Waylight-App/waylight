// Package controller contains the Paperless-ngx HTTP handlers.
//
// Ring: Interface Adapters.
package controller

import (
	"net/http"

	"waylight/internal/modules/paperless/adapter/presenter"
	"waylight/internal/modules/paperless/usecase"
	"waylight/internal/shared/httpapi"
)

// Handlers serves the Paperless-ngx endpoints.
type Handlers struct{ uc usecase.Archive }

// NewHandlers returns the handlers.
func NewHandlers(uc usecase.Archive) *Handlers { return &Handlers{uc: uc} }

// Inbox handles GET /api/paperless/inbox[?connection=<id>&connection=<id>…].
func (h *Handlers) Inbox(w http.ResponseWriter, r *http.Request) {
	res, err := h.uc.Inbox(r.Context(), r.URL.Query()["connection"])
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.Inbox(res))
}

// Search handles GET /api/paperless/search?q=<query>.
func (h *Handlers) Search(w http.ResponseWriter, r *http.Request) {
	res, err := h.uc.Search(r.Context(), r.URL.Query().Get("q"))
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.Found(res))
}
