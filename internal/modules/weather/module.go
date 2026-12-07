package weather

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"waylight/internal/modules"
	"waylight/internal/modules/weather/adapter/controller"
	"waylight/internal/modules/weather/adapter/gateway"
	"waylight/internal/modules/weather/domain"
	"waylight/internal/modules/weather/usecase"
	"waylight/internal/shared/kernel"
)

// TonightAgendaRoute serves the outlook's agenda; guests reach it only
// while a Tonight card with the agenda switched on is on their tabs (#941).
const TonightAgendaRoute = "/api/weather/tonight/agenda"

// TonightShowsAgenda reports whether a Tonight card's settings (JSON) show
// the agenda; it is on unless switched off with "agenda": false.
func TonightShowsAgenda(config string) bool {
	var c struct {
		Agenda *bool `json:"agenda"`
	}
	if err := json.Unmarshal([]byte(config), &c); err != nil {
		return true
	}
	return c.Agenda == nil || *c.Agenda
}

// refreshInterval keeps cached forecasts fresh; Open-Meteo updates hourly.
const refreshInterval = 15 * time.Minute

// Module wires the weather rings and implements modules.Module.
type Module struct {
	modules.Base
	uc       usecase.Weather
	handlers *controller.Handlers
	alerts   *controller.AlertHandlers
	health   *controller.HealthHandlers
	agenda   *controller.AgendaHandlers
	warnings usecase.Alerts
	// agendaSource feeds the Tonight card's outlook; set by UseAgenda.
	agendaSource usecase.AgendaSource
}

// New builds the weather module. client is used for Open-Meteo requests.
func New(client *http.Client, clock kernel.Clock) *Module {
	provider := gateway.NewOpenMeteo(client, gateway.DefaultForecastURL, gateway.DefaultGeocodingURL)
	uc := usecase.NewWeather(provider, gateway.NewMemoryCache(), clock)
	dwd := gateway.NewDWD(client, gateway.DefaultDWDWFS, gateway.DefaultDWDWMS)
	alerts := usecase.NewAlerts(dwd, dwd, clock)
	health := usecase.NewHealth(gateway.NewHealth(dwd, gateway.DefaultPollenURL, gateway.DefaultUVURL), clock)
	m := &Module{uc: uc, handlers: controller.NewHandlers(uc), alerts: controller.NewAlertHandlers(alerts),
		health: controller.NewHealthHandlers(health), warnings: alerts}
	m.agenda = controller.NewAgendaHandlers(usecase.NewAgenda(func() usecase.AgendaSource { return m.agendaSource }, clock))
	return m
}

// UseAgenda sets where the Tonight card's outlook reads appointments,
// to-dos, waste collections and services (#941). The composition root calls
// it once all modules exist, before the server starts.
func (m *Module) UseAgenda(src usecase.AgendaSource) { m.agendaSource = src }

// Name implements modules.Module.
func (m *Module) Name() string { return "weather" }

// DataKind declares who owns the module's data (ADR 0018).
func (m *Module) DataKind() modules.DataKind { return modules.InstanceData }

// WidgetKinds implements modules.Module.
func (m *Module) WidgetKinds() []string { return []string{"weather", "radar", "tonight"} }

// RegisterRoutes implements modules.Module.
func (m *Module) RegisterRoutes(r modules.Router) {
	r.Protected("GET /api/weather", m.handlers.Forecast)
	r.Protected("GET /api/weather/places", m.handlers.Places)
	r.Protected("GET /api/weather/warnings", m.alerts.Warnings)
	r.Protected("GET /api/weather/radar", m.alerts.Radar)
	r.Protected("GET /api/weather/health/options", m.health.Options)
	r.Protected("GET /api/weather/health", m.health.Report)
	r.Protected("GET "+TonightAgendaRoute, m.agenda.Agenda)
}

// Jobs implements modules.Module.
func (m *Module) Jobs() []modules.Job {
	return []modules.Job{{Name: "weather.refresh", Interval: refreshInterval, Run: func(ctx context.Context) error {
		return m.uc.RefreshAll(ctx)
	}}}
}

// Warnings returns the active weather warnings for a location (read
// access for the briefing, ADR 0016).
func (m *Module) Warnings(ctx context.Context, lat, lon float64) ([]domain.Warning, error) {
	return m.warnings.Warnings(ctx, lat, lon)
}

// CompactStateFor implements modules.CompactParamProvider (#641): the
// current weather at the widget's location, given as ?lat=&lon=.
func (m *Module) CompactStateFor(ctx context.Context, params url.Values) (kernel.CompactState, error) {
	lat, errLat := strconv.ParseFloat(params.Get("lat"), 64)
	lon, errLon := strconv.ParseFloat(params.Get("lon"), 64)
	if errLat != nil || errLon != nil {
		return kernel.CompactState{}, kernel.NewValidationError("lat", "Latitude and longitude are required.")
	}
	f, err := m.uc.GetForecast(ctx, usecase.ForecastRequest{Lat: lat, Lon: lon})
	if err != nil {
		return kernel.CompactState{}, err
	}
	return usecase.CompactState(f), nil
}

// CompactParams implements modules.CompactParamProvider.
func (m *Module) CompactParams() []string { return []string{"lat", "lon"} }
