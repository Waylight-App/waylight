// Package controller is the HTTP API of the team calendar (#299).
//
// Ring: Interface adapters (controller).
package controller

import (
	"net/http"

	"waylight/ee/teamcalendar/usecase"
	"waylight/internal/shared/httpapi"
)

// Handlers serve the API.
type Handlers struct{ s *usecase.Service }

// NewHandlers returns the handlers.
func NewHandlers(s *usecase.Service) *Handlers { return &Handlers{s: s} }

// AccountDTO is an own connected account and who sees it.
type AccountDTO struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Visibility string `json:"visibility"`
}

// Accounts handles GET /api/teamcalendar/accounts.
func (h *Handlers) Accounts(w http.ResponseWriter, r *http.Request) {
	list, err := h.s.Accounts(r.Context())
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	out := make([]AccountDTO, 0, len(list))
	for _, a := range list {
		out = append(out, AccountDTO{ID: a.ID, Name: a.Name, Visibility: string(a.Visibility)})
	}
	httpapi.WriteJSON(w, http.StatusOK, out)
}

// ShareAccount handles PUT /api/teamcalendar/accounts/{id} {visibility}.
func (h *Handlers) ShareAccount(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Visibility string `json:"visibility"`
	}
	if err := httpapi.DecodeJSON(w, r, &in); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	if err := h.s.ShareAccount(r.Context(), r.PathValue("id"), in.Visibility); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
