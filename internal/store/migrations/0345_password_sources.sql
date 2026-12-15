-- Archive password list subscriptions (GONZBD-235).
--   password_sources    one row per source: an HTTPS address or a file in the config folder. url,
--                       header_secret and passwords are secrets: backups blank them and seal them,
--                       the API shows the address without its query string and the header masked,
--                       and passwords (the last good copy, one per line) is never part of an answer.
--                       interval is hourly, 6h, daily or weekly. attempted_at is the last try,
--                       fetched_at the last good copy. error_day is the day (UTC) the failure was
--                       last put in the activity log, so a source says it once a day.
--   password_successes  the passwords that opened an archive, so they are tried first within their
--                       list. password is a secret (not unique, so a backup can blank it); at most
--                       1000 rows are kept.
--   password_retries    the failed jobs retried once after a refresh added passwords.
-- Only the main process writes these tables.
CREATE TABLE password_sources (
	id            TEXT PRIMARY KEY,
	name          TEXT NOT NULL,
	kind          TEXT NOT NULL,
	url           TEXT NOT NULL DEFAULT '',
	path          TEXT NOT NULL DEFAULT '',
	header_name   TEXT NOT NULL DEFAULT '',
	header_secret TEXT NOT NULL DEFAULT '',
	interval      TEXT NOT NULL DEFAULT 'daily',
	enabled       INTEGER NOT NULL DEFAULT 1,
	position      INTEGER NOT NULL DEFAULT 0,
	passwords     TEXT NOT NULL DEFAULT '',
	entry_count   INTEGER NOT NULL DEFAULT 0,
	fetched_at    TEXT NOT NULL DEFAULT '',
	attempted_at  TEXT NOT NULL DEFAULT '',
	last_error    TEXT NOT NULL DEFAULT '',
	error_day     TEXT NOT NULL DEFAULT '',
	created_at    TEXT NOT NULL
);

CREATE TABLE password_successes (
	id       INTEGER PRIMARY KEY,
	password TEXT NOT NULL,
	opened   INTEGER NOT NULL DEFAULT 1,
	last_at  TEXT NOT NULL
);

CREATE TABLE password_retries (
	job_id TEXT PRIMARY KEY,
	at     TEXT NOT NULL
);
