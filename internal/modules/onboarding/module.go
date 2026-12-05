package onboarding

import (
	"context"
	"database/sql"
	"io/fs"

	"waylight/internal/modules"
	"waylight/internal/modules/onboarding/adapter/controller"
	"waylight/internal/modules/onboarding/adapter/gateway"
	"waylight/internal/modules/onboarding/usecase"
	"waylight/internal/shared/kernel"
)

// Module wires the onboarding rings and implements modules.Module.
type Module struct {
	modules.Base
	uc       usecase.Onboarding
	handlers *controller.Handlers
}

// New builds the onboarding module; localize may be nil (no sample data).
func New(db *sql.DB, clock kernel.Clock, localize usecase.SampleLocalizer) *Module {
	uc := usecase.NewOnboarding(gateway.NewRepository(db), clock, localize)
	return &Module{uc: uc, handlers: controller.NewHandlers(uc)}
}

// Name implements modules.Module.
func (m *Module) Name() string { return "onboarding" }

// DataKind declares who owns the module's data (ADR 0018).
func (m *Module) DataKind() modules.DataKind { return modules.PersonalSettings }

// Migrations implements modules.Module.
func (m *Module) Migrations() fs.FS { return gateway.Migrations() }

// RegisterRoutes implements modules.Module.
func (m *Module) RegisterRoutes(r modules.Router) {
	r.Protected("GET /api/onboarding", m.handlers.Status)
	r.Protected("PUT /api/onboarding", m.handlers.Update)
}

// RestartTour makes the tour show again, e.g. after a new account was set up.
func (m *Module) RestartTour(ctx context.Context) error {
	_, err := m.uc.Restart(ctx)
	return err
}
