-- The user role (GONZBD-241, GONZBD-ADR-20): a third role between viewer and admin. A user adds
-- downloads and manages only the jobs it owns. SQLite cannot change a CHECK in place, so the
-- users table is rebuilt.
--
-- The CHECK lists every role there is: admin, user, viewer. A later migration that rebuilds this
-- table must carry the whole list (TestUserRoleMigration inserts one of each), as the client key
-- scopes had to (0331, 0333, 0336).
--
-- Dropping users with foreign keys on deletes the rows of the tables that reference it with
-- ON DELETE CASCADE (passkeys, api_tokens), so their rows are kept aside and put back. Nothing
-- else references users: sessions (auth_sessions.user_id) and the preferences are keyed by value.
CREATE TABLE passkeys_keep AS SELECT * FROM passkeys;
CREATE TABLE api_tokens_keep AS SELECT * FROM api_tokens;

CREATE TABLE users_new (
	id                  INTEGER PRIMARY KEY AUTOINCREMENT,
	username            TEXT NOT NULL,
	email               TEXT NOT NULL DEFAULT '',
	password_hash       TEXT NOT NULL,
	role                TEXT NOT NULL CHECK (role IN ('admin', 'user', 'viewer')),
	totp_secret         TEXT NOT NULL DEFAULT '',
	totp_pending        TEXT NOT NULL DEFAULT '',
	totp_last_step      INTEGER NOT NULL DEFAULT 0,
	recovery_codes      TEXT NOT NULL DEFAULT '[]',
	created_at          TEXT NOT NULL,
	updated_at          TEXT NOT NULL,
	password_changed_at TEXT NOT NULL DEFAULT '',
	last_seen_at        TEXT NOT NULL DEFAULT '',
	token_only          INTEGER NOT NULL DEFAULT 0,
	token_hash          TEXT NOT NULL DEFAULT '',
	token_set_at        TEXT NOT NULL DEFAULT '',
	last_signin_at      TEXT NOT NULL DEFAULT ''
);
INSERT INTO users_new(id, username, email, password_hash, role, totp_secret, totp_pending, totp_last_step, recovery_codes,
                      created_at, updated_at, password_changed_at, last_seen_at, token_only, token_hash, token_set_at, last_signin_at)
	SELECT id, username, email, password_hash, role, totp_secret, totp_pending, totp_last_step, recovery_codes,
	       created_at, updated_at, password_changed_at, last_seen_at, token_only, token_hash, token_set_at, last_signin_at FROM users;
DROP TABLE users;
ALTER TABLE users_new RENAME TO users;
CREATE UNIQUE INDEX users_username_nocase ON users(username COLLATE NOCASE);

-- A token-only (kiosk) account stays a viewer, whatever code path writes it (GONZBD-ADR-13).
CREATE TRIGGER users_token_only_viewer_insert BEFORE INSERT ON users
WHEN NEW.token_only = 1 AND NEW.role <> 'viewer'
BEGIN SELECT RAISE(ABORT, 'a token-only account must be a viewer'); END;

CREATE TRIGGER users_token_only_viewer_update BEFORE UPDATE ON users
WHEN NEW.token_only = 1 AND NEW.role <> 'viewer'
BEGIN SELECT RAISE(ABORT, 'a token-only account must be a viewer'); END;

INSERT INTO passkeys SELECT * FROM passkeys_keep;
INSERT INTO api_tokens SELECT * FROM api_tokens_keep;
DROP TABLE passkeys_keep;
DROP TABLE api_tokens_keep;
