package demo

import (
	"net/http"
	"time"
)

// UptimeKumaURL is the Uptime Kuma of the showcase.
const UptimeKumaURL = "http://uptimekuma.demo.invalid:3001"

func init() { handle(hostIs("uptimekuma.demo.invalid"), uptimeKuma) }

func uptimeKuma(req *http.Request, _ time.Time) (int, string, string) {
	if req.URL.Path != "/metrics" {
		return http.StatusNotFound, "text/plain", "not found"
	}
	return http.StatusOK, "text/plain", `# HELP monitor_status Monitor Status (1 = UP, 0= DOWN, 2= PENDING, 3= MAINTENANCE)
# TYPE monitor_status gauge
monitor_status{monitor_name="Website",monitor_type="http"} 1
monitor_status{monitor_name="Mail server",monitor_type="port"} 1
monitor_status{monitor_name="Printer",monitor_type="ping"} 0
monitor_status{monitor_name="Router",monitor_type="ping"} 1
monitor_status{monitor_name="Photo library",monitor_type="http"} 1
monitor_status{monitor_name="Backup target",monitor_type="ping"} 3
`
}
