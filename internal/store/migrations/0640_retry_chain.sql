-- The retry chain (GONZBD-320). A cross-protocol retry links a failed job to the job that was added in
-- its place; the link must outlive either job, so deleting one of them neither deletes the other nor
-- breaks the link display. cross_retry loses its foreign keys and keeps the name and protocol of both
-- jobs as they were, so a deleted end still reads as what it was. A trigger removes a row once neither
-- of its jobs exists any more.
CREATE TABLE cross_retry_new (
	job_id     TEXT NOT NULL,
	target     TEXT NOT NULL,
	state      TEXT NOT NULL,
	code       TEXT NOT NULL DEFAULT '',
	params     TEXT NOT NULL DEFAULT '{}',
	new_job_id TEXT,
	title      TEXT NOT NULL DEFAULT '',
	created_at INTEGER NOT NULL,
	job_name   TEXT NOT NULL DEFAULT '',
	job_kind   TEXT NOT NULL DEFAULT 'nzb',
	new_name   TEXT NOT NULL DEFAULT '',
	new_kind   TEXT NOT NULL DEFAULT '',
	PRIMARY KEY (job_id, target)
);
INSERT INTO cross_retry_new (job_id, target, state, code, params, new_job_id, title, created_at, job_name, job_kind, new_name, new_kind)
	SELECT c.job_id, c.target, c.state, c.code, c.params, c.new_job_id, c.title, c.created_at,
		COALESCE(j.name, ''), COALESCE(j.kind, 'nzb'), COALESCE(n.name, ''), COALESCE(n.kind, '')
	FROM cross_retry c LEFT JOIN jobs j ON j.id = c.job_id LEFT JOIN jobs n ON n.id = c.new_job_id;
DROP TABLE cross_retry;
ALTER TABLE cross_retry_new RENAME TO cross_retry;
CREATE INDEX cross_retry_new_job ON cross_retry(new_job_id) WHERE new_job_id IS NOT NULL;

CREATE TRIGGER cross_retry_gone AFTER DELETE ON jobs BEGIN
	DELETE FROM cross_retry
	WHERE (job_id = OLD.id OR new_job_id = OLD.id)
	  AND NOT EXISTS (SELECT 1 FROM jobs WHERE id = cross_retry.job_id)
	  AND (new_job_id IS NULL OR NOT EXISTS (SELECT 1 FROM jobs WHERE id = cross_retry.new_job_id));
END;

-- Chains counted once (GONZBD-320): jobs that completed as the retry of a failed job. The statistics
-- show such a chain as one job that failed and was recovered, not as a failure plus a success.
ALTER TABLE stats_day_category ADD COLUMN jobs_recovered INTEGER NOT NULL DEFAULT 0;
