package gateway

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"waylight/internal/modules/downloads/domain"
	"waylight/internal/modules/downloads/usecase"
	"waylight/internal/shared/kernel"
)

func source(url string) domain.Source {
	return domain.Source{Name: "box", URL: url, Username: "admin", Secret: "pw"}
}

func TestQBittorrentReadsTheQueueWithASession(t *testing.T) {
	// 4.x answers the login with "Ok.", 5.2 and newer with 204.
	logins := map[string]http.HandlerFunc{
		"4.x": func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "Ok.") },
		"5.2": func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) },
	}
	for version, answer := range logins {
		t.Run(version, func(t *testing.T) {
			loggedOut := false
			mux := http.NewServeMux()
			mux.HandleFunc("POST /api/v2/auth/login", func(w http.ResponseWriter, r *http.Request) {
				if r.PostFormValue("password") != "pw" || r.Referer() == "" {
					t.Errorf("login: %v", r.Header)
				}
				http.SetCookie(w, &http.Cookie{Name: "QBT_SID_8080", Value: "s1"})
				answer(w, r)
			})
			mux.HandleFunc("GET /api/v2/torrents/info", func(w http.ResponseWriter, r *http.Request) {
				if c, err := r.Cookie("QBT_SID_8080"); err != nil || c.Value != "s1" {
					w.WriteHeader(http.StatusForbidden)
					return
				}
				_, _ = io.WriteString(w, `[{"name":"image.iso","state":"downloading","progress":0.25,"size":4000,"dlspeed":100,"eta":30},
					{"name":"old.iso","state":"stoppedDL","progress":0.5,"eta":8640000}]`)
			})
			mux.HandleFunc("POST /api/v2/auth/logout", func(_ http.ResponseWriter, r *http.Request) {
				_, err := r.Cookie("QBT_SID_8080")
				loggedOut = err == nil
			})
			srv := httptest.NewServer(mux)
			defer srv.Close()

			snap, err := NewQBittorrent(srv.Client()).Snapshot(context.Background(), source(srv.URL))
			if err != nil {
				t.Fatal(err)
			}
			want := domain.Download{Source: "box", Name: "image.iso", State: domain.StateDownloading,
				Progress: 25, Size: 4000, Speed: 100, TimeLeft: 30 * time.Second}
			if snap.Speed != 100 || len(snap.Downloads) != 2 || snap.Downloads[0] != want || snap.Downloads[1].State != domain.StatePaused {
				t.Fatalf("snapshot: %+v", snap)
			}
			if !loggedOut {
				t.Error("the session was not ended")
			}
		})
	}
}

func TestSABnzbdReadsTheQueue(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RawQuery != "" || r.PostFormValue("apikey") != "pw" || r.PostFormValue("mode") != "queue" {
			t.Errorf("request: %s %v", r.URL, r.PostForm)
		}
		_, _ = io.WriteString(w, `{"queue":{"paused":false,"kbpersec":"2.00","slots":[
			{"filename":"first","status":"Downloading","percentage":"40","mb":"1.5","timeleft":"1:00:01:05"},
			{"filename":"next","status":"Queued","percentage":"0","mb":"10","timeleft":"0:10:00"}]}}`)
	}))
	defer srv.Close()

	snap, err := NewSABnzbd(srv.Client()).Snapshot(context.Background(), source(srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	want := domain.Download{Source: "box", Name: "first", State: domain.StateDownloading, Progress: 40,
		Size: 3 << 19, TimeLeft: 24*time.Hour + time.Minute + 5*time.Second}
	if snap.Speed != 2048 || len(snap.Downloads) != 2 || snap.Downloads[0] != want {
		t.Fatalf("snapshot: %+v", snap)
	}
	if next := snap.Downloads[1]; next.State != domain.StateQueued || next.TimeLeft != 0 {
		t.Fatalf("queued job: %+v", next)
	}
}

func TestSlotStateOfAPausedQueue(t *testing.T) {
	if slotState("Queued", true) != domain.StatePaused || slotState("Downloading", true) != domain.StateDownloading {
		t.Fatal("a paused queue stops waiting jobs only")
	}
}

func TestErrorsNameTheCause(t *testing.T) {
	answer := func(status int, body string) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(status)
			_, _ = io.WriteString(w, body)
		}
	}
	clients := map[domain.Client]func(*http.Client) usecase.Client{
		domain.ClientQBittorrent: func(c *http.Client) usecase.Client { return NewQBittorrent(c) },
		domain.ClientSABnzbd:     func(c *http.Client) usecase.Client { return NewSABnzbd(c) },
	}
	cases := map[string]struct {
		client domain.Client
		answer http.HandlerFunc
		want   error
	}{
		"qb wrong password":     {domain.ClientQBittorrent, answer(200, "Fails."), kernel.ErrTargetAuth},
		"qb 5.2 wrong password": {domain.ClientQBittorrent, answer(401, ""), kernel.ErrTargetAuth},
		"qb banned":             {domain.ClientQBittorrent, answer(403, ""), domain.ErrBanned},
		"qb banned is refused":  {domain.ClientQBittorrent, answer(403, ""), kernel.ErrTargetAuth},
		"qb other page":         {domain.ClientQBittorrent, answer(200, "<html>"), kernel.ErrTargetWrongService},
		"sab wrong key":         {domain.ClientSABnzbd, answer(403, "API Key Incorrect"), kernel.ErrTargetAuth},
		"sab old wrong key":     {domain.ClientSABnzbd, answer(200, `{"status":false,"error":"API Key Incorrect"}`), kernel.ErrTargetAuth},
		"sab host name":         {domain.ClientSABnzbd, answer(403, "Access denied - Hostname verification failed"), domain.ErrHostRefused},
		"sab other service":     {domain.ClientSABnzbd, answer(200, `{}`), kernel.ErrTargetWrongService},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(tc.answer)
			defer srv.Close()
			_, err := clients[tc.client](srv.Client()).Snapshot(context.Background(), source(srv.URL))
			if !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
}

func TestOversizedQueueIsNamed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v2/torrents/info" {
			_, _ = io.WriteString(w, `[{"name":"`+strings.Repeat("a", maxTorrentBytes))
			return
		}
		_, _ = io.WriteString(w, "Ok.")
	}))
	defer srv.Close()
	_, err := NewQBittorrent(srv.Client()).Snapshot(context.Background(), source(srv.URL))
	if !errors.Is(err, domain.ErrQueueTooLarge) {
		t.Fatalf("got %v", err)
	}
}
