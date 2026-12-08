package reverseproxy

import (
	"log/slog"
	"net/http"

	"waylight/internal/modules"
	"waylight/internal/modules/reverseproxy/adapter/controller"
	"waylight/internal/modules/reverseproxy/adapter/gateway"
	"waylight/internal/modules/reverseproxy/domain"
	"waylight/internal/modules/reverseproxy/usecase"
	"waylight/internal/shared/kernel"
)

// Module wires the reverse proxy rings and implements modules.Module.
type Module struct {
	modules.Base
	uc       usecase.Proxies
	handlers *controller.Handlers
	specs    []modules.ConnectionSpec
}

// New builds the reverse proxy module (#966); conns reads the named
// connections of the proxies.
func New(client *http.Client, conns modules.ConnectionDirectory, clock kernel.Clock) *Module {
	readers := map[domain.Proxy]usecase.Reader{
		domain.ProxyTraefik:      gateway.NewTraefik(client),
		domain.ProxyNginxManager: gateway.NewNginxManager(client),
	}
	uc := usecase.New(usecase.Deps{Connections: connections{conns}, Readers: readers, Clock: clock, Log: slog.Default()})
	return &Module{uc: uc, handlers: controller.NewHandlers(uc), specs: connectionSpecs(readers)}
}

// Name implements modules.Module.
func (m *Module) Name() string { return "reverseproxy" }

// DataKind says the hosts belong to the instance; the module stores nothing
// itself.
func (m *Module) DataKind() modules.DataKind { return modules.InstanceData }

// WidgetKinds implements modules.Module.
func (m *Module) WidgetKinds() []string { return []string{"reverseproxy"} }

// RegisterRoutes implements modules.Module.
func (m *Module) RegisterRoutes(r modules.Router) {
	r.Protected("GET /api/reverseproxy/overview", m.handlers.Overview)
}

// ConnectionSpecs implements modules.Connectable (#610).
func (m *Module) ConnectionSpecs() []modules.ConnectionSpec { return m.specs }
