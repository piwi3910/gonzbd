-- BitTorrent downloads (GONZBD-228, GONZBD-ADR-19).
--
-- A job of kind torrent keeps what it was given: the magnet link or the .torrent file (both can carry a
-- tracker passkey, so they are secrets: the backup blanks them and the job shows a redacted source), the
-- files the user picked ('' for all of them, otherwise a JSON array of indexes into the torrent's own
-- file list) and whether to download in order. Once the metadata is known (at once for a .torrent file,
-- from the swarm for a magnet link) the info hash and the list of files are recorded for the job's
-- detail, and for a magnet link the metainfo too, so a restart does not fetch it again.
--
-- The state the torrent library keeps (which pieces are verified) is not here: it lives in files in
-- the state directory, which gonzbd writes at bounded intervals (package torrentdl).
CREATE TABLE job_torrent (
	job_id     TEXT PRIMARY KEY REFERENCES jobs(id) ON DELETE CASCADE,
	input      TEXT NOT NULL CHECK (input IN ('magnet', 'torrent')),
	source     TEXT NOT NULL DEFAULT '',  -- the magnet link
	torrent    TEXT NOT NULL DEFAULT '',  -- the .torrent file (or the metainfo of a magnet link) as base64
	info_hash  TEXT NOT NULL DEFAULT '',
	selected   TEXT NOT NULL DEFAULT '',  -- JSON array of file indexes; '' = every file
	sequential INTEGER NOT NULL DEFAULT 0,
	files      TEXT NOT NULL DEFAULT '[]', -- JSON array of {index, path, size}
	updated_at TEXT NOT NULL DEFAULT ''
);
