package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/net/websocket"

	"waylight/internal/modules/truenas/domain"
	"waylight/internal/shared/kernel"
)

const (
	apiPath = "/api/current"
	// readTimeout bounds connecting, signing in and reading one system.
	readTimeout = 12 * time.Second
	// maxSessionBytes bounds everything read from one connection.
	maxSessionBytes = 8 << 20
	// maxNameRunes and maxTextRunes bound a pool name and an alert text.
	maxNameRunes = 100
	maxTextRunes = 300
)

// Error codes of JSON-RPC and of TrueNAS.
const (
	codeMethodNotFound  = -32601
	codeTooManyCalls    = -32000
	responseTypeSuccess = "SUCCESS"
	// responseTypeRedirect is the answer of a standby node.
	responseTypeRedirect = "REDIRECT"
)

// Dialer opens the TLS connection to address; a fingerprint pins the
// certificate.
type Dialer func(ctx context.Context, address, fingerprint string) (net.Conn, error)

// Client implements usecase.Reader.
type Client struct{ dial Dialer }

// NewClient returns the reader.
func NewClient(dial Dialer) *Client { return &Client{dial: dial} }

type pool struct {
	Name      string `json:"name"`
	Status    string `json:"status"`
	Healthy   bool   `json:"healthy"`
	Warning   bool   `json:"warning"`
	Size      *int64 `json:"size"`
	Allocated *int64 `json:"allocated"`
}

type alert struct {
	Level     string `json:"level"`
	Formatted string `json:"formatted"`
	Class     string `json:"klass"`
	Dismissed bool   `json:"dismissed"`
}

// Snapshot implements usecase.Reader. It signs in with the API key, reads
// the pools and alerts and closes the connection again.
func (c *Client) Snapshot(ctx context.Context, s domain.Source) (domain.Snapshot, error) {
	ctx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	sess, err := c.connect(ctx, s)
	if err != nil {
		return domain.Snapshot{}, err
	}
	defer sess.close()
	if err := sess.signIn(s); err != nil {
		return domain.Snapshot{}, err
	}
	var pools []pool
	options := map[string]any{"select": []string{"name", "status", "healthy", "warning", "size", "allocated"}}
	if err := sess.call("pool.query", &pools, []any{}, options); err != nil {
		return domain.Snapshot{}, err
	}
	var alerts []alert
	if err := sess.call("alert.list", &alerts); err != nil {
		return domain.Snapshot{}, err
	}
	var snap domain.Snapshot
	for _, p := range pools {
		out := domain.Pool{Source: s.Name, Name: shorten(p.Name, maxNameRunes), Status: shorten(p.Status, maxNameRunes),
			State: domain.PoolState(p.Status, p.Healthy, p.Warning)}
		if p.Size != nil && p.Allocated != nil && *p.Size > 0 {
			out.Size, out.Used = *p.Size, *p.Allocated
		}
		snap.Pools = append(snap.Pools, out)
	}
	for _, a := range alerts {
		if a.Dismissed {
			continue
		}
		text := plain(a.Formatted)
		if text == "" {
			text = a.Class
		}
		snap.Alerts = append(snap.Alerts, domain.Alert{Source: s.Name, Severity: domain.SeverityOf(a.Level), Text: shorten(text, maxTextRunes)})
	}
	return snap, nil
}

// session is one signed-in WebSocket connection.
type session struct {
	ctx  context.Context
	ws   *websocket.Conn
	conn *boundedConn
	// messages reads across frames, so a split message is read whole.
	messages *json.Decoder
	lastID   int
	release  func()
}

// boundedConn limits what is read from a connection, the handshake and its
// headers included, and remembers the status line of the handshake, which
// the WebSocket package does not tell.
type boundedConn struct {
	net.Conn
	head []byte
	read int
}

// statusLineBytes covers "HTTP/1.1 503".
const statusLineBytes = 12

// Read implements net.Conn.
func (c *boundedConn) Read(p []byte) (int, error) {
	if c.exceeded() {
		return 0, domain.ErrAnswerTooLarge
	}
	n, err := c.Conn.Read(p)
	c.read += n
	c.head = append(c.head, p[:min(n, statusLineBytes-len(c.head))]...)
	return n, err
}

func (c *boundedConn) exceeded() bool { return c.read > maxSessionBytes }

// status is the HTTP status of the answer, 0 without one.
func (c *boundedConn) status() int {
	_, code, _ := strings.Cut(string(c.head), " ")
	n, _ := strconv.Atoi(code)
	return n
}

func (c *Client) connect(ctx context.Context, s domain.Source) (*session, error) {
	u, err := url.Parse(s.URL)
	// A key must never leave without TLS, whatever the caller checked.
	if err != nil || u.Scheme != "https" {
		return nil, domain.ErrNeedsHTTPS
	}
	port := u.Port()
	if port == "" {
		port = "443"
	}
	cfg, err := websocket.NewConfig("wss://"+u.Host+u.EscapedPath()+apiPath, "https://"+u.Host)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	raw, err := c.dial(ctx, net.JoinHostPort(u.Hostname(), port), s.Fingerprint)
	if err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}
	conn := &boundedConn{Conn: raw}
	// Closing the connection ends any blocked read or write.
	stop := context.AfterFunc(ctx, func() { _ = raw.Close() })
	release := func() { stop(); _ = raw.Close() }
	ws, err := websocket.NewClient(cfg, conn)
	if err != nil {
		release()
		return nil, handshakeError(ctx, conn, err)
	}
	return &session{ctx: ctx, ws: ws, conn: conn, messages: json.NewDecoder(ws), release: release}, nil
}

