package domain

import (
	"errors"
	"fmt"
	"testing"

	"waylight/internal/shared/kernel"
)

func TestNewSource(t *testing.T) {
	for raw, want := range map[string]string{
		"https://portainer.example.lan:9443/":                       "https://portainer.example.lan:9443",
		"https://portainer.example.lan:9443/#!/home":                "https://portainer.example.lan:9443",
		"https://home.example.lan/portainer/#!/1/docker/containers": "https://home.example.lan/portainer",
		"https://api":     "https://api",
		"http://api/api/": "http://api",
		"http://portainer.example.lan:9000/api?x=1":                  "http://portainer.example.lan:9000",
		"https://home.example.lan/portainer/api/#!/2/docker/stacks/": "https://home.example.lan/portainer",
	} {
		if s, err := NewSource("", raw, " t ", ""); err != nil || s.URL != want || s.Token != "t" || s.Name != "Portainer" {
			t.Errorf("%q: %+v, %v", raw, s, err)
		}
	}
	for _, raw := range []string{"", "portainer.example.lan", "ftp://x", "https://admin:secret@portainer.example.lan"} {
		if _, err := NewSource("", raw, "t", ""); err == nil {
			t.Errorf("%q accepted", raw)
		}
	}
}

func TestSourceProblem(t *testing.T) {
	fp := "AB:AB:AB:AB:AB:AB:AB:AB:AB:AB:AB:AB:AB:AB:AB:AB:AB:AB:AB:AB:AB:AB:AB:AB:AB:AB:AB:AB:AB:AB:AB:AB"
	for _, tc := range []struct {
		url, token, fp string
		want           error
	}{
		{"http://p", "t", "", nil},
		{"https://p", "t", fp, nil},
		{"https://p", "", "", ErrTokenMissing},
		{"https://p", "t", "abcd", ErrInvalidFingerprint},
		{"http://p", "t", fp, ErrFingerprintNoTLS},
	} {
		s, err := NewSource("", tc.url, tc.token, tc.fp)
		if err != nil {
			t.Fatal(err)
		}
		got := s.Problem()
		if !errors.Is(got, tc.want) || (tc.want != nil && !errors.Is(got, kernel.ErrTargetAuth)) {
			t.Errorf("%+v: %v", tc, got)
		}
	}
}

func TestNeedsAttention(t *testing.T) {
	for c, want := range map[Container]bool{
		{State: "running", Status: "Up 1 hour (healthy)"}:     false,
		{State: "running", Status: "Up 1 hour (unhealthy)"}:   true,
		{State: "restarting", Status: "Restarting (1)"}:       true,
		{State: "dead", Status: "Dead"}:                       true,
		{State: "exited", Status: "Exited (0) 2 hours ago"}:   false,
		{State: "exited", Status: "Exited (137) 2 hours ago"}: false,
		{State: "exited", Status: "Exited (143) 2 hours ago"}: false,
		{State: "exited", Status: "Exited (1) 2 hours ago"}:   true,
		{State: "created", Status: "Created"}:                 false,
		{State: "paused", Status: "Up 1 hour (Paused)"}:       false,
	} {
		if c.NeedsAttention() != want {
			t.Errorf("%+v: want %v", c, want)
		}
	}
	if (Container{Status: "Up (health: starting)"}).Health() != HealthStarting {
		t.Error("starting")
	}
}

func TestWithContainersCountsAllAndListsTroubledFirst(t *testing.T) {
	all := []Container{{Name: "off", State: "created"}}
	for i := range MaxContainers {
		all = append(all, Container{Name: fmt.Sprintf("web%02d", i), State: "running"})
	}
	all = append(all, Container{Name: "zz", State: "running", Status: "(unhealthy)"})
	e := Environment{}.WithContainers(all)
	if e.State != StateOK || e.Counts != (Counts{Running: MaxContainers + 1, Stopped: 1, Unhealthy: 1}) || e.Problems != 1 {
		t.Fatalf("%+v", e.Counts)
	}
	if len(e.Containers) != MaxContainers || e.Containers[0].Name != "zz" || e.Containers[1].Name != "web00" {
		t.Fatalf("%v", e.Containers[:2])
	}
}

func TestMerge(t *testing.T) {
	o := Merge([]Source{{Name: "a"}, {Name: "b"}}, []Snapshot{
		{Environments: []Environment{{Name: "fine", State: StateOK}, {Name: "kube", State: StateUnsupported}}, Omitted: 2},
		{Environments: []Environment{{Name: "troubled", State: StateOK, Problems: 3}, {Name: "gone", State: StateDown}}},
	}, []error{nil, nil})
	got := ""
	for _, e := range o.Environments {
		got += e.Name + " "
	}
	if got != "gone troubled fine kube " || o.Omitted != 2 || len(o.Sources) != 2 {
		t.Fatalf("%q %+v", got, o)
	}
}
