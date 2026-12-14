-- Credentials of a remote plugin (GONZBD-197): the key it calls /api/v1 with (scoped to the plugin's
-- capabilities, GONZBD-214's model: only the SHA-256 is stored and the secret is shown once) and the
-- secret gonzbd signs its events with (HMAC-SHA256 like a custom webhook, so it has to be kept).
--   prefix  the first characters of the key, safe to show.
CREATE TABLE plugin_keys (
	plugin_id      TEXT PRIMARY KEY,
	key_hash       TEXT NOT NULL UNIQUE,
	prefix         TEXT NOT NULL,
	signing_secret TEXT NOT NULL,
	created_at     TEXT NOT NULL,
	last_used_at   TEXT NOT NULL DEFAULT ''
);
