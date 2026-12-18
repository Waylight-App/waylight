package gateway

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"waylight/internal/modules/birthdays/domain"
	"waylight/internal/shared/ical"
)

// maxICSBytes bounds one downloaded birthday calendar.
const maxICSBytes = 5 << 20

// noTitle is the summary internal/shared/ical gives to an event without one.
const noTitle = "(no title)"

// unknownYear is the year Apple and others store when the birth year is unknown.
const unknownYear = 1604

// ICS implements usecase.Calendar: it reads birthdays from an iCalendar
// feed or file in which every all-day event is one person's birthday.
type ICS struct{ client *http.Client }

// NewICS returns the calendar reader; client is the guarded integration client.
func NewICS(client *http.Client) *ICS { return &ICS{client: client} }

// Fetch implements usecase.Calendar.
func (g *ICS) Fetch(ctx context.Context, url string) ([]domain.Card, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Accept", "text/calendar, */*;q=0.5")
	res, err := g.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("server answered %s", res.Status)
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, maxICSBytes))
	if err != nil {
		return nil, fmt.Errorf("read calendar: %w", err)
	}
	return g.Parse(string(raw))
}

// Parse implements usecase.Calendar. Events that are not all-day or have no
// name are skipped; the start year is the birth year.
func (g *ICS) Parse(data string) ([]domain.Card, error) {
	events, err := ical.Parse(data, time.UTC)
	if err != nil {
		return nil, errors.New("not an iCalendar file")
	}
	var out []domain.Card
	for _, e := range events {
		name := domain.BirthdayName(e.Summary)
		if !e.AllDay || name == "" || e.Summary == noTitle {
			continue
		}
		year := e.Start.Year()
		if year == unknownYear {
			year = 0
		}
		out = append(out, domain.Card{UID: e.UID, Name: name, Month: int(e.Start.Month()), Day: e.Start.Day(), Year: year})
	}
	return out, nil
}
