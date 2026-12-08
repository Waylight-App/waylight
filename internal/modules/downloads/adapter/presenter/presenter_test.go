package presenter

import (
	"encoding/json"
	"testing"
	"time"

	"waylight/internal/modules/downloads/domain"
)

func TestQueue(t *testing.T) {
	b, err := json.Marshal(Queue(domain.Overview{}))
	if err != nil || string(b) != `{"sources":[],"downloads":[],"total":0}` {
		t.Fatalf("empty: %s, %v", b, err)
	}
	d := Queue(domain.Overview{Downloads: []domain.Download{{State: domain.StateDownloading, Progress: 99.9, TimeLeft: 90 * time.Second}}}).Downloads[0]
	if d.Progress != 99 || d.TimeLeftSeconds != 90 || d.State != "downloading" {
		t.Fatalf("download: %+v", d)
	}
}
