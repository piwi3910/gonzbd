-- Job detail screen (GONZBD-129).
--
-- paused_until is when a job paused for a limited time resumes by itself
-- ('' = no timer). It is cleared whenever the job leaves the paused state.
ALTER TABLE jobs ADD COLUMN paused_until TEXT NOT NULL DEFAULT '';

-- What each server delivered for a job, kept so a finished job still shows
-- where its bytes came from. series is a JSON array of cumulative samples
-- [unix seconds, bytes], bounded to a few hundred points (see
-- engine.srvSeries); it is empty once nothing was sampled.
CREATE TABLE job_servers (
	job_id     TEXT NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
	server_id  TEXT NOT NULL,
	bytes      INTEGER NOT NULL DEFAULT 0,
	articles   INTEGER NOT NULL DEFAULT 0,
	missing    INTEGER NOT NULL DEFAULT 0,
	series     TEXT NOT NULL DEFAULT '',
	updated_at TEXT NOT NULL,
	PRIMARY KEY (job_id, server_id)
);

-- Append-only record of sensitive actions (revealing an archive password,
-- ...). Rows are never updated or deleted by the application; GONZBD-135
-- builds the activity log on top of it. detail holds redaction-safe text
-- only, never a secret.
CREATE TABLE audit_log (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	at          TEXT NOT NULL,
	actor       TEXT NOT NULL,
	action      TEXT NOT NULL,
	target_type TEXT NOT NULL DEFAULT '',
	target_id   TEXT NOT NULL DEFAULT '',
	detail      TEXT NOT NULL DEFAULT ''
);
CREATE INDEX audit_log_at ON audit_log(at);
