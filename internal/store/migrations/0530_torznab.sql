-- Torznab indexers and torrent feeds (GONZBD-232, GONZBD-ADR-19).
--
-- indexers.type says which dialect the indexer speaks: 'newznab' (usenet) or 'torznab' (torrents).
-- Every indexer so far is a Newznab one, which is the default.
--
-- rss_feeds.torrent is the user's opt-in to torrents for a feed: only a feed with it set turns a magnet
-- link or a .torrent item into a torrent job. Every existing feed keeps 0, so a torrent that turns up in
-- a feed that was set up for NZBs is still refused.
--
-- prowlarr_sync.skipped_torrent is no longer written: Prowlarr's torrent indexers are synced as Torznab
-- indexers now. The column stays (it is 0) so the migration needs no table rebuild.
ALTER TABLE indexers ADD COLUMN type TEXT NOT NULL DEFAULT 'newznab' CHECK (type IN ('newznab', 'torznab'));
ALTER TABLE rss_feeds ADD COLUMN torrent INTEGER NOT NULL DEFAULT 0;
