-- Long-term statistics (GONZBD-133): daily rollups the main process writes
-- incrementally (on job completion and from the per-server byte counters and
-- the metrics sampler), never per article. Rows older than 13 months are
-- pruned. "day" is the local date, YYYY-MM-DD. Rollups carry no foreign
-- keys: they outlive the servers and jobs they were measured from.

-- Bytes and article results a server delivered per day. name and fallback
-- are the server's at the time of the last write, so a deleted server keeps
-- a label. Cost is not stored: it is bytes times the server's price at read
-- time.
CREATE TABLE stats_day_server (
	day       TEXT NOT NULL,
	server_id TEXT NOT NULL,
	name      TEXT NOT NULL DEFAULT '',
	fallback  INTEGER NOT NULL DEFAULT 0,
	bytes     INTEGER NOT NULL DEFAULT 0,
	articles  INTEGER NOT NULL DEFAULT 0,  -- delivered
	missing   INTEGER NOT NULL DEFAULT 0,  -- reported missing
	PRIMARY KEY (day, server_id)
);

-- Jobs per day and category by outcome, and the bytes of completed jobs.
CREATE TABLE stats_day_category (
	day            TEXT NOT NULL,
	category       TEXT NOT NULL,
	bytes          INTEGER NOT NULL DEFAULT 0,
	jobs_ok        INTEGER NOT NULL DEFAULT 0,
	jobs_failed    INTEGER NOT NULL DEFAULT 0,
	jobs_cancelled INTEGER NOT NULL DEFAULT 0,
	repaired       INTEGER NOT NULL DEFAULT 0,  -- completed jobs that went through repair
	PRIMARY KEY (day, category)
);

-- Queue-to-output duration histogram of completed jobs (bucket index into
-- the fixed edges in internal/stats).
CREATE TABLE stats_day_duration (
	day    TEXT NOT NULL,
	bucket INTEGER NOT NULL,
	jobs   INTEGER NOT NULL DEFAULT 0,
	PRIMARY KEY (day, bucket)
);

-- Failed and cancelled jobs by reason code.
CREATE TABLE stats_day_failure (
	day    TEXT NOT NULL,
	reason TEXT NOT NULL,
	jobs   INTEGER NOT NULL DEFAULT 0,
	PRIMARY KEY (day, reason)
);

-- Speed samples taken while downloading, as sums and counts per day and hour
-- (the weekday comes from the day): the mean is sum / samples.
CREATE TABLE stats_day_heat (
	day     TEXT NOT NULL,
	hour    INTEGER NOT NULL,
	sum_bps REAL NOT NULL DEFAULT 0,
	samples INTEGER NOT NULL DEFAULT 0,
	PRIMARY KEY (day, hour)
);

CREATE TABLE stats_meta (
	key   TEXT PRIMARY KEY,
	value TEXT NOT NULL
);
