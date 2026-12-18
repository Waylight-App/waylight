-- Optional birthday calendar (ICS link), read by the same sync job as the
-- address book. The link may carry a private token, so it stays per account.
ALTER TABLE birthday_settings ADD COLUMN ics_url TEXT NOT NULL DEFAULT '';
