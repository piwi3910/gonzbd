-- Post-processing stage counts (GONZBD-159): one row per local day and stage,
-- written by the main process from in-memory counts every few seconds, never
-- per article. Diagnostics shows the last 30 days; rows older than 35 days are
-- pruned, so the table holds at most a few rows per day. "day" is the local
-- date, YYYY-MM-DD. cross_device counts publishes that had to copy because
-- the output folder is on another filesystem than the download folder; it is
-- only ever set on the finalize stage.
CREATE TABLE stats_day_stage (
	day          TEXT NOT NULL,
	stage        TEXT NOT NULL,
	runs         INTEGER NOT NULL DEFAULT 0,
	failed       INTEGER NOT NULL DEFAULT 0,
	total_ms     INTEGER NOT NULL DEFAULT 0,  -- summed duration of the runs
	cross_device INTEGER NOT NULL DEFAULT 0,
	PRIMARY KEY (day, stage)
);
