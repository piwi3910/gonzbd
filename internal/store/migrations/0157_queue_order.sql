-- Queue order, measured line speed and schedule server holds (GONZBD-157).
--
-- queue_policy: one row, id 1; a missing row reads as the defaults.
--   placement    where a new job goes: 'priority' (after the jobs of its
--                priority or higher, oldest first), 'bottom', 'top' or 'size'
--                (smallest first)
--   small_first  start jobs that finish in under small_seconds ahead of the
--                other jobs of their priority; it needs a measured line speed
--
-- line_speed: one row, id 1, the persisted estimate of the line speed in
-- bytes per second. samples is how many sustained windows fed it. A missing
-- row or 0 means nothing was measured yet.
--
-- schedule_server_holds: the servers a schedule rule disabled and the state
-- they had before, so the window's end puts each back as it was.
CREATE TABLE queue_policy (
	id            INTEGER PRIMARY KEY CHECK (id = 1),
	placement     TEXT    NOT NULL DEFAULT 'priority',
	small_first   INTEGER NOT NULL DEFAULT 0,
	small_seconds INTEGER NOT NULL DEFAULT 60,
	updated_at    TEXT    NOT NULL DEFAULT ''
);

CREATE TABLE line_speed (
	id          INTEGER PRIMARY KEY CHECK (id = 1),
	bytes_per_s INTEGER NOT NULL DEFAULT 0,
	samples     INTEGER NOT NULL DEFAULT 0,
	measured_at TEXT    NOT NULL DEFAULT ''
);

CREATE TABLE schedule_server_holds (
	server_id    TEXT    PRIMARY KEY,
	rule_id      TEXT    NOT NULL DEFAULT '',
	prev_enabled INTEGER NOT NULL DEFAULT 1,
	since        TEXT    NOT NULL DEFAULT ''
);

-- Schedule rules gain two fields: servers (a JSON list of server IDs the
-- disable_server action turns off for its window) and percent (a bandwidth
-- rule's limit as a share of the measured line speed, NULL for a limit in
-- bytes per second).
ALTER TABLE schedules ADD COLUMN servers TEXT NOT NULL DEFAULT '[]';
ALTER TABLE schedules ADD COLUMN percent INTEGER;
