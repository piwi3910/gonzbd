-- The stored NZB of a job moves out of the jobs row. It sat in the middle of the row (jobs.nzb, the
-- tenth column), so every read of a column after it (created_at, updated_at, owner_id and the
-- rest, that is every list of the queue and the history) had to walk the overflow pages of the
-- blob: a queue poll cost what the NZBs weigh (100 KB to 1 MB a job), not what the columns
-- weigh. jobs.nzb stays as an unused column, now always NULL; job_nzbs holds the compressed
-- document, one row per job, and ends with its job.
CREATE TABLE job_nzbs (
	job_id TEXT PRIMARY KEY REFERENCES jobs(id) ON DELETE CASCADE,
	nzb    BLOB NOT NULL
);
INSERT INTO job_nzbs(job_id, nzb) SELECT id, nzb FROM jobs WHERE nzb IS NOT NULL;
UPDATE jobs SET nzb = NULL WHERE nzb IS NOT NULL;
