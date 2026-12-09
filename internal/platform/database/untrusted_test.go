package database

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// walDatabase returns the bytes of a database in write-ahead-log mode,
// closed so that everything is in the main file.
func walDatabase(t *testing.T) []byte {
	t.Helper()
	path := filepath.Join(t.TempDir(), "other.db")
	db, err := Open(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("CREATE TABLE a(x TEXT); INSERT INTO a VALUES ('kept')"); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestReadUntrusted(t *testing.T) {
	ctx := context.Background()
	data := walDatabase(t)
	err := ReadUntrusted(ctx, data, func(c *sql.Conn) error {
		var x string
		if err := c.QueryRowContext(ctx, "SELECT x FROM a").Scan(&x); err != nil || x != "kept" {
			t.Fatalf("read: %q %v", x, err)
		}
		if _, err := c.ExecContext(ctx, "DELETE FROM a"); err == nil {
			t.Error("the copy must be read-only")
		}
		var long string
		err := c.QueryRowContext(ctx, "SELECT hex(zeroblob(?))", minUntrustedValueBytes).Scan(&long)
		if err == nil || !strings.Contains(err.Error(), "too big") {
			t.Errorf("values must be bounded: %v", err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if data[headerReadVersion] != versionWAL {
		t.Error("the caller's bytes must not be changed")
	}
	err = ReadUntrusted(ctx, []byte("not a database, only text"), func(c *sql.Conn) error {
		var n int
		return c.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_master").Scan(&n)
	})
	if err == nil {
		t.Error("garbage must fail")
	}
}
