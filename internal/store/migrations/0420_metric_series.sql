-- The chart history of the Dashboard, Servers and Diagnostics views survives a restart. The
-- sampler keeps ten-second slots in memory; the main process writes the finished ones here once a
-- minute (and the last at shutdown) and loads the last 24 hours back at startup.
--
-- One row per scope and slot. scope is 'global' or 's:' || server id, slot is unix seconds / 10 and
-- vals holds the slot's channels as little-endian float32 (global: 7 channels, 28 bytes; server:
-- 4 channels, 16 bytes). Rows older than 24 hours are deleted in the transaction that writes. At
-- most 8640 rows per scope: with 5 servers about 52000 rows, roughly 3 MB.
CREATE TABLE series_slots (
	scope TEXT    NOT NULL,
	slot  INTEGER NOT NULL,
	vals  BLOB    NOT NULL,
	PRIMARY KEY (scope, slot)
) WITHOUT ROWID;

CREATE INDEX series_slots_slot ON series_slots (slot);

-- A deleted server takes its history with it, whichever path deleted it.
CREATE TRIGGER series_slots_server_gone AFTER DELETE ON servers
BEGIN
	DELETE FROM series_slots WHERE scope = 's:' || old.id;
END;
