package gateway

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"waylight/internal/modules/reverseproxy/domain"
	"waylight/internal/shared/kernel"
)

// answer is what the fake proxy says for one path.
type answer struct {
	status int
	body   string
}

func serve(t *testing.T, answers map[string]answer, seen func(*http.Request)) domain.Source {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if seen != nil {
			seen(r)
		}
		a, ok := answers[r.URL.Path]
		if !ok {
			a = answer{http.StatusNotFound, "404 page not found"}
		}
		w.WriteHeader(a.status)
		_, _ = io.WriteString(w, a.body)
	}))
	t.Cleanup(srv.Close)
	return domain.Source{Name: "Edge", URL: srv.URL, Username: "admin@example.lan", Password: "pw"}
}

func TestTraefik(t *testing.T) {
	routers := answer{200, `[{"name":"web@docker","provider":"docker","status":"enabled"},
		{"name":"broken@file","provider":"file","status":"disabled"},
		{"name":"odd@file","provider":"file","status":"warning"},
		{"name":"api@internal","provider":"internal","status":"enabled"},
		{"name":"app@docker","provider":"docker","status":"enabled"},{"name":"app@file","provider":"file","status":"enabled"}]`}
	s := serve(t, map[string]answer{
		"/api/http/routers": routers,
		"/api/certificates": {200, `[{"commonName":"","sans":["a.example.lan"],"notAfter":"2026-05-01T00:00:00Z"},{"commonName":"zero"}]`},
	}, func(r *http.Request) {
		if user, pw, _ := r.BasicAuth(); user != "admin@example.lan" || pw != "pw" || r.URL.Query().Get("per_page") != "10000" {
			t.Errorf("request: %q %q %s", user, pw, r.URL)
		}
	})
	snap, err := NewTraefik(http.DefaultClient).Snapshot(context.Background(), s)
	if err != nil {
		t.Fatal(err)
	}
	want := []domain.Host{{Source: "Edge", Name: "web", State: domain.StateOK},
		{Source: "Edge", Name: "broken", State: domain.StateError}, {Source: "Edge", Name: "odd", State: domain.StateWarning}}
	if len(snap.Hosts) != 5 || !slices.Equal(snap.Hosts[:3], want) || snap.Hosts[3].Name != "app@docker" || snap.Hosts[4].Name != "app@file" {
		t.Fatalf("hosts: %+v", snap.Hosts)
	}
	if snap.NoCertificates || len(snap.Certificates) != 1 || snap.Certificates[0].Name != "a.example.lan" {
		t.Fatalf("certificates: %+v", snap)
	}

	older := serve(t, map[string]answer{"/api/http/routers": routers}, nil)
	if snap, err = NewTraefik(http.DefaultClient).Snapshot(context.Background(), older); err != nil || !snap.NoCertificates {
		t.Fatalf("before 3.7: %+v, %v", snap, err)
	}
}

