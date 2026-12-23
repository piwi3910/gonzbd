-- Remote files over FTP, FTPS, SFTP, WebDAV and S3 (GONZBD-226, GONZBD-ADR-19).
--
-- A remote source is a saved server: its address and options in config, its credentials in secret
-- (blanked in a backup snapshot and sealed in the backup's secrets entry, like backup_destinations).
-- A source may also watch one folder: each new item there becomes a job. remote_seen is what the
-- watcher remembers about the items it saw (their size and time at the last polls, and the job each
-- one became), so a restart adds nothing twice and an item still being written is not taken.
CREATE TABLE remote_sources (
	id             TEXT PRIMARY KEY,
	name           TEXT NOT NULL,
	kind           TEXT NOT NULL CHECK (kind IN ('ftp', 'sftp', 'webdav', 's3')),
	config         TEXT NOT NULL DEFAULT '{}',
	secret         TEXT NOT NULL DEFAULT '',
	max_parallel   INTEGER NOT NULL DEFAULT 2,
	watch_enabled  INTEGER NOT NULL DEFAULT 0,
	watch_path     TEXT NOT NULL DEFAULT '',
	watch_category TEXT NOT NULL DEFAULT '',
	watch_interval INTEGER NOT NULL DEFAULT 60,
	watch_delete   INTEGER NOT NULL DEFAULT 0,
	watch_checked  TEXT NOT NULL DEFAULT '',
	watch_error    TEXT NOT NULL DEFAULT '',
	position       INTEGER NOT NULL DEFAULT 0,
	created_at     TEXT NOT NULL,
	updated_at     TEXT NOT NULL DEFAULT ''
);

CREATE TABLE remote_seen (
	source_id TEXT NOT NULL REFERENCES remote_sources(id) ON DELETE CASCADE,
	item      TEXT NOT NULL,
	size      INTEGER NOT NULL DEFAULT 0,
	mtime     TEXT NOT NULL DEFAULT '',
	polls     INTEGER NOT NULL DEFAULT 1,  -- consecutive polls that saw the same size and time
	job_id    TEXT NOT NULL DEFAULT '',    -- the job the item became; '' while it has not been added
	added_at  TEXT NOT NULL DEFAULT '',
	PRIMARY KEY (source_id, item)
);

-- A job of kind 'remote' keeps its source here: which saved source, which path inside it, and whether
-- the remote copy is deleted once the output is published (never by default).
CREATE TABLE job_remote (
	job_id        TEXT PRIMARY KEY REFERENCES jobs(id) ON DELETE CASCADE,
	source_id     TEXT NOT NULL,
	path          TEXT NOT NULL,
	delete_remote INTEGER NOT NULL DEFAULT 0,
	planned       INTEGER NOT NULL DEFAULT 0,  -- the files below were listed
	is_dir        INTEGER NOT NULL DEFAULT 0,
	deleted_at    TEXT NOT NULL DEFAULT ''     -- when the remote copy was deleted, '' until then
);

-- The files of a job, with the progress of each: done is the number of bytes at the start of the file
-- that were fsynced before it was committed (the same order as download_files), complete says the file
-- was fetched whole and its size checked.
CREATE TABLE job_remote_files (
	job_id         TEXT NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
	idx            INTEGER NOT NULL,
	rel            TEXT NOT NULL,              -- the path below the job's path, '/'-separated
	size           INTEGER NOT NULL,
	mtime          TEXT NOT NULL DEFAULT '',
	done           INTEGER NOT NULL DEFAULT 0,
	complete       INTEGER NOT NULL DEFAULT 0,
	remote_deleted INTEGER NOT NULL DEFAULT 0,
	PRIMARY KEY (job_id, idx)
);
