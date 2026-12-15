-- The decoded size of a non-final article of a file (GONZBD-205), recorded
-- with its checkpoint: after a restart the engine knows where each finished
-- article lies in the file, which streaming a media file while it downloads
-- needs. 0 means unknown (irregular parts, or a checkpoint from before).
ALTER TABLE download_files ADD COLUMN part_size INTEGER NOT NULL DEFAULT 0;
