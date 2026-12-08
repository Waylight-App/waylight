package controller

import (
	"bytes"
	"net/http"

	"waylight/internal/modules/embed/adapter/presenter"
	"waylight/internal/modules/embed/usecase"
	"waylight/internal/shared/httpapi"
)

// Handlers serves the embed endpoints.
type Handlers struct {
	frame usecase.Frame
	// publicHost is the configured public address, "" when there is none.
	publicHost string
}

// NewHandlers returns embed handlers.
func NewHandlers(frame usecase.Frame, publicHost string) *Handlers {
	return &Handlers{frame: frame, publicHost: publicHost}
}

// Frame handles GET /api/embed/widgets/{id}. It is the only response the
// dashboard itself may frame, so it replaces the framing headers every other
// response carries.
func (h *Handlers) Frame(w http.ResponseWriter, r *http.Request) {
	address, err := h.frame.Execute(r.Context(), r.PathValue("id"), r.Host, h.publicHost)
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	var body bytes.Buffer
	if err := presenter.Page(&body, address); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", presenter.Policy(address.Origin()))
	w.Header().Set("X-Frame-Options", "SAMEORIGIN")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(body.Bytes())
}
