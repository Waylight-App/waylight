package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"waylight/internal/modules/portainer/domain"
	"waylight/internal/shared/kernel"
)

const (
	// readTimeout bounds reading one Portainer; environmentTimeout keeps one
	// slow environment from using it up.
	readTimeout        = 12 * time.Second
	environmentTimeout = 8 * time.Second
	// maxResponseBytes bounds one answer.
	maxResponseBytes = 4 << 20
	// maxNameRunes bounds a name or status text.
	maxNameRunes = 100
	apiKeyHeader = "X-API-Key" //nolint:gosec // the name of the header, not a key
)

// Environment types and states of the Portainer API.
const (
	typeDocker      = 1
	typeAgentDocker = 2
	typeEdgeDocker  = 4
	typeEdgeKube    = 7
	statusDown      = 2
)

// PinnedClientFactory returns an HTTP client that accepts exactly the server
// certificate with the given SHA-256 fingerprint.
type PinnedClientFactory func(fingerprint string) *http.Client

// Client implements usecase.Reader.
type Client struct {
	plain  *http.Client
	pinned PinnedClientFactory
	mu     sync.Mutex
	// byFingerprint keeps one pinned client per fingerprint, so connections
	// are reused.
	byFingerprint map[string]*http.Client
}

// NewClient returns the reader.
func NewClient(plain *http.Client, pinned PinnedClientFactory) *Client {
	return &Client{plain: plain, pinned: pinned, byFingerprint: map[string]*http.Client{}}
}

type environment struct {
	ID     int    `json:"Id"`
	Name   string `json:"Name"`
	Type   int    `json:"Type"`
	Status int    `json:"Status"`
	// Heartbeat says whether an edge agent checked in lately.
	Heartbeat bool `json:"Heartbeat"`
	Snapshots []struct {
		Running   int `json:"RunningContainerCount"`
		Stopped   int `json:"StoppedContainerCount"`
		Unhealthy int `json:"UnhealthyContainerCount"`
	} `json:"Snapshots"`
}

type container struct {
	ID     string   `json:"Id"`
	Names  []string `json:"Names"`
	State  string   `json:"State"`
	Status string   `json:"Status"`
}

// Check implements usecase.Reader.
func (c *Client) Check(ctx context.Context, s domain.Source) error {
	ctx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	_, _, err := c.environments(ctx, s)
	return err
}

// Snapshot implements usecase.Reader. The containers of the environments are
// read in parallel; one that fails is marked and does not hide the others.
func (c *Client) Snapshot(ctx context.Context, s domain.Source) (domain.Snapshot, error) {
	ctx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	envs, total, err := c.environments(ctx, s)
	if err != nil {
		return domain.Snapshot{}, err
	}
	snap := domain.Snapshot{Environments: make([]domain.Environment, len(envs)), Omitted: total - len(envs)}
	var wg sync.WaitGroup
	for i, e := range envs {
		wg.Go(func() { snap.Environments[i] = c.environment(ctx, s, e) })
	}
	wg.Wait()
	return snap, nil
}

// environments lists the first environments by name and counts all of them.
func (c *Client) environments(ctx context.Context, s domain.Source) ([]environment, int, error) {
	path := fmt.Sprintf("/api/endpoints?start=1&limit=%d&sort=Name&order=asc", domain.MaxEnvironments)
	var envs []environment
	header, err := c.get(ctx, s, path, &envs)
	if err != nil {
		return nil, 0, err
	}
	envs = envs[:min(len(envs), domain.MaxEnvironments)]
	// Without the header, what was listed is all that is known.
	total, _ := strconv.Atoi(header.Get("X-Total-Count"))
	return envs, max(total, len(envs)), nil
}

// environment reads what is known about e. Edge environments are not asked
// for their containers: that would open a tunnel to them and keep it open.
func (c *Client) environment(ctx context.Context, s domain.Source, e environment) domain.Environment {
	out := domain.Environment{Source: s.Name, Name: shorten(e.Name), State: domain.StateNoData}
	switch {
	case e.Type == typeEdgeDocker || e.Type == typeEdgeKube:
		switch {
		case !e.Heartbeat:
			out.State = domain.StateDown
		case e.Type == typeEdgeKube:
			out.State = domain.StateUnsupported
		case len(e.Snapshots) > 0:
			snap := e.Snapshots[0]
			out = out.WithCounts(domain.Counts{Running: snap.Running, Stopped: snap.Stopped, Unhealthy: snap.Unhealthy})
		}
	case e.Status == statusDown:
		out.State = domain.StateDown
	case e.Type != typeDocker && e.Type != typeAgentDocker:
		out.State = domain.StateUnsupported
	default:
		ctx, cancel := context.WithTimeout(ctx, environmentTimeout)
		defer cancel()
		var list []container
		if _, err := c.get(ctx, s, fmt.Sprintf("/api/endpoints/%d/docker/containers/json?all=1", e.ID), &list); err != nil {
			out.State, out.Err = domain.StateUnreadable, err
		} else {
			out = out.WithContainers(containers(list))
		}
	}
	return out
}

