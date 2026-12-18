-- Finished output nobody picked up (GONZBD-261).
--   storage_settings.unimported_after  minutes a completed job's output folder may stay in place
--                                      before it is marked "Not imported" (0 = off; default 2 hours)
--   job_unimported                     one row per completed job the scan looked at past that age:
--                                      state 'unimported' while the output folder is still there,
--                                      'imported' once it was gone (moved or deleted) and never
--                                      looked at again. notified says the one activity entry and
--                                      notification of the job went out, so a restart or a folder
--                                      that comes back does not send them again.
--   category_api_use                   when an API key last named the category in a SABnzbd API
--                                      call (the apps that import finished jobs poll their own
--                                      category); written at most once a minute per category
ALTER TABLE storage_settings ADD COLUMN unimported_after INTEGER NOT NULL DEFAULT 120;

CREATE TABLE job_unimported (
	job_id     TEXT PRIMARY KEY REFERENCES jobs(id) ON DELETE CASCADE,
	state      TEXT NOT NULL CHECK (state IN ('unimported', 'imported')),
	marked_at  TEXT NOT NULL DEFAULT '',
	checked_at TEXT NOT NULL DEFAULT '',
	notified   INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX job_unimported_state ON job_unimported(state, checked_at);

CREATE TABLE category_api_use (
	category  TEXT PRIMARY KEY,
	last_seen TEXT NOT NULL
);

-- Web push has the event on by default, as it has job.held; a channel subscribes in Settings,
-- Notifications. Everyone's other choices are kept.
UPDATE push_settings SET events = json_insert(events, '$[#]', 'job.not_imported')
 WHERE events NOT LIKE '%"job.not_imported"%';
