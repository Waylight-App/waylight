package domain

import (
	"errors"
	"strings"
	"testing"

	"waylight/internal/shared/kernel"
)

func TestNewSource(t *testing.T) {
	fingerprint := strings.Repeat("AB:", 31) + "AB"
	s, err := NewSource(" ", " https://nas.example.lan/ ", " monitor ", " 1-key ", fingerprint)
	if err != nil || s.Name != "TrueNAS" || s.URL != "https://nas.example.lan" || s.Username != "monitor" ||
		s.APIKey != "1-key" || s.Fingerprint != strings.Repeat("ab", 32) || s.Problem() != nil {
		t.Fatalf("%+v, %v", s, err)
	}
	for _, u := range []string{"", "nas.example.lan", "ftp://nas", "https://u:p@nas", "https://nas?key=1"} {
		if _, err := NewSource("", u, "a", "b", ""); !errors.Is(err, kernel.ErrInvalid) {
			t.Errorf("%q: %v", u, err)
		}
	}
}

func TestAPastedInterfaceAddressIsCut(t *testing.T) {
	for in, want := range map[string]string{
		"https://nas.example.lan/ui":                    "https://nas.example.lan",
		"https://nas.example.lan/ui/storage?pool=1#top": "https://nas.example.lan",
		"https://home.example.lan/nas/ui/dashboard/":    "https://home.example.lan/nas",
		"https://home.example.lan/uix/":                 "https://home.example.lan/uix",
		"https://ui":                                    "https://ui",
	} {
		if s, err := NewSource("", in, "a", "b", ""); err != nil || s.URL != want {
			t.Errorf("%s: %q, %v", in, s.URL, err)
		}
	}
}

func TestProblems(t *testing.T) {
	cases := map[string]struct {
		url, user, key, fingerprint string
		want                        error
	}{
		"plain http":      {"http://nas.example.lan", "a", "b", "", ErrNeedsHTTPS},
		"no user":         {"https://nas", "", "b", "", ErrSignInMissing},
		"no key":          {"https://nas", "a", "", "", ErrSignInMissing},
		"short fingerpr.": {"https://nas", "a", "b", "abcd", ErrInvalidFingerprint},
		"no hex":          {"https://nas", "a", "b", strings.Repeat("zz", 32), ErrInvalidFingerprint},
		"upper scheme":    {"HTTPS://nas", "a", "b", "", nil},
	}
	for name, c := range cases {
		s, err := NewSource("", c.url, c.user, c.key, c.fingerprint)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		got := s.Problem()
		if !errors.Is(got, c.want) || (c.want != nil) != errors.Is(got, kernel.ErrTargetAuth) {
			t.Errorf("%s: %v", name, got)
		}
	}
}

func TestStatesAndSeverities(t *testing.T) {
	if PoolState("ONLINE", true, false) != StateOK || PoolState("ONLINE", true, true) != StateWarning ||
		PoolState("ONLINE", false, false) != StateError || PoolState("DEGRADED", true, false) != StateError {
		t.Error("pool states")
	}
	for level, want := range map[string]Severity{"INFO": SeverityInfo, "NOTICE": SeverityInfo, "WARNING": SeverityWarning,
		"CRITICAL": SeverityError, "EMERGENCY": SeverityError, "NEW": SeverityWarning} {
		if got := SeverityOf(level); got != want {
			t.Errorf("%s: %s", level, got)
		}
	}
}

func TestMergeOrdersCountsAndBounds(t *testing.T) {
	first := Snapshot{Pools: []Pool{{Name: "tank", State: StateOK}},
		Alerts: []Alert{{Text: "note", Severity: SeverityInfo}, {Text: "warm", Severity: SeverityWarning}}}
	var many Snapshot
	for range MaxPools {
		many.Pools = append(many.Pools, Pool{State: StateError})
	}
	for range MaxAlerts {
		many.Alerts = append(many.Alerts, Alert{Severity: SeverityError})
	}
	o := Merge([]Source{{Name: "a"}, {Name: "b"}, {Name: "c"}}, []Snapshot{first, many, {}}, []error{nil, nil, ErrBusy})
	if len(o.Sources) != 3 || o.Sources[2].Err == nil || o.PoolTotal != MaxPools+1 || len(o.Pools) != MaxPools ||
		o.Troubled != MaxPools || o.Pools[0].State != StateError || o.AlertTotal != MaxAlerts+2 ||
		len(o.Alerts) != MaxAlerts || o.Urgent != MaxAlerts+1 || o.Alerts[0].Severity != SeverityError {
		t.Fatalf("%+v", o)
	}
	if first.Pools[0].Name != "tank" || first.Alerts[0].Text != "note" {
		t.Error("the snapshots changed")
	}
}
