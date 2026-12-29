-- One row per cache check made for a torrent or magnet that was meant for a debrid service
-- (GONZBD-325): when, which account, and what the service said (cached, not_cached or unknown). The
-- statistics count them into the cache hit rate. No foreign key to jobs: the counts outlive the jobs, and
-- a statistics reset or the retention deletes them.
CREATE TABLE stats_debrid_cache (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	at         TEXT NOT NULL,
	day        TEXT NOT NULL,
	account_id TEXT NOT NULL DEFAULT '',
	state      TEXT NOT NULL CHECK (state IN ('cached', 'not_cached', 'unknown'))
);
CREATE INDEX stats_debrid_cache_day ON stats_debrid_cache(day);
