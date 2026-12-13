-- Token-only kiosk users (GONZBD-151, GONZBD-ADR-13).
--   token_only       the account signs in with a token link and has no password,
--                    passkey or two-factor codes. It is always a viewer.
--   token_hash       SHA-256 of the sign-in token; the token itself is shown once
--                    and never stored. Empty once the token is revoked.
--   token_set_at     when the token was created or last rotated.
--   last_signin_at   when the account last signed in by any method.
ALTER TABLE users ADD COLUMN token_only INTEGER NOT NULL DEFAULT 0;
ALTER TABLE users ADD COLUMN token_hash TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN token_set_at TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN last_signin_at TEXT NOT NULL DEFAULT '';

-- A token-only account can never be an admin, whatever code path writes it.
CREATE TRIGGER users_token_only_viewer_insert BEFORE INSERT ON users
WHEN NEW.token_only = 1 AND NEW.role <> 'viewer'
BEGIN SELECT RAISE(ABORT, 'a token-only account must be a viewer'); END;

CREATE TRIGGER users_token_only_viewer_update BEFORE UPDATE ON users
WHEN NEW.token_only = 1 AND NEW.role <> 'viewer'
BEGIN SELECT RAISE(ABORT, 'a token-only account must be a viewer'); END;
