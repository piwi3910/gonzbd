-- The completion forecast recorded with a job (GONZBD-203) and, once the job ends, its outcome, so the
-- forecast's accuracy can be shown. No foreign key: the record outlives the job's history entry until the
-- statistics retention deletes it.
--   class      likely, doubtful, unlikely or unknown (nothing could be measured).
--   reasons    JSON array of {code, severity, params}; the interface turns the codes into sentences.
--   detail     JSON of the figures the forecast was made from.
--   day        the local day it was made, as the statistics days are.
--   outcome    NULL while the job runs, then completed, failed or cancelled.
CREATE TABLE job_forecasts (
	job_id      TEXT PRIMARY KEY,
	class       TEXT NOT NULL,
	reasons     TEXT NOT NULL,
	detail      TEXT NOT NULL,
	created_at  TEXT NOT NULL,
	day         TEXT NOT NULL,
	outcome     TEXT,
	finished_at TEXT
);

CREATE INDEX job_forecasts_day ON job_forecasts(day);
