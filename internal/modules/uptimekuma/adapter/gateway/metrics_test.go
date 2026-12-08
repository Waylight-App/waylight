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

	"waylight/internal/modules/uptimekuma/domain"
	"waylight/internal/shared/kernel"
)

const header = "# HELP monitor_status Monitor Status (1 = UP, 0= DOWN, 2= PENDING, 3= MAINTENANCE)\n# TYPE monitor_status gauge\n"

func read(t *testing.T, status int, body string) ([]domain.Monitor, error) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, key, ok := r.BasicAuth(); !ok || key != "uk1_key" || r.URL.Path != "/kuma/metrics" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	return NewMetrics(srv.Client()).Monitors(context.Background(), domain.Source{Name: "Home", URL: srv.URL + "/kuma", APIKey: "uk1_key"})
}

func TestMonitorsReadsNamesAndStates(t *testing.T) {
	got, err := read(t, http.StatusOK, header+
		`monitor_status{monitor_id="1",monitor_name="Web \"main\" {a,b}",monitor_type="http",monitor_url="https://example.lan/?a=1} 2"} 0
monitor_status{monitor_name="NAS",monitor_type="ping"} 1 1700000000
monitor_status{monitor_name="Retry",monitor_type="ping"} 2
monitor_status{monitor_name="Work",monitor_type="ping"} 3
monitor_status{monitor_name="Everything",monitor_type="group"} 0
monitor_status{monitor_name="Odd",monitor_type="ping"} 9
monitor_status{monitor_name="Broken
monitor_status{monitor_name="Cut"}
monitor_response_time{monitor_name="NAS"} 4
`)
	want := []domain.Monitor{
		{Source: "Home", Name: `Web "main" {a,b}`, State: domain.StateDown},
		{Source: "Home", Name: "NAS", State: domain.StateUp},
		{Source: "Home", Name: "Retry", State: domain.StatePending},
		{Source: "Home", Name: "Work", State: domain.StateMaintenance},
	}
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("%v, %v", got, err)
	}
}

func TestMonitorsOfAnEmptyInstance(t *testing.T) {
	if got, err := read(t, http.StatusOK, header); err != nil || len(got) != 0 {
		t.Fatalf("%v, %v", got, err)
	}
}

func TestMonitorsShortensLongNames(t *testing.T) {
	got, err := read(t, http.StatusOK, header+`monitor_status{monitor_name="`+strings.Repeat("ä", maxNameRunes+1)+`"} 1`+"\n")
	if err != nil || got[0].Name != strings.Repeat("ä", maxNameRunes)+"…" {
		t.Fatalf("%v, %v", got, err)
	}
}

func TestMonitorsClassifiesFailures(t *testing.T) {
	cases := map[string]struct {
		status int
		body   string
		want   error
	}{
		"refused":          {http.StatusUnauthorized, "", kernel.ErrTargetAuth},
		"no endpoint":      {http.StatusNotFound, "", kernel.ErrTargetWrongService},
		"web page":         {http.StatusOK, "<html></html>", kernel.ErrTargetWrongService},
		"other exporter":   {http.StatusOK, "# TYPE up gauge\nup 1\n", kernel.ErrTargetWrongService},
		"endless line":     {http.StatusOK, header + strings.Repeat("a", maxLineBytes+1), domain.ErrAnswerTooLarge},
		"too large answer": {http.StatusOK, header + strings.Repeat("x 1\n", maxResponseBytes/4+1), domain.ErrAnswerTooLarge},
	}
	for name, tc := range cases {
		if _, err := read(t, tc.status, tc.body); !errors.Is(err, tc.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := read(t, http.StatusBadGateway, ""); err == nil {
		t.Error("a bad gateway is a failure")
	}
}
