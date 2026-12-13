// Package oidc is a small OpenID Connect relying party: discovery, the
// authorization code flow with PKCE (S256) and ID token validation (RS256,
// ES256) against the provider's JWKS. It implements only what Waylight
// needs and uses the standard library only (ADR 0013).
//
// Ring: Frameworks & Drivers.
package oidc

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"
)

// clockSkew tolerates small clock differences between provider and server.
const clockSkew = 2 * time.Minute

// jwksTTL bounds how long signing keys are cached (key rotation).
const jwksTTL = time.Hour

// Config identifies the client at the provider.
type Config struct {
	Issuer       string
	ClientID     string
	ClientSecret string
	RedirectURL  string
	// LogoutURL, when set, is used instead of the discovered
	// end_session_endpoint (#1070).
	LogoutURL string
	// GroupsClaim names a claim with a list of groups (e.g. "groups" or
	// "roles"); empty reads none. Used by single sign-on for members (#302).
	GroupsClaim string
	// Tenants turns the provider into a Microsoft multi-tenant endpoint
	// (#537), such as https://login.microsoftonline.com/common/v2.0: the
	// issuer of an ID token then names the account's directory
	// (https://login.microsoftonline.com/{tid}/v2.0, with the tid claim),
	// and only the directories listed here may sign in. Empty keeps the
	// single issuer of Issuer.
	Tenants []string
}

// ErrTenantNotAllowed is returned for an ID token of a directory that is
// not in Config.Tenants.
var ErrTenantNotAllowed = errors.New("id token: directory not allowed")

// tenantPlaceholder is how Microsoft's discovery document of a multi-tenant
// endpoint writes the directory in its issuer.
const tenantPlaceholder = "{tenantid}"

// Identity is the verified subject of an ID token.
type Identity struct {
	// Issuer is the verified issuer of the token; for a multi-tenant
	// provider it names the account's directory.
	Issuer        string
	Subject       string
	Email         string
	EmailVerified bool
	Name          string
	// Username is preferred_username, a short login name some providers send.
	Username string
	// Groups come from Config.GroupsClaim; nil without it.
	Groups []string
}

// Provider talks to one OpenID provider.
type Provider struct {
	cfg    Config
	client *http.Client
	now    func() time.Time

	mu        sync.Mutex
	discovery *discovery
	keys      map[string]crypto.PublicKey
	keysAt    time.Time
}

type discovery struct {
	Issuer        string `json:"issuer"`
	AuthEndpoint  string `json:"authorization_endpoint"`
	TokenEndpoint string `json:"token_endpoint"`
	JWKSURI       string `json:"jwks_uri"`
	// DeviceEndpoint is the device authorization endpoint (RFC 8628), if any.
	DeviceEndpoint string `json:"device_authorization_endpoint"`
	// EndSessionEndpoint ends the session at the provider (OpenID Connect
	// RP-Initiated Logout), if the provider offers it.
	EndSessionEndpoint string `json:"end_session_endpoint"`
}

// New returns a provider; discovery happens lazily on first use.
func New(cfg Config, client *http.Client, now func() time.Time) *Provider {
	cfg.Issuer = strings.TrimRight(cfg.Issuer, "/")
	return &Provider{cfg: cfg, client: client, now: now}
}

// Issuer is the provider's issuer URL as configured, without a trailing slash.
func (p *Provider) Issuer() string { return p.cfg.Issuer }

func (p *Provider) getJSON(ctx context.Context, u string, v any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	res, err := p.client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("%s answered %s", u, res.Status)
	}
	return json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(v)
}

