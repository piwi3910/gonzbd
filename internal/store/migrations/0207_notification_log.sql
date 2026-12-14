-- GONZBD-207: one notification log for every delivery (channels, webhooks, web push).
--   notification_events      one row per event that fired: what, when, about which job or server.
--   notification_deliveries  one row per delivery attempt of an event, to a channel, a webhook or a
--                            device. It replaces webhook_deliveries, whose rows are carried over.
--                            request holds a body preview and target the host and path of the call, both
--                            scrubbed of secrets before they are stored.
-- Rows are pruned by age and count (settings notification_log_days, notification_log_rows).
-- Only the main process writes these tables.
CREATE TABLE notification_events (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	at          TEXT NOT NULL,
	type        TEXT NOT NULL,
	level       TEXT NOT NULL DEFAULT 'info',
	source      TEXT NOT NULL DEFAULT '',
	subject     TEXT NOT NULL DEFAULT '',
	title       TEXT NOT NULL DEFAULT '',
	detail      TEXT NOT NULL DEFAULT '',
	target_type TEXT NOT NULL DEFAULT '',
	target_id   TEXT NOT NULL DEFAULT ''
);
CREATE INDEX notification_events_type ON notification_events(type, id);

CREATE TABLE notification_deliveries (
	id            INTEGER PRIMARY KEY AUTOINCREMENT,
	event_id      INTEGER REFERENCES notification_events(id) ON DELETE CASCADE,
	kind          TEXT NOT NULL,            -- channel, webhook, push
	target_id     TEXT NOT NULL,
	target_name   TEXT NOT NULL DEFAULT '',
	method        TEXT NOT NULL DEFAULT '', -- the channel type: discord, email, webhook, push, ...
	at            TEXT NOT NULL,
	event         TEXT NOT NULL,
	attempt       INTEGER NOT NULL DEFAULT 1,
	status        TEXT NOT NULL,            -- ok, retrying, failed, skipped
	reason        TEXT NOT NULL DEFAULT '', -- why a delivery was skipped
	duration_ms   INTEGER NOT NULL DEFAULT 0,
	http_method   TEXT NOT NULL DEFAULT '',
	target        TEXT NOT NULL DEFAULT '',
	signed        INTEGER NOT NULL DEFAULT 0,
	request       TEXT NOT NULL DEFAULT '',
	response_code INTEGER NOT NULL DEFAULT 0,
	response_body TEXT NOT NULL DEFAULT '',
	error         TEXT NOT NULL DEFAULT ''
);
CREATE INDEX notification_deliveries_event ON notification_deliveries(event_id);
CREATE INDEX notification_deliveries_target ON notification_deliveries(kind, target_id, id);

INSERT INTO notification_deliveries(kind, target_id, target_name, method, at, event, attempt, status, duration_ms, response_code, response_body, error)
SELECT 'webhook', d.webhook_id, COALESCE((SELECT name FROM webhooks w WHERE w.id = d.webhook_id), ''), 'webhook',
       d.at, d.event, d.attempt, d.status, d.duration_ms, d.response_code, d.response_body, d.error
  FROM webhook_deliveries d ORDER BY d.id;
DROP TABLE webhook_deliveries;
