-- The chart history keeps two coarser tiers next to the ten-second slots of series_slots: one-minute
-- slots for 7 days (tier 1) and ten-minute slots for 31 days (tier 2), so the Dashboard can draw a
-- week and a month. Each is the mean of the slots below it (the byte-counter channels are sums); the
-- main process computes them when a slot is complete and writes them in the transaction that writes
-- series_slots, and deletes the rows that left their tier's window there.
--
-- scope is 'global' or 's:' || server id, slot is unix seconds / 60 (tier 1) or / 600 (tier 2) and
-- vals holds the channels as little-endian float32 (global 9 channels, 36 bytes; server 6, 24 bytes).
-- At most 10080 + 4464 rows per scope; with 5 servers about 87000 rows, roughly 5 MB.
CREATE TABLE series_rollups (
	tier  INTEGER NOT NULL,
	scope TEXT    NOT NULL,
	slot  INTEGER NOT NULL,
	vals  BLOB    NOT NULL,
	PRIMARY KEY (tier, scope, slot)
) WITHOUT ROWID;

CREATE INDEX series_rollups_slot ON series_rollups (tier, slot);

CREATE TRIGGER series_rollups_server_gone AFTER DELETE ON servers
BEGIN
	DELETE FROM series_rollups WHERE scope = 's:' || old.id;
END;
