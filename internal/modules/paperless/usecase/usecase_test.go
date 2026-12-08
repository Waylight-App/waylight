package usecase

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"waylight/internal/modules/paperless/domain"
	"waylight/internal/shared/kernel"
)

type clock struct{ now time.Time }

func (c *clock) Now() time.Time { return c.now }

type connections map[string]domain.Source

func (c connections) IDs(context.Context) ([]string, error) {
	var ids []string
	for _, id := range []string{"a", "b", "gone"} {
		if _, ok := c[id]; ok || id == "gone" {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

func (c connections) Source(_ context.Context, id string) (domain.Source, error) {
	s, ok := c[id]
	if !ok {
		return s, errors.New("unknown")
	}
	return s, nil
}

type reader struct {
	mu       sync.Mutex
	errs     map[string]error // by source name
	searches int
}

func (r *reader) Inbox(_ context.Context, s domain.Source) (domain.Inbox, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return domain.Inbox{Count: 2}, r.errs[s.Name]
}

func (r *reader) Search(_ context.Context, s domain.Source, query string) ([]domain.Document, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.searches++
	return []domain.Document{{Source: s.Name, Title: query}}, r.errs[s.Name]
}

var two = connections{"a": {Name: "Home", Token: "t1"}, "b": {Name: "Office", Token: "t2"}}

func setup(conns connections) (Archive, *reader, *clock, *bytes.Buffer) {
	r, c, log := &reader{errs: map[string]error{}}, &clock{now: time.Unix(0, 0)}, &bytes.Buffer{}
	return New(Deps{Connections: conns, Reader: r, Clock: c, Log: slog.New(slog.NewTextHandler(log, nil))}), r, c, log
}

func TestInbox(t *testing.T) {
	uc, _, _, _ := setup(two)
	for _, ids := range [][]string{nil, {"gone"}} {
		o, err := uc.Inbox(context.Background(), ids)
		if err != nil || o.Count != 4 || len(o.Sources) != 2 {
			t.Fatalf("%v: %+v, %v", ids, o, err)
		}
	}
	if o, err := uc.Inbox(context.Background(), []string{"b"}); err != nil || o.Count != 2 {
		t.Fatalf("chosen: %+v, %v", o, err)
	}
	none, _, _, _ := setup(connections{})
	if _, err := none.Inbox(context.Background(), nil); !errors.Is(err, domain.ErrNotConfigured) {
		t.Fatalf("unconfigured: %v", err)
	}
}

func TestSearch(t *testing.T) {
	ctx := context.Background()
	uc, r, c, log := setup(two)
	r.errs["Office"] = fmt.Errorf("refused: %w", kernel.ErrTargetAuth)
	for range 3 {
		found, err := uc.Search(ctx, "invoice")
		if err != nil || len(found.Documents) != 1 || len(found.Failed) != 1 || found.Failed[0] != "Office" {
			t.Fatalf("%+v, %v", found, err)
		}
	}
	// The refused token is asked once and the outage logged once.
	if r.searches != 4 || strings.Count(log.String(), "not searchable") != 1 || strings.Contains(log.String(), "t2") {
		t.Fatalf("searches %d, log %s", r.searches, log)
	}
	c.now = c.now.Add(refusedBackoff)
	delete(r.errs, "Office")
	if found, _ := uc.Search(ctx, "invoice"); len(found.Documents) != 2 || found.Failed != nil {
		t.Fatalf("after the backoff: %+v", found)
	}
	if found, err := uc.Search(ctx, "ab"); err != nil || found.Documents != nil || r.searches != 6 {
		t.Fatalf("short: %+v, %v", found, err)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := uc.Search(canceled, "invoice"); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled: %v", err)
	}
}

func TestCheckForgetsRefusals(t *testing.T) {
	ctx := context.Background()
	uc, r, _, _ := setup(connections{"a": {Name: "Home", Token: "t1"}})
	r.errs["Home"] = kernel.ErrTargetAuth
	if o, _ := uc.Inbox(ctx, nil); o.Sources[0].Err == nil {
		t.Fatal("not refused")
	}
	if found, _ := uc.Search(ctx, "invoice"); len(found.Failed) != 1 {
		t.Fatal("not refused")
	}
	delete(r.errs, "Home")
	if err := uc.Check(ctx, domain.Source{Token: "t1"}); err != nil {
		// The fake answers by name, which a check does not know.
		t.Fatal(err)
	}
	if o, _ := uc.Inbox(ctx, nil); o.Sources[0].Err != nil {
		t.Fatalf("inbox still refused: %v", o.Sources[0].Err)
	}
	if found, _ := uc.Search(ctx, "invoice"); found.Failed != nil {
		t.Fatalf("search still refused: %+v", found)
	}
}
