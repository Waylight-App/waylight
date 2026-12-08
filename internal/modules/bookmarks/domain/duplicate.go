package domain

import (
	"net"
	"net/url"
	"strings"
)

// AddressKey returns the form under which two bookmarks count as the same
// address (#991): scheme and host are compared without case, the default
// port and trailing slashes of the path are ignored. Query and fragment can
// select another page, so they stay significant.
func AddressKey(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return raw
	}
	u.Scheme = strings.ToLower(u.Scheme)
	u.Host = strings.ToLower(u.Host)
	if host, port, err := net.SplitHostPort(u.Host); err == nil && port == defaultPorts[u.Scheme] {
		u.Host = strings.TrimSuffix(net.JoinHostPort(host, ""), ":")
	}
	u.Path, u.RawPath = strings.TrimRight(u.Path, "/"), strings.TrimRight(u.RawPath, "/")
	return u.String()
}

var defaultPorts = map[string]string{"http": "80", "https": "443"}

// DuplicateAddresses returns, by bookmark ID, the address key of every
// bookmark that shares it with another one of the list.
func DuplicateAddresses(list []Bookmark) map[string]string {
	ids := map[string][]string{}
	for _, b := range list {
		key := AddressKey(b.URL())
		ids[key] = append(ids[key], b.ID())
	}
	out := map[string]string{}
	for key, same := range ids {
		if len(same) < 2 {
			continue
		}
		for _, id := range same {
			out[id] = key
		}
	}
	return out
}
