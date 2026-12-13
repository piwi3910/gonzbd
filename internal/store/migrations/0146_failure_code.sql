-- The reason code a failed job was recorded with, decided by the stage that
-- failed. Empty for jobs that are not failed.
ALTER TABLE jobs ADD COLUMN failure_code TEXT NOT NULL DEFAULT '';

-- Jobs that failed before this column existed keep the code the message gave
-- them: the same rules as job.classifyFailure, over the stage the job left
-- and the recorded explanation.
UPDATE jobs SET failure_code = (
  SELECT CASE
    WHEN instr(r, 'interrupted') > 0 THEN 'interrupted'
    WHEN instr(r, 'password') > 0 THEN 'password_required'
    WHEN instr(r, 'space') > 0 OR instr(r, 'disk full') > 0 THEN 'no_space'
    WHEN instr(r, 'missing on all servers') > 0 OR instr(r, 'articles missing') > 0 THEN 'articles_missing'
    WHEN s = 'repairing' OR instr(r, 'repair') > 0 OR instr(r, 'par2') > 0 THEN 'repair_insufficient'
    WHEN s IN ('submitted', 'fetching_nzb', 'queued') THEN 'fetch_failed'
    WHEN s = 'extracting' THEN 'extract_failed'
    WHEN s = 'finalizing' THEN 'publish_failed'
    ELSE 'failed'
  END
  FROM (SELECT lower(jobs.explanation) AS r,
               COALESCE((SELECT from_state FROM job_history h WHERE h.job_id = jobs.id AND h.to_state = 'failed' ORDER BY h.seq DESC LIMIT 1), '') AS s)
) WHERE state = 'failed';

CREATE INDEX idx_jobs_failure_code ON jobs(failure_code) WHERE failure_code != '';
