package domain

import "testing"

func TestNewAddress(t *testing.T) {
	tests := []struct {
		raw, origin string
	}{
		{"https://Grafana.lan/d-solo/abc?panelId=1", "https://grafana.lan"},
		{"http://192.168.1.20:8080/stream", "http://192.168.1.20:8080"},
		{"http://camera-1/", "http://camera-1"},
		{"http://camera_1/", ""},
		{"ftp://example.org", ""},
		{"javascript:alert(1)", ""},
		{"data:text/html,x", ""},
		{"//example.org", ""},
		{"https://user:secret@example.org", ""},
		{"https://example.org;script-src", ""},
		{"https://*.example.org", ""},
		{"https://[::1]/", ""},
		{"https://home.example.org/x", ""},
		{"http://HOME.example.org:80", ""},
		{"https://home.example.org.:443", ""},
		{"http://10.0.0.5:8090", ""},
	}
	for _, tt := range tests {
		a, err := NewAddress(tt.raw, "home.example.org", "10.0.0.5:8090")
		if tt.origin == "" {
			if err == nil {
				t.Errorf("%q accepted", tt.raw)
			}
			continue
		}
		if err != nil || a.Origin() != tt.origin {
			t.Errorf("%q: origin %q, err %v; want %q", tt.raw, a.Origin(), err, tt.origin)
		}
	}
}
