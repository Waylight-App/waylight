package presenter

import (
	"encoding/json"
	"errors"
	"testing"

	"waylight/internal/modules/uptimekuma/domain"
)

func TestMonitorsKeepsTheReasonOnTheServer(t *testing.T) {
	b, err := json.Marshal(Monitors(domain.Overview{
		Sources:  []domain.SourceStatus{{Name: "Home", Err: errors.New("dial status.example.lan")}},
		Monitors: []domain.Monitor{{Source: "Home", Name: "NAS", State: domain.StateDown}},
		Total:    1, Down: 1,
	}))
	want := `{"sources":[{"name":"Home","failed":true}],"monitors":[{"source":"Home","name":"NAS","state":"down"}],"total":1,"down":1}`
	if err != nil || string(b) != want {
		t.Fatalf("%s, %v", b, err)
	}
	if b, _ := json.Marshal(Monitors(domain.Overview{})); string(b) != `{"sources":[],"monitors":[],"total":0,"down":0}` {
		t.Fatalf("empty: %s", b)
	}
}
