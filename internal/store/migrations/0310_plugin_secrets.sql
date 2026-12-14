-- Secret fields of a plugin's settings form (GONZBD-198). They are kept apart from plugin_kv so
-- the API never returns them and a backup seals them (internal/backup/secrets.go lists this
-- table). ref is "<plugin id>/<field key>": one value per field.
CREATE TABLE plugin_secrets (
	ref        TEXT PRIMARY KEY,
	plugin_id  TEXT NOT NULL,
	key        TEXT NOT NULL,
	value      TEXT NOT NULL,
	updated_at TEXT NOT NULL
) WITHOUT ROWID;
CREATE INDEX plugin_secrets_plugin ON plugin_secrets(plugin_id);
