-- Preferences, setup and search (GONZBD-140).
--   user_prefs         one JSON document of interface preferences per user. user_key
--                      is the session's user (id or name); the empty key is the
--                      single global row every user falls back to until they save
--                      their own.
--   jobs_name_nocase   serves the prefix search of GET /api/v1/search over the
--                      whole queue and history without scanning the table.
CREATE TABLE user_prefs (
	user_key   TEXT PRIMARY KEY,
	body       TEXT NOT NULL,
	updated_at TEXT NOT NULL
);

CREATE INDEX jobs_name_nocase ON jobs(name COLLATE NOCASE);
