package gateway

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

const birthdayCalendar = "BEGIN:VCALENDAR\r\nVERSION:2.0\r\n" +
	"BEGIN:VEVENT\r\nUID:a\r\nDTSTART;VALUE=DATE:19900517\r\nRRULE:FREQ=YEARLY\r\nSUMMARY:Anna Müller's birthday\r\nEND:VEVENT\r\n" +
	"BEGIN:VEVENT\r\nUID:b\r\nDTSTART;VALUE=DATE:16040102\r\nSUMMARY:Geburtstag von Bernd\r\nEND:VEVENT\r\n" +
	"BEGIN:VEVENT\r\nUID:c\r\nDTSTART:20260601T100000Z\r\nSUMMARY:Meeting\r\nEND:VEVENT\r\n" +
	"BEGIN:VEVENT\r\nUID:d\r\nDTSTART;VALUE=DATE:20000229\r\nSUMMARY:\r\nEND:VEVENT\r\n" +
	"END:VCALENDAR\r\n"

func TestICSParse(t *testing.T) {
	cards, err := NewICS(nil).Parse(birthdayCalendar)
	if err != nil || len(cards) != 2 {
		t.Fatalf("timed and unnamed events are skipped: %+v %v", cards, err)
	}
	if a := cards[0]; a.UID != "a" || a.Name != "Anna Müller" || a.Month != 5 || a.Day != 17 || a.Year != 1990 {
		t.Fatalf("%+v", a)
	}
	if b := cards[1]; b.Name != "Bernd" || b.Month != 1 || b.Day != 2 || b.Year != 0 {
		t.Fatalf("1604 means the year is unknown: %+v", b)
	}
	if _, err := NewICS(nil).Parse("BEGIN:VCARD\r\nEND:VCARD\r\n"); err == nil {
		t.Fatal("a vCard is not a calendar")
	}
}

func TestICSFetch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/b.ics" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(birthdayCalendar))
	}))
	defer srv.Close()
	g := NewICS(srv.Client())
	if cards, err := g.Fetch(context.Background(), srv.URL+"/b.ics"); err != nil || len(cards) != 2 {
		t.Fatalf("%+v %v", cards, err)
	}
	if _, err := g.Fetch(context.Background(), srv.URL+"/missing.ics"); err == nil {
		t.Fatal("a 404 is an error")
	}
}
