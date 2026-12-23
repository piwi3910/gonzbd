-- Tags of a job, for the qBittorrent-compatible API (GONZBD-231, GONZBD-ADR-19).
--
-- qBittorrent clients label a torrent with free-form tags next to its category. gonzbd keeps them
-- as a small set per job, only so that torrents/addTags and torrents/info round-trip; nothing else
-- reads them. A tag is removed with its job.
CREATE TABLE job_tag (
	job_id TEXT NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
	tag    TEXT NOT NULL,
	PRIMARY KEY (job_id, tag)
);
