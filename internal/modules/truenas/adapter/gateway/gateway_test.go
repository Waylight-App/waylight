package gateway

import (
	"context"
	"crypto/tls"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/net/websocket"

	"waylight/internal/modules/truenas/domain"
	"waylight/internal/shared/kernel"
)

type received struct {
	Method string `json:"method"`
	ID     int    `json:"id"`
	Params []any  `json:"params"`
}

// answers maps a method to what follows "id" in its response.
type answers map[string]string

func healthy() answers {
	return answers{
		"auth.login_ex": `"result":{"response_type":"SUCCESS","authenticator":"LEVEL_1"}`,
		"pool.query": `"result":[{"name":"tank","status":"ONLINE","healthy":true,"warning":false,"size":1000,"allocated":400},
			{"name":"old","status":"OFFLINE","healthy":false,"warning":false,"size":null,"allocated":null}]`,
		"alert.list": `"result":[{"level":"CRITICAL","formatted":"Pool old is<br>offline.","klass":"VolumeStatus","dismissed":false,"datetime":{"$date":1}},
			{"level":"INFO","formatted":null,"klass":"Update","dismissed":false},
			{"level":"WARNING","formatted":"seen","dismissed":true}]`,
	}
}

// server speaks the JSON-RPC API over TLS and keeps what it was sent.
func server(t *testing.T, a answers, calls chan<- received) domain.Source {
	t.Helper()
	srv := httptest.NewTLSServer(websocket.Server{Handler: func(ws *websocket.Conn) {
		for {
			var req received
			if websocket.JSON.Receive(ws, &req) != nil {
				return
			}
			if calls != nil {
				calls <- req
			}
			body, ok := a[req.Method]
			if !ok {
				return // closes without an answer
			}
			// A notification before the answer is skipped.
			_ = websocket.Message.Send(ws, `{"jsonrpc":"2.0","method":"collection_update","params":{}}`)
			_ = websocket.Message.Send(ws, `{"jsonrpc":"2.0","id":`+string(rune('0'+req.ID))+`,`+body+`}`)
		}
	}})
	t.Cleanup(srv.Close)
	return domain.Source{Name: "NAS", URL: srv.URL, Username: "monitor", APIKey: "1-secret"}
}

func dial(ctx context.Context, address, _ string) (net.Conn, error) {
	d := tls.Dialer{Config: &tls.Config{InsecureSkipVerify: true}}
	return d.DialContext(ctx, "tcp", address)
}

func TestSnapshot(t *testing.T) {
	calls := make(chan received, 3)
	snap, err := NewClient(dial).Snapshot(context.Background(), server(t, healthy(), calls))
	if err != nil {
		t.Fatal(err)
	}
	login := <-calls
	if p, ok := login.Params[0].(map[string]any); login.Method != "auth.login_ex" || !ok || p["mechanism"] != "API_KEY_PLAIN" ||
		p["username"] != "monitor" || p["api_key"] != "1-secret" {
		t.Fatalf("login: %+v", login)
	}
	want := []domain.Pool{{Source: "NAS", Name: "tank", Status: "ONLINE", State: domain.StateOK, Size: 1000, Used: 400},
		{Source: "NAS", Name: "old", Status: "OFFLINE", State: domain.StateError}}
	if len(snap.Pools) != 2 || snap.Pools[0] != want[0] || snap.Pools[1] != want[1] {
		t.Fatalf("pools: %+v", snap.Pools)
	}
	if len(snap.Alerts) != 2 || snap.Alerts[0] != (domain.Alert{Source: "NAS", Severity: domain.SeverityError, Text: "Pool old is offline."}) ||
		snap.Alerts[1].Text != "Update" {
		t.Fatalf("alerts: %+v", snap.Alerts)
	}
}

