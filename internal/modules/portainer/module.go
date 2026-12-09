package portainer

import (
	"log/slog"
	"net/http"

	"waylight/internal/modules"
	"waylight/internal/modules/portainer/adapter/controller"
	"waylight/internal/modules/portainer/adapter/gateway"
	"waylight/internal/modules/portainer/usecase"
	"waylight/internal/shared/kernel"
)

// Module wires the Portainer rings and implements modules.Module.
type Module struct {
	modules.Base
	uc       usecase.Portainers
	handlers *controller.Handlers
}

// New builds the Portainer module (#968); pinned builds the clients for
// pinned certificates and conns reads the named connections.
func New(client *http.Client, pinned gateway.PinnedClientFactory, conns modules.ConnectionDirectory, clock kernel.Clock) *Module {
	uc := usecase.New(usecase.Deps{Connections: connections{conns}, Reader: gateway.NewClient(client, pinned), Clock: clock, Log: slog.Default()})
	return &Module{uc: uc, handlers: controller.NewHandlers(uc)}
}

// Name implements modules.Module.
func (m *Module) Name() string { return "portainer" }

// DataKind says the environments belong to the instance; the module stores
// nothing itself.
func (m *Module) DataKind() modules.DataKind { return modules.InstanceData }

// WidgetKinds implements modules.Module.
func (m *Module) WidgetKinds() []string { return []string{"portainer"} }

// RegisterRoutes implements modules.Module.
func (m *Module) RegisterRoutes(r modules.Router) {
	r.Protected("GET /api/portainer/overview", m.handlers.Overview)
}

// ConnectionSpecs implements modules.Connectable (#610).
func (m *Module) ConnectionSpecs() []modules.ConnectionSpec {
	return []modules.ConnectionSpec{connectionSpec(m.uc)}
}
