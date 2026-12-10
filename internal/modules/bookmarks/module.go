package bookmarks

import (
	"context"
	"database/sql"
	"io/fs"
	"net/http"
	"time"

	"waylight/internal/modules"
	"waylight/internal/modules/bookmarks/adapter/configfile"
	"waylight/internal/modules/bookmarks/adapter/controller"
	"waylight/internal/modules/bookmarks/adapter/gateway"
	"waylight/internal/modules/bookmarks/usecase"
	"waylight/internal/shared/kernel"
)

// Module wires the bookmarks rings and implements modules.Module.
type Module struct {
	modules.Base
	modules.Transferable
	handlers *controller.Handlers
	seed     usecase.SeedSampleData
	check    usecase.CheckLinks
	config   usecase.Config
	list     usecase.ListBookmarks
	create   usecase.CreateBookmark
}

// Link is a bookmark found by Find.
type Link struct{ Title, URL string }

// Find returns up to limit bookmarks matching query that the account in ctx
// may see, for searches outside the app such as a chat command (#333).
func (m *Module) Find(ctx context.Context, query string, limit int) ([]Link, error) {
	res, err := m.list.Execute(ctx, usecase.Filter{Query: query})
	if err != nil {
		return nil, err
	}
	out := []Link{}
	for _, b := range res.Bookmarks {
		if len(out) == limit {
			break
		}
		out = append(out, Link{Title: b.Title, URL: b.URL})
	}
	return out, nil
}

// SeedSampleData implements modules.Seeder.
func (m *Module) SeedSampleData(ctx context.Context) error { return m.seed.Execute(ctx) }

// SeedsFromInternet implements modules.OnlineSeeder: the browser loads the
// icons of the example bookmarks from their sites.
func (m *Module) SeedsFromInternet() {}

// linkCheckInterval is how often the link check job runs; each run checks
// at most 25 links that were last checked a week ago or never (#72).
const linkCheckInterval = time.Hour

// Jobs implements modules.Module.
func (m *Module) Jobs() []modules.Job {
	return []modules.Job{{Name: "bookmarks.links", Interval: linkCheckInterval, Run: func(ctx context.Context) error {
		_, err := m.check.Execute(ctx)
		return err
	}}}
}

// New builds the bookmarks module. client is used for the opt-in title,
// favicon and link checks and should carry the internal address guard.
func New(db *sql.DB, clock kernel.Clock, ids kernel.IDGenerator, client *http.Client) *Module {
	repo := gateway.NewRepository(db)
	d := usecase.Deps{Repo: repo, Clock: clock, IDs: ids, Settings: repo, Links: repo, Icons: repo}
	config := usecase.NewConfig(repo, clock, ids)
	if client != nil {
		web := gateway.NewWeb(client)
		d.Metadata, d.Checker = web, web
	}
	list := usecase.NewListBookmarks(d)
	create := usecase.NewCreateBookmark(d)
	return &Module{Transferable: modules.Transferable{DB: db, Tables: gateway.TransferTables}, seed: usecase.NewSeedSampleData(d), config: config,
		list: list, create: create, check: usecase.NewCheckLinks(d), handlers: controller.NewHandlers(controller.UseCases{
			GetSettings: usecase.NewGetSettings(d), SaveSettings: usecase.NewSaveSettings(d), Enrich: usecase.NewEnrichBookmark(d),
			CheckLink: usecase.NewCheckLink(d), Icon: usecase.NewGetIcon(d), SetIcon: usecase.NewSetIcon(d),
			List: list, Create: create, Update: usecase.NewUpdateBookmark(d),
			Delete: usecase.NewDeleteBookmark(d), CreateFolder: usecase.NewCreateFolder(d),
			RenameFolder: usecase.NewRenameFolder(d), ShareFolder: usecase.NewShareFolder(d), DeleteFolder: usecase.NewDeleteFolder(d),
			Import: usecase.NewImportBookmarks(d),
		})}
}

// ConfigSection implements modules.Configurable.
func (m *Module) ConfigSection() string { return "bookmarks" }

// ExportConfig implements modules.Configurable.
func (m *Module) ExportConfig(ctx context.Context) (any, error) {
	s, err := m.config.Export(ctx)
	if err != nil {
		return nil, err
	}
	return configfile.FromSection(s), nil
}

// ConfigRoutes implements modules.Configurable. Fetching titles and icons and link checks stay available.
func (m *Module) ConfigRoutes() []string {
	return []string{
		"POST /api/bookmarks",
		"PUT /api/bookmarks/{id}",
		"DELETE /api/bookmarks/{id}",
		"POST /api/bookmarks/folders",
		"PATCH /api/bookmarks/folders/{id}",
		"DELETE /api/bookmarks/folders/{id}",
		"POST /api/bookmarks/import",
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
	cs, err := s.Section()
	if err != nil {
		return err
	}
	return m.config.Apply(ctx, cs)
}

// Name implements modules.Module.
func (m *Module) Name() string { return "bookmarks" }

// DataKind declares who owns the module's data (ADR 0018).
func (m *Module) DataKind() modules.DataKind { return modules.PersonalContent }

// Migrations implements modules.Module.
func (m *Module) Migrations() fs.FS { return gateway.Migrations() }

// WidgetKinds implements modules.Module.
func (m *Module) WidgetKinds() []string { return []string{"bookmarks", "quicklinks"} }

// RegisterRoutes implements modules.Module.
func (m *Module) RegisterRoutes(r modules.Router) {
	h := m.handlers
	r.Protected("GET /api/bookmarks", h.List)
	r.Protected("GET /api/bookmarks/settings", h.GetSettings)
	r.Protected("PUT /api/bookmarks/settings", h.SaveSettings)
	r.Protected("POST /api/bookmarks/{id}/enrich", h.Enrich)
	r.Protected("POST /api/bookmarks/{id}/check", h.CheckLink)
	r.Protected("GET /api/bookmarks/{id}/icon", h.Icon)
	r.Protected("PUT /api/bookmarks/{id}/icon", h.SetIcon)
	r.Protected("POST /api/bookmarks", h.Create)
	r.Protected("PUT /api/bookmarks/{id}", h.Update)
	r.Protected("DELETE /api/bookmarks/{id}", h.Delete)
	r.Protected("POST /api/bookmarks/folders", h.CreateFolder)
	r.Protected("PATCH /api/bookmarks/folders/{id}", h.RenameFolder)
	r.Protected("PUT /api/bookmarks/folders/{id}/visibility", h.ShareFolder)
	r.Protected("DELETE /api/bookmarks/folders/{id}", h.DeleteFolder)
	r.Protected("POST /api/bookmarks/import", h.Import)
}
