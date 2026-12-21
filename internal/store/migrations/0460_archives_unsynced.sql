-- Jobs whose archive volumes were not fsynced at the final download checkpoint.
--   archives_unsynced   one row per job whose final checkpoint skipped the fsync of the archive
--                       volumes that extraction consumes (and left their checkpoint rows at what the
--                       last periodic, fsynced checkpoint recorded). The row is written in the
--                       final checkpoint's transaction and deleted in the transaction that records
--                       the job's destination, after the output was fsynced. A job found in
--                       post-processing with the row still there is downloaded again from its
--                       checkpoints instead of being post-processed from files a power loss may
--                       have left with holes.
CREATE TABLE archives_unsynced (
	job_id     TEXT PRIMARY KEY REFERENCES jobs(id) ON DELETE CASCADE,
	created_at TEXT NOT NULL
);
