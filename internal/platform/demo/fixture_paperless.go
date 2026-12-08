package demo

import (
	"fmt"
	"net/http"
	"strings"
	"time"
)

// PaperlessURL is the Paperless-ngx of the showcase.
const PaperlessURL = "http://paperless.demo.invalid:8000"

func init() { handle(hostIs("paperless.demo.invalid"), paperless) }

// paperlessInbox are made-up titles with their age.
var paperlessInbox = []struct {
	title string
	age   time.Duration
}{
	{"Electricity bill November", 3 * time.Hour},
	{"Letter from the property manager", 26 * time.Hour},
	{"Washing machine warranty", 50 * time.Hour},
	{"Dentist receipt", 4 * 24 * time.Hour},
}

// paperless serves the inbox, and for a search the titles that contain it.
func paperless(req *http.Request, now time.Time) (int, string, string) {
	if req.URL.Path != "/api/documents/" {
		return http.StatusNotFound, "text/plain", "not found"
	}
	query := strings.ToLower(req.URL.Query().Get("query"))
	var results []string
	for i, d := range paperlessInbox {
		if strings.Contains(strings.ToLower(d.title), query) {
			results = append(results, fmt.Sprintf(`{"id":%d,"title":%q,"added":%q}`, i+1, d.title, now.Add(-d.age).Format(time.RFC3339)))
		}
	}
	return jsonOK(fmt.Sprintf(`{"count":%d,"results":[%s]}`, len(results), strings.Join(results, ",")))
}
