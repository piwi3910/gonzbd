-- Scheduler overrides (GONZBD-145): vacation mode, a free-space threshold
-- below which no new job starts, and the window in which repair and
-- extraction children run at a lower priority. One row, id 1; a missing row
-- reads as the defaults (everything off, nice 15 from 08:00 to 23:00).
--   vacation_until  the last day of vacation mode, YYYY-MM-DD in the
--                   schedule's time zone; '' while it is off.
--   low_disk_bytes  0 disables the check.
CREATE TABLE schedule_overrides (
	id               INTEGER PRIMARY KEY CHECK (id = 1),
	vacation_enabled INTEGER NOT NULL DEFAULT 0,
	vacation_until   TEXT    NOT NULL DEFAULT '',
	low_disk_bytes   INTEGER NOT NULL DEFAULT 0,
	nice_enabled     INTEGER NOT NULL DEFAULT 0,
	nice_value       INTEGER NOT NULL DEFAULT 15,
	nice_from        TEXT    NOT NULL DEFAULT '08:00',
	nice_until       TEXT    NOT NULL DEFAULT '23:00',
	updated_at       TEXT    NOT NULL DEFAULT ''
);
