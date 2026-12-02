package demo

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Transport answers outbound requests with fixtures and refuses everything
// else, so a demo instance never contacts third parties.
type Transport struct {
	// Now returns the current time; fixtures are generated relative to it.
	Now func() time.Time
}

// RoundTrip implements http.RoundTripper.
func (t Transport) RoundTrip(req *http.Request) (*http.Response, error) {
	// Fixtures may read the body (e.g. Grafana's query API); it is closed
	// once they answered.
	if req.Body != nil {
		defer func() { _ = req.Body.Close() }()
	}
	now := time.Now()
	if t.Now != nil {
		now = t.Now()
	}
	host, path := req.URL.Hostname(), req.URL.Path
	for _, r := range routes {
		if r.match(host, path) {
			status, contentType, body := r.serve(req, now)
			return respond(req, status, contentType, body)
		}
	}
	switch {
	case host == "api.open-meteo.com":
		return respond(req, http.StatusOK, "application/json", forecast(now))
	case host == "geocoding-api.open-meteo.com":
		return respond(req, http.StatusOK, "application/json", geocoding)
	case host == "www.ecb.europa.eu":
		return respond(req, http.StatusOK, "application/xml", ecbRates(now))
	case host == "stooq.com":
		return respond(req, http.StatusOK, "text/csv", stooqCloses(req.URL.Query().Get("s"), now))
	case host == "api.openligadb.de":
		return respond(req, http.StatusOK, "application/json", football(path, now))
	case strings.HasPrefix(host, "api.awattar."):
		return respond(req, http.StatusOK, "application/json", marketPrices(req))
	case strings.HasSuffix(path, "/containers/json"):
		return respond(req, http.StatusOK, "application/json", containers(now))
	case strings.HasSuffix(host, "go.dev") || strings.HasSuffix(host, "hnrss.org") || strings.Contains(path, "feed") || strings.HasSuffix(path, ".xml"):
		return respond(req, http.StatusOK, "application/atom+xml", feed(req.URL.Host, now))
	}
	return respond(req, http.StatusServiceUnavailable, "text/plain", "outbound requests are disabled in demo mode")
}

func respond(req *http.Request, status int, contentType, body string) (*http.Response, error) {
	return &http.Response{
		StatusCode: status, Status: fmt.Sprintf("%d %s", status, http.StatusText(status)),
		Proto: "HTTP/1.1", ProtoMajor: 1, ProtoMinor: 1,
		Header:        http.Header{"Content-Type": {contentType}},
		Body:          io.NopCloser(bytes.NewBufferString(body)),
		ContentLength: int64(len(body)),
		Request:       req,
	}, nil
}

func mustJSON(v any) string {
	b, _ := json.Marshal(v) // only maps, slices and numbers: cannot fail
	return string(b)
}

// Shape of the made-up hourly temperature: a daily wave around the mean that
// peaks in the afternoon, cool enough at night for the Tonight outlook.
const (
	demoMeanTemp  = 8.0
	demoTempSwing = 6.0
	demoPeakHour  = 15
	demoHours     = 24
	// Hours with a few clouds; the rest of the day is clear.
	demoCloudsFrom, demoCloudsUntil = 9, 18
	demoRainChance                  = 10
)

