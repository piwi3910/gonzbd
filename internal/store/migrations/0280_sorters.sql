-- Sorters (GONZBD-191): format strings that place and rename TV and movie downloads inside the
-- category's complete folder. The first enabled sorter, by position, whose categories and types
-- fit the job wins. Off by default: with no rows nothing is sorted.
--   categories  JSON array of category names, [] = every category ("*" is the default category)
--   types       JSON array of "tv", "date", "movie", "unknown"; [] = every type
--   min_size    bytes; a file smaller than this is moved but never renamed
--   include_api 1 = also sort jobs another tool added through the SABnzbd API or the native API
CREATE TABLE sorters (
	id              TEXT PRIMARY KEY,
	name            TEXT NOT NULL,
	position        INTEGER NOT NULL DEFAULT 0,
	enabled         INTEGER NOT NULL DEFAULT 1,
	categories      TEXT NOT NULL DEFAULT '[]',
	types           TEXT NOT NULL DEFAULT '[]',
	min_size        INTEGER NOT NULL DEFAULT 52428800,
	multipart_label TEXT NOT NULL DEFAULT '',
	format          TEXT NOT NULL,
	include_api     INTEGER NOT NULL DEFAULT 0
);
