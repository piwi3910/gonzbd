-- Per-category switch for renaming obfuscated files (GONZBD-175).
--   categories.deobfuscate  -1 follows the post-processing default, 0 off, 1 on
ALTER TABLE categories ADD COLUMN deobfuscate INTEGER NOT NULL DEFAULT -1;
