package domain

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestNewSource(t *testing.T) {
	for raw, want := range map[string]string{
		"http://paperless.example.lan:8000/":                  "http://paperless.example.lan:8000",
		"http://paperless.example.lan:8000/dashboard":         "http://paperless.example.lan:8000",
		"https://example.lan/paperless/documents/12/details":  "https://example.lan/paperless",
		"https://example.lan/paperless/api/":                  "https://example.lan/paperless",
		"http://paperless.example.lan/accounts/login/?next=/": "http://paperless.example.lan",
		"https://example.lan/documents":                       "https://example.lan/documents",
		"http://api:8000":                                     "http://api:8000",
		"http://dashboard/dashboard":                          "http://dashboard",
		"http://[fd00::2]:8000/api/documents/?page=2#top":     "http://[fd00::2]:8000",
	} {
		s, err := NewSource("", raw, " abc ")
		if err != nil || s.URL != want || s.Token != "abc" || s.Name != "Paperless-ngx" {
			t.Errorf("%s: %+v, %v", raw, s, err)
		}
	}
	for _, raw := range []string{"", "paperless.example.lan", "ftp://example.lan", "http://user:pw@example.lan"} {
		if _, err := NewSource("", raw, "abc"); err == nil {
			t.Errorf("%q accepted", raw)
		}
	}
	if _, err := NewSource("", "http://example.lan", " "); err == nil {
		t.Error("empty token accepted")
	}
	if got := (Source{URL: "http://example.lan"}).DocumentURL(7); got != "http://example.lan/documents/7/details" {
		t.Errorf("document: %s", got)
	}
}

func TestMerge(t *testing.T) {
	day := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	docs := make([]Document, MaxListed)
	for i := range docs {
		docs[i] = Document{Title: "old", Added: day}
	}
	down := errors.New("down")
	o := Merge([]Source{{Name: "a"}, {Name: "b"}, {Name: "c"}},
		[]Inbox{{Count: 40, Documents: docs}, {Count: 1, Documents: []Document{{Title: "new", Added: day.Add(time.Hour)}}}, {}},
		[]error{nil, nil, down})
	if o.Count != 41 || len(o.Documents) != MaxListed || o.Documents[0].Title != "new" || !errors.Is(o.Sources[2].Err, down) {
		t.Fatalf("%+v", o)
	}
}

func TestQuery(t *testing.T) {
	if q, ok := Query("  tax  "); !ok || q != "tax" {
		t.Errorf("%q %v", q, ok)
	}
	if _, ok := Query(" ab "); ok {
		t.Error("short query accepted")
	}
	if q, _ := Query(strings.Repeat("ä", MaxQueryRunes+5)); len([]rune(q)) != MaxQueryRunes {
		t.Errorf("not cut: %d", len([]rune(q)))
	}
}
