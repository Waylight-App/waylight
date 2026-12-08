package domain

import (
	"net/url"
	"regexp"
	"strings"

	"waylight/internal/shared/kernel"
)

// MaxURLLength limits the configured address.
const MaxURLLength = 2048

// hostPattern is what may appear in a Content-Security-Policy source: ASCII
// host names and IPv4 addresses with an optional port. The policy syntax has
// no form for IPv6 literals or underscores (browsers drop such a source), and
// anything else (spaces, semicolons, wildcards) would change the meaning of
// the header.
var hostPattern = regexp.MustCompile(`^[a-z0-9-]+(\.[a-z0-9-]+)*\.?(:[0-9]{1,5})?$`)

var defaultPorts = map[string]string{"http": "80", "https": "443"}

// Address is a web page that may be shown in a frame.
type Address struct {
	url    string
	origin string
}

// URL returns the address of the page.
func (a Address) URL() string { return a.url }

// Origin returns scheme, host and port, the source the frame is limited to.
func (a Address) Origin() string { return a.origin }

// NewAddress validates raw. ownHosts are the hosts Waylight itself is
// reached under: framing one of them would hand the page the same origin as
// the dashboard.
func NewAddress(raw string, ownHosts ...string) (Address, error) {
	raw = strings.TrimSpace(raw)
	u, err := url.Parse(raw)
	if err != nil || len(raw) > MaxURLLength || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil {
		return Address{}, kernel.NewValidationError("url", "The address must start with http:// or https:// and must not contain a password.")
	}
	host := strings.ToLower(u.Host)
	if !hostPattern.MatchString(host) {
		return Address{}, kernel.NewValidationError("url", "The host of the address is not supported.")
	}
	for _, own := range ownHosts {
		if own != "" && canonicalHost(host) == canonicalHost(own) {
			return Address{}, kernel.NewValidationError("url", "Waylight cannot be embedded in itself.")
		}
	}
	return Address{url: u.String(), origin: u.Scheme + "://" + host}, nil
}

// canonicalHost drops what does not change the server a host names. Both
// default ports are dropped because a reverse proxy may hide the scheme.
func canonicalHost(host string) string {
	host = strings.ToLower(host)
	for _, port := range defaultPorts {
		host = strings.TrimSuffix(host, ":"+port)
	}
	return strings.TrimSuffix(host, ".")
}
