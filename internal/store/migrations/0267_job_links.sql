-- Hard links gonzbd made into a job's output folder while it downloaded (GONZBD-188), so that a
-- failed or cancelled job removes exactly those links, and a restart can finish the removal.
--   job_link_dirs  the output folder the links go into (device and inode tell whether it is
--                  still the folder gonzbd made)
--   job_links      one row per link: rel is the name inside the folder; dev and ino identify the
--                  file the link names, so a file that was replaced is never removed
CREATE TABLE job_link_dirs (
	job_id     TEXT PRIMARY KEY REFERENCES jobs(id) ON DELETE CASCADE,
	dir        TEXT NOT NULL,
	dev        INTEGER NOT NULL,
	ino        INTEGER NOT NULL,
	created_at TEXT NOT NULL
);
CREATE TABLE job_links (
	job_id TEXT NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
	rel    TEXT NOT NULL,
	dev    INTEGER NOT NULL,
	ino    INTEGER NOT NULL,
	PRIMARY KEY (job_id, rel)
);
