package demo

import (
	"net/http"
	"time"
)

// PortainerURL is the Portainer of the showcase.
const PortainerURL = "https://portainer.demo.invalid:9443"

func init() { handle(hostIs("portainer.demo.invalid"), portainer) }

func portainer(req *http.Request, _ time.Time) (int, string, string) {
	switch req.URL.Path {
	case "/api/endpoints":
		return jsonOK(`[{"Id":1,"Name":"homeserver","Type":1,"Status":1},
			{"Id":2,"Name":"media-box","Type":2,"Status":1},
			{"Id":3,"Name":"garage-pi","Type":2,"Status":2}]`)
	case "/api/endpoints/1/docker/containers/json":
		return jsonOK(`[{"Id":"a1","Names":["/paperless"],"State":"running","Status":"Up 6 days (healthy)"},
			{"Id":"a2","Names":["/vaultwarden"],"State":"running","Status":"Up 6 days (healthy)"},
			{"Id":"a3","Names":["/backup-job"],"State":"exited","Status":"Exited (0) 3 hours ago"}]`)
	case "/api/endpoints/2/docker/containers/json":
		return jsonOK(`[{"Id":"b1","Names":["/jellyfin"],"State":"running","Status":"Up 2 days (healthy)"},
			{"Id":"b2","Names":["/transcoder"],"State":"restarting","Status":"Restarting (1) 20 seconds ago"}]`)
	}
	return http.StatusNotFound, "text/plain", "not found"
}
