-- The download allowance, the jobs-at-once limit and the priority weight of a user
-- (GONZBD-242, GONZBD-ADR-20). A user without a row has no limit and weight 1.
--   period           how often the allowance renews, in the server's time zone: a calendar
--                    day, a week (from Monday) or a month.
--   bytes            the allowance of one period, in downloaded (decoded) bytes; 0 is no allowance.
--   max_jobs         jobs of this user downloading at once; 0 is no limit.
--   weight           the user's share of the turns when the queue order is "by user in turn"
--                    (GONZBD-253); 1 to 100.
--   lifted_period    the start of the period an admin lifted the hold for; the allowance does not
--                    hold the user's jobs for the rest of that period.
--   notified_period  the start of the period the user was told its jobs are held.
CREATE TABLE user_quotas (
	user_id         INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
	period          TEXT NOT NULL DEFAULT 'day' CHECK (period IN ('day', 'week', 'month')),
	bytes           INTEGER NOT NULL DEFAULT 0 CHECK (bytes >= 0),
	max_jobs        INTEGER NOT NULL DEFAULT 0 CHECK (max_jobs >= 0),
	weight          INTEGER NOT NULL DEFAULT 1 CHECK (weight BETWEEN 1 AND 100),
	lifted_period   TEXT NOT NULL DEFAULT '',
	notified_period TEXT NOT NULL DEFAULT '',
	updated_at      TEXT NOT NULL
);
