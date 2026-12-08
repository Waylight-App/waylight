package presenter

import (
	"encoding/json"
	"errors"
	"testing"

	"waylight/internal/modules/reverseproxy/domain"
)

func TestOverviewKeepsTheReasonOnTheServer(t *testing.T) {
	b, err := json.Marshal(Overview(domain.Overview{
		Sources:      []domain.SourceStatus{{Name: "Edge", NoCertificates: true, Err: errors.New("dial proxy.example.lan")}},
		Hosts:        []domain.Host{{Source: "Edge", Name: "web", State: domain.StateError}},
		Certificates: []domain.Certificate{{Source: "Edge", Name: "a.example.lan", Validity: domain.ValidityExpiring, DaysLeft: 3}},
		Total:        1, Errors: 1, Expiring: 1,
	}))
	want := `{"sources":[{"name":"Edge","failed":true,"noCertificates":true}],"hosts":[{"source":"Edge","name":"web","state":"error"}],"total":1,"errors":1,` +
		`"certificates":[{"source":"Edge","name":"a.example.lan","validity":"expiring","daysLeft":3}],"expiring":1}`
	if err != nil || string(b) != want {
		t.Fatalf("%s, %v", b, err)
	}
	empty := `{"sources":[],"hosts":[],"total":0,"errors":0,"certificates":[],"expiring":0}`
	if b, _ := json.Marshal(Overview(domain.Overview{})); string(b) != empty {
		t.Fatalf("empty: %s", b)
	}
}
