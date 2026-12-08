package gateway

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"time"

	"waylight/internal/modules/reverseproxy/domain"
)

// listAll asks for one page that holds everything; Traefik sends 100
// entries otherwise.
const listAll = "?per_page=10000"

const (
	// internalProvider marks the routers Traefik adds for itself.
	internalProvider = "internal"
	statusEnabled    = "enabled"
	statusWarning    = "warning"
)

// Traefik reads the HTTP routers and certificates from Traefik's API.
type Traefik struct{ http *http.Client }

// NewTraefik returns the reader.
func NewTraefik(client *http.Client) *Traefik { return &Traefik{http: client} }

type router struct {
	Name     string `json:"name"`
	Provider string `json:"provider"`
	Status   string `json:"status"`
}

type traefikCertificate struct {
	CommonName string    `json:"commonName"`
	SANs       []string  `json:"sans"`
	NotAfter   time.Time `json:"notAfter"`
}

// Snapshot implements usecase.Reader. The certificate list exists from
// Traefik 3.7 on.
func (t *Traefik) Snapshot(ctx context.Context, s domain.Source) (domain.Snapshot, error) {
	var routers []router
	if _, err := t.get(ctx, s, "/api/http/routers", &routers); err != nil {
		return domain.Snapshot{}, err
	}
	var certificates []traefikCertificate
	status, err := t.get(ctx, s, "/api/certificates", &certificates)
	missing := status == http.StatusNotFound
	if err != nil && !missing {
		return domain.Snapshot{}, err
	}
	snap := domain.Snapshot{NoCertificates: missing}
	routers = slices.DeleteFunc(routers, func(r router) bool { return r.Provider == internalProvider && r.Status == statusEnabled })
	named := map[string]int{}
	for _, r := range routers {
		named[shortName(r.Name)]++
	}
	for _, r := range routers {
		// The provider stays where it is all that tells two routers apart.
		name := shortName(r.Name)
		if named[name] > 1 {
			name = r.Name
		}
		snap.Hosts = append(snap.Hosts, domain.Host{Source: s.Name, Name: shorten(name), State: routerState(r.Status)})
	}
	for _, c := range certificates {
		name := c.CommonName
		if name == "" && len(c.SANs) > 0 {
			name = c.SANs[0]
		}
		if !c.NotAfter.IsZero() {
			snap.Certificates = append(snap.Certificates, domain.Certificate{Source: s.Name, Name: shorten(name), ExpiresAt: c.NotAfter})
		}
	}
	return snap, nil
}

// shortName drops the provider Traefik appends to a router name.
func shortName(name string) string {
	short, _, _ := strings.Cut(name, "@")
	return short
}

// get reads one list and returns the HTTP status, 0 without an answer.
func (t *Traefik) get(ctx context.Context, s domain.Source, path string, dst any) (int, error) {
	req, err := newRequest(ctx, http.MethodGet, s.URL+path+listAll, nil)
	if err != nil {
		return 0, err
	}
	// The API has no sign-in of its own; this is for the basic auth
	// middleware that usually protects it.
	if s.Username != "" {
		req.SetBasicAuth(s.Username, s.Password)
	}
	res, err := do(t.http, req)
	if err != nil {
		return 0, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return res.StatusCode, statusError(res)
	}
	return res.StatusCode, decode(res.Body, dst)
}

// routerState maps Traefik's status. It disables a router only because of an
// error; nobody can switch one off.
func routerState(status string) domain.State {
	switch status {
	case statusEnabled:
		return domain.StateOK
	case statusWarning:
		return domain.StateWarning
	}
	return domain.StateError
}
