-- Job intake (GONZBD-70, -71, -74): the category options a job was submitted
-- with, where it came from, and the identity of its NZB content.
--   output_dir   destination under the complete dir, relative and already
--                validated ('' = the complete dir itself)
--   post_process SABnzbd pp level (0 none, 1 repair, 2 unpack, 3 unpack+delete)
--   source       where the NZB came from, secrets redacted ('' = uploaded)
--   nzb_hash     sha256 of the sorted segment message ids ('' = not known yet)
ALTER TABLE jobs ADD COLUMN output_dir TEXT NOT NULL DEFAULT '';
ALTER TABLE jobs ADD COLUMN post_process INTEGER NOT NULL DEFAULT 3;
ALTER TABLE jobs ADD COLUMN source TEXT NOT NULL DEFAULT '';
ALTER TABLE jobs ADD COLUMN nzb_hash TEXT NOT NULL DEFAULT '';
CREATE INDEX jobs_nzb_hash ON jobs(nzb_hash) WHERE nzb_hash != '';
