-- Cross-protocol retry (GONZBD-318): the rules that decide whether a job that failed for good is
-- tried again as another protocol.
--
-- job_origin: the compatibility API that added the job ('sabnzbd' or 'qbittorrent'); no row for a
-- job added any other way. Sonarr and Radarr run their own retry after a failure, so a job from
-- these APIs is only eligible when the setting says so.
-- categories.cross_retry_off: 1 switches the retry off for the category's jobs.
CREATE TABLE job_origin (
	job_id TEXT PRIMARY KEY REFERENCES jobs(id) ON DELETE CASCADE,
	origin TEXT NOT NULL
);

ALTER TABLE categories ADD COLUMN cross_retry_off INTEGER NOT NULL DEFAULT 0;
