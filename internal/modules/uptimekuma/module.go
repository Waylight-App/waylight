package uptimekuma

import (
	"log/slog"
	"net/http"

	"waylight/internal/modules"
	"waylight/internal/modules/uptimekuma/adapter/controller"
	"waylight/internal/modules/uptimekuma/adapter/gateway"
	"waylight/internal/modules/uptimekuma/usecase"
	"waylight/internal/shared/kernel"
)

// Module wires the Uptime Kuma rings and implements modules.Module.
type Module struct {
	modules.Base
	uc       usecase.Monitoring
	handlers *controller.Handlers
	spec     modules.ConnectionSpec
}

// New builds the Uptime Kuma module (#965); conns reads the named
// connections of the instances.
func New(client *http.Client, conns modules.ConnectionDirectory, clock kernel.Clock) *Module {
	reader := gateway.NewMetrics(client)
	uc := usecase.New(usecase.Deps{Connections: connections{conns}, Reader: reader, Clock: clock, Log: slog.Default()})
	return &Module{uc: uc, handlers: controller.NewHandlers(uc), spec: connectionSpec(reader)}
}

// Name implements modules.Module.
func (m *Module) Name() string { return "uptimekuma" }

// DataKind says the monitors belong to the instance; the module stores
// nothing itself.
func (m *Module) DataKind() modules.DataKind { return modules.InstanceData }

// WidgetKinds implements modules.Module.
func (m *Module) WidgetKinds() []string { return []string{"uptimekuma"} }

// RegisterRoutes implements modules.Module.
func (m *Module) RegisterRoutes(r modules.Router) {
	r.Protected("GET /api/uptimekuma/monitors", m.handlers.Monitors)
}

// ConnectionSpecs implements modules.Connectable (#610).
func (m *Module) ConnectionSpecs() []modules.ConnectionSpec { return []modules.ConnectionSpec{m.spec} }
