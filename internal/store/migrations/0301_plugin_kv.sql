-- Key-value storage of plugins (GONZBD-197): per plugin, bounded in size (the host refuses a write
-- past the limits of package plugins), owned by the main process.
CREATE TABLE plugin_kv (
	plugin_id  TEXT NOT NULL,
	key        TEXT NOT NULL,
	value      TEXT NOT NULL,
	updated_at TEXT NOT NULL,
	PRIMARY KEY (plugin_id, key)
) WITHOUT ROWID;