func (p *Provider) discover(ctx context.Context) (*discovery, error) {
	p.mu.Lock()
	d := p.discovery
	p.mu.Unlock()
	if d != nil {
		return d, nil
	}
	var doc discovery
	if err := p.getJSON(ctx, p.cfg.Issuer+"/.well-known/openid-configuration", &doc); err != nil {
		return nil, fmt.Errorf("oidc discovery: %w", err)
	}
	if len(p.cfg.Tenants) > 0 {
		// A multi-tenant endpoint has no issuer of its own; its document
		// names the template that verify fills with the token's directory.
		if !strings.Contains(doc.Issuer, tenantPlaceholder) {
			return nil, fmt.Errorf("oidc discovery: %q is no multi-tenant issuer", doc.Issuer)
		}
	} else if strings.TrimRight(doc.Issuer, "/") != p.cfg.Issuer {
		return nil, fmt.Errorf("oidc discovery: issuer %q does not match %q", doc.Issuer, p.cfg.Issuer)
	}
	if doc.AuthEndpoint == "" || doc.TokenEndpoint == "" || doc.JWKSURI == "" {
		return nil, errors.New("oidc discovery: endpoints missing")
	}
	p.mu.Lock()
	p.discovery = &doc
	p.mu.Unlock()
	return &doc, nil
}

// EndSessionURL returns the provider's end-session URL for this client, or
// "" when the provider advertises none (#1061). Without it a sign-in page
// that redirects to the provider would sign the person straight back in.
func (p *Provider) EndSessionURL(ctx context.Context) (string, error) {
	if p.cfg.LogoutURL != "" {
		return p.cfg.LogoutURL, nil
	}
	d, err := p.discover(ctx)
	if err != nil || d.EndSessionEndpoint == "" {
		return "", err
	}
	sep := "?"
	if strings.Contains(d.EndSessionEndpoint, "?") {
		sep = "&"
	}
	return d.EndSessionEndpoint + sep + url.Values{"client_id": {p.cfg.ClientID}}.Encode(), nil
}

