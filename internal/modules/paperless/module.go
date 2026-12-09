package paperless

import (
	"log/slog"
	"net/http"

	"waylight/internal/modules"
	"waylight/internal/modules/paperless/adapter/controller"
	"waylight/internal/modules/paperless/adapter/gateway"
	"waylight/internal/modules/paperless/usecase"
	"waylight/internal/shared/kernel"
)

// Module wires the Paperless-ngx rings and implements modules.Module.
type Module struct {
	modules.Base
	uc       usecase.Archive
	handlers *controller.Handlers
}

// New builds the Paperless-ngx module (#969); conns reads the named
// connections of the instances.
func New(client *http.Client, conns modules.ConnectionDirectory, clock kernel.Clock) *Module {
	uc := usecase.New(usecase.Deps{Connections: connections{conns}, Reader: gateway.NewClient(client), Clock: clock, Log: slog.Default()})
	return &Module{uc: uc, handlers: controller.NewHandlers(uc)}
}

// Name implements modules.Module.
func (m *Module) Name() string { return "paperless" }

// DataKind says the documents belong to the instance; the module stores
// nothing itself.
func (m *Module) DataKind() modules.DataKind { return modules.InstanceData }

// WidgetKinds implements modules.Module.
func (m *Module) WidgetKinds() []string { return []string{"paperless"} }

// GuestGatedRoutes implements modules.GuestGated: documents are private, so
// guests and kiosk displays read none, whatever is on their tabs.
func (m *Module) GuestGatedRoutes() map[string]string {
	return map[string]string{"/api/paperless": ""}
}

// RegisterRoutes implements modules.Module.
func (m *Module) RegisterRoutes(r modules.Router) {
	r.Protected("GET /api/paperless/inbox", m.handlers.Inbox)
	r.Protected("GET /api/paperless/search", m.handlers.Search)
}

// ConnectionSpecs implements modules.Connectable (#610).
func (m *Module) ConnectionSpecs() []modules.ConnectionSpec {
	return []modules.ConnectionSpec{connectionSpec(m.uc)}
}
