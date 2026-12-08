package services

import (
	"context"
	"database/sql"
	"io/fs"
	"net/http"
	"time"

	"waylight/internal/modules"
	"waylight/internal/modules/services/adapter/configfile"
	"waylight/internal/modules/services/adapter/controller"
	"waylight/internal/modules/services/adapter/gateway"
	"waylight/internal/modules/services/adapter/smartsearch"
	"waylight/internal/modules/services/usecase"
	"waylight/internal/shared/answers"
	"waylight/internal/shared/kernel"
)

const checkInterval = time.Minute

// Deps are the infrastructure services the module needs.
type Deps struct {
	DB             *sql.DB
	Client         *http.Client
	InsecureClient *http.Client
	Clock          kernel.Clock
	IDs            kernel.IDGenerator
	Observations   kernel.ObservationSink
	Waker          usecase.Waker
	// Maintenance excludes planned downtime from the uptime; may be nil.
	Maintenance usecase.MaintenanceReader
	// Containers feeds Docker autodiscovery (#78); nil when the docker
	// module is disabled.
	Containers usecase.ContainerSource
}

// Module wires the services rings and implements modules.Module.
type Module struct {
	modules.Base
	modules.Transferable
	uc        usecase.Services
	seed      usecase.SeedSampleData
	discovery usecase.Discovery
	handlers  *controller.Handlers
	disc      *controller.DiscoveryHandlers
	config    usecase.Config
	clock     kernel.Clock
}

// New builds the services module.
func New(d Deps) *Module {
	repo := gateway.NewRepository(d.DB)
	deps := usecase.Deps{
		Repo: repo, Status: gateway.NewStatusStore(),
		Checker: gateway.NewHTTPChecker(d.Client, d.InsecureClient), History: gateway.NewHistoryStore(d.DB), Waker: d.Waker, Observations: d.Observations, Clock: d.Clock, IDs: d.IDs,
		Uptime: gateway.NewUptimeStore(d.DB), Maintenance: d.Maintenance, Location: time.Local,
	}
	uc := usecase.NewServices(deps)
	disc := usecase.NewDiscovery(deps, d.Containers, gateway.NewDiscoveryStore(d.DB))
	return &Module{
		Transferable: modules.Transferable{DB: d.DB, Tables: gateway.TransferTables}, uc: uc, seed: usecase.NewSeedSampleData(deps),
		discovery: disc, handlers: controller.NewHandlers(uc), disc: controller.NewDiscoveryHandlers(disc),
		config: usecase.NewConfig(repo, d.IDs), clock: d.Clock,
	}
}

// ConfigSection implements modules.Configurable.
func (m *Module) ConfigSection() string { return "services" }

// ExportConfig implements modules.Configurable.
func (m *Module) ExportConfig(ctx context.Context) (any, error) {
	list, err := m.config.Export(ctx)
	if err != nil {
		return nil, err
	}
	return configfile.FromList(list), nil
}

// ConfigRoutes implements modules.Configurable. Health checks, Wake-on-LAN and Docker discovery stay available.
func (m *Module) ConfigRoutes() []string {
	return []string{
		"POST /api/services",
		"PUT /api/services/order",
		"PUT /api/services/{id}",
		"DELETE /api/services/{id}",
		"DELETE /api/services/examples",
	}
}

// NewConfig implements modules.Configurable.
func (m *Module) NewConfig() any { return &configfile.Section{} }

// ApplyConfig implements modules.Configurable.
func (m *Module) ApplyConfig(ctx context.Context, section any) error {
	s, ok := section.(*configfile.Section)
	if !ok {
		return modules.ErrConfigType
	}
	return m.config.Apply(ctx, s.List())
}

// SeedSampleData implements modules.Seeder. The example tiles are checked in
// the background so they show their status right away without delaying setup.
func (m *Module) SeedSampleData(ctx context.Context) error {
	created, err := m.seed.Execute(ctx)
	if err != nil || !created {
		return err
	}
	go func() {
		bg, cancel := context.WithTimeout(context.WithoutCancel(ctx), checkInterval)
		defer cancel()
		_ = m.uc.CheckAll(bg) // failures show up as offline tiles and are retried by the job
	}()
	return nil
}

