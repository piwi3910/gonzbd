-- The jobs the job.added plugin hook has run for (GONZBD-197): the hook fires at most once per
-- job, even when the process restarts and the job is started again. No foreign key: a row is
-- written before the job's first start; the plugin manager prunes the rows of jobs that no
-- longer exist when it starts.
CREATE TABLE plugin_job_added (
	job_id TEXT PRIMARY KEY,
	at     TEXT NOT NULL
) WITHOUT ROWID;
