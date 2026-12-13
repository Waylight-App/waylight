package controller

import (
	"net/http"

	"waylight/internal/modules/appearance/adapter/presenter"
	"waylight/internal/modules/appearance/usecase"
	"waylight/internal/shared/httpapi"
)

// Handlers serves /api/appearance.
type Handlers struct {
	get    usecase.GetAppearance
	update usecase.UpdateAppearance
}

// NewHandlers returns appearance handlers.
func NewHandlers(get usecase.GetAppearance, update usecase.UpdateAppearance) *Handlers {
	return &Handlers{get: get, update: update}
}

// Get handles GET /api/appearance.
func (h *Handlers) Get(w http.ResponseWriter, r *http.Request) {
	res, err := h.get.Execute(r.Context())
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.Appearance(res))
}

// Update handles PUT /api/appearance.
func (h *Handlers) Update(w http.ResponseWriter, r *http.Request) {
	var dto presenter.AppearanceDTO
	if err := httpapi.DecodeJSON(w, r, &dto); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	var sun *usecase.SunPlace
	if dto.SunPlace != nil {
		sun = &usecase.SunPlace{ID: dto.SunPlace.ID, Lat: dto.SunPlace.Lat, Lon: dto.SunPlace.Lon}
	}
	var quiet *usecase.QuietHours
	if dto.QuietHours != nil {
		quiet = &usecase.QuietHours{Enabled: dto.QuietHours.Enabled, Start: dto.QuietHours.Start, End: dto.QuietHours.End}
	}
	res, err := h.update.Execute(r.Context(), usecase.UpdateAppearanceRequest{
		Theme: dto.Theme, AccentColor: dto.AccentColor, BackgroundImage: dto.BackgroundImage, CustomCSS: dto.CustomCSS, Language: dto.Language,
		GreetingName: dto.GreetingName, GreetingMoment: dto.GreetingMoment, Launcher: dto.Launcher, Profile: dto.Profile,
		ShowAdvanced: dto.ShowAdvanced, TextSize: dto.TextSize, HighContrast: dto.HighContrast, SimpleView: dto.SimpleView,
		SunPlace: sun, QuietHours: quiet,
	})
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.Appearance(res))
}
