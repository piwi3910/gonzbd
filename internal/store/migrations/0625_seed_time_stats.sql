-- Seed time and ratio goals met in the statistics (GONZBD-324).
--
-- A seed keeps the seconds it actually uploaded: time the seeding was held (the torrent network
-- path was down) or Gonzo was stopped is not part of it. Seeds that ended before this migration
-- have only their start and end, so for them the seconds are the whole span between the two.
ALTER TABLE job_seed ADD COLUMN seed_seconds INTEGER NOT NULL DEFAULT 0;

UPDATE job_seed SET seed_seconds = MAX(CAST((julianday(ended_at) - julianday(started_at)) * 86400 AS INTEGER), 0)
WHERE state = 'done' AND ended_at != '';

-- The statistics by protocol count the seeds that ended in a day: how many met a goal (the ratio or
-- the time limit), and the seconds of all of them and their number, so the average over a range is
-- sum / n.
ALTER TABLE stats_day_protocol ADD COLUMN seed_goal_met INTEGER NOT NULL DEFAULT 0;
ALTER TABLE stats_day_protocol ADD COLUMN seed_seconds_sum INTEGER NOT NULL DEFAULT 0;
ALTER TABLE stats_day_protocol ADD COLUMN seed_n INTEGER NOT NULL DEFAULT 0;

-- Seeds that ended before this migration: counted on the (UTC) day they ended.
INSERT INTO stats_day_protocol (day, protocol, seed_goal_met, seed_seconds_sum, seed_n)
	SELECT substr(ended_at, 1, 10), 'torrent', SUM(reason IN ('ratio', 'time')), SUM(seed_seconds), COUNT(*)
	FROM job_seed WHERE state = 'done' AND ended_at != '' GROUP BY substr(ended_at, 1, 10)
	ON CONFLICT(day, protocol) DO UPDATE SET seed_goal_met = excluded.seed_goal_met,
		seed_seconds_sum = excluded.seed_seconds_sum, seed_n = excluded.seed_n;
