-- The newest post date of a job's NZB files, unix seconds (GONZBD-178). The
-- propagation delay holds a job until this plus the delay has passed; 0 means
-- the NZB gave no date, and such a job is never held.
ALTER TABLE jobs ADD COLUMN post_date INTEGER NOT NULL DEFAULT 0;