func handshakeError(ctx context.Context, conn *boundedConn, cause error) error {
	status := conn.status()
	switch {
	case ctx.Err() != nil:
		return ctx.Err()
	case conn.exceeded():
		return domain.ErrAnswerTooLarge
	case status >= http.StatusInternalServerError:
		return fmt.Errorf("%w (%d)", domain.ErrServer, status)
	case status == http.StatusTooManyRequests:
		return domain.ErrBusy
	case status == http.StatusUnauthorized, status == http.StatusForbidden:
		// No key was sent yet; the refusal is kept like one of the key.
		return fmt.Errorf("%w (%d): %w", domain.ErrAccessDenied, status, kernel.ErrTargetAuth)
	case status == http.StatusNotFound:
		return domain.ErrNoAPI
	}
	return fmt.Errorf("%w: %w", kernel.ErrTargetWrongService, cause)
}

func (s *session) close() {
	_ = s.ws.Close()
	s.release()
}

func (s *session) signIn(src domain.Source) error {
	var res struct {
		Type string `json:"response_type"`
	}
	login := map[string]any{"mechanism": "API_KEY_PLAIN", "username": src.Username, "api_key": src.APIKey,
		"login_options": map[string]any{"user_info": false}}
	if err := s.call("auth.login_ex", &res, login); err != nil {
		return err
	}
	switch res.Type {
	case responseTypeSuccess:
		return nil
	case responseTypeRedirect:
		return domain.ErrStandby
	}
	// Wrong, expired and revoked keys, and accounts that need a second step.
	return fmt.Errorf("%w: %w", domain.ErrRefused, kernel.ErrTargetAuth)
}

type request struct {
	Version string `json:"jsonrpc"`
	ID      int    `json:"id"`
	Method  string `json:"method"`
	Params  []any  `json:"params"`
}

type response struct {
	// ID is absent from notifications.
	ID     *int            `json:"id"`
	Result json.RawMessage `json:"result"`
	Error  *rpcError       `json:"error"`
}

type rpcError struct {
	Code int `json:"code"`
	Data struct {
		Name string `json:"errname"`
	} `json:"data"`
}

// call sends one request and waits for its answer.
func (s *session) call(method string, result any, params ...any) error {
	s.lastID++
	if params == nil {
		params = []any{}
	}
	if err := websocket.JSON.Send(s.ws, request{Version: "2.0", ID: s.lastID, Method: method, Params: params}); err != nil {
		return s.broken(err)
	}
	for {
		var res response
		if err := s.messages.Decode(&res); err != nil {
			return s.broken(err)
		}
		switch {
		case res.Error != nil && (res.ID == nil || *res.ID == s.lastID):
			return callError(method, *res.Error)
		case res.ID == nil || *res.ID != s.lastID:
			continue
		}
		if err := json.Unmarshal(res.Result, result); err != nil {
			return fmt.Errorf("%w: %s: %w", kernel.ErrTargetWrongService, method, err)
		}
		return nil
	}
}

// broken classifies a connection that stopped before the answer arrived.
func (s *session) broken(cause error) error {
	var syntax *json.SyntaxError
	var mismatch *json.UnmarshalTypeError
	switch {
	case s.ctx.Err() != nil:
		return s.ctx.Err()
	case s.conn.exceeded():
		return domain.ErrAnswerTooLarge
	case errors.As(cause, &syntax), errors.As(cause, &mismatch):
		return fmt.Errorf("%w: %w", kernel.ErrTargetWrongService, cause)
	}
	return fmt.Errorf("%w (%w)", domain.ErrClosed, cause)
}

// callError names the refusals a person can act on. The reason TrueNAS gives
// is left out, since it may repeat what was sent.
func callError(method string, e rpcError) error {
	switch {
	case e.Data.Name == "EACCES", e.Data.Name == "EPERM", e.Data.Name == "ENOTAUTHENTICATED":
		return fmt.Errorf("%w: %w", domain.ErrPermission, kernel.ErrTargetAuth)
	case e.Data.Name == "EBUSY", e.Code == codeTooManyCalls:
		return domain.ErrBusy
	case e.Code == codeMethodNotFound:
		return domain.ErrNoAPI
	}
	return fmt.Errorf("%w (%s: code %d, %.20q)", domain.ErrUnreadable, method, e.Code, e.Data.Name)
}

// tags are the markup alert texts carry; other angle brackets are part of the
// message, such as in a threshold or an address.
var tags = regexp.MustCompile(`(?i)</?(?:a|b|br|code|em|i|li|ol|p|pre|strong|ul)(?:\s[^<>]*)?/?>`)

// plain removes the markup, entities and line breaks of an alert text.
func plain(text string) string {
	// Tags first, so that escaped brackets stay.
	return strings.Join(strings.Fields(html.UnescapeString(tags.ReplaceAllString(text, " "))), " ")
}

func shorten(text string, limit int) string {
	if utf8.RuneCountInString(text) <= limit {
		return text
	}
	return string([]rune(text)[:limit]) + "…"
}
