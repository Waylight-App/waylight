package gateway

import (
	"archive/zip"
	"bytes"
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"waylight/internal/modules/transfer/domain"
	"waylight/internal/platform/database"
	"waylight/internal/shared/kernel"
)

var homarr = Homarr{ReadDatabase: database.ReadUntrusted}

// homarrDB runs the scripts in a new database and returns a vacuumed copy,
// which is how Homarr builds the database of its backup.
func homarrDB(t *testing.T, scripts ...string) []byte {
	t.Helper()
	dir := t.TempDir()
	db, err := database.Open(context.Background(), filepath.Join(dir, "live.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	// The fixture leaves out boards, so the references to them are not kept.
	for _, s := range append([]string{"PRAGMA foreign_keys=OFF"}, scripts...) {
		if _, err := db.Exec(s); err != nil {
			t.Fatal(err)
		}
	}
	copyPath := filepath.Join(dir, "db.sqlite")
	if _, err := db.Exec("VACUUM INTO ?", copyPath); err != nil {
		t.Fatal(err)
	}
	out, err := os.ReadFile(copyPath)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func archive(t *testing.T, members map[string][]byte) map[string][]byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, data := range members {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return map[string][]byte{"homarr-backup.zip": buf.Bytes()}
}

func fixture(t *testing.T, name string) string {
	t.Helper()
	return string(read(t, "homarr/"+name)["homarr/"+name])
}

func TestHomarrBackup(t *testing.T) {
	db := homarrDB(t, fixture(t, "schema.sql"), fixture(t, "backup.sql"))
	p, err := homarr.Parse(context.Background(), archive(t, map[string][]byte{
		"db.sqlite":     db,
		"metadata.json": []byte(`{"dbDialect":"sqlite","encryptionKey":"sample-key"}`),
	}))
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Tiles) != 2 || p.Tiles[0].Name != "Jellyfin" || p.Tiles[0].URL != "https://jellyfin.example.org" ||
		p.Tiles[0].Description != "Movies and series" || p.Tiles[0].Icon == "" || p.Tiles[1].Icon != "" {
		t.Fatalf("tiles: %+v", p.Tiles)
	}
	if len(p.Widgets) != 2 || p.Widgets[0].Kind != "clock" || p.Widgets[1].Config["label"] != "Berlin" {
		t.Fatalf("widgets: %+v", p.Widgets)
	}
	if len(p.Folders) != 1 || p.Folders[0].Name != "Reading" || len(p.Folders[0].Links) != 1 || p.Folders[0].Links[0].Title != "docs.example.org" {
		t.Fatalf("folders: %+v", p.Folders)
	}
	all := domain.ImportPlan{Warnings: append(p.Notes, p.Warnings...)}
	for _, want := range []string{"No link skipped", "Script skipped", "ftp://files.example.org skipped", "weather skipped",
		"downloads skipped (2)", "bookmarks skipped: its settings", "Integrations and their credentials", "/api/user-medias/m1"} {
		if !hasWarning(all, want) {
			t.Errorf("missing warning %q in %v", want, all.Warnings)
		}
	}
	if strings.Contains(strings.Join(all.Warnings, " "), "sample-key") {
		t.Error("metadata.json must not be read")
	}
}

func TestHomarrBackupLimitsEntries(t *testing.T) {
	db := homarrDB(t, fixture(t, "schema.sql"), `WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i+1 FROM n WHERE i < 600)
		INSERT INTO app (id, name, icon_url, href) SELECT 'a'||i, 'App '||i, '', 'https://example.org/'||i FROM n`)
	p, err := homarr.Parse(context.Background(), archive(t, map[string][]byte{"db.sqlite": db}))
	if err != nil {
		t.Fatal(err)
	}
	if b := p.Bounded(); len(b.Tiles) != domain.MaxImportTiles || !strings.Contains(strings.Join(b.Notes, " "), "Only the first 500 tiles") {
		t.Fatalf("tiles: %d %v", len(b.Tiles), b.Notes)
	}
}

// Apps that cannot become tiles must not use up the limit of the tiles.
func TestHomarrBackupCountsUsableApps(t *testing.T) {
	db := homarrDB(t, fixture(t, "schema.sql"), `WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i+1 FROM n WHERE i < 600)
		INSERT INTO app (id, name, icon_url, href) SELECT 'x'||i, 'A '||i, '', NULL FROM n`,
		`WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i+1 FROM n WHERE i < 501)
		INSERT INTO app (id, name, icon_url, href) SELECT 'a'||i, 'B '||i, '', 'https://example.org/'||i FROM n`)
	p, err := homarr.Parse(context.Background(), archive(t, map[string][]byte{"db.sqlite": db}))
	if err != nil {
		t.Fatal(err)
	}
	b := p.Bounded()
	notes := strings.Join(b.Notes, " ")
	if len(b.Tiles) != domain.MaxImportTiles || len(b.Warnings) != maxNamedApps ||
		!strings.Contains(notes, "Only the first 500 tiles") || !strings.Contains(notes, "600 apps without") {
		t.Fatalf("%d tiles, %d warnings, %s", len(b.Tiles), len(b.Warnings), notes)
	}
}

func TestHomarrBackupReadsLargeRows(t *testing.T) {
	db := homarrDB(t, fixture(t, "schema.sql"),
		`INSERT INTO app (id, name, icon_url, href) VALUES ('a', 'Big icon', 'data:image/png;base64,' || hex(zeroblob(600000)), 'https://example.org')`,
		`INSERT INTO item (id, board_id, kind, options) VALUES ('i', 'b', 'bookmarks', '{"json": {"title": "' || hex(zeroblob(40000)) || '"}}')`,
		`INSERT INTO item (id, board_id, kind, options) VALUES ('j', 'b', 'bookmarks', '{"json": {"items": ["url:ftp://me:hunter2@files.example.org"]}}')`)
	p, err := homarr.Parse(context.Background(), archive(t, map[string][]byte{"db.sqlite": db}))
	if err != nil || len(p.Tiles) != 1 {
		t.Fatalf("%+v %v", p.Tiles, err)
	}
	if !hasWarning(p, "settings are too large") || !hasWarning(p, "ftp://files.example.org skipped") || hasWarning(p, "hunter2") {
		t.Fatalf("warnings: %v", p.Warnings)
	}
}

// A failure that is not about the file must not be reported as a bad file.
func TestHomarrBackupKeepsOtherErrors(t *testing.T) {
	files := archive(t, map[string][]byte{"db.sqlite": homarrDB(t, fixture(t, "schema.sql"))})
	broken := errors.New("no memory")
	failing := Homarr{ReadDatabase: func(context.Context, []byte, func(*sql.Conn) error) error { return broken }}
	if _, err := failing.Parse(context.Background(), files); !errors.Is(err, broken) || errors.Is(err, kernel.ErrInvalid) {
		t.Fatalf("infrastructure: %v", err)
	}
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := homarr.Parse(cancelled, files); !errors.Is(err, context.Canceled) || errors.Is(err, kernel.ErrInvalid) {
		t.Fatalf("cancelled: %v", err)
	}
}

func TestHomarrBackupRejects(t *testing.T) {
	schema := fixture(t, "schema.sql")
	many := map[string][]byte{}
	for i := range maxArchiveMembers + 1 {
		many[strings.Repeat("x", i+1)] = nil
	}
	cases := map[string]map[string][]byte{
		"broken zip":       {"b.zip": []byte(zipMagic + "rubbish")},
		"no database":      archive(t, map[string][]byte{"metadata.json": []byte("{}")}),
		"path in the name": archive(t, map[string][]byte{"../db.sqlite": homarrDB(t, schema)}),
		"too many members": archive(t, many),
		"zip bomb":         archive(t, map[string][]byte{"db.sqlite": make([]byte, maxDatabaseBytes+1)}),
		"not a database":   archive(t, map[string][]byte{"db.sqlite": []byte("plain text")}),
		"foreign database": archive(t, map[string][]byte{"db.sqlite": homarrDB(t, "CREATE TABLE other(x)")}),
		"view instead of table": archive(t, map[string][]byte{"db.sqlite": homarrDB(t,
			`CREATE VIEW app AS WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i+1 FROM n) SELECT i AS name FROM n`,
			`CREATE TABLE item(id, kind, options)`)}),
		"generated column": archive(t, map[string][]byte{"db.sqlite": homarrDB(t,
			`CREATE TABLE app(id, name AS (hex(zeroblob(100))), description, icon_url, href)`,
			`CREATE TABLE item(id, kind, options)`)}),
		"shadowed table list": archive(t, map[string][]byte{"db.sqlite": homarrDB(t,
			`CREATE TABLE pragma_table_list(schema, name, type)`,
			`INSERT INTO pragma_table_list VALUES ('main', 'app', 'table'), ('main', 'item', 'table')`,
			`CREATE VIEW app AS SELECT 'a' AS id, 'n' AS name, '' AS description, '' AS icon_url, '' AS href`,
			`CREATE TABLE item(id, kind, options)`)}),
	}
	for name, files := range cases {
		if _, err := homarr.Parse(context.Background(), files); !errors.Is(err, kernel.ErrInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
