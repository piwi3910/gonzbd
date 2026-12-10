-- One row per attempt of a post-processing stage of a job. Written only by the
-- main process (workers never open the database). finished_at stays NULL while
-- the attempt runs; a row still unfinished at startup is an interrupted attempt.
CREATE TABLE stage_attempts (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	job_id      TEXT NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
	stage       TEXT NOT NULL,
	attempt     INTEGER NOT NULL,
	started_at  TEXT NOT NULL,
	finished_at TEXT,
	ok          INTEGER NOT NULL DEFAULT 0,
	exit_code   INTEGER NOT NULL DEFAULT 0,
	outcome     TEXT NOT NULL DEFAULT '',
	error       TEXT NOT NULL DEFAULT '',
	log         BLOB
);

CREATE INDEX stage_attempts_job ON stage_attempts(job_id, stage, attempt);
