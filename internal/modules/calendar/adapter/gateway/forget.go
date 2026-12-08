package gateway

import (
	"context"
	"database/sql"
	"fmt"
)

// DeleteOwnedBy deletes everything an account set up: its CalDAV settings,
// subscriptions and connected accounts.
//
//archtest:all-owners the account is gone, so no principal names it
func DeleteOwnedBy(ctx context.Context, db *sql.DB, accountID string) error {
	for _, query := range []string{
		`DELETE FROM calendar_settings WHERE account_id = ?`,
		`DELETE FROM calendar_subscriptions WHERE owner_id = ?`,
		`DELETE FROM calendar_accounts WHERE owner_id = ?`,
	} {
		if _, err := db.ExecContext(ctx, query, accountID); err != nil {
			return fmt.Errorf("delete calendars of an account: %w", err)
		}
	}
	return nil
}
