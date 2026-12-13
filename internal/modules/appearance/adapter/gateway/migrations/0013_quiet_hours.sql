-- The quiet window of an account (#1106): local clock times as HH:MM. The
-- mode is off by default, so existing accounts keep their look.
ALTER TABLE appearance_settings ADD COLUMN quiet_enabled INTEGER NOT NULL DEFAULT 0;
ALTER TABLE appearance_settings ADD COLUMN quiet_start TEXT NOT NULL DEFAULT '22:00';
ALTER TABLE appearance_settings ADD COLUMN quiet_end TEXT NOT NULL DEFAULT '07:00';
