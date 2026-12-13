package domain

import (
	"strings"
	"testing"
)

func TestNewAppearance(t *testing.T) {
	tests := []struct {
		name            string
		theme           Theme
		accent, bg, css string
		wantErr         bool
	}{
		{"defaults", ThemeSystem, "", "", "", false},
		{"full", ThemeDark, "#AABBCC", "https://example.com/bg.jpg", "body{}", false},
		{"bad theme", "pink", "", "", "", true},
		{"bad color", ThemeLight, "red", "", "", true},
		{"javascript url", ThemeLight, "", "javascript:alert(1)", "", true},
		{"css injection", ThemeLight, "", "https://x.y/a.png);background:red", "", true},
		{"huge css", ThemeLight, "", "", strings.Repeat("a", MaxCustomCSSBytes+1), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a, err := NewAppearance(tt.theme, tt.accent, tt.bg, tt.css)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && tt.accent != "" && a.AccentColor() != strings.ToLower(tt.accent) {
				t.Fatal("accent color not normalised")
			}
		})
	}
}

func TestLanguage(t *testing.T) {
	a := Default()
	if err := a.SetLanguage(" DE "); err != nil || a.Language() != "de" {
		t.Fatalf("%q %v", a.Language(), err)
	}
	if err := a.SetLanguage("fr"); err == nil {
		t.Fatal("unsupported language accepted")
	}
}

func TestGreetingNameAndLauncher(t *testing.T) {
	a := Default()
	if a.GreetingName() != "" || a.Launcher() != LauncherBoth {
		t.Fatal("defaults")
	}
	if err := a.SetGreetingName("  Tristan "); err != nil || a.GreetingName() != "Tristan" {
		t.Fatalf("%q %v", a.GreetingName(), err)
	}
	for _, bad := range []string{strings.Repeat("x", 41), "Tris\ntan"} {
		if err := a.SetGreetingName(bad); err == nil {
			t.Errorf("name %q accepted", bad)
		}
	}
	if err := a.SetLauncher("services"); err != nil || a.Launcher() != LauncherServices {
		t.Fatalf("launcher %v", err)
	}
	if err := a.SetLauncher(""); err != nil || a.Launcher() != LauncherBoth {
		t.Fatal("empty launcher is both")
	}
	if err := a.SetLauncher("widgets"); err == nil {
		t.Fatal("unknown launcher accepted")
	}
}

// Applying a theme or a preset changes the look only: the profile, the
// greeting and its line by time of day stay (#512).
func TestStyleKeepsPersonalSettings(t *testing.T) {
	a := Default()
	if err := a.SetProfile("everyday"); err != nil {
		t.Fatal(err)
	}
	if err := a.SetGreetingName("Alex"); err != nil {
		t.Fatal(err)
	}
	a.SetGreetingMoment(true)
	a.SetShowAdvanced(true)
	access, err := NewAccessibility("larger", true, true)
	if err != nil {
		t.Fatal(err)
	}
	a.SetAccessibility(access)
	styled, err := a.WithStyle("/* waylight theme: x */", ThemeDark, "")
	if err != nil {
		t.Fatal(err)
	}
	schemed, err := a.WithScheme(ThemeLight, "#0055aa")
	if err != nil {
		t.Fatal(err)
	}
	for name, b := range map[string]Appearance{"style": styled, "scheme": schemed} {
		if b.Profile() != ProfileEveryday || b.GreetingName() != "Alex" || !b.GreetingMoment() || !b.ShowAdvanced() || b.Accessibility() != access {
			t.Errorf("%s: %+v", name, b)
		}
	}
}

func TestAccessibility(t *testing.T) {
	if got := Default().Accessibility(); got != (Accessibility{TextSize: TextNormal}) {
		t.Fatalf("default: %+v", got)
	}
	for _, size := range []string{"", "normal", "large", "larger"} {
		if _, err := NewAccessibility(size, false, false); err != nil {
			t.Errorf("%q: %v", size, err)
		}
	}
	if acc, _ := NewAccessibility("", false, false); acc.TextSize != TextNormal {
		t.Errorf("empty text size is normal: %+v", acc)
	}
	if _, err := NewAccessibility("huge", false, false); err == nil {
		t.Error("unknown text size accepted")
	}
}

func TestSunPlace(t *testing.T) {
	if Default().SunPlace() != (SunPlace{}) {
		t.Fatal("default follows the system")
	}
	if p, err := NewSunPlace("  ", 1, 2); err != nil || p != (SunPlace{}) {
		t.Fatalf("empty id switches the schedule off: %+v %v", p, err)
	}
	if p, err := NewSunPlace("home", 52.5, 13.4); err != nil || p.ID != "home" {
		t.Fatalf("valid place: %+v %v", p, err)
	}
	for name, c := range map[string]struct {
		id       string
		lat, lon float64
	}{"latitude": {"home", 91, 0}, "longitude": {"home", 0, -181}, "control character": {"ho\nme", 0, 0}, "too long": {strings.Repeat("a", 65), 0, 0}} {
		if _, err := NewSunPlace(c.id, c.lat, c.lon); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

func TestQuietHours(t *testing.T) {
	if q := Default().QuietHours(); q.Enabled || q.Start != DefaultQuietStart || q.End != DefaultQuietEnd {
		t.Fatalf("off by default with the default night: %+v", q)
	}
	if q, err := NewQuietHours(true, "", ""); err != nil || !q.Enabled || q.Start != DefaultQuietStart || q.End != DefaultQuietEnd {
		t.Fatalf("empty times take the defaults: %+v %v", q, err)
	}
	if q, err := NewQuietHours(true, "00:00", "23:59"); err != nil || q.Start != "00:00" {
		t.Fatalf("day boundaries: %+v %v", q, err)
	}
	for name, c := range map[string][2]string{"hour": {"24:00", "07:00"}, "format": {"22", "07:00"}, "end": {"22:00", "7am"}, "equal": {"08:00", "08:00"}} {
		if _, err := NewQuietHours(true, c[0], c[1]); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

func TestSingleSchemeThemeCSS(t *testing.T) {
	if IsSingleSchemeThemeCSS("body { color: red }") {
		t.Error("own CSS is no theme")
	}
	if !IsSingleSchemeThemeCSS(ThemeCSSMarker + "x */\n:root{}") {
		t.Error("a theme without a dark block is single-scheme")
	}
	if IsSingleSchemeThemeCSS(ThemeCSSMarker + "x */\n" + darkVariantSelector + "{}") {
		t.Error("a theme with a dark block has variants")
	}
}
