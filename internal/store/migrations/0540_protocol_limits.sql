-- Speed limits per protocol (GONZBD-251). The separate limits of the web file, remote file and
-- debrid downloads become the limit of one group, direct: the lowest of those that were set, so no
-- download runs faster than it was allowed to. The torrent limit held for both directions; it stays
-- the download limit and also becomes the upload limit. A schedule rule can now name the limit it
-- sets (target); '' is the global limit, as before.
INSERT INTO settings(key, value, updated_at)
SELECT 'bandwidth_limit.direct', CAST(MIN(CAST(value AS INTEGER)) AS TEXT), strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
FROM settings
WHERE key IN ('bandwidth_limit.http', 'bandwidth_limit.remote', 'bandwidth_limit.debrid') AND CAST(value AS INTEGER) > 0
HAVING COUNT(*) > 0
ON CONFLICT(key) DO NOTHING;

INSERT INTO settings(key, value, updated_at)
SELECT 'bandwidth_limit.torrent_up', value, strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
FROM settings
WHERE key = 'bandwidth_limit.torrent' AND CAST(value AS INTEGER) > 0
ON CONFLICT(key) DO NOTHING;

DELETE FROM settings WHERE key IN ('bandwidth_limit.http', 'bandwidth_limit.remote', 'bandwidth_limit.debrid');

ALTER TABLE schedules ADD COLUMN target TEXT NOT NULL DEFAULT '';
