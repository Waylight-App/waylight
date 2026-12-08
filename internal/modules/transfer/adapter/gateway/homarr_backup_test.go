package gateway

import (
	"archive/zip"
	"bytes"
	"context"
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
	if len(p.Folders) != 1 || p.Folders[0].Name != "Reading" || len(p.Folders[0].Links) != 1 {
		t.Fatalf("folders: %+v", p.Folders)
	}
	for _, want := range []string{"No link skipped", "Script skipped", "ftp://files.example.org skipped", "weather skipped",
		"downloads skipped (2)", "bookmarks skipped: its settings", "Integrations and their credentials", "/api/user-medias/m1"} {
		if !hasWarning(p, want) {
			t.Errorf("missing warning %q in %v", want, p.Warnings)
		}
	}
	if strings.Contains(strings.Join(p.Warnings, " "), "sample-key") {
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
	if b := p.Bounded(); len(b.Tiles) != domain.MaxImportTiles || !hasWarning(b, "Only the first 500 tiles") {
		t.Fatalf("tiles: %d %v", len(b.Tiles), b.Warnings)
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
