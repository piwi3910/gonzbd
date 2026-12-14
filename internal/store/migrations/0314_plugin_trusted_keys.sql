-- Public keys the admin added to the keys plugin signatures are checked against (GONZBD-199). The
-- first-party key is built into the binary and is not stored here.
--   key_id      the first 16 hex characters of the SHA-256 of the raw public key.
--   public_key  the raw ed25519 public key, base64.
CREATE TABLE plugin_trusted_keys (
	key_id     TEXT PRIMARY KEY,
	public_key TEXT NOT NULL,
	label      TEXT NOT NULL DEFAULT '',
	added_at   TEXT NOT NULL
);
