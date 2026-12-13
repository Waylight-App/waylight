-- Entries of the attention line that an account snoozed until the next
-- morning (#1104). level and count say how bad the entry was, so the line
-- can show it again early when it gets worse. Rows end by themselves and are
-- dropped when the next snooze is saved or the account is deleted.
CREATE TABLE attention_snoozes (
    account_id TEXT NOT NULL,
    entry_id   TEXT NOT NULL,
    level      TEXT NOT NULL,
    count      INTEGER NOT NULL DEFAULT 0,
    until_at   TEXT NOT NULL,
    PRIMARY KEY (account_id, entry_id)
);
