-- Marks mailbox messages that went out on a stream. Only those can be
-- acknowledged, so a Last-Event-ID ahead of the stream cannot delete
-- messages the device never got.
ALTER TABLE mailbox ADD COLUMN sent INTEGER NOT NULL DEFAULT 0;
