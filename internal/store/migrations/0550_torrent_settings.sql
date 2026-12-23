-- Settings of one torrent (GONZBD-249, GONZBD-ADR-19).
--
-- trackers: the tracker list the user made of the torrent, a JSON array of tiers, each an array of
-- announce URLs ('' = the trackers the torrent or the magnet link names). A tracker URL of a private
-- tracker carries the account's passkey, so this column is a secret like the magnet link: the backup
-- blanks it and it is only shown redacted.
-- priorities: the files that are not at normal priority, a JSON object from the file index to "low" or
-- "high". A file that is skipped is not in `selected` (the one list of the files that are downloaded);
-- this column says nothing about it.
-- up_limit, max_peers: the torrent's own upload limit in bytes per second and its maximum of connected
-- peers; 0 is none (the client's own limits apply). The download limit is the job's speed_limit.
ALTER TABLE job_torrent ADD COLUMN trackers   TEXT    NOT NULL DEFAULT '';
ALTER TABLE job_torrent ADD COLUMN priorities TEXT    NOT NULL DEFAULT '';
ALTER TABLE job_torrent ADD COLUMN up_limit   INTEGER NOT NULL DEFAULT 0;
ALTER TABLE job_torrent ADD COLUMN max_peers  INTEGER NOT NULL DEFAULT 0;
