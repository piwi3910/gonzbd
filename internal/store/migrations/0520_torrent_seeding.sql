-- Seeding of finished torrents (GONZBD-229, GONZBD-ADR-19).
--
-- A torrent job is published by hard link (a copy across filesystems) and its own files stay in the
-- job's folder, where the torrent client keeps uploading them until a limit is reached. One row per
-- job that seeds: 'seeding' while it does, 'done' once a limit was reached or the user stopped it
-- (the reason says which). The job itself is completed from the moment it is published.
--
-- uploaded is what was uploaded in total, across restarts (written at bounded intervals and when the
-- seeding ends); size is the bytes of the selected files, the base of the ratio; started_at is when
-- the job was published, the base of the seed time. dir is the folder the files are in. A category's
-- limits are not copied here: they are read when they are checked, so a change applies at once.
CREATE TABLE job_seed (
	job_id     TEXT PRIMARY KEY REFERENCES jobs(id) ON DELETE CASCADE,
	state      TEXT NOT NULL CHECK (state IN ('seeding', 'done')),
	dir        TEXT NOT NULL DEFAULT '',
	size       INTEGER NOT NULL DEFAULT 0,
	uploaded   INTEGER NOT NULL DEFAULT 0,
	started_at TEXT NOT NULL,
	ended_at   TEXT NOT NULL DEFAULT '',
	reason     TEXT NOT NULL DEFAULT '' CHECK (reason IN ('', 'ratio', 'time', 'user', 'removed', 'missing'))
);
CREATE INDEX job_seed_state ON job_seed(state);

-- Limits of a category's seeding: NULL follows the global setting, 0 is no limit.
ALTER TABLE categories ADD COLUMN seed_ratio REAL;
ALTER TABLE categories ADD COLUMN seed_minutes INTEGER;
