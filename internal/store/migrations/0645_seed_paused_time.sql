-- Seeding paused at runtime (GONZBD-312).
--
-- While the user pauses seeding no torrent uploads, and the time spent paused must not count toward
-- the seed time goal of a job. paused_seconds is that time for the job so far, across restarts
-- (written at the same bounded interval as the upload total): the goal is reached when the time since
-- the publish, less paused_seconds, reaches the limit.
ALTER TABLE job_seed ADD COLUMN paused_seconds INTEGER NOT NULL DEFAULT 0;
