package main

import (
	"io"
	"net/http"
	"strings"
)

func init() {
	registerModuleE2E(moduleE2E{
		Name: "reverseproxy",
		Upstream: func(mux *http.ServeMux) {
			mux.HandleFunc("GET /traefik/api/http/routers", func(w http.ResponseWriter, _ *http.Request) {
				_, _ = io.WriteString(w, `[{"name":"web@docker","provider":"docker","status":"disabled"}]`)
			})
			mux.HandleFunc("POST /npm/api/tokens", func(w http.ResponseWriter, _ *http.Request) {
				_, _ = io.WriteString(w, `{"token":"jwt"}`)
			})
			mux.HandleFunc("GET /npm/api/nginx/proxy-hosts", func(w http.ResponseWriter, _ *http.Request) {
				_, _ = io.WriteString(w, `[{"domain_names":["a.example.lan"],"enabled":true}]`)
			})
			mux.HandleFunc("GET /npm/api/nginx/certificates", func(w http.ResponseWriter, _ *http.Request) {
				_, _ = io.WriteString(w, `[{"nice_name":"a","expires_on":"2000-01-01T00:00:00Z"}]`)
			})
		},
		Check: func(e e2eEnv) {
			t, c, up := e.t, e.c, e.up
			c.do(http.MethodGet, "/api/reverseproxy/overview", nil, http.StatusNotFound)
			// Traefik without a sign-in and without a certificate list.
			traefik := connectionE2E(c, "traefik", up.URL+"/traefik", obj{})
			npm := connectionE2E(c, "nginxproxymanager", up.URL+"/npm", obj{"username": "admin@example.lan", "password": "npm-secret"})
			body := string(c.do(http.MethodGet, "/api/reverseproxy/overview", nil, http.StatusOK))
			if strings.Contains(body, "npm-secret") || strings.Contains(body, "jwt") {
				t.Fatalf("a credential leaked: %s", body)
			}
			var o obj
			c.json(http.MethodGet, "/api/reverseproxy/overview", nil, http.StatusOK, &o)
			if o["total"] != float64(2) || o["errors"] != float64(1) || o["expiring"] != float64(1) {
				t.Fatalf("reverse proxies: %v", o)
			}
			c.json(http.MethodGet, "/api/reverseproxy/overview?connection="+npm, nil, http.StatusOK, &o)
			if o["total"] != float64(1) || o["errors"] != float64(0) {
				t.Fatalf("one connection: %v", o)
			}
			for _, id := range []string{traefik, npm} {
				c.do(http.MethodDelete, "/api/integrations/connections/"+id, nil, http.StatusNoContent)
			}
		},
	})
}