// PKCEChallenge returns the S256 code challenge for verifier.
func PKCEChallenge(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

// AuthCodeURL returns the URL the browser is sent to.
func (p *Provider) AuthCodeURL(ctx context.Context, state, nonce, verifier string) (string, error) {
	d, err := p.discover(ctx)
	if err != nil {
		return "", err
	}
	q := url.Values{
		"response_type":         {"code"},
		"client_id":             {p.cfg.ClientID},
		"redirect_uri":          {p.cfg.RedirectURL},
		"scope":                 {"openid email profile"},
		"state":                 {state},
		"nonce":                 {nonce},
		"code_challenge":        {PKCEChallenge(verifier)},
		"code_challenge_method": {"S256"},
	}
	sep := "?"
	if strings.Contains(d.AuthEndpoint, "?") {
		sep = "&"
	}
	return d.AuthEndpoint + sep + q.Encode(), nil
}

// Exchange redeems the authorization code and returns the verified identity.
func (p *Provider) Exchange(ctx context.Context, code, verifier, nonce string) (Identity, error) {
	d, err := p.discover(ctx)
	if err != nil {
		return Identity{}, err
	}
	form := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"redirect_uri":  {p.cfg.RedirectURL},
		"code_verifier": {verifier},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, d.TokenEndpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return Identity{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetBasicAuth(url.QueryEscape(p.cfg.ClientID), url.QueryEscape(p.cfg.ClientSecret))
	res, err := p.client.Do(req)
	if err != nil {
		return Identity{}, fmt.Errorf("oidc token request: %w", err)
	}
	defer res.Body.Close()
	var body struct {
		IDToken string `json:"id_token"`
		Error   string `json:"error"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&body); err != nil {
		return Identity{}, fmt.Errorf("oidc token response: %w", err)
	}
	if res.StatusCode != http.StatusOK || body.IDToken == "" {
		return Identity{}, fmt.Errorf("oidc token request failed: %s %s", res.Status, body.Error)
	}
	return p.Verify(ctx, body.IDToken, nonce)
}

type header struct {
	Alg string `json:"alg"`
	Kid string `json:"kid"`
}

type claims struct {
	Iss           string          `json:"iss"`
	Sub           string          `json:"sub"`
	Aud           json.RawMessage `json:"aud"`
	Exp           int64           `json:"exp"`
	Iat           int64           `json:"iat"`
	Nonce         string          `json:"nonce"`
	Email         string          `json:"email"`
	EmailVerified bool            `json:"email_verified"`
	Name          string          `json:"name"`
	Username      string          `json:"preferred_username"`
	// Tid is the directory of a Microsoft account (#537).
	Tid string `json:"tid"`
}

func (c claims) audience() []string {
	var one string
	if json.Unmarshal(c.Aud, &one) == nil {
		return []string{one}
	}
	var many []string
	_ = json.Unmarshal(c.Aud, &many)
	return many
}

// Verify validates an ID token: signature (RS256/ES256 only), issuer,
// audience, expiry, issue time and nonce.
func (p *Provider) Verify(ctx context.Context, raw, nonce string) (Identity, error) {
	return p.verify(ctx, raw, nonce, true)
}

// expectedIssuer is the issuer an ID token must carry: the configured one,
// or for a multi-tenant provider the template filled with the token's
// directory, which must be one of Config.Tenants.
func (p *Provider) expectedIssuer(ctx context.Context, tid string) (string, error) {
	if len(p.cfg.Tenants) == 0 {
		return p.cfg.Issuer, nil
	}
	if tid == "" || !slices.Contains(p.cfg.Tenants, tid) {
		return "", ErrTenantNotAllowed
	}
	d, err := p.discover(ctx)
	if err != nil {
		return "", err
	}
	return strings.TrimRight(strings.ReplaceAll(d.Issuer, tenantPlaceholder, tid), "/"), nil
}

// verify checks an ID token; withNonce is false only for the device flow,
// which has no nonce (its device code is single use and never leaves the
// server).
func (p *Provider) verify(ctx context.Context, raw, nonce string, withNonce bool) (Identity, error) {
	parts := strings.Split(raw, ".")
	if len(parts) != 3 {
		return Identity{}, errors.New("id token: malformed")
	}
	var h header
	if err := decodePart(parts[0], &h); err != nil {
		return Identity{}, fmt.Errorf("id token header: %w", err)
	}
	if h.Alg != "RS256" && h.Alg != "ES256" {
		return Identity{}, fmt.Errorf("id token: algorithm %q not allowed", h.Alg)
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return Identity{}, errors.New("id token: bad signature encoding")
	}
	key, err := p.key(ctx, h.Kid)
	if err != nil {
		return Identity{}, err
	}
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if err := verifySignature(h.Alg, key, digest[:], sig); err != nil {
		return Identity{}, err
	}
	var c claims
	if err := decodePart(parts[1], &c); err != nil {
		return Identity{}, fmt.Errorf("id token claims: %w", err)
	}
	issuer, err := p.expectedIssuer(ctx, c.Tid)
	if err != nil {
		return Identity{}, err
	}
	now := p.now()
	switch {
	case strings.TrimRight(c.Iss, "/") != issuer:
		return Identity{}, errors.New("id token: wrong issuer")
	case !contains(c.audience(), p.cfg.ClientID):
		return Identity{}, errors.New("id token: wrong audience")
	case c.Exp == 0 || now.After(time.Unix(c.Exp, 0).Add(clockSkew)):
		return Identity{}, errors.New("id token: expired")
	case c.Iat != 0 && time.Unix(c.Iat, 0).After(now.Add(clockSkew)):
		return Identity{}, errors.New("id token: issued in the future")
	case withNonce && (nonce == "" || c.Nonce != nonce):
		return Identity{}, errors.New("id token: wrong nonce")
	case c.Sub == "":
		return Identity{}, errors.New("id token: no subject")
	}
	id := Identity{Issuer: issuer, Subject: c.Sub, Email: c.Email, EmailVerified: c.EmailVerified, Name: c.Name, Username: c.Username}
	if p.cfg.GroupsClaim != "" {
		var all map[string]json.RawMessage
		if err := decodePart(parts[1], &all); err == nil {
			id.Groups = listClaim(all[p.cfg.GroupsClaim])
		}
	}
	return id, nil
}

// listClaim reads a claim that is a list of strings or a single string;
// anything else (missing, numbers, objects) counts as no groups.
func listClaim(raw json.RawMessage) []string {
	var many []string
	if json.Unmarshal(raw, &many) == nil {
		return many
	}
	var one string
	if json.Unmarshal(raw, &one) == nil && one != "" {
		return []string{one}
	}
	return []string{}
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

func decodePart(s string, v any) error {
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

func verifySignature(alg string, key crypto.PublicKey, digest, sig []byte) error {
	switch alg {
	case "RS256":
		k, ok := key.(*rsa.PublicKey)
		if !ok || rsa.VerifyPKCS1v15(k, crypto.SHA256, digest, sig) != nil {
			return errors.New("id token: invalid signature")
		}
	case "ES256":
		k, ok := key.(*ecdsa.PublicKey)
		if !ok || len(sig) != 64 {
			return errors.New("id token: invalid signature")
		}
		r, s := new(big.Int).SetBytes(sig[:32]), new(big.Int).SetBytes(sig[32:])
		if !ecdsa.Verify(k, digest, r, s) {
			return errors.New("id token: invalid signature")
		}
	}
	return nil
}

// key returns the signing key kid, refreshing the JWKS when it is unknown
// or older than jwksTTL (key rotation).
func (p *Provider) key(ctx context.Context, kid string) (crypto.PublicKey, error) {
	p.mu.Lock()
	k, ok := p.keys[kid]
	fresh := p.now().Sub(p.keysAt) < jwksTTL
	p.mu.Unlock()
	if ok && fresh {
		return k, nil
	}
	d, err := p.discover(ctx)
	if err != nil {
		return nil, err
	}
	var set struct {
		Keys []jwk `json:"keys"`
	}
	if err := p.getJSON(ctx, d.JWKSURI, &set); err != nil {
		return nil, fmt.Errorf("oidc jwks: %w", err)
	}
	keys := map[string]crypto.PublicKey{}
	for _, j := range set.Keys {
		if pk, err := j.publicKey(); err == nil {
			keys[j.Kid] = pk
		}
	}
	p.mu.Lock()
	p.keys, p.keysAt = keys, p.now()
	p.mu.Unlock()
	if k, ok := keys[kid]; ok {
		return k, nil
	}
	return nil, errors.New("id token: unknown signing key")
}

type jwk struct {
	Kty string `json:"kty"`
	Kid string `json:"kid"`
	Use string `json:"use"`
	N   string `json:"n"`
	E   string `json:"e"`
	Crv string `json:"crv"`
	X   string `json:"x"`
	Y   string `json:"y"`
}

func (j jwk) publicKey() (crypto.PublicKey, error) {
	if j.Use != "" && j.Use != "sig" {
		return nil, errors.New("not a signing key")
	}
	switch j.Kty {
	case "RSA":
		n, err1 := base64.RawURLEncoding.DecodeString(j.N)
		e, err2 := base64.RawURLEncoding.DecodeString(j.E)
		if err1 != nil || err2 != nil || len(e) > 4 {
			return nil, errors.New("bad rsa key")
		}
		exp := 0
		for _, b := range e {
			exp = exp<<8 | int(b)
		}
		return &rsa.PublicKey{N: new(big.Int).SetBytes(n), E: exp}, nil
	case "EC":
		if j.Crv != "P-256" {
			return nil, errors.New("unsupported curve")
		}
		x, err1 := base64.RawURLEncoding.DecodeString(j.X)
		y, err2 := base64.RawURLEncoding.DecodeString(j.Y)
		if err1 != nil || err2 != nil || len(x) > 32 || len(y) > 32 {
			return nil, errors.New("bad ec key")
		}
		point := make([]byte, 65)
		point[0] = 4 // uncompressed
		copy(point[33-len(x):33], x)
		copy(point[65-len(y):], y)
		// Rejects points that are not on the curve.
		return ecdsa.ParseUncompressedPublicKey(elliptic.P256(), point)
	}
	return nil, errors.New("unsupported key type")
}
