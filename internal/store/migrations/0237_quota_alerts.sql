-- GONZBD-184: quota alerts at 75, 90 and 100 percent.
--   quota_alerts  one row per threshold already announced for a server in one quota period, so a
--                 restart never announces it twice. period is the end of the quota period (its next
--                 reset) as RFC 3339, or "block" for a quota that never renews. Rows of older periods
--                 are removed when the server's next period is seen. Only the main process writes it.
-- The quota alert is its own event key (quota.low); a channel, webhook or web push that listened for
-- server.down also heard about a quota running low, so it keeps hearing about it.
CREATE TABLE quota_alerts (
	server_id TEXT NOT NULL,
	period    TEXT NOT NULL,
	threshold INTEGER NOT NULL,
	fired_at  TEXT NOT NULL,
	PRIMARY KEY (server_id, period, threshold)
);

UPDATE notification_channels SET events = json_insert(events, '$[#]', 'quota.low')
 WHERE events LIKE '%"server.down"%' AND events NOT LIKE '%"quota.low"%';
UPDATE webhooks SET events = json_insert(events, '$[#]', 'quota.low')
 WHERE events LIKE '%"server.down"%' AND events NOT LIKE '%"quota.low"%';
UPDATE push_settings SET events = json_insert(events, '$[#]', 'quota.low')
 WHERE events LIKE '%"server.down"%' AND events NOT LIKE '%"quota.low"%';
