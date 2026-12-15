-- Indexers kept in step with a Prowlarr (GONZBD-245).
--   managed_by       the id of the Prowlarr integration that owns this indexer ('' for one added by hand
--                    or imported once). A managed indexer's name, address and key follow Prowlarr; its
--                    categories and limits stay the user's.
--   remote_id        the indexer's id in that Prowlarr.
--   disabled_reason  why the sync switched the indexer off (for example it was removed in Prowlarr);
--                    '' when it is on or the user switched it off.
-- Only the main process writes this table.
ALTER TABLE indexers ADD COLUMN managed_by TEXT NOT NULL DEFAULT '';
ALTER TABLE indexers ADD COLUMN remote_id INTEGER NOT NULL DEFAULT 0;
ALTER TABLE indexers ADD COLUMN disabled_reason TEXT NOT NULL DEFAULT '';
