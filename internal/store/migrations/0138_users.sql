-- Users, sign-in options and per-client API keys (GONZBD-138, GONZBD-ADR-13).
--   users          every account with its role (admin or viewer), the argon2id
--                  hash, and the optional TOTP secret and hashed recovery codes.
--                  The single account of auth_users moves in as an admin.
--   passkeys       WebAuthn credentials of a user (ES256 or RS256 public keys).
--   auth_sessions  gains the public session id, the owner and the device data
--                  the session list shows.
--   client_keys    one API key per client with a scope; only the SHA-256 of
--                  the key is stored. The two SABnzbd keys stay in api_keys.
--   job_key        which client key added a job (own_jobs_only keys manage only
--                  their own jobs).
--   sab_clients    accepts every key scope.
CREATE TABLE users (
	id                  INTEGER PRIMARY KEY AUTOINCREMENT,
	username            TEXT NOT NULL,
	email               TEXT NOT NULL DEFAULT '',
	password_hash       TEXT NOT NULL,
	role                TEXT NOT NULL CHECK (role IN ('admin', 'viewer')),
	totp_secret         TEXT NOT NULL DEFAULT '',
	totp_pending        TEXT NOT NULL DEFAULT '',
	totp_last_step      INTEGER NOT NULL DEFAULT 0,
	recovery_codes      TEXT NOT NULL DEFAULT '[]',
	created_at          TEXT NOT NULL,
	updated_at          TEXT NOT NULL,
	password_changed_at TEXT NOT NULL DEFAULT '',
	last_seen_at        TEXT NOT NULL DEFAULT ''
);
CREATE UNIQUE INDEX users_username_nocase ON users(username COLLATE NOCASE);

INSERT INTO users(id, username, password_hash, role, created_at, updated_at, password_changed_at)
	SELECT id, username, password_hash, 'admin', created_at, updated_at, updated_at FROM auth_users;
DROP TABLE auth_users;

CREATE TABLE passkeys (
	id            INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id       INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	credential_id BLOB NOT NULL UNIQUE,
	public_key    BLOB NOT NULL,
	alg           INTEGER NOT NULL,
	sign_count    INTEGER NOT NULL DEFAULT 0,
	name          TEXT NOT NULL DEFAULT '',
	created_at    TEXT NOT NULL,
	last_used_at  TEXT NOT NULL DEFAULT ''
);
CREATE INDEX passkeys_user ON passkeys(user_id);

ALTER TABLE auth_sessions ADD COLUMN session_id TEXT NOT NULL DEFAULT '';
ALTER TABLE auth_sessions ADD COLUMN user_id INTEGER NOT NULL DEFAULT 1;
ALTER TABLE auth_sessions ADD COLUMN device TEXT NOT NULL DEFAULT '';
ALTER TABLE auth_sessions ADD COLUMN ip TEXT NOT NULL DEFAULT '';
ALTER TABLE auth_sessions ADD COLUMN remember INTEGER NOT NULL DEFAULT 0;
UPDATE auth_sessions SET session_id = lower(hex(randomblob(9))) WHERE session_id = '';
CREATE UNIQUE INDEX auth_sessions_public_id ON auth_sessions(session_id);
CREATE INDEX auth_sessions_user ON auth_sessions(user_id);

CREATE TABLE client_keys (
	id           TEXT PRIMARY KEY,
	name         TEXT NOT NULL,
	scope        TEXT NOT NULL CHECK (scope IN ('full', 'add_only', 'read_only', 'own_jobs_only')),
	key_hash     TEXT NOT NULL UNIQUE,
	prefix       TEXT NOT NULL,
	enabled      INTEGER NOT NULL DEFAULT 1,
	created_at   TEXT NOT NULL,
	last_used_at TEXT NOT NULL DEFAULT '',
	last_client  TEXT NOT NULL DEFAULT '',
	revoked_at   TEXT NOT NULL DEFAULT ''
);

CREATE TABLE job_key (
	job_id TEXT PRIMARY KEY REFERENCES jobs(id) ON DELETE CASCADE,
	key_id TEXT NOT NULL
);
CREATE INDEX job_key_key ON job_key(key_id);

CREATE TABLE sab_clients_new (
	name       TEXT NOT NULL,
	scope      TEXT NOT NULL,
	version    TEXT NOT NULL DEFAULT '',
	first_seen TEXT NOT NULL,
	last_seen  TEXT NOT NULL,
	calls      INTEGER NOT NULL DEFAULT 0,
	PRIMARY KEY (name, scope)
);
INSERT INTO sab_clients_new SELECT name, scope, version, first_seen, last_seen, calls FROM sab_clients;
DROP TABLE sab_clients;
ALTER TABLE sab_clients_new RENAME TO sab_clients;
