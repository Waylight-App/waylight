package domain

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestMergeTilesOnlyAdds(t *testing.T) {
	cur := []any{map[string]any{"name": "NAS", "url": "https://nas"}}
	out, added, skipped := MergeTiles(cur, []ImportTile{{Name: "nas", URL: "https://other"}, {Name: "Wiki", URL: "https://wiki", Icon: "https://wiki/i.png"}})
	if added != 1 || skipped != 1 || len(out) != 2 || out[1].(map[string]any)["icon"] != "https://wiki/i.png" {
		t.Fatalf("%v %d %d", out, added, skipped)
	}
}

func TestMergeFolders(t *testing.T) {
	cur := []any{
		map[string]any{"url": "https://loose"},
		map[string]any{"folder": "Dev", "bookmarks": []any{map[string]any{"url": "https://github.com/"}}},
	}
	out, added, skipped := MergeFolders(cur, []ImportFolder{
		{Name: "dev", Links: []ImportLink{{Title: "GH", URL: "https://github.com/"}, {Title: "Go", URL: "https://go.dev"}}},
		{Name: "New", Links: []ImportLink{{URL: "https://loose"}, {URL: "https://new"}}},
	})
	if added != 2 || skipped != 2 || len(out) != 3 {
		t.Fatalf("%v %d %d", out, added, skipped)
	}
	if dev := out[1].(map[string]any)["bookmarks"].([]any); len(dev) != 2 {
		t.Fatalf("existing folder extended: %v", dev)
	}
}

func TestAddImportTab(t *testing.T) {
	dash := map[string]any{"tabs": []any{map[string]any{"name": "Home"}}}
	plan := ImportPlan{Source: "Homepage", Widgets: []ImportWidget{{Kind: "clock"}, {Kind: "weather", Config: map[string]any{"lat": 1.0}}, {Kind: "system"}}}
	available := func(k string) bool { return k != "weather" }
	name, n, warnings := AddImportTab(dash, plan, true, true, available)
	if name != "Homepage" || n != 4 || len(warnings) != 1 || !strings.Contains(warnings[0], "weather") {
		t.Fatalf("%q %d %v", name, n, warnings)
	}
	widgets := dash["tabs"].([]any)[1].(map[string]any)["widgets"].([]any)
	at := func(i int) map[string]any { return widgets[i].(map[string]any)["at"].(map[string]any) }
	// services 8 wide and bookmarks 4 wide fill the first row; clock and system go below.
	if at(1)["x"] != 8 || at(2)["y"] != 4 || at(3)["x"] != 4 {
		t.Fatalf("layout: %v", widgets)
	}
	if name, n, w := AddImportTab(dash, plan, true, true, available); name != "" || n != 0 || len(w) != 1 {
		t.Fatalf("a second import must not add the tab again: %q %d %v", name, n, w)
	}
	if name, n, _ := AddImportTab(map[string]any{}, ImportPlan{Source: "X"}, false, false, available); name != "" || n != 0 {
		t.Fatal("nothing to place means no tab")
	}
}

func TestBounded(t *testing.T) {
	long := strings.Repeat("ä", 300)
	p := ImportPlan{Source: "Homarr",
		Tiles: []ImportTile{
			{Name: long, URL: "https://user:secret@nas.example.org/x", Icon: "data:image/png;base64,AAAA", Description: long},
			{Name: "Script", URL: "javascript:alert(1)"},
			{Name: "Long", URL: "https://example.org/" + strings.Repeat("a", MaxImportURLBytes)},
		},
		Folders: []ImportFolder{{Links: []ImportLink{{Title: long, URL: "http://wiki.example.org"}, {URL: "file:///etc/passwd"}}}},
		Widgets: make([]ImportWidget, MaxImportWidgets+1),
	}.Bounded()
	if len(p.Tiles) != 1 || p.Tiles[0].URL != "https://nas.example.org/x" || p.Tiles[0].Icon != "" ||
		utf8.RuneCountInString(p.Tiles[0].Name) != 60 || utf8.RuneCountInString(p.Tiles[0].Description) != 200 {
		t.Fatalf("tiles: %+v", p.Tiles)
	}
	if len(p.Folders) != 1 || p.Folders[0].Name != "Homarr" || len(p.Folders[0].Links) != 1 || len(p.Widgets) != MaxImportWidgets {
		t.Fatalf("folders and widgets: %+v %d", p.Folders, len(p.Widgets))
	}
	if all := strings.Join(p.Warnings, "\n"); strings.Contains(all, "secret") || !strings.Contains(all, "password") || !strings.Contains(all, "Script skipped") {
		t.Fatalf("warnings: %v", p.Warnings)
	}
	links := make([]ImportLink, MaxImportLinks+5)
	for i := range links {
		links[i] = ImportLink{URL: fmt.Sprintf("https://example.org/%d", i)}
	}
	p = ImportPlan{Folders: []ImportFolder{{Name: "A", Links: links}, {Name: "B", Links: links}}}.Bounded()
	if len(p.Folders) != 1 || len(p.Folders[0].Links) != MaxImportLinks || len(p.Notes) != 1 {
		t.Fatalf("link limit: %d folders, %v", len(p.Folders), p.Notes)
	}
}

func TestCapWarnings(t *testing.T) {
	got := CapWarnings(make([]string, maxImportWarnings+7))
	if len(got) != maxImportWarnings+1 || got[maxImportWarnings] != "7 more notes are not listed." {
		t.Fatalf("%d %q", len(got), got[len(got)-1])
	}
}

// An address that is not changed stays as written, so that importing again
// finds it.
func TestBoundedKeepsAddresses(t *testing.T) {
	for _, raw := range []string{"HTTPS://Example.org/Küche?q=a b", "http://example.org/%7e"} {
		p := ImportPlan{Tiles: []ImportTile{{Name: "A", URL: " " + raw}}}.Bounded()
		if len(p.Tiles) != 1 || p.Tiles[0].URL != raw {
			t.Errorf("%q: %+v %v", raw, p.Tiles, p.Warnings)
		}
	}
}
