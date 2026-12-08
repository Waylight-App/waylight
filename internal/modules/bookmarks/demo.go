package bookmarks

import (
	"context"

	"waylight/internal/modules/bookmarks/usecase"
	"waylight/internal/shared/kernel"
)

// SeedDemo implements modules.DemoSeeder: a second copy of a sample bookmark,
// so the public demo shows the "duplicates only" filter.
func (m *Module) SeedDemo(ctx context.Context) error {
	ctx = kernel.WithPrincipal(ctx, kernel.AdminPrincipal())
	duplicates, err := m.list.Execute(ctx, usecase.Filter{Duplicates: true})
	if err != nil || len(duplicates.Bookmarks) > 0 {
		return err
	}
	_, err = m.create.Execute(ctx, usecase.Input{Title: "OpenStreetMap map", URL: "https://www.openstreetmap.org"})
	return err
}
