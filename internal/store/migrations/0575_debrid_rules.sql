-- Routing rules for debrid (GONZBD-294). The rules themselves are one JSON document in the settings
-- table (key debrid_rules), so backup and restore carry them with the other settings.
--
-- The rule that picked a job's route is recorded with the route (rule_id, rule_name; '' when no rule
-- matched), so the job and the history can say why it went where it did.
ALTER TABLE job_route ADD COLUMN rule_id   TEXT NOT NULL DEFAULT '';
ALTER TABLE job_route ADD COLUMN rule_name TEXT NOT NULL DEFAULT '';

-- A job sent to the service for an item that is not cached waits for the service to fetch it. A limit
-- (uncached_wait, seconds, 0 for none) bounds that wait; after_steps are the steps of the route list
-- behind the one that took the job, for when the limit is reached (a JSON array). added_at is when
-- the item was added at the service, which the wait is counted from.
ALTER TABLE job_debrid ADD COLUMN uncached_wait INTEGER NOT NULL DEFAULT 0;
ALTER TABLE job_debrid ADD COLUMN after_steps   TEXT    NOT NULL DEFAULT '[]';
ALTER TABLE job_debrid ADD COLUMN added_at      TEXT    NOT NULL DEFAULT '';
