-- Personal API tokens (GONZBD-214, GONZBD-ADR-18): a user makes a token to call the native API (/api/v1)
-- from a script or another tool, as "Authorization: Bearer <token>". Only the SHA-256 of the token is
-- stored (the token has 256 bits of randomness, so a plain hash is enough); the secret is shown once,
-- when it is created. prefix is the part shown in lists and in the audit log ("gzt_Ab3d").
--   scope        read, write or admin; the effective permission is the lower of this and the user's role.
--   expires_at   empty: never.
--   last_used_at / last_ip  written at most once a minute per token.
-- A token ends with its user (ON DELETE CASCADE) or when it is revoked (the row is deleted). Only the
-- main process writes this table.
CREATE TABLE api_tokens (
	id           TEXT PRIMARY KEY,
	user_id      INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	name         TEXT NOT NULL,
	prefix       TEXT NOT NULL,
	token_hash   TEXT NOT NULL UNIQUE,
	scope        TEXT NOT NULL CHECK (scope IN ('read', 'write', 'admin')),
	created_at   TEXT NOT NULL,
	expires_at   TEXT NOT NULL DEFAULT '',
	last_used_at TEXT NOT NULL DEFAULT '',
	last_ip      TEXT NOT NULL DEFAULT ''
);
CREATE INDEX api_tokens_user ON api_tokens(user_id);
