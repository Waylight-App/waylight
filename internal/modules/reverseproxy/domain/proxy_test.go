package domain

import (
	"errors"
	"testing"
	"time"

	"waylight/internal/shared/kernel"
)

func TestNewSource(t *testing.T) {
	cases := map[string]struct {
		proxy                   Proxy
		url, username, password string
		ok                      bool
	}{
		"open traefik":           {ProxyTraefik, " http://proxy.example.lan:8080/ ", "", "", true},
		"protected traefik":      {ProxyTraefik, "https://traefik.example.lan", "admin", "pw", true},
		"nginx proxy manager":    {ProxyNginxManager, "http://proxy.example.lan:81", "admin@example.lan", "pw", true},
		"unknown proxy":          {"caddy", "http://proxy.example.lan", "", "", false},
		"no scheme":              {ProxyTraefik, "proxy.example.lan", "", "", false},
		"credentials in address": {ProxyTraefik, "http://a:b@proxy.example.lan", "", "", false},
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

func TestProblemNamesAFaultySignIn(t *testing.T) {
	cases := map[string]struct {
		source Source
		want   error
	}{
		"open traefik":              {Source{Proxy: ProxyTraefik}, nil},
		"password without name":     {Source{Proxy: ProxyTraefik, Password: "pw"}, ErrSignInIncomplete},
		"name without password":     {Source{Proxy: ProxyTraefik, Username: "admin"}, ErrSignInIncomplete},
		"manager without a sign-in": {Source{Proxy: ProxyNginxManager}, ErrSignInMissing},
	}
	for name, tc := range cases {
		err := tc.source.Problem()
		if !errors.Is(err, tc.want) || (tc.want != nil && !errors.Is(err, kernel.ErrTargetAuth)) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestLimitTakesTurnsBetweenTheProxies(t *testing.T) {
	var sources []Source
	for range MaxSources + 3 {
		sources = append(sources, Source{Proxy: ProxyTraefik})
	}
	sources = append(sources, Source{Proxy: ProxyNginxManager, Name: "a"}, Source{Proxy: ProxyNginxManager, Name: "b"})
	got := Limit(sources)
	if len(got) != MaxSources || got[1].Name != "a" || got[3].Name != "b" {
		t.Fatalf("limit: %+v", got)
	}
	if got := Limit(sources[:2]); len(got) != 2 {
		t.Fatalf("few: %+v", got)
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
