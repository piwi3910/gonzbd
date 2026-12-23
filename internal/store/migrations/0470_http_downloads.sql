-- HTTP(S) downloads (GONZBD-224, GONZBD-ADR-19). A job of kind 'http' keeps its source here, apart
-- from the jobs row: the address as it was given (it may carry a token, so the backup treats it as a
-- secret), the checksum the user gave, and what the downloader learned about the remote file, so a
-- restart can resume it. The progress is a bitmap of finished chunks of chunk_size bytes, committed
-- only after the file was fsynced (the same order as download_files); validators (ETag,
-- Last-Modified) say whether the remote file is still the one the bitmap describes.
CREATE TABLE job_http (
	job_id        TEXT PRIMARY KEY REFERENCES jobs(id) ON DELETE CASCADE,
	url           TEXT NOT NULL,
	host          TEXT NOT NULL DEFAULT '',
	checksum      TEXT NOT NULL DEFAULT '',  -- "algorithm:hex" the user gave, or ''
	filename      TEXT NOT NULL DEFAULT '',  -- the name of the file in the job folder, once known
	size          INTEGER NOT NULL DEFAULT 0,
	etag          TEXT NOT NULL DEFAULT '',
	last_modified TEXT NOT NULL DEFAULT '',
	ranges        INTEGER NOT NULL DEFAULT 0,
	chunk_size    INTEGER NOT NULL DEFAULT 0,
	done          BLOB NOT NULL DEFAULT x'',
	updated_at    TEXT NOT NULL DEFAULT ''
);

-- Credentials per site: request headers and a cookie sent to one host. Both are secrets (the
-- backup blanks them in the snapshot and carries them in its sealed entry).
CREATE TABLE http_sites (
	host       TEXT PRIMARY KEY,
	headers    TEXT NOT NULL DEFAULT '{}',
	cookie     TEXT NOT NULL DEFAULT '',
	updated_at TEXT NOT NULL DEFAULT ''
);
