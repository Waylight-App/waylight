package controller

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"waylight/internal/modules/weather/usecase"
)

type fakeWeather struct{ usecase.Weather }

func (fakeWeather) GetForecast(_ context.Context, req usecase.ForecastRequest) (usecase.ForecastResponse, error) {
	return usecase.ForecastResponse{Lat: req.Lat, Lon: req.Lon, Temperature: 5}, nil
}

func TestForecastHandler(t *testing.T) {
	h := NewHandlers(fakeWeather{})
	for url, want := range map[string]int{
		"/api/weather?lat=53.1&lon=8.2": http.StatusOK,
		"/api/weather?lat=abc&lon=8.2":  http.StatusUnprocessableEntity,
		"/api/weather":                  http.StatusUnprocessableEntity,
	} {
		rec := httptest.NewRecorder()
		h.Forecast(rec, httptest.NewRequest(http.MethodGet, url, nil))
		if rec.Code != want {
			t.Errorf("%s: status %d, want %d", url, rec.Code, want)
		}
	}
}

func TestPlaceLanguage(t *testing.T) {
	for _, tt := range []struct{ url, accept, want string }{
		{"/api/weather/places?q=x", "", "en"},
		{"/api/weather/places?q=x", "de-DE,de;q=0.9,en;q=0.8", "de"},
		{"/api/weather/places?q=x", "fr", "en"},
		{"/api/weather/places?q=x&lang=de", "en", "de"},
		{"/api/weather/places?q=x&lang=en", "de", "en"},
	} {
		r := httptest.NewRequest(http.MethodGet, tt.url, nil)
		if tt.accept != "" {
			r.Header.Set("Accept-Language", tt.accept)
		}
		if got := placeLanguage(r); got != tt.want {
			t.Errorf("%s with %q: %q, want %q", tt.url, tt.accept, got, tt.want)
		}
	}
}
