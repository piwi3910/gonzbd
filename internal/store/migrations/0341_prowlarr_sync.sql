-- The last Prowlarr sync of each integration (GONZBD-245): what it did, when it last worked and, when the
-- last one failed, why. A failed sync leaves the indexers as the last good one made them; last_ok_at says
-- how old they are. No secret is stored here.
-- Only the main process writes this table.
CREATE TABLE prowlarr_sync (
	integration_id  TEXT PRIMARY KEY,
	at              TEXT NOT NULL DEFAULT '',
	ok              INTEGER NOT NULL DEFAULT 0,
	error           TEXT NOT NULL DEFAULT '',
	last_ok_at      TEXT NOT NULL DEFAULT '',
	added           INTEGER NOT NULL DEFAULT 0,
	updated         INTEGER NOT NULL DEFAULT 0,
	disabled        INTEGER NOT NULL DEFAULT 0,
	unchanged       INTEGER NOT NULL DEFAULT 0,
	skipped_torrent INTEGER NOT NULL DEFAULT 0,
	skipped_manual  INTEGER NOT NULL DEFAULT 0
);
