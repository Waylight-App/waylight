package gateway

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"waylight/internal/modules/downloads/domain"
	"waylight/internal/shared/kernel"
)

// SABnzbd counts speed in KB and sizes in MB, both binary.
const (
	kib = 1 << 10
	mib = 1 << 20
)

// SABnzbd reads the queue through the API of SABnzbd.
type SABnzbd struct{ http *http.Client }

// NewSABnzbd returns the client.
func NewSABnzbd(client *http.Client) *SABnzbd { return &SABnzbd{http: client} }

type sabQueue struct {
	// Error is set instead of Queue when the request is refused.
	Error string `json:"error"`
	Queue *struct {
		Paused   bool   `json:"paused"`
		KBPerSec string `json:"kbpersec"`
		Slots    []struct {
			Name       string `json:"filename"`
			Status     string `json:"status"`
			Percentage string `json:"percentage"`
			MB         string `json:"mb"`
			TimeLeft   string `json:"timeleft"`
		} `json:"slots"`
	} `json:"queue"`
}

// Snapshot implements usecase.Client.
func (c *SABnzbd) Snapshot(ctx context.Context, s domain.Source) (domain.Snapshot, error) {
	res, err := postForm(ctx, c.http, s.URL+"/api",
		url.Values{"mode": {"queue"}, "output": {"json"}, "apikey": {s.Secret}})
	if err != nil {
		return domain.Snapshot{}, err
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusForbidden && strings.Contains(reply(res), "Hostname verification") {
		return domain.Snapshot{}, domain.ErrHostRefused
	}
	if res.StatusCode != http.StatusOK {
		return domain.Snapshot{}, statusError(res)
	}
	var payload sabQueue
	if err := decode(res, &payload, maxResponseBytes); err != nil {
		return domain.Snapshot{}, err
	}
	// Older versions refuse a key with 200 and a message.
	if strings.HasPrefix(payload.Error, "API Key") {
		return domain.Snapshot{}, fmt.Errorf("%w: %s", kernel.ErrTargetAuth, payload.Error)
	}
	q := payload.Queue
	if q == nil {
		return domain.Snapshot{}, fmt.Errorf("%w: no queue in the answer", kernel.ErrTargetWrongService)
	}
	snap := domain.Snapshot{Speed: int64(number(q.KBPerSec) * kib)}
	for _, slot := range q.Slots {
		d := domain.Download{Source: s.Name, Name: slot.Name, State: slotState(slot.Status, q.Paused),
			Progress: number(slot.Percentage), Size: int64(number(slot.MB) * mib)}
		if d.State == domain.StateDownloading {
			d.TimeLeft = timeLeft(slot.TimeLeft)
		}
		snap.Downloads = append(snap.Downloads, d)
	}
	return snap, nil
}

// number reads the numbers SABnzbd sends as strings; anything else is 0.
func number(s string) float64 {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return v
}

// timeLeft reads "h:mm:ss" or "d:hh:mm:ss".
func timeLeft(s string) time.Duration {
	units := []time.Duration{time.Second, time.Minute, time.Hour, 24 * time.Hour}
	parts := strings.Split(s, ":")
	if len(parts) > len(units) {
		return 0
	}
	var total time.Duration
	for i, unit := range units[:len(parts)] {
		n, err := strconv.Atoi(parts[len(parts)-1-i])
		if err != nil {
			return 0
		}
		total += time.Duration(n) * unit
	}
	return total
}

// slotState maps a job status. A paused queue stops every job except those
// forced to download.
func slotState(status string, queuePaused bool) domain.State {
	switch {
	case status == "Downloading":
		return domain.StateDownloading
	case status == "Paused" || queuePaused:
		return domain.StatePaused
	case status == "Fetching" || status == "Grabbing" || status == "Checking":
		return domain.StateChecking
	}
	return domain.StateQueued
}
