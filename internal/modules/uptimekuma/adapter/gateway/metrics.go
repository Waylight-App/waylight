package gateway

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"unicode/utf8"

	"waylight/internal/modules/uptimekuma/domain"
	"waylight/internal/shared/kernel"
)

const (
	// maxResponseBytes bounds an answer; a monitor takes a few kilobytes,
	// so a few thousand stay below it.
	maxResponseBytes = 16 << 20
	// maxLineBytes bounds one sample, whose labels hold the monitor's
	// address and tags.
	maxLineBytes = 256 << 10
	// maxNameRunes bounds a monitor name; longer ones do not fit anywhere.
	maxNameRunes = 100
)

const (
	statusMetric = "monitor_status"
	// groupType marks a group, which is down whenever one of its monitors
	// is and would count the same outage twice.
	groupType = "group"
)

// states maps the sample values of monitor_status.
var states = map[string]domain.State{
	"0": domain.StateDown,
	"1": domain.StateUp,
	"2": domain.StatePending,
	"3": domain.StateMaintenance,
}

// Metrics reads monitors from the /metrics endpoint.
type Metrics struct{ http *http.Client }

// NewMetrics returns the reader.
func NewMetrics(client *http.Client) *Metrics { return &Metrics{http: client} }

// Monitors implements usecase.Reader.
func (c *Metrics) Monitors(ctx context.Context, s domain.Source) ([]domain.Monitor, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.URL+"/metrics", nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	// Uptime Kuma takes the key as the password and ignores the user name.
	req.SetBasicAuth("", s.APIKey)
	res, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusOK:
		return parse(res.Body, s.Name)
	case http.StatusUnauthorized, http.StatusForbidden:
		return nil, fmt.Errorf("%w (%s)", kernel.ErrTargetAuth, res.Status)
	case http.StatusNotFound:
		return nil, fmt.Errorf("%w: %s", kernel.ErrTargetWrongService, res.Status)
	}
	return nil, fmt.Errorf("unexpected answer: %s", res.Status)
}

// parse picks the monitor states out of the Prometheus text format.
func parse(r io.Reader, source string) ([]domain.Monitor, error) {
	// One byte more tells a cut-off answer from a complete one.
	body := &io.LimitedReader{R: r, N: maxResponseBytes + 1}
	lines := bufio.NewScanner(body)
	lines.Buffer(nil, maxLineBytes)
	var out []domain.Monitor
	declared := false
	for lines.Scan() {
		line := lines.Text()
		if strings.HasPrefix(line, "# TYPE "+statusMetric+" ") {
			declared = true
			continue
		}
		rest, ok := strings.CutPrefix(line, statusMetric+"{")
		if !ok {
			continue
		}
		labels, value, ok := sample(rest)
		state, known := states[value]
		if !ok || !known || labels["monitor_type"] == groupType {
			continue
		}
		out = append(out, domain.Monitor{Source: source, Name: shorten(labels["monitor_name"]), State: state})
	}
	switch err := lines.Err(); {
	case errors.Is(err, bufio.ErrTooLong) || body.N <= 0:
		return nil, domain.ErrAnswerTooLarge
	case err != nil:
		return nil, fmt.Errorf("read metrics: %w", err)
	case !declared:
		// Uptime Kuma declares the metric even without a single monitor.
		return nil, fmt.Errorf("%w: no %s in the answer", kernel.ErrTargetWrongService, statusMetric)
	}
	return out, nil
}

// sample reads `name="value",…} number`, the part of a line after the brace.
func sample(s string) (labels map[string]string, value string, ok bool) {
	labels = map[string]string{}
	for !strings.HasPrefix(s, "}") {
		name, rest, found := strings.Cut(s, `="`)
		if !found {
			return nil, "", false
		}
		text, rest, found := quoted(rest)
		if !found {
			return nil, "", false
		}
		labels[name] = text
		s = strings.TrimPrefix(rest, ",")
	}
	fields := strings.Fields(s[1:]) // a timestamp may follow the number
	if len(fields) == 0 {
		return nil, "", false
	}
	return labels, fields[0], true
}

// quoted reads a label value up to its closing quote and returns the rest.
func quoted(s string) (text, rest string, ok bool) {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		switch c := s[i]; c {
		case '"':
			return b.String(), s[i+1:], true
		case '\\':
			if i++; i == len(s) {
				return "", "", false
			}
			if s[i] == 'n' {
				b.WriteByte(' ')
			} else {
				b.WriteByte(s[i])
			}
		default:
			b.WriteByte(c)
		}
	}
	return "", "", false
}

func shorten(name string) string {
	if utf8.RuneCountInString(name) <= maxNameRunes {
		return name
	}
	return string([]rune(name)[:maxNameRunes]) + "…"
}
