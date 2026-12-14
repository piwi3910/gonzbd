-- Entries of uploaded NZB archives that were refused as duplicates (GONZBD-186). Written in the transaction
-- that records the archive's other entries, so an archive seen again after a restart does not retry them.
-- Only the last day counts (see job.ArchiveRefusal).
CREATE TABLE nzb_archive_refusals (
	entry_key TEXT PRIMARY KEY,
	reason    TEXT NOT NULL,
	at        TEXT NOT NULL
);
