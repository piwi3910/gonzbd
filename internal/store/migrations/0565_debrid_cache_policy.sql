-- Use debrid only when the item is cached (GONZBD-293). Per category: the ordered list of routes
-- tried for a torrent that goes to a debrid account (debrid_cached, torrent, debrid_uncached, refuse;
-- a JSON array) and the list for a torrent the cache check cannot place. An empty list follows the
-- default category, whose empty list sends every torrent to the service, as before.
ALTER TABLE categories ADD COLUMN debrid_routes TEXT NOT NULL DEFAULT '[]';
ALTER TABLE categories ADD COLUMN debrid_unknown_routes TEXT NOT NULL DEFAULT '[]';

-- The route a job took and why, written with the job: route is debrid or torrent, cache what the check
-- said ('' when none was made), reason_code a stable code the interface translates, reason the same in
-- English, service the debrid service's name.
CREATE TABLE job_route (
	job_id      TEXT PRIMARY KEY REFERENCES jobs(id) ON DELETE CASCADE,
	route       TEXT NOT NULL CHECK (route IN ('debrid', 'torrent')),
	cache       TEXT NOT NULL DEFAULT '',
	reason_code TEXT NOT NULL DEFAULT '',
	reason      TEXT NOT NULL DEFAULT '',
	service     TEXT NOT NULL DEFAULT ''
);
