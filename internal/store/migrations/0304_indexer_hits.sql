-- The requests gonzbd made to each indexer in the last day, so a restart does not reset the
-- per-hour and per-day limits of an indexer (GONZBD-201). One row per request (at is unix
-- seconds); rows older than a day are pruned as new ones are added. Only the main process writes it.
CREATE TABLE indexer_hits (
	indexer_id TEXT NOT NULL REFERENCES indexers(id) ON DELETE CASCADE,
	at         INTEGER NOT NULL
);
CREATE INDEX indexer_hits_idx ON indexer_hits(indexer_id, at);
