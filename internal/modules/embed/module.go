package embed

import (
	"context"

	"waylight/internal/modules"
	"waylight/internal/modules/embed/adapter/controller"
	"waylight/internal/modules/embed/adapter/gateway"
	"waylight/internal/modules/embed/usecase"
)

// Widgets reads kind and settings of a widget the account of the context may see.
type Widgets = func(ctx context.Context, id string) (kind, config string, err error)

// Module wires the embed widget and implements modules.Module (#990).
type Module struct {
	modules.Base
	handlers *controller.Handlers
}

// New builds the embed module. publicHost is the host of the configured
// public address, "" when there is none.
func New(widgets Widgets, publicHost string) *Module {
	return &Module{handlers: controller.NewHandlers(usecase.NewFrame(gateway.Widgets(widgets)), publicHost)}
}

// Name implements modules.Module.
func (m *Module) Name() string { return "embed" }

// DataKind declares who owns the module's data (ADR 0018): the addresses are
// part of the widgets on the account's tabs.
func (m *Module) DataKind() modules.DataKind { return modules.PersonalContent }

// WidgetKinds implements modules.Module.
func (m *Module) WidgetKinds() []string { return []string{usecase.WidgetKind} }

// RegisterRoutes implements modules.Module.
func (m *Module) RegisterRoutes(r modules.Router) {
	r.Protected("GET /api/embed/widgets/{id}", m.handlers.Frame)
}
