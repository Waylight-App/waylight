package kernel

import "net/netip"

// ipv6ClientPrefixBits groups IPv6 clients by their /64 network: a single
// host usually controls a whole /64, so per-address limits would be useless.
const ipv6ClientPrefixBits = 64

// ClientGroup maps a client key to the key it is throttled under: IPv6
// addresses by their /64 network, everything else as it is.
func ClientGroup(key string) string {
	addr, err := netip.ParseAddr(key)
	if err != nil {
		return key
	}
	addr = addr.Unmap()
	if !addr.Is6() {
		return addr.String()
	}
	prefix, err := addr.WithZone("").Prefix(ipv6ClientPrefixBits)
	if err != nil {
		return key
	}
	return prefix.String()
}
