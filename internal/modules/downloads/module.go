package downloads

import (
	"context"
	"net/http"
	"slices"

	"waylight/internal/modules"
	"waylight/internal/modules/downloads/adapter/controller"
	"waylight/internal/modules/downloads/adapter/gateway"
	"waylight/internal/modules/downloads/domain"
	"waylight/internal/modules/downloads/usecase"
	"waylight/internal/shared/kernel"
)

// Module wires the download rings and implements modules.Module.
type Module struct {
	modules.Base
	uc       usecase.Downloads
	handlers *controller.Handlers
	specs    []modules.ConnectionSpec
}

// New builds the downloads module (#964); conns reads the named
// connections of the clients.
func New(client *http.Client, conns modules.ConnectionDirectory, clock kernel.Clock) *Module {
	clients := map[domain.Client]usecase.Client{
		domain.ClientQBittorrent: gateway.NewQBittorrent(client),
		domain.ClientSABnzbd:     gateway.NewSABnzbd(client),
	}
	uc := usecase.New(usecase.Deps{Connections: connections{conns}, Clients: clients, Clock: clock})
	return &Module{uc: uc, handlers: controller.NewHandlers(uc), specs: connectionSpecs(clients)}
}

// Name implements modules.Module.
func (m *Module) Name() string { return "downloads" }

// DataKind says the queue belongs to the instance; the module stores
// nothing itself.
func (m *Module) DataKind() modules.DataKind { return modules.InstanceData }

// WidgetKinds implements modules.Module.
func (m *Module) WidgetKinds() []string { return []string{"downloads"} }

// RegisterRoutes implements modules.Module.
func (m *Module) RegisterRoutes(r modules.Router) {
	r.Protected("GET /api/downloads/queue", m.handlers.Queue)
}

// ConnectionSpecs implements modules.Connectable (#610).
func (m *Module) ConnectionSpecs() []modules.ConnectionSpec { return m.specs }

// errClientDown is the reason when one of the clients fails; the widget
// names which one.
var errClientDown = kernel.NewPublicError(kernel.ErrUnavailable, "A download client does not answer.")

// ConnectionStatus implements modules.StatusReporter (#592).
func (m *Module) ConnectionStatus(ctx context.Context) modules.ConnectionStatus {
	o, err := m.uc.Queue(ctx, nil)
	if err == nil && slices.ContainsFunc(o.Sources, func(s domain.SourceStatus) bool { return s.Failed }) {
		err = errClientDown
	}
	return modules.StatusOf(err, domain.ErrNotConfigured)
}
