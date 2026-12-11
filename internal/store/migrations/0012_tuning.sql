-- Adaptive connection tuning (GONZBD-77..79): the manual override and last
-- tuned value per server, and the most recent tuning decisions with their
-- reasons so the UI can show them across restarts.
CREATE TABLE server_tuning (
	server_id TEXT PRIMARY KEY REFERENCES servers(id) ON DELETE CASCADE,
	override  INTEGER NOT NULL DEFAULT 0, -- 0 = none
	tuned     INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE tuning_decisions (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	server_id  TEXT NOT NULL REFERENCES servers(id) ON DELETE CASCADE,
	at         TEXT NOT NULL,
	from_conns INTEGER NOT NULL,
	to_conns   INTEGER NOT NULL,
	kind       TEXT NOT NULL,
	reason     TEXT NOT NULL,
	goodput    REAL NOT NULL DEFAULT 0,
	error_rate REAL NOT NULL DEFAULT 0
);
CREATE INDEX tuning_decisions_server ON tuning_decisions (server_id, id);