func TestPlainKeepsBracketsThatAreNoMarkup(t *testing.T) {
	for in, want := range map[string]string{
		`Pool <b>tank</b> is full.<br/>Free space:<ul><li>&lt; 5 %</li></ul>`: "Pool tank is full. Free space: < 5 %",
		`See <a href="https://example.org">the notes</a> &amp; act.`:          "See the notes & act.",
		"Temperature > 50 and < 60 from <admin@example.lan>.":                 "Temperature > 50 and < 60 from <admin@example.lan>.",
	} {
		if got := plain(in); got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
}

func TestFailures(t *testing.T) {
	login := func(responseType string) answers {
		return answers{"auth.login_ex": `"result":{"response_type":"` + responseType + `"}`}
	}
	failing := func(rpc string) answers {
		a := healthy()
		a["pool.query"] = `"error":` + rpc
		return a
	}
	huge := healthy()
	huge["alert.list"] = `"result":[{"formatted":"` + strings.Repeat("x", 2*maxSessionBytes) + `"}]`
	odd := healthy()
	odd["pool.query"] = `"result":"no list"`
	cases := map[string]struct {
		a    answers
		want []error
	}{
		"wrong key":   {login("AUTH_ERR"), []error{domain.ErrRefused, kernel.ErrTargetAuth}},
		"revoked key": {login("EXPIRED"), []error{domain.ErrRefused, kernel.ErrTargetAuth}},
		"standby":     {login("REDIRECT"), []error{domain.ErrStandby}},
		"no role":     {failing(`{"code":-32001,"data":{"errname":"EACCES","reason":"x"}}`), []error{domain.ErrPermission, kernel.ErrTargetAuth}},
		"rate limit":  {failing(`{"code":-32001,"data":{"errname":"EBUSY"}}`), []error{domain.ErrBusy}},
		"call error":  {failing(`{"code":-32001,"data":{"errname":"EFAULT"}}`), []error{domain.ErrUnreadable}},
		"old API":     {answers{"auth.login_ex": `"error":{"code":-32601}`}, []error{domain.ErrNoAPI}},
		"closed":      {answers{}, []error{domain.ErrClosed}},
		"too large":   {huge, []error{domain.ErrAnswerTooLarge}},
		"odd answer":  {odd, []error{kernel.ErrTargetWrongService}},
	}
	for name, c := range cases {
		_, err := NewClient(dial).Snapshot(context.Background(), server(t, c.a, nil))
		for _, want := range c.want {
			if !errors.Is(err, want) {
				t.Errorf("%s: %v", name, err)
			}
		}
		if err != nil && strings.Contains(err.Error(), "secret") {
			t.Errorf("%s leaks the key: %v", name, err)
		}
	}
}

func TestRefusedUpgrades(t *testing.T) {
	for status, want := range map[int]error{
		http.StatusInternalServerError: domain.ErrServer, http.StatusBadGateway: domain.ErrServer,
		http.StatusTooManyRequests: domain.ErrBusy, http.StatusUnauthorized: domain.ErrAccessDenied, http.StatusForbidden: domain.ErrAccessDenied,
		http.StatusNotFound: domain.ErrNoAPI, http.StatusOK: kernel.ErrTargetWrongService,
	} {
		srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/nas/api/current" {
				t.Errorf("path: %s", r.URL.Path)
			}
			w.WriteHeader(status)
		}))
		_, err := NewClient(dial).Snapshot(context.Background(), domain.Source{URL: srv.URL + "/nas", Username: "a", APIKey: "b"})
		// A denial is backed off like a refused key.
		if !errors.Is(err, want) || errors.Is(want, domain.ErrAccessDenied) != errors.Is(err, kernel.ErrTargetAuth) {
			t.Errorf("%d: %v", status, err)
		}
		srv.Close()
	}
}

func TestEndlessHeadersAreCutOff(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-Padding", strings.Repeat("x", 2*maxSessionBytes))
		w.WriteHeader(http.StatusSwitchingProtocols)
	}))
	defer srv.Close()
	_, err := NewClient(dial).Snapshot(context.Background(), domain.Source{URL: srv.URL, Username: "a", APIKey: "b"})
	if !errors.Is(err, domain.ErrAnswerTooLarge) {
		t.Fatalf("err = %v", err)
	}
}

func TestNothingIsSentWithoutTLS(t *testing.T) {
	c := NewClient(func(context.Context, string, string) (net.Conn, error) {
		t.Error("dialled")
		return nil, io.EOF
	})
	_, err := c.Snapshot(context.Background(), domain.Source{URL: "http://nas.example.lan", Username: "a", APIKey: "b"})
	if !errors.Is(err, domain.ErrNeedsHTTPS) {
		t.Fatalf("err = %v", err)
	}
}

func TestASilentSystemTimesOut(t *testing.T) {
	srv := httptest.NewTLSServer(websocket.Server{Handler: func(ws *websocket.Conn) {
		_, _ = io.Copy(io.Discard, ws)
	}})
	t.Cleanup(srv.Close)
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	_, err := NewClient(dial).Snapshot(ctx, domain.Source{URL: srv.URL, Username: "a", APIKey: "b"})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v", err)
	}
}
