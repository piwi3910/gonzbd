-- Decoded bytes downloaded for each owner and calendar day (GONZBD-242). owner_id 0 is the
-- system. The day is the date in the server's time zone when the bytes were counted; a period's
-- usage is the sum of its days. Counted at the checkpoint interval, never per article. Kept for
-- the statistics; rows older than two years are pruned.
CREATE TABLE user_usage_day (
	owner_id INTEGER NOT NULL,
	day      TEXT NOT NULL,
	bytes    INTEGER NOT NULL DEFAULT 0,
	PRIMARY KEY (owner_id, day)
) WITHOUT ROWID;
