package domain

import (
	"cmp"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"

	"waylight/internal/shared/kernel"
)

// Proxy is a supported reverse proxy.
type Proxy string

// Supported reverse proxies.
const (
	ProxyTraefik      Proxy = "traefik"
	ProxyNginxManager Proxy = "nginxproxymanager"
)

// Proxies lists every supported reverse proxy.
func Proxies() []Proxy { return []Proxy{ProxyTraefik, ProxyNginxManager} }

// Title is the product name in its own spelling.
func (p Proxy) Title() string {
	switch p {
	case ProxyTraefik:
		return "Traefik"
	case ProxyNginxManager:
		return "Nginx Proxy Manager"
	}
	return string(p)
}

// Limits of the module.
const (
	// MaxSources bounds the proxies one widget asks.
	MaxSources = 10
	// MaxHosts and MaxCertificates bound what is listed; a tile cannot show
	// more.
	MaxHosts        = 50
	MaxCertificates = 20
	// ExpiringWithin is when a certificate is highlighted. Both proxies
	// renew Let's Encrypt certificates about 30 days ahead, so one this
	// close has been failing to renew for a while.
	ExpiringWithin = 14 * 24 * time.Hour
)

const day = 24 * time.Hour

// ErrNotConfigured is returned while there is no usable connection.
var ErrNotConfigured = kernel.NewPublicError(kernel.ErrNotFound, "No Traefik or Nginx Proxy Manager connection is set up yet.")

// ErrTraefikRefused covers the authentication in front of Traefik's API.
var ErrTraefikRefused = kernel.NewPublicError(kernel.ErrInvalid, "Traefik does not accept the sign-in. Check the user name and password.")

// ErrNginxManagerRefused covers a wrong account and missing permissions.
var ErrNginxManagerRefused = kernel.NewPublicError(kernel.ErrInvalid, "Nginx Proxy Manager does not accept the sign-in. Check the email, password and permissions.")

// ErrTwoFactor means the account needs a code Waylight cannot give.
var ErrTwoFactor = kernel.NewPublicError(kernel.ErrInvalid, "This account uses two-factor sign-in, which is not supported. Use an account without it.")

// ErrTooManyAttempts is the rate limit of Nginx Proxy Manager's sign-in.
var ErrTooManyAttempts = kernel.NewPublicError(kernel.ErrInvalid, "Nginx Proxy Manager has paused sign-ins after too many attempts. Try again later.")

// ErrSignInIncomplete means a connection holds only half a sign-in.
var ErrSignInIncomplete = kernel.NewPublicError(kernel.ErrInvalid, "Enter both the user name and the password, or neither.")

// ErrSignInMissing means a connection lacks what Nginx Proxy Manager needs.
var ErrSignInMissing = kernel.NewPublicError(kernel.ErrInvalid, "Nginx Proxy Manager needs an email address and a password.")

// ErrServer means the proxy, or something in front of it, failed.
var ErrServer = kernel.NewPublicError(kernel.ErrUnavailable, "The reverse proxy answers with a server error. Try again later.")

// ErrBusy is a rate limit on reading.
var ErrBusy = kernel.NewPublicError(kernel.ErrUnavailable, "The reverse proxy refuses further requests for now. Try again later.")

// ErrAnswerTooLarge means an answer exceeds what is read.
var ErrAnswerTooLarge = kernel.NewPublicError(kernel.ErrUnavailable, "The answer of the reverse proxy is too large to read.")

// Source is one reverse proxy to read.
type Source struct {
	Proxy Proxy
	Name  string
	URL   string
	// Username is the email address for Nginx Proxy Manager. Traefik needs
	// both or neither, depending on what protects its API.
	Username string
	Password string
}

// NewSource validates the proxy and address; the name defaults to the
// product. Whether the sign-in is complete is up to Problem, so that a saved
// connection with a faulty one is reported instead of left out.
func NewSource(proxy Proxy, name, rawURL, username, password string) (Source, error) {
	if !slices.Contains(Proxies(), proxy) {
		return Source{}, kernel.NewValidationError("proxy", "Choose Traefik or Nginx Proxy Manager.")
	}
	rawURL = strings.TrimRight(strings.TrimSpace(rawURL), "/")
	u, err := url.Parse(rawURL)
	// Credentials in the address would be stored and logged unencrypted.
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil {
		return Source{}, kernel.NewValidationError("url", "The address must look like http://proxy.example.lan:8080.")
	}
	return Source{Proxy: proxy, Name: cmp.Or(strings.TrimSpace(name), proxy.Title()), URL: rawURL,
		Username: strings.TrimSpace(username), Password: password}, nil
}

