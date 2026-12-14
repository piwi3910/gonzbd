-- Category aliases (GONZBD-187): names, with "*" and "?" wildcards, that an
-- indexer or API client may submit for the category (JSON array of strings).
ALTER TABLE categories ADD COLUMN aliases TEXT NOT NULL DEFAULT '[]';
