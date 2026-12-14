-- Where an installed plugin came from and what the admin approved (GONZBD-199, GONZBD-ADR-16). A row is
-- written when a plugin is installed or updated through the plugin manager; a plugin folder that was put
-- there by hand has none.
--   source       how it came: 'file' (an uploaded package), 'catalogue' or 'url' (a remote plugin's manifest).
--   source_url   the catalogue or manifest address, kept for updates; it can carry a token, so backups
--                treat it as a secret. '' for a file.
--   sha256       the package's SHA-256 (the manifest's for a remote plugin).
--   signature    'valid', 'unsigned' or 'unknown_key' at install time; key_id and signer say who signed.
--   approved     JSON {capabilities, hosts, hooks, ui}: what the admin approved. An update that asks for
--                more than this needs approval again.
-- Only the main process writes this table.
CREATE TABLE plugin_installs (
	plugin_id    TEXT PRIMARY KEY,
	source       TEXT NOT NULL CHECK (source IN ('file', 'catalogue', 'url')),
	source_url   TEXT NOT NULL DEFAULT '',
	version      TEXT NOT NULL,
	sha256       TEXT NOT NULL DEFAULT '',
	signature    TEXT NOT NULL DEFAULT 'unsigned',
	key_id       TEXT NOT NULL DEFAULT '',
	signer       TEXT NOT NULL DEFAULT '',
	approved     TEXT NOT NULL DEFAULT '{}',
	installed_at TEXT NOT NULL,
	updated_at   TEXT NOT NULL
);
