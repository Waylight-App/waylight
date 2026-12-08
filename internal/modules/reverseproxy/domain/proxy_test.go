package domain

import (
	"errors"
	"testing"
	"time"
)

func TestNewSource(t *testing.T) {
	cases := map[string]struct {
		proxy                   Proxy
		url, username, password string
		ok                      bool
	}{
		"open traefik":              {ProxyTraefik, " http://proxy.example.lan:8080/ ", "", "", true},
		"protected traefik":         {ProxyTraefik, "https://traefik.example.lan", "admin", "pw", true},
		"nginx proxy manager":       {ProxyNginxManager, "http://proxy.example.lan:81", "admin@example.lan", "pw", true},
		"unknown proxy":             {"caddy", "http://proxy.example.lan", "", "", false},
		"no scheme":                 {ProxyTraefik, "proxy.example.lan", "", "", false},
		"credentials in address":    {ProxyTraefik, "http://a:b@proxy.example.lan", "", "", false},
		"password without name":     {ProxyTraefik, "http://proxy.example.lan", "", "pw", false},
		"name without password":     {ProxyTraefik, "http://proxy.example.lan", "admin", "", false},
		"manager without a sign-in": {ProxyNginxManager, "http://proxy.example.lan", "", "", false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			s, err := NewSource(tc.proxy, "", tc.url, tc.username, tc.password)
			if (err == nil) != tc.ok {
				t.Fatalf("err = %v", err)
			}
			if tc.ok && (s.Name != tc.proxy.Title() || s.URL[len(s.URL)-1] == '/') {
				t.Fatalf("source: %+v", s)
			}
		})
	}
}

func TestMergeOrdersCountsAndCaps(t *testing.T) {
	now := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	hosts := make([]Host, MaxHosts)
	certs := make([]Certificate, MaxCertificates)
	for i := range hosts {
		hosts[i] = Host{State: StateOK}
	}
	for i := range certs {
		certs[i] = Certificate{ExpiresAt: now.Add(90 * day)}
	}
	second := Snapshot{
		Hosts: []Host{{Name: "off", State: StateDisabled}, {Name: "broken", State: StateError}},
		Certificates: []Certificate{
			{Name: "soon", ExpiresAt: now.Add(ExpiringWithin - time.Hour)},
			{Name: "gone", ExpiresAt: now.Add(-time.Hour)},
		},
		NoCertificates: true,
	}
	o := Merge([]Source{{Name: "a"}, {Name: "b"}}, []Snapshot{{Hosts: hosts, Certificates: certs}, second},
		[]error{errors.New("down"), nil}, now)
	if o.Total != MaxHosts+2 || o.Errors != 1 || len(o.Hosts) != MaxHosts || o.Hosts[0].Name != "broken" {
		t.Fatalf("hosts: total %d, errors %d, first %+v", o.Total, o.Errors, o.Hosts[0])
	}
	if o.Expiring != 2 || len(o.Certificates) != MaxCertificates {
		t.Fatalf("certificates: %d expiring, %d listed", o.Expiring, len(o.Certificates))
	}
	gone, soon, fine := o.Certificates[0], o.Certificates[1], o.Certificates[2]
	if gone.Validity != ValidityExpired || soon.Validity != ValidityExpiring || soon.DaysLeft != 13 || fine.Validity != ValidityValid {
		t.Fatalf("validity: %+v %+v %+v", gone, soon, fine)
	}
	if o.Sources[0].Err == nil || !o.Sources[1].NoCertificates || second.Certificates[1].Validity != "" {
		t.Fatalf("sources: %+v", o.Sources)
	}
}
