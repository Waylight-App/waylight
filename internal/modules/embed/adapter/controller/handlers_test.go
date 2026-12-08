package controller

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"waylight/internal/modules/embed/adapter/gateway"
	"waylight/internal/modules/embed/usecase"
	"waylight/internal/platform/middleware"
)

func serve(kind, config string) *httptest.ResponseRecorder {
	h := NewHandlers(usecase.NewFrame(gateway.Widgets(func(context.Context, string) (string, string, error) { return kind, config, nil })), "")
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "http://waylight.lan/api/embed/widgets/w1", nil)
	middleware.SecurityHeaders(http.HandlerFunc(h.Frame)).ServeHTTP(rec, req)
	return rec
}

func TestFrameAllowsTheConfiguredOriginOnly(t *testing.T) {
	rec := serve("embed", `{"url":"https://grafana.lan/panel?a=1&b=\\\"><script>"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	policy := rec.Header().Get("Content-Security-Policy")
	for _, want := range []string{"default-src 'none'", "frame-src https://grafana.lan;", "frame-ancestors 'self'", "sandbox allow-scripts"} {
		if !strings.Contains(policy, want) {
			t.Errorf("policy %q lacks %q", policy, want)
		}
	}
	if got := rec.Header().Get("X-Frame-Options"); got != "SAMEORIGIN" {
		t.Errorf("X-Frame-Options %q", got)
	}
	if strings.Contains(rec.Body.String(), "<script>") || strings.Contains(policy, "allow-top-navigation") {
		t.Errorf("unsafe response: %s", rec.Body)
	}
}

func TestFrameRefused(t *testing.T) {
	tests := map[string]struct {
		kind, config string
		status       int
	}{
		"other widget":  {"bookmarks", `{"url":"https://example.org"}`, http.StatusNotFound},
		"no address":    {"embed", `{}`, http.StatusNotFound},
		"own origin":    {"embed", `{"url":"http://waylight.lan/settings"}`, http.StatusUnprocessableEntity},
		"other scheme":  {"embed", `{"url":"file:///etc/passwd"}`, http.StatusUnprocessableEntity},
		"broken config": {"embed", `nope`, http.StatusNotFound},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			rec := serve(tt.kind, tt.config)
			if rec.Code != tt.status {
				t.Errorf("status %d, want %d", rec.Code, tt.status)
			}
			if got := rec.Header().Get("X-Frame-Options"); got != "DENY" {
				t.Errorf("X-Frame-Options %q", got)
			}
		})
	}
}
