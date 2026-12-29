-- TorBox Usenet route (GONZBD-296). A category can hand an NZB to TorBox's Usenet downloader when the
-- user's own servers cannot complete it ('fallback') or always ('always'). The job stays one NZB job;
-- this table says it went to TorBox, why, and how far the item at TorBox is. It mirrors job_debrid:
-- the id of the item is recorded before the first poll so a restart resumes polling instead of adding
-- the NZB twice, and file_idx is how many of the files are downloaded.
CREATE TABLE job_torbox (
	job_id         TEXT PRIMARY KEY REFERENCES jobs(id) ON DELETE CASCADE,
	account_id     TEXT NOT NULL,
	route          TEXT NOT NULL CHECK (route IN ('fallback', 'always')),
	own_failure    TEXT NOT NULL DEFAULT '',  -- why the own servers could not complete the job; '' for 'always'
	own_reason     TEXT NOT NULL DEFAULT '',  -- the reason code of that failure
	remote_id      TEXT NOT NULL DEFAULT '',
	remote_status  TEXT NOT NULL DEFAULT '',  -- queued, downloading, ready
	percent        REAL NOT NULL DEFAULT 0,
	files          TEXT NOT NULL DEFAULT '[]',
	file_idx       INTEGER NOT NULL DEFAULT 0,
	remote_deleted INTEGER NOT NULL DEFAULT 0,
	created_at     TEXT NOT NULL DEFAULT '',
	updated_at     TEXT NOT NULL DEFAULT ''
);

-- Per category: how its NZBs use TorBox Usenet. '' follows the default category's choice (off on the
-- default category), 'off', 'fallback' or 'always'; torbox_account names the TorBox account ('' picks
-- the category's TorBox debrid account, else the first TorBox account).
ALTER TABLE categories ADD COLUMN torbox_usenet TEXT NOT NULL DEFAULT '';
ALTER TABLE categories ADD COLUMN torbox_account TEXT NOT NULL DEFAULT '';
