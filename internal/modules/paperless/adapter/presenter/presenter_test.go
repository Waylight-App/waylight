package presenter

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"waylight/internal/modules/paperless/domain"
)

func TestInbox(t *testing.T) {
	out, err := json.Marshal(Inbox(domain.Overview{
		Sources: []domain.SourceStatus{{Name: "Home", Err: errors.New("dial paperless.example.lan")}},
		Documents: []domain.Document{
			{Title: "Invoice", Added: time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC)},
			{Title: "Letter"},
		},
		Count: 2,
	}))
	if err != nil {
		t.Fatal(err)
	}
	body := string(out)
	for _, want := range []string{`"failed":true`, `"added":"2026-01-02T10:00:00Z"`, `"added":""`, `"count":2`} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "dial") {
		t.Errorf("the reason must stay on the server: %s", body)
	}
}

func TestFoundHasNoNulls(t *testing.T) {
	out, err := json.Marshal(Found(domain.Found{}))
	if err != nil || string(out) != `{"documents":[],"failed":[]}` {
		t.Fatalf("%s, %v", out, err)
	}
}
