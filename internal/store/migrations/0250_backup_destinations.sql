-- GONZBD-213: backups copied to remote destinations.
--   backup_destinations  one row per destination (a folder or mount, SFTP, FTP or FTPS, SMB, S3, WebDAV).
--                        config holds the settings that are not secret (host, path, bucket, pinned host
--                        key, ...); secret holds the credentials as JSON and is blanked in a backup's
--                        database snapshot and sealed into secrets.enc like every other secret
--                        (GONZBD-ADR-15). last_* is the result of the latest upload.
--   backup_uploads       the backups already copied to a destination, so a restart or a later round
--                        sends only what is missing.
-- Only the main process writes these tables.
CREATE TABLE backup_destinations (
	id             TEXT PRIMARY KEY,
	name           TEXT NOT NULL,
	kind           TEXT NOT NULL,
	enabled        INTEGER NOT NULL DEFAULT 1,
	config         TEXT NOT NULL DEFAULT '{}',
	secret         TEXT NOT NULL DEFAULT '',
	before_upgrade INTEGER NOT NULL DEFAULT 0,   -- also upload the backup made before an upgrade
	keep_count     INTEGER NOT NULL DEFAULT 0,   -- keep the newest N backups (0: no limit)
	keep_days      INTEGER NOT NULL DEFAULT 0,   -- keep backups newer than D days (0: no limit)
	position       INTEGER NOT NULL DEFAULT 0,
	created_at     TEXT NOT NULL,
	last_status    TEXT NOT NULL DEFAULT '',     -- '', ok or failed
	last_at        TEXT NOT NULL DEFAULT '',
	last_file      TEXT NOT NULL DEFAULT '',
	last_bytes     INTEGER NOT NULL DEFAULT 0,
	last_ms        INTEGER NOT NULL DEFAULT 0,
	last_error     TEXT NOT NULL DEFAULT ''
);

CREATE TABLE backup_uploads (
	destination_id TEXT NOT NULL REFERENCES backup_destinations(id) ON DELETE CASCADE,
	name           TEXT NOT NULL,
	uploaded_at    TEXT NOT NULL,
	bytes          INTEGER NOT NULL DEFAULT 0,
	PRIMARY KEY (destination_id, name)
);
