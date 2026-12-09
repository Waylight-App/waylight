package gateway

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"waylight/internal/modules/paperless/domain"
	"waylight/internal/shared/kernel"
)

const (
	// maxResponseBytes bounds one answer; only a few fields of a few
	// documents are asked for.
	maxResponseBytes = 1 << 20
	// maxErrorBytes bounds the body of a refusal that is looked at.
	maxErrorBytes = 4 << 10
	// maxTitleRunes bounds a title; longer ones do not fit anywhere.
	maxTitleRunes = 150
	// accept asks for API version 9, which Paperless-ngx 2.x and 3.x offer.
	accept = "application/json; version=9"
	// searchFailed starts the plain text 400 of Paperless-ngx 2.x for a query
	// it cannot run.
	searchFailed = "Error listing search results"
	// documentFields leaves out the text of the documents.
	documentFields = "id,title,added"
)

// Client implements usecase.Reader.
type Client struct{ http *http.Client }

// NewClient returns the reader.
func NewClient(client *http.Client) *Client { return &Client{http: client} }

// errBadQuery marks a query Paperless-ngx cannot parse.
var errBadQuery = errors.New("the query is not valid")

type page struct {
	// Count is a pointer to tell the answer of another service apart.
	Count   *int `json:"count"`
	Results []struct {
		ID    int       `json:"id"`
		Title string    `json:"title"`
		Added time.Time `json:"added"`
	} `json:"results"`
}

// Inbox implements usecase.Reader.
func (c *Client) Inbox(ctx context.Context, s domain.Source) (domain.Inbox, error) {
	count, documents, err := c.documents(ctx, s, url.Values{"is_in_inbox": {"true"}, "ordering": {"-added"}}, domain.MaxListed)
	return domain.Inbox{Count: count, Documents: documents}, err
}

// Search implements usecase.Reader with the full text search, whose syntax
// is that of Paperless-ngx. A query it cannot parse finds nothing.
func (c *Client) Search(ctx context.Context, s domain.Source, query string) ([]domain.Document, error) {
	_, documents, err := c.documents(ctx, s, url.Values{"query": {query}}, domain.MaxFound)
	if errors.Is(err, errBadQuery) {
		return nil, nil
	}
	return documents, err
}

// documents reads the first page of a document list. The token goes in a
// header, never the address.
func (c *Client) documents(ctx context.Context, s domain.Source, params url.Values, limit int) (int, []domain.Document, error) {
	params.Set("page_size", strconv.Itoa(limit))
	params.Set("fields", documentFields)
	params.Set("truncate_content", "true")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.URL+"/api/documents/?"+params.Encode(), nil)
	if err != nil {
		return 0, nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Authorization", "Token "+s.Token)
	req.Header.Set("Accept", accept)
	res, err := c.http.Do(req)
	if err != nil {
		return 0, nil, requestError(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return 0, nil, statusError(res)
	}
	var answer page
	// One byte more tells a cut-off answer from one that is not JSON.
	limited := &io.LimitedReader{R: res.Body, N: maxResponseBytes + 1}
	if err := json.NewDecoder(limited).Decode(&answer); err != nil {
		return 0, nil, decodeError(limited, err)
	}
	if answer.Count == nil {
		return 0, nil, fmt.Errorf("%w: not a document list", kernel.ErrTargetWrongService)
	}
	results := answer.Results[:min(len(answer.Results), limit)]
	documents := make([]domain.Document, len(results))
	for i, d := range results {
		title := cmp.Or(strings.TrimSpace(d.Title), "#"+strconv.Itoa(d.ID))
		documents[i] = domain.Document{Source: s.Name, Title: shorten(title), Added: d.Added, URL: s.DocumentURL(d.ID)}
	}
	return max(*answer.Count, len(documents)), documents, nil
}

// requestError drops the address from the error, which holds the search
// query and would end up in the log.
func requestError(err error) error {
	if errors.Is(err, http.ErrSchemeMismatch) {
		return domain.ErrNoTLS
	}
	var withAddress *url.Error
	if errors.As(err, &withAddress) {
		err = withAddress.Err
	}
	return fmt.Errorf("request failed: %w", err)
}

func decodeError(limited *io.LimitedReader, cause error) error {
	var (
		syntax   *json.SyntaxError
		mismatch *json.UnmarshalTypeError
	)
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
	// A body cut off or missing only makes the classification less exact.
	body, _ := io.ReadAll(io.LimitReader(res.Body, maxErrorBytes))
	switch {
	case status >= http.StatusInternalServerError:
		return fmt.Errorf("%w (%s)", domain.ErrServer, res.Status)
	case status == http.StatusTooManyRequests:
		return domain.ErrBusy
	case status == http.StatusUnauthorized, status == http.StatusForbidden:
		problem := domain.ErrAccessDenied
		switch {
		case !hasKey(body, "detail"):
		case status == http.StatusUnauthorized:
			problem = domain.ErrRefused
		default:
			problem = domain.ErrPermission
		}
		return fmt.Errorf("%w (%s): %w", problem, res.Status, kernel.ErrTargetAuth)
	case status >= http.StatusMultipleChoices && status < http.StatusBadRequest:
		return domain.ErrRedirect
	case status == http.StatusBadRequest && (hasKey(body, "query") || bytes.HasPrefix(body, []byte(searchFailed))):
		return errBadQuery
	// Django answers a host name it does not allow this way.
	case status == http.StatusBadRequest:
		return domain.ErrRejected
	case status == http.StatusNotFound:
		return domain.ErrNothingThere
	case status == http.StatusNotAcceptable:
		return domain.ErrTooOld
	}
	return fmt.Errorf("%w (%s)", domain.ErrUnreadable, res.Status)
}

// hasKey reports whether the answer is a JSON object with the key, as the
// API of Paperless-ngx words its errors.
func hasKey(body []byte, key string) bool {
	var object map[string]json.RawMessage
	return json.Unmarshal(body, &object) == nil && object[key] != nil
}

func shorten(text string) string {
	if utf8.RuneCountInString(text) <= maxTitleRunes {
		return text
	}
	return string([]rune(text)[:maxTitleRunes]) + "…"
}
