package gateway

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"waylight/internal/modules/portainer/domain"
	"waylight/internal/shared/kernel"
)

const token = "ptr_token"

func read(t *testing.T, h http.HandlerFunc) (domain.Snapshot, error) {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return NewClient(srv.Client(), nil).Snapshot(context.Background(), domain.Source{Name: "Home", URL: srv.URL, Token: token})
}

func answer(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}
}

func TestSnapshot(t *testing.T) {
	answers := map[string]string{
		"/api/endpoints": `[
			{"Id":1,"Name":"local","Type":1,"Status":1},
			{"Id":2,"Name":"broken","Type":2,"Status":1},
			{"Id":3,"Name":"off","Type":2,"Status":2},
			{"Id":4,"Name":"edge","Type":4,"Heartbeat":true,"Snapshots":[{"RunningContainerCount":3,"StoppedContainerCount":1,"UnhealthyContainerCount":1}]},
			{"Id":5,"Name":"edge-off","Type":4,"Status":1},
			{"Id":6,"Name":"edge-new","Type":4,"Heartbeat":true},
			{"Id":7,"Name":"kube","Type":5,"Status":1},
			{"Id":8,"Name":"edge-kube","Type":7,"Heartbeat":true}]`,
		"/api/endpoints/1/docker/containers/json": `[{"Id":"abc","Names":["/web"],"State":"running","Status":"Up 1 hour"},
			{"Id":"def","State":"dead","Status":"` + strings.Repeat("x", maxNameRunes+1) + `"}]`,
	}
	snap, err := read(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get(apiKeyHeader) != token || strings.Contains(r.URL.String(), token) {
			t.Errorf("token not sent as header only: %s", r.URL)
		}
		if r.URL.Path == "/api/endpoints" {
			if r.URL.Query().Get("limit") != "20" {
				t.Errorf("query: %s", r.URL.RawQuery)
			}
			w.Header().Set("X-Total-Count", "11")
		}
		body, ok := answers[r.URL.Path]
		if !ok {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		_, _ = io.WriteString(w, body)
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []domain.State{domain.StateOK, domain.StateUnreadable, domain.StateDown, domain.StateOK, domain.StateDown,
		domain.StateNoData, domain.StateUnsupported, domain.StateUnsupported}
	for i, e := range snap.Environments {
		if e.State != want[i] || e.Source != "Home" {
			t.Errorf("%s: %s, want %s", e.Name, e.State, want[i])
		}
	}
	if snap.Environments[1].Err == nil || snap.Environments[5].Err != nil {
		t.Errorf("errors: %v, %v", snap.Environments[1].Err, snap.Environments[5].Err)
	}
	local, edge := snap.Environments[0], snap.Environments[3]
	if snap.Omitted != 3 || local.Counts.Running != 1 || local.Containers[0].Name != "def" || len([]rune(local.Containers[0].Status)) != maxNameRunes+1 {
		t.Errorf("local: %d %+v", snap.Omitted, local)
	}
	if !edge.CountsOnly || edge.Counts != (domain.Counts{Running: 3, Stopped: 1, Unhealthy: 1}) || edge.Problems != 1 {
		t.Errorf("edge: %+v", edge)
	}
}

func TestFailures(t *testing.T) {
	refusal := `{"message":"Invalid JWT token","details":"Unauthorized"}`
	for name, tc := range map[string]struct {
		h       http.HandlerFunc
		want    error
		refused bool
	}{
		"token":      {answer(http.StatusUnauthorized, refusal), domain.ErrRefused, true},
		"permission": {answer(http.StatusForbidden, refusal), domain.ErrPermission, true},
		"proxy 401":  {answer(http.StatusUnauthorized, "<html>"), domain.ErrAccessDenied, true},
		"proxy 403":  {answer(http.StatusForbidden, ""), domain.ErrAccessDenied, true},
		"server":     {answer(http.StatusBadGateway, ""), domain.ErrServer, false},
		"busy":       {answer(http.StatusTooManyRequests, ""), domain.ErrBusy, false},
		"redirect":   {answer(http.StatusTemporaryRedirect, ""), domain.ErrRedirect, false},
		"https port": {answer(http.StatusBadRequest, ""), domain.ErrNeedsHTTPS, false},
		"other":      {answer(http.StatusConflict, ""), domain.ErrUnreadable, false},
		"missing":    {answer(http.StatusNotFound, ""), kernel.ErrTargetWrongService, false},
		"html":       {answer(http.StatusOK, "<html>"), kernel.ErrTargetWrongService, false},
		"object":     {answer(http.StatusOK, "{}"), kernel.ErrTargetWrongService, false},
		"cut off":    {answer(http.StatusOK, `[{"Id":1`), domain.ErrUnreadable, false},
		"huge":       {answer(http.StatusOK, `["`+strings.Repeat("x", maxResponseBytes)+`"]`), domain.ErrAnswerTooLarge, false},
	} {
		_, err := read(t, tc.h)
		if !errors.Is(err, tc.want) || errors.Is(err, kernel.ErrTargetAuth) != tc.refused {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestHTTPSAgainstThePlainPort(t *testing.T) {
	srv := httptest.NewServer(answer(http.StatusOK, "[]"))
	defer srv.Close()
	s := domain.Source{URL: strings.Replace(srv.URL, "http://", "https://", 1), Token: token}
	if err := NewClient(http.DefaultClient, nil).Check(context.Background(), s); !errors.Is(err, domain.ErrNoTLS) {
		t.Errorf("%v", err)
	}
}

func TestAFingerprintUsesAPinnedClient(t *testing.T) {
	srv := httptest.NewTLSServer(answer(http.StatusOK, "[]"))
	defer srv.Close()
	built := 0
	c := NewClient(http.DefaultClient, func(string) *http.Client { built++; return srv.Client() })
	s := domain.Source{URL: srv.URL, Token: token, Fingerprint: "ab"}
	for range 2 {
		if err := c.Check(context.Background(), s); err != nil {
			t.Fatal(err)
		}
	}
	if built != 1 {
		t.Errorf("built %d clients", built)
	}
	// Without a fingerprint the certificate has to verify.
	s.Fingerprint = ""
	if err := c.Check(context.Background(), s); err == nil {
		t.Error("an unknown certificate was accepted")
	}
}
