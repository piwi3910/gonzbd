-- Cross-protocol retry search (GONZBD-319): one row per failed job and protocol that was looked in.
-- The primary key is what makes the search run at most once for a job and a target protocol, over
-- restarts too. state is searching, added, no_match or error; code and params say why (the
-- interface words them). new_job_id is the job that was added; it is cleared, not deleted, when
-- that job is deleted, and the row goes with the failed job.
CREATE TABLE cross_retry (
	job_id     TEXT NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
	target     TEXT NOT NULL,
	state      TEXT NOT NULL,
	code       TEXT NOT NULL DEFAULT '',
	params     TEXT NOT NULL DEFAULT '{}',
	new_job_id TEXT REFERENCES jobs(id) ON DELETE SET NULL,
	title      TEXT NOT NULL DEFAULT '',
	created_at INTEGER NOT NULL,
	PRIMARY KEY (job_id, target)
);
CREATE INDEX cross_retry_new_job ON cross_retry(new_job_id) WHERE new_job_id IS NOT NULL;
