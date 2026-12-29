-- Uploaded bytes and ratio in the statistics (GONZBD-323).
--
-- A torrent that stops seeding keeps what it uploaded and its ratio on its own row, so the history
-- can show them (NULL: not recorded, which is every job that never seeded, every other kind and
-- every seed that ended before this migration without a size). Jobs whose seed already ended get
-- the values from their seeding record.
ALTER TABLE jobs ADD COLUMN uploaded_bytes INTEGER;
ALTER TABLE jobs ADD COLUMN ratio REAL;

UPDATE jobs SET
	uploaded_bytes = (SELECT s.uploaded FROM job_seed s WHERE s.job_id = jobs.id),
	ratio = (SELECT CASE WHEN s.size > 0 THEN s.uploaded * 1.0 / s.size END FROM job_seed s WHERE s.job_id = jobs.id)
WHERE id IN (SELECT job_id FROM job_seed WHERE state = 'done');

-- The long-term statistics by protocol count the bytes uploaded per day, and the ratios of the
-- seeds that ended that day: the sum and the number of them, so the average over a range is
-- sum / n and a day or a seed without a ratio is not a ratio of 0.
ALTER TABLE stats_day_protocol ADD COLUMN uploaded_bytes INTEGER NOT NULL DEFAULT 0;
ALTER TABLE stats_day_protocol ADD COLUMN ratio_sum REAL NOT NULL DEFAULT 0;
ALTER TABLE stats_day_protocol ADD COLUMN ratio_n INTEGER NOT NULL DEFAULT 0;

-- Seeds that ended before this migration: counted on the (UTC) day they ended.
INSERT INTO stats_day_protocol (day, protocol, uploaded_bytes, ratio_sum, ratio_n)
	SELECT substr(ended_at, 1, 10), 'torrent', SUM(uploaded),
		COALESCE(SUM(CASE WHEN size > 0 THEN uploaded * 1.0 / size END), 0),
		SUM(size > 0)
	FROM job_seed WHERE state = 'done' AND ended_at != '' GROUP BY substr(ended_at, 1, 10)
	ON CONFLICT(day, protocol) DO UPDATE SET uploaded_bytes = excluded.uploaded_bytes,
		ratio_sum = excluded.ratio_sum, ratio_n = excluded.ratio_n;
