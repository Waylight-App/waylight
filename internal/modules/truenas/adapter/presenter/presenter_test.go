package presenter

import (
	"encoding/json"
	"errors"
	"testing"

	"waylight/internal/modules/truenas/domain"
)

func TestOverviewKeepsTheReasonOnTheServer(t *testing.T) {
	b, err := json.Marshal(Overview(domain.Overview{
		Sources:   []domain.SourceStatus{{Name: "NAS", Err: errors.New("dial nas.example.lan")}},
		Pools:     []domain.Pool{{Source: "NAS", Name: "tank", Status: "ONLINE", State: domain.StateOK, Size: 2, Used: 1}},
		Alerts:    []domain.Alert{{Source: "NAS", Severity: domain.SeverityInfo, Text: "Update available."}},
		PoolTotal: 1, AlertTotal: 1,
	}))
	want := `{"sources":[{"name":"NAS","failed":true}],"pools":[{"source":"NAS","name":"tank","status":"ONLINE","state":"ok","sizeBytes":2,"usedBytes":1}],` +
		`"poolTotal":1,"troubled":0,"alerts":[{"source":"NAS","severity":"info","text":"Update available."}],"alertTotal":1}`
	if err != nil || string(b) != want {
		t.Fatalf("%s, %v", b, err)
	}
	empty := `{"sources":[],"pools":[],"poolTotal":0,"troubled":0,"alerts":[],"alertTotal":0}`
	if b, _ := json.Marshal(Overview(domain.Overview{})); string(b) != empty {
		t.Fatalf("empty: %s", b)
	}
}