func containers(list []container) []domain.Container {
	out := make([]domain.Container, 0, len(list))
	for _, c := range list {
		name := c.ID
		if len(c.Names) > 0 {
			name = strings.TrimPrefix(c.Names[0], "/")
		}
		out = append(out, domain.Container{Name: shorten(name), State: shorten(c.State), Status: shorten(c.Status)})
	}
	return out
}

func (c *Client) clientFor(s domain.Source) *http.Client {
	if s.Fingerprint == "" {
		return c.plain
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	client, ok := c.byFingerprint[s.Fingerprint]
	if !ok {
		client = c.pinned(s.Fingerprint)
		c.byFingerprint[s.Fingerprint] = client
	}
	return client
}

// get reads one JSON answer. The token goes in a header, never the address.
func (c *Client) get(ctx context.Context, s domain.Source, path string, dst any) (http.Header, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.URL+path, nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set(apiKeyHeader, s.Token)
	res, err := c.clientFor(s).Do(req)
	if errors.Is(err, http.ErrSchemeMismatch) {
		return nil, domain.ErrNoTLS
	}
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, statusError(res)
	}
	// One byte more tells a cut-off answer from one that is not JSON.
	limited := &io.LimitedReader{R: res.Body, N: maxResponseBytes + 1}
	if err := json.NewDecoder(limited).Decode(dst); err != nil {
		return nil, decodeError(limited, err)
	}
	return res.Header, nil
}

func decodeError(limited *io.LimitedReader, cause error) error {
	var syntax *json.SyntaxError
	var mismatch *json.UnmarshalTypeError
	switch {
	case limited.N <= 0:
		return domain.ErrAnswerTooLarge
	case errors.As(cause, &syntax), errors.As(cause, &mismatch):
		return fmt.Errorf("%w: %w", kernel.ErrTargetWrongService, cause)
	}
	return fmt.Errorf("%w (%w)", domain.ErrUnreadable, cause)
}

// statusError classifies an answer other than the expected one.
func statusError(res *http.Response) error {
	status := res.StatusCode
	switch {
	case status >= http.StatusInternalServerError:
		return fmt.Errorf("%w (%s)", domain.ErrServer, res.Status)
	case status == http.StatusTooManyRequests:
		return domain.ErrBusy
	case status == http.StatusUnauthorized, status == http.StatusForbidden:
		problem := domain.ErrAccessDenied
		switch {
		case !fromPortainer(res):
		case status == http.StatusUnauthorized:
			problem = domain.ErrRefused
		default:
			problem = domain.ErrPermission
		}
		return fmt.Errorf("%w (%s): %w", problem, res.Status, kernel.ErrTargetAuth)
	case status >= http.StatusMultipleChoices && status < http.StatusBadRequest:
		return domain.ErrRedirect
	// Portainer's https port answers plain http this way.
	case status == http.StatusBadRequest && res.Request != nil && res.Request.URL.Scheme == "http":
		return domain.ErrNeedsHTTPS
	case status == http.StatusNotFound:
		return fmt.Errorf("%w: %s", kernel.ErrTargetWrongService, res.Status)
	}
	return fmt.Errorf("%w (%s)", domain.ErrUnreadable, res.Status)
}

// maxErrorBytes bounds the body of a refusal that is looked at.
const maxErrorBytes = 4 << 10

// fromPortainer tells a refusal of Portainer, a JSON object with a message,
// from one of something in front of it.
func fromPortainer(res *http.Response) bool {
	var body struct {
		Message string `json:"message"`
	}
	return json.NewDecoder(io.LimitReader(res.Body, maxErrorBytes)).Decode(&body) == nil && body.Message != ""
}

func shorten(text string) string {
	if utf8.RuneCountInString(text) <= maxNameRunes {
		return text
	}
	return string([]rune(text)[:maxNameRunes]) + "…"
}
