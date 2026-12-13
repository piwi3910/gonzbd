-- Storage settings that change at runtime (GONZBD-153). One row, id 1; a
-- missing row means the environment (GONZBD_INCOMPLETE_DIR, GONZBD_COMPLETE_DIR,
-- GONZBD_MIN_FREE_*) gives every value: the environment is the initial value,
-- the first save in Settings makes the row the truth.
--   incomplete_dir, complete_dir  where new jobs download and publish
--   min_free_bytes                pause intake below this much free space on the
--                                 incomplete folder (0 = off). It is the same
--                                 threshold as the scheduler's low-disk override,
--                                 which reads and writes this column.
--   min_free_percent              the same as a share of the volume (0 = off);
--                                 the larger of the two applies
--   min_free_complete             floor kept free on the complete folder
--   reserve_factor                multiplier for extraction whose unpacked size
--                                 is unknown (1.1 = archive size plus 10%)
--   orphan_scan, orphan_cleanup   weekly scan for files no job owns; cleanup
--                                 removes what it finds
--   file_owner, file_mode         "uid:gid" and octal mode applied to published
--                                 files ('' leaves them as written)
--   prev_incomplete               JSON list of earlier incomplete folders that
--                                 may still hold running jobs' files
--   orphan_scanned_at/_count/_bytes  the last weekly scan
CREATE TABLE storage_settings (
	id                 INTEGER PRIMARY KEY CHECK (id = 1),
	incomplete_dir     TEXT    NOT NULL DEFAULT '',
	complete_dir       TEXT    NOT NULL DEFAULT '',
	min_free_bytes     INTEGER NOT NULL DEFAULT 0,
	min_free_percent   INTEGER NOT NULL DEFAULT 0,
	min_free_complete  INTEGER NOT NULL DEFAULT 0,
	reserve_factor     REAL    NOT NULL DEFAULT 1.1,
	orphan_scan        INTEGER NOT NULL DEFAULT 0,
	orphan_cleanup     INTEGER NOT NULL DEFAULT 0,
	file_owner         TEXT    NOT NULL DEFAULT '',
	file_mode          TEXT    NOT NULL DEFAULT '',
	prev_incomplete    TEXT    NOT NULL DEFAULT '[]',
	orphan_scanned_at  TEXT    NOT NULL DEFAULT '',
	orphan_found_count INTEGER NOT NULL DEFAULT 0,
	orphan_found_bytes INTEGER NOT NULL DEFAULT 0,
	updated_at         TEXT    NOT NULL DEFAULT ''
);
