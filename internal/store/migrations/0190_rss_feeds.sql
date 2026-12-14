-- RSS feeds with filter rules (GONZBD-190).
--   rss_feeds  one row per feed. url is a secret (it usually carries an API key): backups blank it and
--              seal it, and the API shows it redacted. seeded says the first fetch has run, which only
--              marks what the feed lists as seen unless take_backlog is on. etag and last_modified make
--              the next fetch conditional. fail_count drives the backoff after errors.
--   rss_rules  the feed's ordered rules (position), see internal/rss.
--   rss_seen   what a feed has listed and what became of it: state is seen (the backlog of the first
--              fetch), taken (a job was added) or failed (adding it failed, it is not tried again).
--              key is a hash of the item's guid or link, never the link itself, which carries the key.
--              last_seen is refreshed while the feed still lists the item; rows are pruned once the
--              feed has not listed them for 90 days.
-- Only the main process writes these tables.
CREATE TABLE rss_feeds (
	id               TEXT PRIMARY KEY,
	name             TEXT NOT NULL,
	url              TEXT NOT NULL DEFAULT '',
	interval_minutes INTEGER NOT NULL DEFAULT 15,
	category         TEXT NOT NULL DEFAULT '',
	priority         INTEGER,
	enabled          INTEGER NOT NULL DEFAULT 1,
	take_backlog     INTEGER NOT NULL DEFAULT 0,
	position         INTEGER NOT NULL DEFAULT 0,
	created_at       TEXT NOT NULL,
	seeded           INTEGER NOT NULL DEFAULT 0,
	etag             TEXT NOT NULL DEFAULT '',
	last_modified    TEXT NOT NULL DEFAULT '',
	last_fetch_at    TEXT NOT NULL DEFAULT '',
	last_status      TEXT NOT NULL DEFAULT '',      -- ok or error; empty before the first fetch
	last_error       TEXT NOT NULL DEFAULT '',
	last_items       INTEGER NOT NULL DEFAULT 0,
	last_taken       INTEGER NOT NULL DEFAULT 0,
	fail_count       INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE rss_rules (
	id            TEXT PRIMARY KEY,
	feed_id       TEXT NOT NULL REFERENCES rss_feeds(id) ON DELETE CASCADE,
	position      INTEGER NOT NULL,
	name          TEXT NOT NULL DEFAULT '',
	action        TEXT NOT NULL,                    -- accept, reject, require
	title         TEXT NOT NULL DEFAULT '',
	category      TEXT NOT NULL DEFAULT '',
	size_min      INTEGER NOT NULL DEFAULT 0,
	size_max      INTEGER NOT NULL DEFAULT 0,
	max_age_hours INTEGER NOT NULL DEFAULT 0,
	set_category  TEXT NOT NULL DEFAULT '',
	set_priority  INTEGER,
	pause         INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX rss_rules_feed ON rss_rules(feed_id, position);

CREATE TABLE rss_seen (
	feed_id    TEXT NOT NULL REFERENCES rss_feeds(id) ON DELETE CASCADE,
	key        TEXT NOT NULL,
	title      TEXT NOT NULL DEFAULT '',
	state      TEXT NOT NULL,                       -- seen, taken, failed
	job_id     TEXT NOT NULL DEFAULT '',
	rule       INTEGER NOT NULL DEFAULT 0,          -- 1-based position of the rule that took it
	detail     TEXT NOT NULL DEFAULT '',            -- why adding failed
	at         TEXT NOT NULL,
	last_seen  TEXT NOT NULL,
	PRIMARY KEY (feed_id, key)
) WITHOUT ROWID;
CREATE INDEX rss_seen_at ON rss_seen(feed_id, state, at);
