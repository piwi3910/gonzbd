-- Duplicate handling with scores and backups (GONZBD-181).
--
--   job_duplicates.job_id         the job that duplicates another one.
--   job_duplicates.original_id    the job it duplicates; the original may be deleted later, so
--                                 there is no foreign key and original_name keeps its name.
--   job_duplicates.reason         how the match was made: "hash" (the same NZB content), "name"
--                                 (the same name and size) or "smart" (the same movie, episode or
--                                 air date).
--   job_duplicates.detail         what matched, for display ("S02E05", "Dune (2021)").
--   job_duplicates.action         what was done: "allow", "pause", "fail" or "backup".
--   job_duplicates.backup         1 while the job waits as a backup of the original: it returns to
--                                 the queue when the original fails and is cancelled when the
--                                 original completes.
--   categories.duplicate_action   "allow", "pause", "fail", "backup" or "refuse" for the category's
--                                 jobs; empty follows the global default (setting duplicate_action).
CREATE TABLE job_duplicates (
	job_id        TEXT PRIMARY KEY REFERENCES jobs(id) ON DELETE CASCADE,
	original_id   TEXT NOT NULL,
	original_name TEXT NOT NULL DEFAULT '',
	reason        TEXT NOT NULL,
	detail        TEXT NOT NULL DEFAULT '',
	action        TEXT NOT NULL,
	backup        INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX job_duplicates_backup ON job_duplicates(original_id) WHERE backup = 1;
ALTER TABLE categories ADD COLUMN duplicate_action TEXT NOT NULL DEFAULT '';
