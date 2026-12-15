-- A personal API token can have the "stream" scope (GONZBD-205): it reads the
-- stream endpoints of the native API and nothing else, whatever its user's role.
-- SQLite cannot change a CHECK in place, so the table is rebuilt.
CREATE TABLE api_tokens_new (
	id           TEXT PRIMARY KEY,
	user_id      INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	name         TEXT NOT NULL,
	prefix       TEXT NOT NULL,
	token_hash   TEXT NOT NULL UNIQUE,
	scope        TEXT NOT NULL CHECK (scope IN ('read', 'write', 'admin', 'stream')),
	created_at   TEXT NOT NULL,
	expires_at   TEXT NOT NULL DEFAULT '',
	last_used_at TEXT NOT NULL DEFAULT '',
	last_ip      TEXT NOT NULL DEFAULT ''
);
INSERT INTO api_tokens_new SELECT id, user_id, name, prefix, token_hash, scope, created_at, expires_at, last_used_at, last_ip FROM api_tokens;
DROP TABLE api_tokens;
ALTER TABLE api_tokens_new RENAME TO api_tokens;
CREATE INDEX api_tokens_user ON api_tokens(user_id);
