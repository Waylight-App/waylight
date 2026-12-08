package demo

import (
	"bufio"
	"context"
	"encoding/json"
	"net"
	"net/http"

	"golang.org/x/net/websocket"
)

// TrueNASURL is the TrueNAS of the showcase.
const TrueNASURL = "https://truenas.demo.invalid"

const gibibyte = int64(1) << 30

// DialTrueNAS answers like TrueNAS over an in-memory connection: its API is
// a WebSocket, which Transport cannot serve.
func DialTrueNAS(context.Context, string, string) (net.Conn, error) {
	client, server := net.Pipe()
	go serveTrueNAS(server)
	return client, nil
}

func serveTrueNAS(conn net.Conn) {
	defer conn.Close()
	buffered := bufio.NewReadWriter(bufio.NewReader(conn), bufio.NewWriter(conn))
	req, err := http.ReadRequest(buffered.Reader)
	if err != nil {
		return
	}
	websocket.Server{Handler: answerTrueNAS}.ServeHTTP(hijacked{conn, buffered}, req)
}

// hijacked hands the connection to the WebSocket server.
type hijacked struct {
	conn     net.Conn
	buffered *bufio.ReadWriter
}

// Header, Write and WriteHeader are not used once the connection is taken.
func (h hijacked) Header() http.Header         { return http.Header{} }
func (h hijacked) Write(p []byte) (int, error) { return h.buffered.Write(p) }
func (h hijacked) WriteHeader(int)             {}

// Hijack implements http.Hijacker.
func (h hijacked) Hijack() (net.Conn, *bufio.ReadWriter, error) { return h.conn, h.buffered, nil }

func answerTrueNAS(ws *websocket.Conn) {
	pool := func(name, status string, size, used int64) map[string]any {
		return map[string]any{"name": name, "status": status, "healthy": status == "ONLINE", "warning": false,
			"size": size * gibibyte, "allocated": used * gibibyte}
	}
	results := map[string]any{
		"auth.login_ex": map[string]any{"response_type": "SUCCESS"},
		"pool.query":    []any{pool("tank", "ONLINE", 16384, 9820), pool("backup", "DEGRADED", 8192, 6900)},
		"alert.list": []any{
			map[string]any{"level": "CRITICAL", "formatted": "Pool backup is degraded: one drive has failed.", "dismissed": false},
			map[string]any{"level": "INFO", "formatted": "An update is available.", "dismissed": false},
		},
	}
	for {
		var req struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
		}
		if websocket.JSON.Receive(ws, &req) != nil {
			return
		}
		if websocket.JSON.Send(ws, map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": results[req.Method]}) != nil {
			return
		}
	}
}
