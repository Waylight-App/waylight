package presenter

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"waylight/internal/modules/portainer/domain"
)

func TestOverview(t *testing.T) {
	body, err := json.Marshal(Overview(domain.Overview{
		Sources:      []domain.SourceStatus{{Name: "Home", Err: errors.New("dial portainer.internal")}},
		Environments: []domain.Environment{{Name: "local", State: domain.StateOK, Containers: []domain.Container{{Name: "web", State: "dead"}}}, {Name: "off", State: domain.StateDown}},
		Omitted:      4,
	}))
	if err != nil {
		t.Fatal(err)
	}
	got := string(body)
	for _, want := range []string{`"failed":true`, `"health":"none"`, `"needsAttention":true`, `"containers":[]`, `"omittedEnvironments":4`} {
		if !strings.Contains(got, want) {
			t.Errorf("%s missing: %s", want, got)
		}
	}
	if strings.Contains(got, "portainer.internal") {
		t.Errorf("the reason leaked: %s", got)
	}
}
