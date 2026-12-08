package demo

import (
	"net/http"
	"strings"
	"time"
)

// Reverse proxies of the showcase.
const (
	TraefikURL      = "http://traefik.demo.invalid:8080"
	NginxManagerURL = "http://npm.demo.invalid:81"
)

func init() {
	handle(hostIs("traefik.demo.invalid"), traefikProxy)
	handle(hostIs("npm.demo.invalid"), nginxManager)
}

func traefikProxy(req *http.Request, now time.Time) (int, string, string) {
	switch req.URL.Path {
	case "/api/http/routers":
		return jsonOK(`[{"name":"photos@docker","provider":"docker","status":"enabled"},
			{"name":"wiki@docker","provider":"docker","status":"enabled"},
			{"name":"git@file","provider":"file","status":"disabled"},
			{"name":"api@internal","provider":"internal","status":"enabled"}]`)
	case "/api/certificates":
		return jsonOK(certificatesEnding(`[{"commonName":"photos.example.lan","notAfter":"{later}"},
			{"commonName":"wiki.example.lan","notAfter":"{soon}"}]`, now))
	}
	return http.StatusNotFound, "text/plain", "not found"
}

func nginxManager(req *http.Request, now time.Time) (int, string, string) {
	switch req.URL.Path {
	case "/api/tokens":
		return jsonOK(`{"token":"demo-only-token"}`)
	case "/api/nginx/proxy-hosts":
		return jsonOK(`[{"domain_names":["cloud.example.lan"],"enabled":true,"meta":{"nginx_online":true}},
			{"domain_names":["media.example.lan"],"enabled":true,"meta":{"nginx_online":true}},
			{"domain_names":["old.example.lan"],"enabled":false,"meta":{}}]`)
	case "/api/nginx/certificates":
		return jsonOK(certificatesEnding(`[{"nice_name":"cloud.example.lan","expires_on":"{later}"}]`, now))
	}
	return http.StatusNotFound, "text/plain", "not found"
}

// certificatesEnding dates the example certificates relative to now, so one
// always expires soon.
func certificatesEnding(body string, now time.Time) string {
	in := func(days int) string { return now.AddDate(0, 0, days).UTC().Format(time.RFC3339) }
	return strings.NewReplacer("{soon}", in(9), "{later}", in(68)).Replace(body)
}
