-- A speed limit for one job (GONZBD-252): decoded bytes per second the job may download at
-- most, 0 for none. It nests under the global, category and schedule limits: the lowest
-- of them holds. It is kept with the job, so it survives a restart.
ALTER TABLE jobs ADD COLUMN speed_limit INTEGER NOT NULL DEFAULT 0;
