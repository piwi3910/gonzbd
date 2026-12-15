-- Cumulative article counters per endpoint (GONZBD-247), flushed with the
-- server counters, so the Servers page can say which endpoint served what.
CREATE TABLE server_endpoint_stats (
	server_id   TEXT NOT NULL REFERENCES servers(id) ON DELETE CASCADE,
	endpoint_id TEXT NOT NULL,
	bytes       INTEGER NOT NULL DEFAULT 0,
	ok          INTEGER NOT NULL DEFAULT 0,
	missing     INTEGER NOT NULL DEFAULT 0,
	failed      INTEGER NOT NULL DEFAULT 0,
	PRIMARY KEY (server_id, endpoint_id)
) WITHOUT ROWID;
