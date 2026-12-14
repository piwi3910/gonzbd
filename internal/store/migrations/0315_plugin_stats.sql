-- Resource use of a plugin over its lifetime (GONZBD-199): shown in the plugin manager. The counters are
-- kept in memory and written at most every half minute and when the plugin stops.
--   calls, failures  invocations and the ones that failed.
--   total_ms, max_ms time spent in calls (milliseconds) and the longest call.
--   mem_high_bytes   the highest memory use sampled in a call (0 for a plugin whose memory gonzbd does
--                    not see, a remote one).
CREATE TABLE plugin_stats (
	plugin_id      TEXT PRIMARY KEY,
	calls          INTEGER NOT NULL DEFAULT 0,
	failures       INTEGER NOT NULL DEFAULT 0,
	total_ms       INTEGER NOT NULL DEFAULT 0,
	max_ms         INTEGER NOT NULL DEFAULT 0,
	mem_high_bytes INTEGER NOT NULL DEFAULT 0,
	updated_at     TEXT NOT NULL
);
