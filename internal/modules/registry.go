package modules

import (
	"context"
	"fmt"
	"io/fs"
	"net/http"
	"slices"
	"strings"
	"time"

	"waylight/internal/shared/httpapi"
)

// Router lets a module register its HTTP handlers. Patterns use the Go 1.22+
// ServeMux syntax, e.g. "GET /api/bookmarks/{id}".
type Router interface {
	// Public registers a handler that does not require a session.
	Public(pattern string, h http.HandlerFunc)
	// Protected registers a handler that requires a valid session and, for
	// state-changing methods, a valid CSRF token.
	Protected(pattern string, h http.HandlerFunc)
}

// Job is a recurring background task, e.g. refreshing a cache.
type Job struct {
	Name     string
	Interval time.Duration
	Run      func(ctx context.Context) error
}

// Module is the contract between a feature module and the platform.
type Module interface {
	// Name is the unique, lowercase identifier used in configuration.
	Name() string
	// Migrations returns the module's embedded SQL migrations or nil.
	Migrations() fs.FS
	// RegisterRoutes adds the module's HTTP handlers.
	RegisterRoutes(r Router)
	// Jobs returns the module's background jobs.
	Jobs() []Job
	// WidgetKinds lists the dashboard widget kinds the module backs.
	WidgetKinds() []string
	// DataKind says who owns the module's data (ADR 0018). Base has no
	// default on purpose: every module has to decide.
	DataKind() DataKind
}

// Seeder is implemented by modules that can fill a fresh installation with
// sample data. SeedSampleData must be idempotent: it only adds data when the
// module has none yet, so a reset and a second setup create no duplicates.
type Seeder interface {
	SeedSampleData(ctx context.Context) error
}

// OnlineSeeder marks a Seeder whose examples make the server or the browser
// connect to the internet; they are created only when the owner allowed it at setup.
type OnlineSeeder interface {
	Seeder
	SeedsFromInternet()
}

// SampleLocalizer is implemented by modules whose sample data contains
// words. LocalizeSampleData rewrites the sample entries the user has not
// changed into language ("en" or "de"); everything else stays as it is.
type SampleLocalizer interface {
	LocalizeSampleData(ctx context.Context, language string) error
}

// DemoSeeder is implemented by modules that add showcase data to the public
// demo (DEMO_MODE): settings of example integrations, entries that make
// their widget look used. It runs once, after the sample data and before the
// snapshot that the hourly reset restores.
type DemoSeeder interface {
	SeedDemo(ctx context.Context) error
}

// GuestGated is implemented by modules with read endpoints that are too
// personal for every guest of the module (#168): such a route is readable by
// a guest only when the named widget kind is on one of the guest's tabs.
// Keys are path prefixes ("/api/fritzbox/calls"), values widget kinds; an
// empty kind closes the route to every guest.
type GuestGated interface {
	GuestGatedRoutes() map[string]string
}

// Base provides no-op defaults so modules only implement what they need.
type Base struct{}

// Migrations returns nil.
func (Base) Migrations() fs.FS { return nil }

// RegisterRoutes registers nothing.
func (Base) RegisterRoutes(Router) {}

// Jobs returns no jobs.
func (Base) Jobs() []Job { return nil }

// WidgetKinds returns no widget kinds.
func (Base) WidgetKinds() []string { return nil }

// Registry holds the enabled modules in registration order.
type Registry struct {
	modules []Module
	// memberMayUse hides modules from members by admin policy (#304); nil
	// shows all.
	memberMayUse func(ctx context.Context, module string) bool
	// routes maps the first segment of every registered API path to the
	// module that registered it; filled by RouteRecorder while the handler
	// is built, before any request is served.
	routes map[string]string
}

// SetMemberModules installs the admin policy that decides which modules
// members see in /api/modules; the auth module enforces the same rule on
// every request.
func (r *Registry) SetMemberModules(mayUse func(ctx context.Context, module string) bool) {
	r.memberMayUse = mayUse
}

// Register adds m to the registry.
func (r *Registry) Register(m Module) { r.modules = append(r.modules, m) }

// All returns the registered modules in registration order.
func (r *Registry) All() []Module { return slices.Clone(r.modules) }

// Names returns the names of all registered modules.
func (r *Registry) Names() []string {
	names := make([]string, 0, len(r.modules))
	for _, m := range r.modules {
		names = append(names, m.Name())
	}
	return names
}

