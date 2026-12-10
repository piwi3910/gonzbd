-- Download engine state (GONZBD-18..21, 30).
--
-- output_path is where the engine published a job's files; it is recorded
-- before the publishing rename so startup reconciliation can tell whether a
-- finalizing job got as far as the rename.
ALTER TABLE jobs ADD COLUMN output_path TEXT NOT NULL DEFAULT '';

-- One row per file of a job that has completed segments. bitmap holds one bit
-- per segment (bit i%8 of byte i/8, least significant first), set when the
-- segment's decoded bytes were written to the file and fsynced. size is the
-- preallocated file size taken from the yEnc headers.
CREATE TABLE download_files (
	job_id         TEXT NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
	idx            INTEGER NOT NULL,
	name           TEXT NOT NULL,
	size           INTEGER NOT NULL,
	total_segments INTEGER NOT NULL,
	bitmap         BLOB NOT NULL,
	updated_at     TEXT NOT NULL,
	PRIMARY KEY (job_id, idx)
);
