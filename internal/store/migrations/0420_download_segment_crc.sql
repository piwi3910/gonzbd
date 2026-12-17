-- Download checkpoints without fsync (GONZBD-ADR-21). A checkpoint commits the
-- bitmap of written segments without waiting for the disk; each such segment
-- records where it lies in its file and the CRC32 of its decoded bytes, so a
-- restart can read the segments that may not have reached the disk and
-- download again any that did not.
CREATE TABLE download_segments (
	job_id TEXT NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
	idx    INTEGER NOT NULL,
	seg    INTEGER NOT NULL,
	off    INTEGER NOT NULL,
	len    INTEGER NOT NULL,
	crc    INTEGER NOT NULL,
	PRIMARY KEY (job_id, idx, seg)
) WITHOUT ROWID;

-- durable is the bitmap of segments known to be on disk: a full-file fsync
-- completed after they were written. Empty means none. Rows written before this
-- migration were fsynced before they were committed, so all their segments
-- count as durable.
ALTER TABLE download_files ADD COLUMN durable BLOB NOT NULL DEFAULT x'';
UPDATE download_files SET durable = bitmap;
