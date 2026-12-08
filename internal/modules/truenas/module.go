package truenas

import (
	"log/slog"

	"waylight/internal/modules"
	"waylight/internal/modules/truenas/adapter/controller"
	"waylight/internal/modules/truenas/adapter/gateway"
	"waylight/internal/modules/truenas/usecase"
	"waylight/internal/shared/kernel"
)

// Module wires the TrueNAS rings and implements modules.Module.
type Module struct {
	modules.Base
	uc       usecase.Systems
	handlers *controller.Handlers
}

// New builds the TrueNAS module (#967); dial opens the TLS connections and
// conns reads the named connections.
func New(dial gateway.Dialer, conns modules.ConnectionDirectory, clock kernel.Clock) *Module {
	uc := usecase.New(usecase.Deps{Connections: connections{conns}, Reader: gateway.NewClient(dial), Clock: clock, Log: slog.Default()})
	return &Module{uc: uc, handlers: controller.NewHandlers(uc)}
}

// Name implements modules.Module.
func (m *Module) Name() string { return "truenas" }

// DataKind says the pools belong to the instance; the module stores nothing
// itself.
func (m *Module) DataKind() modules.DataKind { return modules.InstanceData }

// WidgetKinds implements modules.Module.
func (m *Module) WidgetKinds() []string { return []string{"truenas"} }

// RegisterRoutes implements modules.Module.
func (m *Module) RegisterRoutes(r modules.Router) {
	r.Protected("GET /api/truenas/overview", m.handlers.Overview)
}

// ConnectionSpecs implements modules.Connectable (#610).
func (m *Module) ConnectionSpecs() []modules.ConnectionSpec {
	return []modules.ConnectionSpec{connectionSpec(m.uc)}
}