func TestNginxManager(t *testing.T) {
	token := answer{200, `{"token":"jwt","expires":"2026-01-01T00:00:00Z"}`}
	hosts := answer{200, `[{"domain_names":["a.example.lan","b.example.lan"],"enabled":true,"meta":{"nginx_online":true}},
		{"domain_names":["c.example.lan"],"enabled":1,"meta":{"nginx_online":false,"nginx_err":"bad"}},
		{"domain_names":["d.example.lan"],"enabled":0,"meta":{}}]`}
	s := serve(t, map[string]answer{
		"/api/tokens":            token,
		"/api/nginx/proxy-hosts": hosts,
		"/api/nginx/certificates": {200, `[{"nice_name":"home","expires_on":"2026-05-01T00:00:00.000Z"},
			{"domain_names":["c.example.lan"],"expires_on":"2026-06-01 10:00:00"},{"nice_name":"pending","expires_on":""}]`},
	}, func(r *http.Request) {
		if r.URL.Path == "/api/tokens" {
			body, _ := io.ReadAll(r.Body)
			if string(body) != `{"identity":"admin@example.lan","secret":"pw"}` || r.URL.RawQuery != "" {
				t.Errorf("sign-in: %s %s", r.URL, body)
			}
		} else if r.Header.Get("Authorization") != "Bearer jwt" {
			t.Errorf("token: %q", r.Header.Get("Authorization"))
		}
	})
	snap, err := NewNginxManager(http.DefaultClient).Snapshot(context.Background(), s)
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Hosts) != 3 || snap.Hosts[0].Name != "a.example.lan, b.example.lan" || snap.Hosts[0].State != domain.StateOK ||
		snap.Hosts[1].State != domain.StateError || snap.Hosts[2].State != domain.StateDisabled {
		t.Fatalf("hosts: %+v", snap.Hosts)
	}
	if len(snap.Certificates) != 2 || snap.Certificates[1].Name != "c.example.lan" || snap.Certificates[1].ExpiresAt.Hour() != 10 {
		t.Fatalf("certificates: %+v", snap.Certificates)
	}

	limited := serve(t, map[string]answer{"/api/tokens": token, "/api/nginx/proxy-hosts": hosts,
		"/api/nginx/certificates": {403, `{}`}}, nil)
	if snap, err = NewNginxManager(http.DefaultClient).Snapshot(context.Background(), limited); err != nil || !snap.NoCertificates {
		t.Fatalf("without permission: %+v, %v", snap, err)
	}
}

func TestFailures(t *testing.T) {
	signIn := func(a answer) map[string]answer { return map[string]answer{"/api/tokens": a} }
	traefik := func(a answer) map[string]answer { return map[string]answer{"/api/http/routers": a} }
	large := "[" + strings.Repeat(" ", maxResponseBytes) + "]"
	cases := map[string]struct {
		proxy   domain.Proxy
		answers map[string]answer
		want    error
	}{
		"traefik sign-in":   {domain.ProxyTraefik, traefik(answer{401, ""}), kernel.ErrTargetAuth},
		"not traefik":       {domain.ProxyTraefik, nil, kernel.ErrTargetWrongService},
		"web page":          {domain.ProxyTraefik, traefik(answer{200, "<html>"}), kernel.ErrTargetWrongService},
		"too large":         {domain.ProxyTraefik, traefik(answer{200, large}), domain.ErrAnswerTooLarge},
		"wrong password":    {domain.ProxyNginxManager, signIn(answer{400, `{"error":{"code":400,"message":"Invalid email or password"}}`}), kernel.ErrTargetAuth},
		"other bad request": {domain.ProxyNginxManager, signIn(answer{400, "no"}), kernel.ErrTargetWrongService},
		"rate limit":        {domain.ProxyNginxManager, signIn(answer{429, ""}), domain.ErrTooManyAttempts},
		"two factor":        {domain.ProxyNginxManager, signIn(answer{200, `{"requires_2fa":true,"challenge_token":"x"}`}), domain.ErrTwoFactor},
		"no token":          {domain.ProxyNginxManager, signIn(answer{200, `{}`}), kernel.ErrTargetWrongService},
		"server error":      {domain.ProxyNginxManager, signIn(answer{500, ""}), domain.ErrServer},
		"bad gateway":       {domain.ProxyTraefik, traefik(answer{502, ""}), domain.ErrServer},
		"too many requests": {domain.ProxyTraefik, traefik(answer{429, ""}), domain.ErrBusy},
	}
	readers := map[domain.Proxy]interface {
		Snapshot(context.Context, domain.Source) (domain.Snapshot, error)
	}{domain.ProxyTraefik: NewTraefik(http.DefaultClient), domain.ProxyNginxManager: NewNginxManager(http.DefaultClient)}
	for name, tc := range cases {
		_, err := readers[tc.proxy].Snapshot(context.Background(), serve(t, tc.answers, nil))
		if err == nil || (tc.want != nil && !errors.Is(err, tc.want)) || strings.Contains(err.Error(), "pw") {
			t.Errorf("%s: %v", name, err)
		}
	}
}
