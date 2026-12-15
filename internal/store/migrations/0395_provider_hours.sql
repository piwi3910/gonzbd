-- Provider bad hours (GONZBD-243). Per server and UTC hour: what the server
-- delivered while it carried traffic. hour_start is the hour as UTC
-- "YYYY-MM-DDTHH", so the weekday and hour in the schedule's zone are worked
-- out when read and a daylight-saving change cannot split or merge rows.
-- active_ms is the time the server was moving bytes, so bytes / active_ms is
-- its speed while it worked. Like the other rollups it has no foreign key: it
-- outlives the server. Written in batches, never per article; kept 8 weeks.
CREATE TABLE stats_hour_server (
	hour_start TEXT NOT NULL,
	server_id  TEXT NOT NULL,
	bytes      INTEGER NOT NULL DEFAULT 0,
	active_ms  INTEGER NOT NULL DEFAULT 0,
	ok         INTEGER NOT NULL DEFAULT 0,
	missing    INTEGER NOT NULL DEFAULT 0,
	failed     INTEGER NOT NULL DEFAULT 0,
	PRIMARY KEY (hour_start, server_id)
);

-- A server's provider-hours setting. mode is off, suggest (the default, also
-- for a server without a row) or apply; allow_hold lets apply hold the server
-- in a bad hour instead of only lowering its priority.
CREATE TABLE server_hours (
	server_id  TEXT PRIMARY KEY REFERENCES servers(id) ON DELETE CASCADE,
	mode       TEXT NOT NULL DEFAULT 'suggest',
	allow_hold INTEGER NOT NULL DEFAULT 0
);
