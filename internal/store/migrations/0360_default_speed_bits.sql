-- New installations show speeds in bits (Mbit/s) by default; installations
-- that existed before this migration keep bytes, the default they were
-- set up with. An installation exists when it has a user, a server, a job or
-- saved preferences. For one, every stored preference document without a
-- speed_units gets "bytes", and the global fallback row (user_key '') is
-- created or given "bytes" so users who never saved preferences keep bytes
-- too. A brand-new database has none of these, so the code default (bits)
-- applies.
UPDATE user_prefs
SET body = json_set(body, '$.speed_units', 'bytes')
WHERE json_valid(body) AND json_extract(body, '$.speed_units') IS NULL;

INSERT INTO user_prefs(user_key, body, updated_at)
SELECT '', '{"speed_units":"bytes"}', strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
WHERE NOT EXISTS (SELECT 1 FROM user_prefs WHERE user_key = '')
  AND (EXISTS (SELECT 1 FROM users) OR EXISTS (SELECT 1 FROM servers)
       OR EXISTS (SELECT 1 FROM jobs) OR EXISTS (SELECT 1 FROM user_prefs));
