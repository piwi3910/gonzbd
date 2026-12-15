-- A client key can have the "widget" scope (GONZBD-208): it reads GET /api/v1/widget and the
-- read modes of the SABnzbd API that dashboard widgets use, and nothing else. SQLite cannot
-- change a CHECK in place, so the table is rebuilt.
CREATE TABLE client_keys_new (
	id           TEXT PRIMARY KEY,
	name         TEXT NOT NULL,
	scope        TEXT NOT NULL CHECK (scope IN ('full', 'add_only', 'read_only', 'own_jobs_only', 'metrics', 'stream', 'widget', 'mcp')),
	key_hash     TEXT NOT NULL UNIQUE,
	prefix       TEXT NOT NULL,
	enabled      INTEGER NOT NULL DEFAULT 1,
	created_at   TEXT NOT NULL,
	last_used_at TEXT NOT NULL DEFAULT '',
	last_client  TEXT NOT NULL DEFAULT '',
	revoked_at   TEXT NOT NULL DEFAULT ''
);
INSERT INTO client_keys_new SELECT id, name, scope, key_hash, prefix, enabled, created_at, last_used_at, last_client, revoked_at FROM client_keys;
DROP TABLE client_keys;
ALTER TABLE client_keys_new RENAME TO client_keys;
