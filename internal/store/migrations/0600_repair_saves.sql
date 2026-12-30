-- Jobs that a PAR2 repair saved, for the statistics (GONZBD-326).
--
-- One row per job, so a job that is run again after it finished is counted once: the job id is the
-- key and the first day it finished after a repair stays. day is the day the job finished (as the
-- other rollups), bytes what it downloaded. A statistics reset empties the table and the 13 month
-- retention prunes it like the other rollups.
CREATE TABLE stats_repair_save (
	job_id TEXT PRIMARY KEY,
	day    TEXT NOT NULL,
	bytes  INTEGER NOT NULL DEFAULT 0
) WITHOUT ROWID;
CREATE INDEX idx_stats_repair_save_day ON stats_repair_save(day);

-- Jobs that finished after a repair before this version (marked-completed jobs did not finish a
-- download and are left out), on the (UTC) day they finished.
INSERT OR IGNORE INTO stats_repair_save (job_id, day, bytes)
	SELECT id, substr(updated_at, 1, 10), bytes FROM jobs
	WHERE state = 'completed' AND manual_completed_at = ''
		AND id IN (SELECT job_id FROM job_history WHERE to_state = 'repairing');