// forecast is a plausible seven-day forecast starting today, with the next
// hours in the zone of the answer.
func forecast(now time.Time) string {
	days := 7
	zone := time.FixedZone("", int(time.Hour/time.Second))
	start := now.In(zone).Truncate(time.Hour)
	hourTimes, temps, codes := make([]string, demoHours), make([]float64, demoHours), make([]int, demoHours)
	probs, amounts := make([]float64, demoHours), make([]float64, demoHours)
	for i := range demoHours {
		at := start.Add(time.Duration(i) * time.Hour)
		hourTimes[i] = at.Format("2006-01-02T15:04")
		temps[i] = math.Round(10*(demoMeanTemp+demoTempSwing*math.Cos(float64(at.Hour()-demoPeakHour)*math.Pi/12))) / 10
		codes[i] = 1
		if at.Hour() >= demoCloudsFrom && at.Hour() < demoCloudsUntil {
			codes[i] = 2
		}
		probs[i] = demoRainChance
	}
	times, sunrise, sunset := make([]string, days), make([]string, days), make([]string, days)
	for i := range days {
		times[i] = now.AddDate(0, 0, i).Format(time.DateOnly)
		sunrise[i], sunset[i] = times[i]+"T07:30", times[i]+"T17:30"
	}
	precip := []any{10, 40, 80, 20, 0, 5, 60}
	return mustJSON(map[string]any{
		"timezone": "Europe/Berlin", "utc_offset_seconds": 3600,
		"current": map[string]any{
			"temperature_2m": 14.2, "apparent_temperature": 12.8, "relative_humidity_2m": 68,
			"wind_speed_10m": 11.5, "weather_code": 2, "is_day": 1,
		},
		"hourly": map[string]any{
			"time": hourTimes, "temperature_2m": temps, "weather_code": codes,
			"precipitation_probability": probs, "precipitation": amounts,
		},
		"daily": map[string]any{
			"time":                          times,
			"weather_code":                  []int{2, 3, 61, 1, 0, 2, 63},
			"temperature_2m_max":            []float64{16, 15, 12, 14, 17, 18, 13},
			"temperature_2m_min":            []float64{8, 9, 7, 6, 7, 9, 8},
			"precipitation_probability_max": precip,
			"sunrise":                       sunrise,
			"sunset":                        sunset,
		},
	})
}

const geocoding = `{"results":[{"name":"Berlin","admin1":"Berlin","country":"Germany","latitude":52.52,"longitude":13.41}]}`

// containers is a made-up container list for the Docker widget.
func containers(now time.Time) string {
	type c struct {
		ID      string            `json:"Id"`
		Names   []string          `json:"Names"`
		Image   string            `json:"Image"`
		State   string            `json:"State"`
		Status  string            `json:"Status"`
		Created int64             `json:"Created"`
		Labels  map[string]string `json:"Labels"`
	}
	created := now.Add(-72 * time.Hour).Unix()
	list := []c{
		{"a1", []string{"/waylight"}, "ghcr.io/waylight-app/waylight:latest", "running", "Up 3 days (healthy)", created, nil},
		{"b2", []string{"/jellyfin"}, "jellyfin/jellyfin:latest", "running", "Up 3 days", created, nil},
		{"c3", []string{"/adguardhome"}, "adguard/adguardhome:latest", "running", "Up 3 days", created, nil},
		{"d4", []string{"/paperless"}, "ghcr.io/paperless-ngx/paperless-ngx:latest", "running", "Up 2 hours", created, nil},
		{"e5", []string{"/backup-job"}, "restic/restic:latest", "exited", "Exited (0) 5 hours ago", created, nil},
	}
	return mustJSON(list)
}

