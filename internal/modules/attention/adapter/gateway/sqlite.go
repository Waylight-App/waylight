package gateway

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"time"

	"waylight/internal/modules/attention/domain"
	"waylight/internal/shared/sqlutil"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

// Migrations returns the module's SQL migrations.
func Migrations() fs.FS {
	sub, _ := fs.Sub(migrationFiles, "migrations") // embedded directory, cannot fail
	return sub
}

// SnoozeStore implements usecase.SnoozeStore on SQLite.
type SnoozeStore struct{ db *sql.DB }

// NewSnoozeStore returns a store backed by db.
func NewSnoozeStore(db *sql.DB) *SnoozeStore { return &SnoozeStore{db: db} }

// List returns the snoozes of one account, ended ones included.
func (s *SnoozeStore) List(ctx context.Context, account string) ([]domain.Snooze, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT entry_id, level, count, until_at FROM attention_snoozes WHERE account_id = ? ORDER BY entry_id`, account)
	if err != nil {
		return nil, fmt.Errorf("query snoozes: %w", err)
	}
	defer rows.Close()
	out := []domain.Snooze{}
	for rows.Next() {
		var sn domain.Snooze
		var level, until string
		if err := rows.Scan(&sn.EntryID, &level, &sn.Count, &until); err != nil {
			return nil, fmt.Errorf("scan snooze: %w", err)
		}
		sn.Level = domain.Level(level)
		if sn.Until, err = sqlutil.ParseTime(until); err != nil {
			return nil, fmt.Errorf("parse snooze end: %w", err)
		}
		out = append(out, sn)
	}
	return out, rows.Err()
}

// Save inserts or replaces the snooze of an entry.
func (s *SnoozeStore) Save(ctx context.Context, account string, sn domain.Snooze) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO attention_snoozes (account_id, entry_id, level, count, until_at) VALUES (?, ?, ?, ?, ?)
		ON CONFLICT (account_id, entry_id) DO UPDATE SET level = excluded.level, count = excluded.count, until_at = excluded.until_at`,
		account, sn.EntryID, string(sn.Level), sn.Count, sqlutil.FormatTime(sn.Until))
	if err != nil {
		return fmt.Errorf("upsert snooze: %w", err)
	}
	return nil
}

// Delete removes the snooze of an entry.
func (s *SnoozeStore) Delete(ctx context.Context, account, entryID string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM attention_snoozes WHERE account_id = ? AND entry_id = ?`, account, entryID)
	return err
}

// DeleteEndedBefore removes the snoozes of every account that ended before t.
func (s *SnoozeStore) DeleteEndedBefore(ctx context.Context, t time.Time) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM attention_snoozes WHERE until_at < ?`, sqlutil.FormatTime(t))
	return err
}

// ForgetAccount removes the snoozes of a deleted account.
func (s *SnoozeStore) ForgetAccount(ctx context.Context, account string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM attention_snoozes WHERE account_id = ?`, account)
	return err
}
