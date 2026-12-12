-- Settings panes (GONZBD-137).
--   categories.speed_cap          per-category bandwidth cap in bytes per second, 0 = none
--   categories.direct_unpack      -1 follows the post-processing default, 0 off, 1 on
--   categories.match_patterns     JSON array of names that file a job here when it has no category
--   categories.start_before_lower jobs of the category start before those of categories lower in the order
--   categories.position           already existed; it is the display and precedence order
--   sab_clients                   clients seen on the SABnzbd API (Sonarr, Radarr, ...), written in
--                                 batches by the main process; bounded to a few dozen rows
ALTER TABLE categories ADD COLUMN speed_cap INTEGER NOT NULL DEFAULT 0;
ALTER TABLE categories ADD COLUMN direct_unpack INTEGER NOT NULL DEFAULT -1;
ALTER TABLE categories ADD COLUMN match_patterns TEXT NOT NULL DEFAULT '[]';
ALTER TABLE categories ADD COLUMN start_before_lower INTEGER NOT NULL DEFAULT 0;

CREATE TABLE sab_clients (
	name       TEXT NOT NULL,
	scope      TEXT NOT NULL CHECK (scope IN ('main', 'nzb')),
	version    TEXT NOT NULL DEFAULT '',
	first_seen TEXT NOT NULL,
	last_seen  TEXT NOT NULL,
	calls      INTEGER NOT NULL DEFAULT 0,
	PRIMARY KEY (name, scope)
);