// RouteRecorder registers routes like next and remembers that the API paths
// belong to m. A module's routes need not start with its name (countdown
// serves /api/countdowns), so ModuleOfPath needs this record to find the
// module whose name keys data kinds, guest reach and policies. Two modules
// claiming the same first segment is a programming error and panics, as the
// ServeMux does for conflicting patterns.
func (r *Registry) RouteRecorder(next Router, m Module) Router {
	return routeRecorder{Router: next, reg: r, module: m.Name()}
}

type routeRecorder struct {
	Router
	reg    *Registry
	module string
}

func (rr routeRecorder) Public(pattern string, h http.HandlerFunc) {
	rr.reg.claim(pattern, rr.module)
	rr.Router.Public(pattern, h)
}

func (rr routeRecorder) Protected(pattern string, h http.HandlerFunc) {
	rr.reg.claim(pattern, rr.module)
	rr.Router.Protected(pattern, h)
}

// claim records the API segment of pattern ("GET /api/notes/{id}") as module's.
func (r *Registry) claim(pattern, module string) {
	_, path, found := strings.Cut(pattern, " ")
	if !found {
		path = pattern
	}
	segment, ok := apiSegment(path)
	if !ok {
		return
	}
	if r.routes == nil {
		r.routes = map[string]string{}
	}
	if owner, taken := r.routes[segment]; taken && owner != module {
		panic(fmt.Sprintf("modules: /api/%s is registered by %s and %s", segment, owner, module))
	}
	r.routes[segment] = module
}

// ModuleOfPath returns the name of the module that serves an API path. A
// path no module registered (the core's own /api/modules, /api/help) is named
// by its first segment, which is how the policies list those endpoints.
func (r *Registry) ModuleOfPath(path string) string {
	segment, _ := apiSegment(path)
	if module, ok := r.routes[segment]; ok {
		return module
	}
	return segment
}

// apiSegment returns the first segment after /api/ and whether path is an
// API path at all.
func apiSegment(path string) (string, bool) {
	rest, ok := strings.CutPrefix(path, "/api/")
	if !ok {
		return "", false
	}
	segment, _, _ := strings.Cut(rest, "/")
	return segment, segment != ""
}

// Seeders returns all registered modules that provide sample data.
func (r *Registry) Seeders() map[string]Seeder {
	out := map[string]Seeder{}
	for _, m := range r.modules {
		if s, ok := m.(Seeder); ok {
			out[m.Name()] = s
		}
	}
	return out
}

// DemoSeeders returns all registered modules that add demo data, keyed by
// module name.
func (r *Registry) DemoSeeders() map[string]DemoSeeder {
	out := map[string]DemoSeeder{}
	for _, m := range r.modules {
		if s, ok := m.(DemoSeeder); ok {
			out[m.Name()] = s
		}
	}
	return out
}

// Portables returns all registered modules whose data can be exported,
// keyed by module name.
func (r *Registry) Portables() map[string]Portable {
	out := map[string]Portable{}
	for _, m := range r.modules {
		if p, ok := m.(Portable); ok {
			out[m.Name()] = p
		}
	}
	return out
}

// WidgetKinds returns every widget kind backed by a registered module.
func (r *Registry) WidgetKinds() []string {
	var kinds []string
	for _, m := range r.modules {
		kinds = append(kinds, m.WidgetKinds()...)
	}
	return kinds
}

// Handler returns a handler that lists the enabled modules so the frontend
// can hide features that are switched off.
// A gated module (#307) without access is left out with its widget kinds;
// one with read access only is listed and named in ReadOnly.
func (r *Registry) Handler(staticKinds []string) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		res := InfoResponse{
			Modules:     []string{},
			WidgetKinds: slices.Clone(staticKinds),
			DataKinds:   map[string]string{},
			ReadOnly:    []string{},
			Compact:     []CompactInfo{},
		}
		for _, m := range r.visible(req.Context()) {
			if accessOf(req.Context(), m) == AccessRead {
				res.ReadOnly = append(res.ReadOnly, m.Name())
			}
			res.Modules = append(res.Modules, m.Name())
			res.WidgetKinds = append(res.WidgetKinds, m.WidgetKinds()...)
			res.DataKinds[m.Name()] = string(m.DataKind())
			if c, ok := CompactInfoOf(m); ok {
				res.Compact = append(res.Compact, c)
			}
		}
		httpapi.WriteJSON(w, http.StatusOK, res)
	}
}
