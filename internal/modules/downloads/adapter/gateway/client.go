package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"waylight/internal/modules/downloads/domain"
	"waylight/internal/shared/kernel"
)

const (
	// maxResponseBytes bounds an answer; a queue of thousands of entries
	// stays below it.
	maxResponseBytes = 4 << 20
	// maxTorrentBytes is larger: qBittorrent has no way to ask for fewer
	// fields and sends a few kilobytes per torrent.
	maxTorrentBytes = 16 << 20
	// maxReplyBytes bounds the short plain-text answers read for errors.
	maxReplyBytes = 512
)

// postForm sends form as the body, so credentials never appear in an
// address that proxies or error messages would record.
func postForm(ctx context.Context, client *http.Client, target string, form url.Values, cookies ...*http.Cookie) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	// qBittorrent's CSRF protection compares it with the Host header.
	req.Header.Set("Referer", target)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	return res, nil
}

// reply reads a short plain-text answer.
func reply(res *http.Response) string {
	b, _ := io.ReadAll(io.LimitReader(res.Body, maxReplyBytes)) // a cut-off answer matches nothing
	return strings.TrimSpace(string(b))
}

// decode reads at most limit bytes of JSON.
func decode(res *http.Response, dst any, limit int64) error {
	// One byte more tells a cut-off answer from one that is not JSON.
	body := &io.LimitedReader{R: res.Body, N: limit + 1}
	if err := json.NewDecoder(body).Decode(dst); err != nil {
		if body.N <= 0 {
			return domain.ErrQueueTooLarge
		}
		return fmt.Errorf("%w: %w", kernel.ErrTargetWrongService, err)
	}
	return nil
}

// statusError classifies an answer other than the expected one.
func statusError(res *http.Response) error {
	switch res.StatusCode {
	case http.StatusUnauthorized, http.StatusForbidden:
		return fmt.Errorf("%w (%s)", kernel.ErrTargetAuth, res.Status)
	case http.StatusNotFound:
		return fmt.Errorf("%w: %s", kernel.ErrTargetWrongService, res.Status)
	}
	return fmt.Errorf("unexpected answer: %s", res.Status)
}
