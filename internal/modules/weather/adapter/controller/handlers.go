package controller

import (
	"net/http"
	"strconv"
	"strings"

	"waylight/internal/modules/weather/adapter/presenter"
	"waylight/internal/modules/weather/usecase"
	"waylight/internal/shared/httpapi"
	"waylight/internal/shared/kernel"
)

// Handlers serves the weather endpoints.
type Handlers struct{ uc usecase.Weather }

// NewHandlers returns weather handlers.
func NewHandlers(uc usecase.Weather) *Handlers { return &Handlers{uc: uc} }

// Forecast handles GET /api/weather?lat=…&lon=….
func (h *Handlers) Forecast(w http.ResponseWriter, r *http.Request) {
	lat, errLat := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	lon, errLon := strconv.ParseFloat(r.URL.Query().Get("lon"), 64)
	if errLat != nil || errLon != nil {
		httpapi.WriteDomainError(w, r, kernel.NewValidationError("lat", "Latitude and longitude are required."))
		return
	}
	res, err := h.uc.GetForecast(r.Context(), usecase.ForecastRequest{Lat: lat, Lon: lon})
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.Forecast(res))
}

// placeLanguage is the language of region names: ?lang=, else Accept-Language,
// "de" for German and "en" otherwise.
func placeLanguage(r *http.Request) string {
	lang := r.URL.Query().Get("lang")
	if lang == "" {
		lang = r.Header.Get("Accept-Language")
	}
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(lang)), "de") {
		return "de"
	}
	return "en"
}

// Places handles GET /api/weather/places?q=…&lang=….
func (h *Handlers) Places(w http.ResponseWriter, r *http.Request) {
	res, err := h.uc.SearchPlaces(r.Context(), r.URL.Query().Get("q"), placeLanguage(r))
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.Places(res))
}
