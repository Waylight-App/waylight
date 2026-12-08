//go:build ee

package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"net/http"
	"testing"
	"time"

	"waylight/ee/licence/domain"
)

// TestTeamCalendar checks the team calendar of #299: sharing a connected
// account needs the licence. Subscriptions are shared without one
// (TestFamilyTemplateSharing).
func TestTeamCalendar(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	saved, savedMembers := licencePublicKey, membersEnabled
	licencePublicKey, membersEnabled = pub, true
	t.Cleanup(func() { licencePublicKey, membersEnabled = saved, savedMembers })

	up := fakeUpstream(t)
	srv := newTestServer(t, up.URL)
	owner := newClient(t, srv.URL)
	var session obj
	owner.json(http.MethodPost, "/api/auth/setup", obj{"setupToken": "e2e-setup-token-0123", "password": "e2e-password-123"}, http.StatusOK, &session)
	owner.csrf = session["csrfToken"].(string)
	owner.do(http.MethodPost, "/api/auth/members", obj{"name": "anna", "password": "member-password-1"}, http.StatusCreated)
	login := func(name, pw string) *client {
		c := newClient(t, srv.URL)
		var s obj
		c.json(http.MethodPost, "/api/auth/login", obj{"username": name, "password": pw}, http.StatusOK, &s)
		c.csrf = s["csrfToken"].(string)
		return c
	}
	a := login("anna", "member-password-1")

	// Without the licence: no sharing.
	a.do(http.MethodPut, "/api/teamcalendar/accounts/nope", obj{"visibility": "everyone"}, http.StatusForbidden)
	now := time.Now().UTC()
	key := domain.Sign(domain.Licence{ID: "t", Licensee: "Example GmbH", Issued: now, Until: now.AddDate(1, 0, 0), Seats: 5,
		Features: []string{"absences"}}, priv)
	owner.do(http.MethodPut, "/api/licence", obj{"key": key}, http.StatusOK)

	var accounts []obj
	a.json(http.MethodGet, "/api/teamcalendar/accounts", nil, http.StatusOK, &accounts)
	if len(accounts) != 0 {
		t.Fatalf("connected accounts: %v", accounts)
	}
	// Not an account of one's own.
	a.do(http.MethodPut, "/api/teamcalendar/accounts/nope", obj{"visibility": "everyone"}, http.StatusNotFound)
}
