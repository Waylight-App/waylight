package main

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"

	"golang.org/x/net/websocket"
)

func init() {
	registerModuleE2E(moduleE2E{
		Name:     "truenas",
		Upstream: func(*http.ServeMux) {},
		Check: func(e e2eEnv) {
			t, c := e.t, e.c
			c.do(http.MethodGet, "/api/truenas/overview", nil, http.StatusNotFound)
			// The API needs TLS, so this module brings a server of its own,
			// trusted through its fingerprint like a self-signed TrueNAS.
			nas := httptest.NewTLSServer(websocket.Server{Handler: func(ws *websocket.Conn) {
				results := map[string]any{
					"auth.login_ex": obj{"response_type": "SUCCESS"},
					"pool.query":    []obj{{"name": "tank", "status": "DEGRADED", "size": 100, "allocated": 60}},
					"alert.list":    []obj{{"level": "WARNING", "formatted": "A drive is warm."}},
				}
				for {
					var req struct {
						ID     int    `json:"id"`
						Method string `json:"method"`
					}
					if websocket.JSON.Receive(ws, &req) != nil {
						return
					}
					_ = websocket.JSON.Send(ws, obj{"jsonrpc": "2.0", "id": req.ID, "result": results[req.Method]})
				}
			}})
			defer nas.Close()
			sum := sha256.Sum256(nas.Certificate().Raw)
			id := connectionE2E(c, "truenas", nas.URL, obj{"username": "monitor", "apiKey": "1-nas-secret",
				"fingerprint": hex.EncodeToString(sum[:])})
			body := string(c.do(http.MethodGet, "/api/truenas/overview?connection="+id, nil, http.StatusOK))
			if strings.Contains(body, "nas-secret") {
				t.Fatalf("a credential leaked: %s", body)
			}
			var o obj
			c.json(http.MethodGet, "/api/truenas/overview", nil, http.StatusOK, &o)
			if o["poolTotal"] != float64(1) || o["troubled"] != float64(1) || o["alertTotal"] != float64(1) {
				t.Fatalf("truenas: %v", o)
			}
			c.do(http.MethodPost, "/api/integrations/connections/"+id+"/check", nil, http.StatusNoContent)
			c.do(http.MethodDelete, "/api/integrations/connections/"+id, nil, http.StatusNoContent)
		},
	})
}
