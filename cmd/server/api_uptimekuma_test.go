package main

import (
	"io"
	"net/http"
	"strings"
)

func init() {
	registerModuleE2E(moduleE2E{
		Name: "uptimekuma",
		Upstream: func(mux *http.ServeMux) {
			mux.HandleFunc("GET /kuma/metrics", func(w http.ResponseWriter, r *http.Request) {
				if _, key, ok := r.BasicAuth(); !ok || key != "uk1_secret" {
					w.WriteHeader(http.StatusUnauthorized)
					return
				}
				_, _ = io.WriteString(w, "# TYPE monitor_status gauge\n"+
					`monitor_status{monitor_name="NAS",monitor_type="ping"} 0`+"\n"+
					`monitor_status{monitor_name="Website",monitor_type="http"} 1`+"\n")
			})
		},
		Check: func(e e2eEnv) {
			t, c, up := e.t, e.c, e.up
			c.do(http.MethodGet, "/api/uptimekuma/monitors", nil, http.StatusNotFound)
			id := connectionE2E(c, "uptimekuma", up.URL+"/kuma", obj{"apiKey": "uk1_secret"})
			body := string(c.do(http.MethodGet, "/api/uptimekuma/monitors", nil, http.StatusOK))
			if strings.Contains(body, "secret") {
				t.Fatalf("a credential leaked: %s", body)
			}
			var res obj
			c.json(http.MethodGet, "/api/uptimekuma/monitors?connection="+id, nil, http.StatusOK, &res)
			if res["total"] != float64(2) || res["down"] != float64(1) {
				t.Fatalf("monitors: %v", res)
			}
			// The monitor that is down is on the attention list.
			attention := string(c.do(http.MethodGet, "/api/attention?fresh=true", nil, http.StatusOK))
			if !strings.Contains(attention, "Down: NAS.") {
				t.Fatalf("attention: %s", attention)
			}
			c.do(http.MethodDelete, "/api/integrations/connections/"+id, nil, http.StatusNoContent)
		},
	})
}
