package domain

import (
	"maps"
	"testing"
	"time"
)

func TestAddressKey(t *testing.T) {
	tests := []struct {
		name, a, b string
		same       bool
	}{
		{"identical", "https://example.org/a", "https://example.org/a", true},
		{"case of scheme and host", "HTTPS://Example.ORG/a", "https://example.org/a", true},
		{"default https port", "https://example.org:443/a", "https://example.org/a", true},
		{"default http port", "http://example.org:80", "http://example.org", true},
		{"default port of an IPv6 host", "http://[::1]:80/a", "http://[::1]/a", true},
		{"trailing slash", "https://example.org/a/", "https://example.org/a", true},
		{"slash of the root", "https://example.org/", "https://example.org", true},
		{"other port", "https://example.org:8443/a", "https://example.org/a", false},
		{"port of the other scheme", "http://example.org:443", "http://example.org", false},
		{"other scheme", "http://example.org", "https://example.org", false},
		{"case of the path", "https://example.org/A", "https://example.org/a", false},
		{"query", "https://example.org/a?x=1", "https://example.org/a?x=2", false},
		{"fragment", "https://example.org/#/one", "https://example.org/#/two", false},
		{"encoded slash", "https://example.org/a%2Fb", "https://example.org/a/b", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := AddressKey(tt.a) == AddressKey(tt.b); got != tt.same {
				t.Errorf("same = %v, want %v (%q, %q)", got, tt.same, AddressKey(tt.a), AddressKey(tt.b))
			}
		})
	}
}

func TestDuplicateAddresses(t *testing.T) {
	mark := func(id, url string) Bookmark { return RestoreBookmark(id, "", id, url, "", nil, time.Time{}) }
	got := DuplicateAddresses([]Bookmark{mark("1", "https://a.example/"), mark("2", "https://A.example"), mark("3", "https://b.example")})
	want := map[string]string{"1": "https://a.example", "2": "https://a.example"}
	if !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
