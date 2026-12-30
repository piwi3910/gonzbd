-- GONZBD-331: the Discover feed card of the dashboard lists what a feed offered that matched one of its
-- rules and was not added. The item has to be stored with what the card shows, so rss_seen keeps the size,
-- the publication time and whether the item is a torrent, and whether a rule accepted it (matched). A row of
-- an older version has none of them and never shows on the card.
ALTER TABLE rss_seen ADD COLUMN size      INTEGER NOT NULL DEFAULT 0;
ALTER TABLE rss_seen ADD COLUMN published TEXT    NOT NULL DEFAULT '';
ALTER TABLE rss_seen ADD COLUMN torrent   INTEGER NOT NULL DEFAULT 0;
ALTER TABLE rss_seen ADD COLUMN matched   INTEGER NOT NULL DEFAULT 0;
CREATE INDEX rss_seen_matched ON rss_seen(matched, state, at) WHERE matched = 1;
