package gateway

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"waylight/internal/modules/paperless/domain"
	"waylight/internal/shared/kernel"
)

func serve(t *testing.T, h http.HandlerFunc) (*Client, domain.Source) {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return NewClient(srv.Client()), domain.Source{Name: "Home", URL: srv.URL, Token: "secret"}
}

func answer(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}
}

func TestInbox(t *testing.T) {
	c, s := serve(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.URL.Path != "/api/documents/" || r.Header.Get("Authorization") != "Token secret" || r.Header.Get("Accept") != accept ||
			q.Get("is_in_inbox") != "true" || q.Get("ordering") != "-added" || q.Get("page_size") != "10" || q.Get("fields") != documentFields {
			w.WriteHeader(http.StatusTeapot)
			return
		}
		_, _ = io.WriteString(w, `{"count":12,"results":[{"id":7,"title":"`+strings.Repeat("x", 200)+`","added":"2026-01-02T10:00:00.5+01:00"}]}`)
	})
	in, err := c.Inbox(context.Background(), s)
	if err != nil || in.Count != 12 || len(in.Documents) != 1 {
		t.Fatalf("%+v, %v", in, err)
	}
	d := in.Documents[0]
	if d.Source != "Home" || d.Added.IsZero() || d.URL != s.URL+"/documents/7/details" || len([]rune(d.Title)) != maxTitleRunes+1 {
		t.Fatalf("%+v", d)
	}
}

func TestSearch(t *testing.T) {
	c, s := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("query") == "bad [" {
			// Paperless-ngx 2.x
			w.WriteHeader(http.StatusBadRequest)
			_, _ = io.WriteString(w, "Error listing search results, check logs for more detail.")
			return
		}
		if r.URL.Query().Get("query") == "bad (" {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = io.WriteString(w, `{"query":["Invalid query"]}`)
			return
		}
		_, _ = io.WriteString(w, `{"count":1,"results":[{"id":1,"title":"Invoice","added":"2026-01-02T10:00:00Z"}]}`)
	})
	if docs, err := c.Search(context.Background(), s, "invoice"); err != nil || len(docs) != 1 {
		t.Fatalf("%+v, %v", docs, err)
	}
	for _, query := range []string{"bad (", "bad ["} {
		if docs, err := c.Search(context.Background(), s, query); err != nil || docs != nil {
			t.Fatalf("%s: %+v, %v", query, docs, err)
		}
	}
}

func TestUntitled(t *testing.T) {
	c, s := serve(t, answer(http.StatusOK, `{"count":1,"results":[{"id":42,"title":" "}]}`))
	if in, err := c.Inbox(context.Background(), s); err != nil || in.Documents[0].Title != "#42" {
		t.Fatalf("%+v, %v", in, err)
	}
}

func TestFailures(t *testing.T) {
	for name, tc := range map[string]struct {
		handler http.HandlerFunc
		want    error
		auth    bool
	}{
		"token":      {answer(http.StatusUnauthorized, `{"detail":"Invalid token."}`), domain.ErrRefused, true},
		"permission": {answer(http.StatusForbidden, `{"detail":"No permission."}`), domain.ErrPermission, true},
		"proxy":      {answer(http.StatusUnauthorized, "<html>"), domain.ErrAccessDenied, true},
		"server":     {answer(http.StatusBadGateway, ""), domain.ErrServer, false},
		"busy":       {answer(http.StatusTooManyRequests, ""), domain.ErrBusy, false},
		"redirect":   {answer(http.StatusMultipleChoices, ""), domain.ErrRedirect, false},
		"host":       {answer(http.StatusBadRequest, "Bad Request (400)"), domain.ErrRejected, false},
		"path":       {answer(http.StatusNotFound, ""), domain.ErrNothingThere, false},
		"old":        {answer(http.StatusNotAcceptable, ""), domain.ErrTooOld, false},
		"page":       {answer(http.StatusOK, "<html>"), kernel.ErrTargetWrongService, false},
		"other json": {answer(http.StatusOK, `{"status":"ok"}`), kernel.ErrTargetWrongService, false},
		"large":      {answer(http.StatusOK, `{"count":1,"x":"`+strings.Repeat("a", maxResponseBytes)+`"}`), domain.ErrAnswerTooLarge, false},
		"cut":        {answer(http.StatusOK, `{"count":1`), domain.ErrUnreadable, false},
	} {
		c, s := serve(t, tc.handler)
		_, err := c.Inbox(context.Background(), s)
		if !errors.Is(err, tc.want) || errors.Is(err, kernel.ErrTargetAuth) != tc.auth {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestRequestErrors(t *testing.T) {
	c, s := serve(t, answer(http.StatusOK, ""))
	s.URL = strings.Replace(s.URL, "http://", "https://", 1)
	if _, err := c.Inbox(context.Background(), s); !errors.Is(err, domain.ErrNoTLS) {
		t.Errorf("scheme: %v", err)
	}
	s.URL = "http://127.0.0.1:1"
	if _, err := c.Search(context.Background(), s, "private words"); err == nil || strings.Contains(err.Error(), "private") {
		t.Errorf("the query must not be in the error: %v", err)
	}
}
