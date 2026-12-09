package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// minUntrustedValueBytes is the smallest bound on a single value or row.
const minUntrustedValueBytes = 1 << 20

// Offsets of the write and read version in the SQLite file header; 2 means
// write-ahead logging, which a database held in memory cannot use.
const (
	headerWriteVersion = 18
	headerReadVersion  = 19
	versionWAL         = 2
	versionRollback    = 1
)

var errDeserialize = errors.New("the SQLite driver cannot load a database from memory")

// ReadUntrusted runs read on an in-memory, read-only copy of a database that
// somebody else made, such as an uploaded backup. Nothing is written to disk
// and functions named in its schema are not trusted.
func ReadUntrusted(ctx context.Context, data []byte, read func(*sql.Conn) error) error {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		return fmt.Errorf("open memory database: %w", err)
	}
	defer func() { _ = db.Close() }()
	conn, err := db.Conn(ctx)
	if err != nil {
		return fmt.Errorf("connect memory database: %w", err)
	}
	defer func() { _ = conn.Close() }()
	// No stored row is larger than the file, so every real one stays readable
	// while a crafted query cannot allocate more than the upload itself.
	if _, err := sqlite.Limit(conn, sqlite3.SQLITE_LIMIT_LENGTH, max(len(data), minUntrustedValueBytes)); err != nil {
		return fmt.Errorf("limit value length: %w", err)
	}
	if len(data) > headerReadVersion && data[headerReadVersion] == versionWAL {
		data = slices.Clone(data)
		data[headerWriteVersion], data[headerReadVersion] = versionRollback, versionRollback
	}
	err = conn.Raw(func(driverConn any) error {
		d, ok := driverConn.(interface{ Deserialize([]byte) error })
		if !ok {
			return errDeserialize
		}
		return d.Deserialize(data)
	})
	if err != nil {
		return fmt.Errorf("load database: %w", err)
	}
	for _, pragma := range []string{"PRAGMA trusted_schema=OFF", "PRAGMA cell_size_check=ON", "PRAGMA query_only=ON"} {
		if _, err := conn.ExecContext(ctx, pragma); err != nil {
			return fmt.Errorf("%s: %w", pragma, err)
		}
	}
	return read(conn)
}