// Problem is why the sign-in cannot work, or nil. It counts as refused.
func (s Source) Problem() error {
	var problem error
	switch {
	case s.Proxy == ProxyNginxManager && (s.Username == "" || s.Password == ""):
		problem = ErrSignInMissing
	case (s.Username == "") != (s.Password == ""):
		problem = ErrSignInIncomplete
	default:
		return nil
	}
	return fmt.Errorf("%w: %w", problem, kernel.ErrTargetAuth)
}

// Limit keeps at most MaxSources, taking turns between the proxies, so that
// many connections of one kind do not shut out the other.
func Limit(sources []Source) []Source {
	var out []Source
	for turn := 0; len(out) < min(len(sources), MaxSources); turn++ {
		seen := map[Proxy]int{}
		for _, s := range sources {
			if seen[s.Proxy] == turn && len(out) < MaxSources {
				out = append(out, s)
			}
			seen[s.Proxy]++
		}
	}
	return out
}

// State is how a host or router is doing.
type State string

// States, in the order hosts are listed.
const (
	StateError   State = "error"
	StateWarning State = "warning"
	StateOK      State = "ok"
	// StateDisabled is a host that was switched off on purpose.
	StateDisabled State = "disabled"
)

var stateOrder = []State{StateError, StateWarning, StateOK, StateDisabled}

// Host is a proxy host of Nginx Proxy Manager or a router of Traefik.
type Host struct {
	Source string
	Name   string
	State  State
}

// Validity is how close a certificate is to its end.
type Validity string

// Validities of a certificate.
const (
	ValidityValid    Validity = "valid"
	ValidityExpiring Validity = "expiring"
	ValidityExpired  Validity = "expired"
)

// Certificate is a certificate a proxy serves.
type Certificate struct {
	Source    string
	Name      string
	ExpiresAt time.Time
	// Validity and DaysLeft are set by Merge.
	Validity Validity
	DaysLeft int
}

// judge sets what depends on the current time.
func (c *Certificate) judge(now time.Time) {
	left := c.ExpiresAt.Sub(now)
	c.DaysLeft = int(left / day)
	switch {
	case left <= 0:
		c.Validity = ValidityExpired
	case left < ExpiringWithin:
		c.Validity = ValidityExpiring
	default:
		c.Validity = ValidityValid
	}
}

// Snapshot is what one proxy reports.
type Snapshot struct {
	Hosts        []Host
	Certificates []Certificate
	// NoCertificates means the proxy does not tell about certificates.
	NoCertificates bool
}

// SourceStatus summarises one proxy.
type SourceStatus struct {
	Proxy          Proxy
	Name           string
	NoCertificates bool
	// Err is why the proxy could not be read, nil when it answered.
	Err error
}

// Overview merges what all asked proxies report.
type Overview struct {
	Sources []SourceStatus
	// Hosts lists at most MaxHosts, errors first.
	Hosts []Host
	// Total and Errors count every host, listed or not.
	Total  int
	Errors int
	// Certificates lists at most MaxCertificates, the next to end first.
	Certificates []Certificate
	// Expiring counts every expired or expiring certificate.
	Expiring int
}

// Merge combines the snapshots in source order; errs[i] is why source i did
// not answer. The snapshots are not changed.
func Merge(sources []Source, snaps []Snapshot, errs []error, now time.Time) Overview {
	var o Overview
	for i, s := range sources {
		o.Sources = append(o.Sources, SourceStatus{Proxy: s.Proxy, Name: s.Name, NoCertificates: snaps[i].NoCertificates, Err: errs[i]})
		o.Hosts = append(o.Hosts, snaps[i].Hosts...)
		o.Certificates = append(o.Certificates, snaps[i].Certificates...)
	}
	slices.SortStableFunc(o.Hosts, func(a, b Host) int {
		return cmp.Or(
			cmp.Compare(slices.Index(stateOrder, a.State), slices.Index(stateOrder, b.State)),
			cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)),
		)
	})
	o.Total = len(o.Hosts)
	for _, h := range o.Hosts {
		if h.State == StateError {
			o.Errors++
		}
	}
	slices.SortStableFunc(o.Certificates, func(a, b Certificate) int { return a.ExpiresAt.Compare(b.ExpiresAt) })
	for i := range o.Certificates {
		o.Certificates[i].judge(now)
		if o.Certificates[i].Validity != ValidityValid {
			o.Expiring++
		}
	}
	o.Hosts = o.Hosts[:min(o.Total, MaxHosts)]
	o.Certificates = o.Certificates[:min(len(o.Certificates), MaxCertificates)]
	return o
}
