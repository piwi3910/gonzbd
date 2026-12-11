-- Schedules (GONZBD-90): rules that pause, resume, limit bandwidth or pause
-- post-processing at a weekday and local time. The time zone lives in the
-- settings table under "timezone". position keeps the user's order.
CREATE TABLE schedules (
	id       TEXT PRIMARY KEY,
	position INTEGER NOT NULL,
	days     TEXT NOT NULL,  -- comma separated: mon,tue,...
	time     TEXT NOT NULL,  -- HH:MM in the schedule's time zone
	action   TEXT NOT NULL,
	value    INTEGER         -- bytes per second, only for the bandwidth action
);
