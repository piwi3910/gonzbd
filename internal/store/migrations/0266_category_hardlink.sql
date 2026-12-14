-- Per-category switch for hard-linking finished files into the complete folder while a job
-- downloads (GONZBD-188).
--   categories.hardlink  -1 follows the post-processing default, 0 off, 1 on
ALTER TABLE categories ADD COLUMN hardlink INTEGER NOT NULL DEFAULT -1;
