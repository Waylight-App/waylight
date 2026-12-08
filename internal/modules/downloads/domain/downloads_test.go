package domain

import (
	"errors"
	"testing"
)

func TestNewSource(t *testing.T) {
	cases := map[string]struct {
		client                Client
		url, username, secret string
		ok                    bool
	}{
		"qbittorrent":             {ClientQBittorrent, " http://downloads.example.lan:8080/ ", "admin", "pw", true},
		"sabnzbd without account": {ClientSABnzbd, "https://downloads.example.lan/sabnzbd", "", "key", true},
		"unknown client":          {"transmission", "http://downloads.example.lan", "a", "b", false},
		"no scheme":               {ClientSABnzbd, "downloads.example.lan", "", "key", false},
		"no secret":               {ClientSABnzbd, "http://downloads.example.lan", "", "", false},
		"qbittorrent no user":     {ClientQBittorrent, "http://downloads.example.lan", " ", "pw", false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			s, err := NewSource(tc.client, "", tc.url, tc.username, tc.secret)
			if (err == nil) != tc.ok {
				t.Fatalf("err = %v", err)
			}
			if tc.ok && (s.Name != tc.client.Title() || s.URL[len(s.URL)-1] == '/') {
				t.Fatalf("source: %+v", s)
			}
		})
	}
}

func TestMergeListsActiveDownloadsFirstAndCaps(t *testing.T) {
	queued := make([]Download, MaxDownloads)
	for i := range queued {
		queued[i] = Download{State: StateQueued}
	}
	o := Merge(
		[]Source{{Name: "a"}, {Name: "b"}},
		[]Snapshot{{Downloads: queued}, {Downloads: []Download{{Name: "running", State: StateDownloading}}, Speed: 5}},
		[]error{errors.New("down"), nil})
	if o.Total != MaxDownloads+1 || len(o.Downloads) != MaxDownloads || o.Downloads[0].Name != "running" {
		t.Fatalf("overview: total %d, listed %d, first %+v", o.Total, len(o.Downloads), o.Downloads[0])
	}
	if o.Sources[0].Err == nil || o.Sources[1].Speed != 5 {
		t.Fatalf("sources: %+v", o.Sources)
	}
}
