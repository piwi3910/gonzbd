-- Every job has a source kind (GONZBD-223, GONZBD-ADR-19): where its data comes from. Jobs recorded
-- before this migration are Usenet jobs, so they become 'nzb'; a job inserted without a kind is nzb
-- too. The kinds are nzb, http, torrent, remote (FTP, FTPS, SFTP, WebDAV, S3) and debrid; the check
-- keeps a stray value out of the table.
ALTER TABLE jobs ADD COLUMN kind TEXT NOT NULL DEFAULT 'nzb'
	CHECK (kind IN ('nzb', 'http', 'torrent', 'remote', 'debrid'));

-- Long-term statistics by protocol (the kind of the jobs): bytes moved and jobs finished per day.
-- bytes are what the downloaders transferred (for nzb, what the servers delivered, the sum of
-- stats_day_server); the job counts are by outcome, as in stats_day_category. All data recorded so
-- far is nzb. Like the other rollups it carries no foreign key and is pruned with them.
CREATE TABLE stats_day_protocol (
	day            TEXT NOT NULL,
	protocol       TEXT NOT NULL,
	bytes          INTEGER NOT NULL DEFAULT 0,
	jobs_ok        INTEGER NOT NULL DEFAULT 0,
	jobs_failed    INTEGER NOT NULL DEFAULT 0,
	jobs_cancelled INTEGER NOT NULL DEFAULT 0,
	PRIMARY KEY (day, protocol)
);

INSERT INTO stats_day_protocol (day, protocol, bytes)
	SELECT day, 'nzb', SUM(bytes) FROM stats_day_server GROUP BY day;

INSERT INTO stats_day_protocol (day, protocol, jobs_ok, jobs_failed, jobs_cancelled)
	SELECT day, 'nzb', SUM(jobs_ok), SUM(jobs_failed), SUM(jobs_cancelled) FROM stats_day_category GROUP BY day
	ON CONFLICT(day, protocol) DO UPDATE SET
		jobs_ok = excluded.jobs_ok, jobs_failed = excluded.jobs_failed, jobs_cancelled = excluded.jobs_cancelled;

-- The chart history is kept per protocol next to the per-server one (scope 'p:' || protocol); the
-- rows are written by the main process like the others. Nothing to migrate: the global scope of the
-- charts so far is all Usenet traffic, and the next samples fill the 'p:nzb' scope.
