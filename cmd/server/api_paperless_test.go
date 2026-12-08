package main

import (
	"io"
	"net/http"
	"strings"
)

func init() {
	registerModuleE2E(moduleE2E{
		Name: "paperless",
		Upstream: func(mux *http.ServeMux) {
			mux.HandleFunc("GET /paperless/api/documents/", func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Authorization") != "Token e2e-secret" {
					w.WriteHeader(http.StatusUnauthorized)
					_, _ = io.WriteString(w, `{"detail":"Invalid token."}`)
					return
				}
				_, _ = io.WriteString(w, `{"count":4,"results":[{"id":3,"title":"Sample invoice","added":"2026-01-02T10:00:00Z"}]}`)
			})
		},
		Check: func(e e2eEnv) {
			t, c, up := e.t, e.c, e.up
			c.do(http.MethodGet, "/api/paperless/inbox", nil, http.StatusNotFound)
			id := connectionE2E(c, "paperless", up.URL+"/paperless", obj{"token": "e2e-secret"})
			body := string(c.do(http.MethodGet, "/api/paperless/inbox?connection="+id, nil, http.StatusOK))
			found := string(c.do(http.MethodGet, "/api/paperless/search?q=invoice", nil, http.StatusOK))
			if strings.Contains(body+found, "e2e-secret") {
				t.Fatalf("a credential leaked: %s %s", body, found)
			}
			if !strings.Contains(body, `"count":4`) || !strings.Contains(found, `/paperless/documents/3/details`) {
				t.Fatalf("paperless: %s %s", body, found)
			}
			c.do(http.MethodPost, "/api/integrations/connections/"+id+"/check", nil, http.StatusNoContent)
			c.do(http.MethodDelete, "/api/integrations/connections/"+id, nil, http.StatusNoContent)
		},
	})
}
