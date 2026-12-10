-- Single admin user. The id check keeps the table to one row.
-- password_hash is a PHC string ($argon2id$v=19$m=..,t=..,p=..$salt$hash), so
-- the parameters used travel with each hash.
CREATE TABLE auth_users (
	id            INTEGER PRIMARY KEY CHECK (id = 1),
	username      TEXT NOT NULL,
	password_hash TEXT NOT NULL,
	created_at    TEXT NOT NULL,
	updated_at    TEXT NOT NULL
);

-- Sessions are keyed by the SHA-256 of the cookie token; the token itself is
-- never stored.
CREATE TABLE auth_sessions (
	token_hash TEXT PRIMARY KEY,
	csrf_token TEXT NOT NULL,
	created_at TEXT NOT NULL,
	last_seen  TEXT NOT NULL,
	expires_at TEXT NOT NULL
);

CREATE INDEX auth_sessions_expires ON auth_sessions(expires_at);
