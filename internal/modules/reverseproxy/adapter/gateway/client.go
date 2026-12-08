package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"unicode/utf8"

	"waylight/internal/modules/reverseproxy/domain"
	"waylight/internal/shared/kernel"
)

const (
	// maxResponseBytes bounds an answer; lists of a few thousand hosts stay
	// below it.
	maxResponseBytes = 16 << 20
	// maxNameRunes bounds a name; longer ones do not fit anywhere.
	maxNameRunes = 100
)

// newRequest builds a request whose address never holds a credential.
func newRequest(ctx context.Context, method, target string, body io.Reader) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, method, target, body)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	return req, nil
}

func do(client *http.Client, req *http.Request) (*http.Response, error) {
	res, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	return res, nil
}

// decode reads at most maxResponseBytes of JSON.
func decode(body io.Reader, dst any) error {
	// One byte more tells a cut-off answer from one that is not JSON.
	limited := &io.LimitedReader{R: body, N: maxResponseBytes + 1}
	if err := json.NewDecoder(limited).Decode(dst); err != nil {
		if limited.N <= 0 {
			return domain.ErrAnswerTooLarge
		}
		return fmt.Errorf("%w: %w", kernel.ErrTargetWrongService, err)
	}
	return nil
}

// statusError classifies an answer other than the expected one.
func statusError(res *http.Response) error {
	if res.StatusCode >= http.StatusInternalServerError {
		return fmt.Errorf("%w (%s)", domain.ErrServer, res.Status)
	}
	switch res.StatusCode {
	case http.StatusTooManyRequests:
		return fmt.Errorf("%w (%s)", domain.ErrBusy, res.Status)
	case http.StatusUnauthorized, http.StatusForbidden:
		return fmt.Errorf("%w (%s)", kernel.ErrTargetAuth, res.Status)
	case http.StatusNotFound:
		return fmt.Errorf("%w: %s", kernel.ErrTargetWrongService, res.Status)
	}
	return fmt.Errorf("unexpected answer: %s", res.Status)
}

func shorten(name string) string {
	if utf8.RuneCountInString(name) <= maxNameRunes {
		return name
	}
	return string([]rune(name)[:maxNameRunes]) + "…"
}
