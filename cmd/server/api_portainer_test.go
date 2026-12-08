package main

import (
	"io"
	"net/http"
	"strings"
)

func init() {
	registerModuleE2E(moduleE2E{
		Name: "portainer",
		Upstream: func(mux *http.ServeMux) {
			serve := func(path, body string) {
				mux.HandleFunc("GET /portainer"+path, func(w http.ResponseWriter, r *http.Request) {
					if r.Header.Get("X-API-Key") != "ptr_e2e-secret" {
						w.WriteHeader(http.StatusUnauthorized)
						_, _ = io.WriteString(w, `{"message":"Invalid JWT token"}`)
						return
					}
					_, _ = io.WriteString(w, body)
				})
			}
			serve("/api/endpoints", `[{"Id":1,"Name":"local","Type":1,"Status":1}]`)
			serve("/api/endpoints/1/docker/containers/json", `[{"Names":["/web"],"State":"dead","Status":"Dead"}]`)
		},
		Check: func(e e2eEnv) {
			t, c, up := e.t, e.c, e.up
			c.do(http.MethodGet, "/api/portainer/overview", nil, http.StatusNotFound)
			id := connectionE2E(c, "portainer", up.URL+"/portainer", obj{"token": "ptr_e2e-secret"})
			body := string(c.do(http.MethodGet, "/api/portainer/overview?connection="+id, nil, http.StatusOK))
			if strings.Contains(body, "e2e-secret") {
				t.Fatalf("a credential leaked: %s", body)
			}
			if !strings.Contains(body, `"name":"web"`) || !strings.Contains(body, `"needsAttention":true`) {
				t.Fatalf("portainer: %s", body)
			}
			c.do(http.MethodPost, "/api/integrations/connections/"+id+"/check", nil, http.StatusNoContent)
			c.do(http.MethodDelete, "/api/integrations/connections/"+id, nil, http.StatusNoContent)
		},
	})
}
