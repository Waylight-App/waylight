package modules

import (
	"net/http"
	"testing"
)

func TestRouteRecorderResolvesTheServingModule(t *testing.T) {
	reg := &Registry{}
	next := muxRouter{mux: http.NewServeMux()}
	ok := func(http.ResponseWriter, *http.Request) {}
	countdown := &gatedModule{name: "countdown"}
	checks := &gatedModule{name: "backupmonitor"}
	reg.RouteRecorder(next, countdown).Protected("GET /api/countdowns", ok)
	reg.RouteRecorder(next, checks).Protected("GET /api/checks/sources", ok)
	reg.RouteRecorder(next, checks).Public("POST /api/backup-status/ping/{token}", ok)
	reg.RouteRecorder(next, checks).Public("GET /paste/{code}", ok) // outside the API: not recorded
	for path, want := range map[string]string{
		"/api/countdowns/c1":        "countdown",
		"/api/checks/sources":       "backupmonitor",
		"/api/backup-status/ping/x": "backupmonitor",
		"/api/modules":              "modules",
		"/paste/x":                  "",
		"/api/":                     "",
	} {
		if got := reg.ModuleOfPath(path); got != want {
			t.Errorf("%s: %q, want %q", path, got, want)
		}
	}
}

func TestRouteRecorderRefusesASharedSegment(t *testing.T) {
	reg := &Registry{}
	next := muxRouter{mux: http.NewServeMux()}
	ok := func(http.ResponseWriter, *http.Request) {}
	reg.RouteRecorder(next, &gatedModule{name: "notes"}).Protected("GET /api/notes", ok)
	defer func() {
		if recover() == nil {
			t.Fatal("a second module claimed /api/notes")
		}
	}()
	reg.RouteRecorder(next, &gatedModule{name: "other"}).Protected("PUT /api/notes/{id}", ok)
}
