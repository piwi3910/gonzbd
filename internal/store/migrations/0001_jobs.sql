CREATE TABLE jobs (
	id          TEXT PRIMARY KEY,
	name        TEXT NOT NULL,
	category    TEXT NOT NULL DEFAULT '',
	priority    INTEGER NOT NULL DEFAULT 0,
	state       TEXT NOT NULL,
	explanation TEXT NOT NULL DEFAULT '',
	password    TEXT NOT NULL DEFAULT '',
	bytes       INTEGER NOT NULL DEFAULT 0,
	position    INTEGER NOT NULL,
	nzb         BLOB,
	created_at  TEXT NOT NULL,
	updated_at  TEXT NOT NULL
);

CREATE INDEX jobs_state_position ON jobs(state, position, created_at);

CREATE TABLE job_history (
	seq         INTEGER PRIMARY KEY AUTOINCREMENT,
	job_id      TEXT NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
	from_state  TEXT NOT NULL,
	to_state    TEXT NOT NULL,
	explanation TEXT NOT NULL DEFAULT '',
	at          TEXT NOT NULL
);

CREATE INDEX job_history_job ON job_history(job_id, seq);
