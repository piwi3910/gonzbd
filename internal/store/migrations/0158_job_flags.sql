-- Per-job direct unpack and notify-on-completion flags (GONZBD-158).
--
--   direct_unpack          -1 follows the category and the post-processing
--                          default, 0 never unpacks while downloading, 1 does.
--   notify_on_completion   1 lists the job as completed in the SABnzbd history
--                          the clients poll; 0 keeps it out of that list (the
--                          job still shows in gonzbd's own history). Existing
--                          jobs notify, as before.
ALTER TABLE jobs ADD COLUMN direct_unpack        INTEGER NOT NULL DEFAULT -1;
ALTER TABLE jobs ADD COLUMN notify_on_completion INTEGER NOT NULL DEFAULT 1;
