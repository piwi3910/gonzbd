-- Server statistics for the Servers view (GONZBD-127): articles another
-- server reported missing that this one then delivered, and the bytes a
-- server delivered per local day ("bytes today"; also the base for later
-- volume rollups).
ALTER TABLE server_stats ADD COLUMN recovered INTEGER NOT NULL DEFAULT 0;

CREATE TABLE server_daily (
	server_id TEXT NOT NULL REFERENCES servers(id) ON DELETE CASCADE,
	day       TEXT NOT NULL,  -- local date, YYYY-MM-DD
	bytes     INTEGER NOT NULL DEFAULT 0,
	PRIMARY KEY (server_id, day)
);
