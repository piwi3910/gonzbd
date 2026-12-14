-- Newznab indexers (GONZBD-201, GONZBD-ADR-17).
--   indexers      one row per indexer. api_key is a secret: backups blank it and seal it, and the API
--                 shows it masked. url is the indexer's API address (for Prowlarr's proxy:
--                 {prowlarr}/{id}/api) and never carries the key. categories is a JSON array of the
--                 category ids enabled from the caps ('' means all). limit_hour and limit_day cap the
--                 requests gonzbd makes (0 means no limit of its own). caps is the last caps answer as
--                 JSON, caps_at when it was read; the search reads it to choose tvsearch or movie.
--                 source is 'prowlarr' for an imported indexer, '' for one added by hand.
-- Only the main process writes this table.
CREATE TABLE indexers (
	id             TEXT PRIMARY KEY,
	name           TEXT NOT NULL,
	url            TEXT NOT NULL,
	api_key        TEXT NOT NULL DEFAULT '',
	categories     TEXT NOT NULL DEFAULT '',
	limit_hour     INTEGER NOT NULL DEFAULT 0,
	limit_day      INTEGER NOT NULL DEFAULT 0,
	enabled        INTEGER NOT NULL DEFAULT 1,
	position       INTEGER NOT NULL DEFAULT 0,
	source         TEXT NOT NULL DEFAULT '',
	created_at     TEXT NOT NULL,
	caps           TEXT NOT NULL DEFAULT '',
	caps_at        TEXT NOT NULL DEFAULT '',
	last_status    TEXT NOT NULL DEFAULT '',      -- ok or error; empty before the first request
	last_error     TEXT NOT NULL DEFAULT '',
	last_request_at TEXT NOT NULL DEFAULT ''
);
