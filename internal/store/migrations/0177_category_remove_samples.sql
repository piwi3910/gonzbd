-- Per-category switch for removing sample and proof files (GONZBD-177).
--   categories.remove_samples  -1 follows the post-processing default, 0 off, 1 on
ALTER TABLE categories ADD COLUMN remove_samples INTEGER NOT NULL DEFAULT -1;
