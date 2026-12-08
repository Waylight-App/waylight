package main

import (
	"io"
	"net/http"
	"strings"
)

func init() {
	registerModuleE2E(moduleE2E{
		Name: "downloads",
		Upstream: func(mux *http.ServeMux) {
			mux.HandleFunc("POST /qb/api/v2/auth/login", func(w http.ResponseWriter, r *http.Request) {
				if r.PostFormValue("password") != "qb-secret" {
					_, _ = io.WriteString(w, "Fails.")
					return
				}
				_, _ = io.WriteString(w, "Ok.")
			})
			mux.HandleFunc("GET /qb/api/v2/torrents/info", func(w http.ResponseWriter, _ *http.Request) {
				_, _ = io.WriteString(w, `[{"name":"image.iso","state":"downloading","progress":0.5,"dlspeed":10}]`)
			})
			mux.HandleFunc("POST /sab/api", func(w http.ResponseWriter, _ *http.Request) {
				_, _ = io.WriteString(w, `{"queue":{"kbpersec":"1","slots":[{"filename":"job","status":"Queued","percentage":"0","mb":"1"}]}}`)
			})
		},
		Check: func(e e2eEnv) {
			t, c, up := e.t, e.c, e.up
			c.do(http.MethodGet, "/api/downloads/queue", nil, http.StatusNotFound)
			qb := connectionE2E(c, "qbittorrent", up.URL+"/qb", obj{"username": "admin", "password": "qb-secret"})
			sab := connectionE2E(c, "sabnzbd", up.URL+"/sab", obj{"apiKey": "sab-secret"})
			body := string(c.do(http.MethodGet, "/api/downloads/queue", nil, http.StatusOK))
			if strings.Contains(body, "secret") {
				t.Fatalf("a credential leaked: %s", body)
			}
			var queue obj
			c.json(http.MethodGet, "/api/downloads/queue", nil, http.StatusOK, &queue)
			if queue["total"] != float64(2) || len(queue["sources"].([]any)) != 2 {
				t.Fatalf("downloads: %v", queue)
			}
			c.json(http.MethodGet, "/api/downloads/queue?connection="+sab, nil, http.StatusOK, &queue)
			if queue["total"] != float64(1) {
				t.Fatalf("downloads through one connection: %v", queue)
			}
			for _, id := range []string{qb, sab} {
				c.do(http.MethodDelete, "/api/integrations/connections/"+id, nil, http.StatusNoContent)
			}
		},
	})
}