// SeedsFromInternet implements modules.OnlineSeeder: the example tiles are
// public sites that are checked every minute.
func (m *Module) SeedsFromInternet() {}

// Name implements modules.Module.
func (m *Module) Name() string { return "services" }

// DataKind declares who owns the module's data (ADR 0018).
func (m *Module) DataKind() modules.DataKind { return modules.InstanceData }

// Migrations implements modules.Module.
func (m *Module) Migrations() fs.FS { return gateway.Migrations() }

// WidgetKinds implements modules.Module.
func (m *Module) WidgetKinds() []string { return []string{"services", "status-overview"} }

// RegisterRoutes implements modules.Module.
func (m *Module) RegisterRoutes(r modules.Router) {
	h := m.handlers
	r.Protected("GET /api/services", h.List)
	r.Protected("POST /api/services", h.Create)
	r.Protected("POST /api/services/check", h.Check)
	r.Protected("GET /api/services/history", h.History)
	r.Protected("GET /api/services/uptime", h.Uptime)
	r.Protected("GET /api/services/incidents", h.Incidents)
	r.Protected("PUT /api/services/order", h.Reorder)
	r.Protected("GET /api/services/discovery", m.disc.Get)
	r.Protected("PUT /api/services/discovery", m.disc.Save)
	r.Protected("POST /api/services/discovery/sync", m.disc.Sync)
	r.Protected("PUT /api/services/{id}", h.Update)
	r.Protected("DELETE /api/services/examples", h.DiscardExamples)
	r.Protected("DELETE /api/services/{id}", h.Delete)
	r.Protected("POST /api/services/{id}/wake", h.Wake)
}

// Jobs implements modules.Module.
func (m *Module) Jobs() []modules.Job {
	return []modules.Job{
		{Name: "services.health-check", Interval: checkInterval, Run: m.uc.CheckAll},
		// The job runs every minute; the user's interval is applied by SyncIfDue.
		{Name: "services.docker-discovery", Interval: time.Minute, Run: m.discovery.SyncIfDue},
	}
}

// Metrics implements kernel.MetricSource (#109): availability, response
// time and certificate expiry per service.
func (m *Module) Metrics(ctx context.Context) []kernel.MetricSample {
	list, err := m.uc.List(ctx)
	if err != nil {
		return nil
	}
	out := make([]kernel.MetricSample, 0, 3*len(list))
	for _, s := range list {
		if s.State == "unknown" {
			continue
		}
		l := kernel.Label{Name: "service", Value: s.Name}
		out = append(out,
			kernel.Gauge("waylight_service_up", "Whether the service answered its last check (1) or not (0).", kernel.Bool(s.State == "online"), l),
			kernel.Gauge("waylight_service_response_seconds", "Response time of the last check in seconds.", float64(s.LatencyMs)/1000, l))
		if !s.CertExpiresAt.IsZero() {
			out = append(out, kernel.Gauge("waylight_service_cert_expiry_timestamp_seconds", "Expiry of the TLS certificate since the Unix epoch.", float64(s.CertExpiresAt.Unix()), l))
		}
	}
	return out
}

// Services returns all services with their last status (read access for
// the briefing, ADR 0016).
func (m *Module) Services(ctx context.Context) ([]usecase.ServiceView, error) { return m.uc.List(ctx) }

// AnswerSources implements answers.Provider: the services answers of the smart
// search (ADR 0026).
func (m *Module) AnswerSources() []answers.Source {
	return []answers.Source{smartsearch.New(m.uc)}
}

// CompactState implements modules.CompactProvider (#594): how many
// services run, and which one is down.
func (m *Module) CompactState(ctx context.Context) (kernel.CompactState, error) {
	list, err := m.uc.List(ctx)
	if err != nil {
		return kernel.CompactState{}, err
	}
	return usecase.CompactState(list, m.clock.Now()), nil
}
