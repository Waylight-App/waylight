package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"waylight/internal/modules/reverseproxy/domain"
	"waylight/internal/shared/kernel"
)

// NginxManager reads the proxy hosts and certificates from the API of Nginx
// Proxy Manager 2. It signs in for each read; the token is not kept.
type NginxManager struct{ http *http.Client }

// NewNginxManager returns the reader.
func NewNginxManager(client *http.Client) *NginxManager { return &NginxManager{http: client} }

type proxyHost struct {
	DomainNames []string `json:"domain_names"`
	// Enabled is a number in older versions.
	Enabled flag `json:"enabled"`
	Meta    struct {
		NginxOnline *bool `json:"nginx_online"`
	} `json:"meta"`
}

// managerCertificate leaves out meta, which can hold keys and DNS
// credentials.
type managerCertificate struct {
	NiceName    string   `json:"nice_name"`
	DomainNames []string `json:"domain_names"`
	ExpiresOn   string   `json:"expires_on"`
}

// flag reads true and 1 alike.
type flag bool

// UnmarshalJSON implements json.Unmarshaler.
func (f *flag) UnmarshalJSON(b []byte) error {
	*f = string(b) == "true" || string(b) == "1"
	return nil
}

// Snapshot implements usecase.Reader.
func (n *NginxManager) Snapshot(ctx context.Context, s domain.Source) (domain.Snapshot, error) {
	token, err := n.signIn(ctx, s)
	if err != nil {
		return domain.Snapshot{}, err
	}
	var hosts []proxyHost
	if _, err := n.get(ctx, s.URL+"/api/nginx/proxy-hosts", token, &hosts); err != nil {
		return domain.Snapshot{}, err
	}
	var certificates []managerCertificate
	status, err := n.get(ctx, s.URL+"/api/nginx/certificates", token, &certificates)
	// An account may be allowed to see hosts but not certificates.
	hidden := status == http.StatusForbidden
	if err != nil && !hidden {
		return domain.Snapshot{}, err
	}
	snap := domain.Snapshot{NoCertificates: hidden}
	for _, h := range hosts {
		snap.Hosts = append(snap.Hosts, domain.Host{Source: s.Name, Name: shorten(strings.Join(h.DomainNames, ", ")), State: hostState(h)})
	}
	for _, c := range certificates {
		expires, ok := expiry(c.ExpiresOn)
		if !ok {
			continue
		}
		name := c.NiceName
		if name == "" {
			name = strings.Join(c.DomainNames, ", ")
		}
		snap.Certificates = append(snap.Certificates, domain.Certificate{Source: s.Name, Name: shorten(name), ExpiresAt: expires})
	}
	return snap, nil
}

// signIn exchanges the account for a token. The password goes in the body;
// the integration client follows no redirect that would carry it elsewhere.
func (n *NginxManager) signIn(ctx context.Context, s domain.Source) (string, error) {
	body, _ := json.Marshal(map[string]string{"identity": s.Username, "secret": s.Password}) // strings cannot fail
	req, err := newRequest(ctx, http.MethodPost, s.URL+"/api/tokens", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := do(n.http, req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	var answer struct {
		Token       string `json:"token"`
		Requires2FA bool   `json:"requires_2fa"`
		Error       *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	switch res.StatusCode {
	case http.StatusOK:
	case http.StatusTooManyRequests:
		return "", fmt.Errorf("%w: %w", domain.ErrTooManyAttempts, kernel.ErrTargetAuth)
	case http.StatusBadRequest:
		// A wrong password is a 400 with an error object.
		if decode(res.Body, &answer) == nil && answer.Error != nil {
			return "", fmt.Errorf("%w: sign-in refused", kernel.ErrTargetAuth)
		}
		return "", fmt.Errorf("%w: %s", kernel.ErrTargetWrongService, res.Status)
	default:
		return "", statusError(res)
	}
	if err := decode(res.Body, &answer); err != nil {
		return "", err
	}
	switch {
	case answer.Requires2FA:
		return "", fmt.Errorf("%w: %w", domain.ErrTwoFactor, kernel.ErrTargetAuth)
	case answer.Token == "":
		return "", fmt.Errorf("%w: no token in the answer", kernel.ErrTargetWrongService)
	}
	return answer.Token, nil
}

// get reads one list and returns the HTTP status, 0 without an answer.
func (n *NginxManager) get(ctx context.Context, target, token string, dst any) (int, error) {
	req, err := newRequest(ctx, http.MethodGet, target, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := do(n.http, req)
	if err != nil {
		return 0, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return res.StatusCode, statusError(res)
	}
	return res.StatusCode, decode(res.Body, dst)
}

// hostState reports a host whose nginx configuration was rejected as an
// error.
func hostState(h proxyHost) domain.State {
	switch {
	case !bool(h.Enabled):
		return domain.StateDisabled
	case h.Meta.NginxOnline != nil && !*h.Meta.NginxOnline:
		return domain.StateError
	}
	return domain.StateOK
}

// expiry reads the ISO time of the API and the database format some versions
// pass through, which counts as UTC.
func expiry(value string) (time.Time, bool) {
	for _, layout := range []string{time.RFC3339, time.DateTime} {
		if t, err := time.Parse(layout, value); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}
