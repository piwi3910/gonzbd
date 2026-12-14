-- Entries of uploaded NZB archives that became jobs (GONZBD-186). entry_key is the archive's hash and the
-- entry's path; the row is written in the transaction that records the job, so a crash after that
-- transaction and before the watched file is moved aside cannot add the same entries again. The row goes
-- with its job.
CREATE TABLE nzb_archive_entries (
	entry_key TEXT PRIMARY KEY,
	job_id    TEXT NOT NULL REFERENCES jobs(id) ON DELETE CASCADE
);
CREATE INDEX nzb_archive_entries_job ON nzb_archive_entries(job_id);
