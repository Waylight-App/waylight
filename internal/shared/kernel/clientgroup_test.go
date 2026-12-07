package kernel

import "testing"

func TestClientGroup(t *testing.T) {
	for in, want := range map[string]string{
		"2001:db8:1:2:aaaa::1": "2001:db8:1:2::/64",
		"::ffff:192.0.2.7":     "192.0.2.7",
		"192.0.2.7":            "192.0.2.7",
		"unknown":              "unknown",
	} {
		if got := ClientGroup(in); got != want {
			t.Errorf("ClientGroup(%q) = %q, want %q", in, got, want)
		}
	}
}
