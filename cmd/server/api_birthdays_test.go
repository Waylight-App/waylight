package main

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strings"
	"time"
)

func init() {
	registerModuleE2E(moduleE2E{
		Name: "birthdays",
		Upstream: func(mux *http.ServeMux) {
			// A CardDAV address book with one contact whose birthday is today.
			// A birthday calendar with one all-day event, far from today.
			mux.HandleFunc("/birthdays.ics", func(w http.ResponseWriter, _ *http.Request) {
				day := time.Now().AddDate(0, 0, 40).Format("20060102")
				_, _ = io.WriteString(w, "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nBEGIN:VEVENT\r\nUID:d1\r\nDTSTART;VALUE=DATE:1985"+day[4:]+
					"\r\nRRULE:FREQ=YEARLY\r\nSUMMARY:Dora's birthday\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n")
			})
			mux.HandleFunc("/carddav/contacts/", func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "REPORT" {
					w.WriteHeader(http.StatusMethodNotAllowed)
					return
				}
				bday := time.Now().Format("2006") + time.Now().Format("-01-02")
				w.WriteHeader(http.StatusMultiStatus)
				_, _ = io.WriteString(w, `<d:multistatus xmlns:d="DAV:" xmlns:card="urn:ietf:params:xml:ns:carddav"><d:response><d:href>/carddav/contacts/c1.vcf</d:href>`+
					`<d:propstat><d:prop><card:address-data>BEGIN:VCARD&#13;&#10;UID:c1&#13;&#10;FN:Carla&#13;&#10;BDAY:--`+bday[5:]+`&#13;&#10;END:VCARD&#13;&#10;</card:address-data></d:prop>`+
					`<d:status>HTTP/1.1 200 OK</d:status></d:propstat></d:response></d:multistatus>`)
			})
		},
		Check: func(e e2eEnv) {
			t, c := e.t, e.c
			c.do(http.MethodPost, "/api/birthdays", obj{"name": "Anna", "month": 2, "day": 30}, http.StatusUnprocessableEntity)
			c.do(http.MethodPost, "/api/birthdays", obj{"name": "Anna", "month": 2, "day": 29, "year": 1992}, http.StatusCreated)

			// vCard import: Anna is already there, Bernd is new. His birthday lies
			// ahead of today's so the CardDAV contact stays first in the list.
			bernd := time.Now().AddDate(0, 0, 10).Format("01-02")
			vcf := "BEGIN:VCARD\r\nFN:Anna\r\nBDAY:1992-02-29\r\nEND:VCARD\r\nBEGIN:VCARD\r\nFN:Bernd\r\nBDAY:--" + bernd + "\r\nEND:VCARD\r\n"
			req, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, c.base+"/api/birthdays/import", bytes.NewBufferString(vcf))
			req.Header.Set("Content-Type", "text/vcard")
			req.Header.Set("X-CSRF-Token", c.csrf)
			res, err := c.http.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			body, _ := io.ReadAll(res.Body)
			res.Body.Close()
			if res.StatusCode != http.StatusOK || !strings.Contains(string(body), `"added":1`) || !strings.Contains(string(body), `"duplicates":1`) {
				t.Fatalf("import: %d %s", res.StatusCode, body)
			}

			var s obj
			c.json(http.MethodPut, "/api/birthdays/settings", obj{"remindEnabled": true, "remindAt": "08:00",
				"cardDavUrl": e.up.URL + "/carddav/contacts", "username": "u", "password": "secret"}, http.StatusOK, &s)
			if s["hasPassword"] != true || s["password"] != nil {
				t.Fatalf("settings: %v", s)
			}
			// A calendar link with an all-day event: read when saved, replaced by the sync.
			c.json(http.MethodPut, "/api/birthdays/settings", obj{"remindAt": "08:00", "icsUrl": e.up.URL + "/birthdays.ics",
				"cardDavUrl": e.up.URL + "/carddav/contacts", "username": "u"}, http.StatusOK, &s)
			if s["icsUrl"] != e.up.URL+"/birthdays.ics" {
				t.Fatalf("settings: %v", s)
			}
			var list []obj
			c.json(http.MethodGet, "/api/birthdays", nil, http.StatusOK, &list)
			if len(list) != 4 || list[2]["name"] != "Dora" || list[2]["source"] != "icsfeed" {
				t.Fatalf("calendar entry: %v", list)
			}
			c.do(http.MethodDelete, "/api/birthdays/"+list[2]["id"].(string), nil, http.StatusUnprocessableEntity)
			c.json(http.MethodPut, "/api/birthdays/settings", obj{"remindAt": "08:00",
				"cardDavUrl": e.up.URL + "/carddav/contacts", "username": "u"}, http.StatusOK, &s)
			c.json(http.MethodGet, "/api/birthdays", nil, http.StatusOK, &list)
			if len(list) != 3 || list[0]["name"] != "Carla" || list[0]["inDays"] != float64(0) || list[0]["source"] != "carddav" {
				t.Fatalf("list: %v", list)
			}
			c.do(http.MethodDelete, "/api/birthdays/"+list[0]["id"].(string), nil, http.StatusUnprocessableEntity)
			c.json(http.MethodGet, "/api/birthdays?limit=1", nil, http.StatusOK, &list)
			if len(list) != 1 {
				t.Fatalf("limit: %v", list)
			}
		},
	})
}
