-- Debrid services (GONZBD-227, GONZBD-ADR-19). An account holds the API token of one service
-- (Real-Debrid, AllDebrid, Premiumize, TorBox); the token is a secret (the backup blanks it in the
-- snapshot and carries it in its sealed entry).
CREATE TABLE debrid_accounts (
	id         TEXT PRIMARY KEY,
	name       TEXT NOT NULL COLLATE NOCASE UNIQUE,
	service    TEXT NOT NULL CHECK (service IN ('realdebrid', 'alldebrid', 'premiumize', 'torbox')),
	token      TEXT NOT NULL,
	created_at TEXT NOT NULL DEFAULT '',
	updated_at TEXT NOT NULL DEFAULT ''
);

-- The source of a job of kind 'debrid': what the user sent (a magnet link, a .torrent file or a
-- hoster link; both the magnet and the link may carry a tracker passkey or a token, so they are
-- secrets), the account it goes to, the id of the item at the service (kept so a restart resumes
-- polling instead of adding it twice), what the service reported last, and the files it will serve.
-- file_idx is how many of the files are downloaded and verified; remote_deleted says the item is
-- gone from the service again.
CREATE TABLE job_debrid (
	job_id         TEXT PRIMARY KEY REFERENCES jobs(id) ON DELETE CASCADE,
	account_id     TEXT NOT NULL,
	input          TEXT NOT NULL CHECK (input IN ('magnet', 'torrent', 'link')),
	source         TEXT NOT NULL DEFAULT '',  -- the magnet link or the hoster link
	torrent        TEXT NOT NULL DEFAULT '',  -- the .torrent file as base64 (its announce URLs can carry a passkey)
	remote_id      TEXT NOT NULL DEFAULT '',
	remote_status  TEXT NOT NULL DEFAULT '',  -- queued, downloading, ready
	percent        REAL NOT NULL DEFAULT 0,
	files          TEXT NOT NULL DEFAULT '[]',
	file_idx       INTEGER NOT NULL DEFAULT 0,
	remote_deleted INTEGER NOT NULL DEFAULT 0,
	updated_at     TEXT NOT NULL DEFAULT ''
);

-- Per category: the debrid account the category's torrents and magnet links go to instead of being
-- refused. '' follows the default category's choice, 'none' sends them nowhere.
ALTER TABLE categories ADD COLUMN debrid_account TEXT NOT NULL DEFAULT '';