// feed is a small Atom feed with entries from the last days.
func feed(host string, now time.Time) string {
	titles := []string{
		"Welcome to the Waylight demo",
		"Widgets can be moved and resized with the mouse or keyboard",
		"Press / or Ctrl+K to search bookmarks, services, notes and to-dos",
		"Everything runs on your own server: no account, no tracking",
	}
	if !strings.HasSuffix(host, "go.dev") {
		titles = []string{
			"Show HN: A self-hosted start page for the home server",
			"Ask HN: How do you monitor your homelab?",
			"Wake-on-LAN from a Docker container, explained",
			"Why I moved my calendar to CalDAV",
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<?xml version="1.0" encoding="utf-8"?><feed xmlns="http://www.w3.org/2005/Atom"><title>Demo feed (%s)</title><id>urn:demo:%s</id><updated>%s</updated>`,
		host, host, now.Format(time.RFC3339))
	for i, title := range titles {
		ts := now.Add(-time.Duration(i*9+1) * time.Hour).Format(time.RFC3339)
		fmt.Fprintf(&b, `<entry><title>%s</title><id>urn:demo:%s:%d</id><link href="https://github.com/Waylight-App/waylight"/><updated>%s</updated><published>%s</published></entry>`,
			title, host, i, ts, ts)
	}
	b.WriteString(`</feed>`)
	return b.String()
}

// HealthyTransport answers every request with 200 OK, so service tiles of
// the demo show as reachable without probing anything.
type HealthyTransport struct{}

// RoundTrip implements http.RoundTripper.
func (HealthyTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	// Fixtures may read the body (e.g. Grafana's query API); it is closed
	// once they answered.
	if req.Body != nil {
		defer func() { _ = req.Body.Close() }()
	}
	return respond(req, http.StatusOK, "text/plain", "ok")
}

// ecbRates is a short ECB reference rate file (#284), newest day first.
func ecbRates(now time.Time) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?><gesmes:Envelope xmlns:gesmes="http://www.gesmes.org/xml/2002-08-01" xmlns="http://www.ecb.int/vocabulary/2002-08-01/eurofxref"><Cube>`)
	for d := range 30 {
		day := now.AddDate(0, 0, -1-d).Format(time.DateOnly)
		fmt.Fprintf(&b, `<Cube time=%q><Cube currency="USD" rate="%.4f"/><Cube currency="CHF" rate="%.4f"/><Cube currency="GBP" rate="%.4f"/></Cube>`,
			day, 1.08+0.004*float64(d%7), 0.93-0.002*float64(d%5), 0.84+0.001*float64(d%4))
	}
	b.WriteString(`</Cube></gesmes:Envelope>`)
	return b.String()
}

// stooqCloses are 30 daily closes of any symbol (#284), a gentle wave.
func stooqCloses(symbol string, now time.Time) string {
	base := 100.0 + float64(len(symbol))*37
	var b strings.Builder
	b.WriteString("Date,Open,High,Low,Close,Volume\n")
	for d := 30; d >= 1; d-- {
		v := base * (1 + 0.02*float64((d*7)%11-5)/5)
		fmt.Fprintf(&b, "%s,%.2f,%.2f,%.2f,%.2f,0\n", now.AddDate(0, 0, -d).Format(time.DateOnly), v, v, v, v)
	}
	return b.String()
}

// football answers OpenLigaDB (#285) with three clubs, a finished and an
// upcoming match and a table.
func football(path string, now time.Time) string {
	teams := []map[string]any{
		{"teamId": 1, "teamName": "FC Musterstadt", "shortName": "Musterstadt"},
		{"teamId": 2, "teamName": "SV Beispielhausen", "shortName": "Beispielhausen"},
		{"teamId": 3, "teamName": "VfB Demodorf", "shortName": "Demodorf"},
	}
	switch {
	case strings.Contains(path, "/getavailableteams/"):
		return mustJSON(teams)
	case strings.Contains(path, "/getbltable/"):
		return mustJSON([]map[string]any{
			{"teamInfoId": 1, "teamName": "FC Musterstadt", "shortName": "Musterstadt", "points": 25, "matches": 11, "goalDiff": 12},
			{"teamInfoId": 3, "teamName": "VfB Demodorf", "shortName": "Demodorf", "points": 20, "matches": 11, "goalDiff": 5},
			{"teamInfoId": 2, "teamName": "SV Beispielhausen", "shortName": "Beispielhausen", "points": 14, "matches": 11, "goalDiff": -4},
		})
	}
	return mustJSON([]map[string]any{
		{"matchDateTimeUTC": now.AddDate(0, 0, -6).UTC().Format(time.RFC3339), "team1": teams[1], "team2": teams[0], "matchIsFinished": true,
			"group":        map[string]any{"groupName": "11. Spieltag"},
			"matchResults": []map[string]any{{"resultTypeID": 2, "pointsTeam1": 1, "pointsTeam2": 2}}},
		{"matchDateTimeUTC": now.AddDate(0, 0, 3).UTC().Format(time.RFC3339), "team1": teams[0], "team2": teams[2], "matchIsFinished": false,
			"group": map[string]any{"groupName": "12. Spieltag"}, "matchResults": []any{}},
	})
}

// marketPrices is an aWATTar answer (#288): 48 hourly day-ahead prices from
// the requested start with a typical daily curve (cheap at night and around
// noon, expensive in the evening).
func marketPrices(req *http.Request) string {
	start, _ := strconv.ParseInt(req.URL.Query().Get("start"), 10, 64)
	curve := []float64{78, 72, 68, 66, 67, 74, 92, 118, 124, 105, 84, 61, 48, 45, 52, 70, 96, 138, 152, 141, 118, 102, 94, 86}
	data := make([]map[string]any, 0, 48)
	for h := range 48 {
		s := start + int64(h)*3_600_000
		data = append(data, map[string]any{"start_timestamp": s, "end_timestamp": s + 3_600_000, "marketprice": curve[h%24] + float64(h/24)*6, "unit": "Eur/MWh"})
	}
	return mustJSON(map[string]any{"object": "list", "data": data})
}
