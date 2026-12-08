package domain

import (
	"errors"
	"fmt"
	"testing"
)

func TestNewSource(t *testing.T) {
	s, err := NewSource("", " http://status.example.lan:3001/ ", " uk1_key ")
	if err != nil || s != (Source{Name: "Uptime Kuma", URL: "http://status.example.lan:3001", APIKey: "uk1_key"}) {
		t.Fatalf("%+v, %v", s, err)
	}
	for _, tc := range [][2]string{{"status.example.lan", "k"}, {"ftp://status.example.lan", "k"}, {"http://status.example.lan", " "}} {
		if _, err := NewSource("", tc[0], tc[1]); err == nil {
			t.Errorf("%v accepted", tc)
		}
	}
}

func TestMergeListsDownMonitorsFirstAndCountsAll(t *testing.T) {
	var many []Monitor
	for i := range MaxListed {
		many = append(many, Monitor{Name: fmt.Sprint(i), State: StateUp})
	}
	o := Merge(
		[]Source{{Name: "a"}, {Name: "b"}, {Name: "c"}},
		[][]Monitor{many, {{Name: "web", State: StateDown}, {Name: "Mail", State: StateDown}, {Name: "x", State: StatePending}}, nil},
		[]error{nil, nil, errors.New("down")},
	)
	if o.Total != MaxListed+3 || o.Down != 2 || len(o.Monitors) != MaxListed || o.Sources[2].Err == nil {
		t.Fatalf("%+v", o)
	}
	if o.Monitors[0].Name != "Mail" || o.Monitors[1].Name != "web" || o.Monitors[2].State != StatePending {
		t.Fatalf("order: %+v", o.Monitors[:3])
	}
}
