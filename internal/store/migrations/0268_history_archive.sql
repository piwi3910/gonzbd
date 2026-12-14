-- History archive and mark as completed (GONZBD-189).
--   archived_at          when the job moved to the archive ('' = it is in the history). Archiving
--                        is a view: nothing on disk and no other row changes. A job that leaves a
--                        terminal state (a retry) leaves the archive too.
--   manual_completed_at  when the user marked a failed job completed by hand ('' = it was not). Such
--                        a job reports as completed but is not a download completion: it fires no
--                        job.completed event and counts in no statistics.
ALTER TABLE jobs ADD COLUMN archived_at TEXT NOT NULL DEFAULT '';
ALTER TABLE jobs ADD COLUMN manual_completed_at TEXT NOT NULL DEFAULT '';
CREATE INDEX idx_jobs_archived ON jobs(archived_at) WHERE archived_at != '';
