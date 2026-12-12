-- Webhooks and Web Push (GONZBD-139).
--   webhooks            outgoing HTTP calls on events. headers is a JSON object whose values may
--                       reference stored secrets as {{secret:name}}; signing_secret signs the body
--                       with HMAC-SHA256. The API never returns signing_secret or webhook_secrets.value.
--   webhook_secrets     named secret values headers refer to.
--   webhook_deliveries  the delivery log, one row per attempt, pruned to the newest 100 per webhook.
--                       response_body is truncated and scrubbed of secrets before it is stored.
--   push_settings       one row: the VAPID key pair (made on first use), whether push is on, quiet
--                       hours (stored here because GONZBD-140's preferences do not exist yet) and
--                       the events that push.
--   push_subscriptions  one row per subscribed device. endpoint is a capability URL, so the API
--                       lists only its host.
-- Only the main process writes these tables.
CREATE TABLE webhooks (
	id               TEXT PRIMARY KEY,
	name             TEXT NOT NULL,
	url              TEXT NOT NULL,
	method           TEXT NOT NULL DEFAULT 'POST',
	headers          TEXT NOT NULL DEFAULT '{}',
	events           TEXT NOT NULL DEFAULT '[]',
	categories       TEXT NOT NULL DEFAULT '[]',
	payload_template TEXT NOT NULL DEFAULT '',
	signing_secret   TEXT NOT NULL DEFAULT '',
	enabled          INTEGER NOT NULL DEFAULT 1,
	position         INTEGER NOT NULL DEFAULT 0,
	last_at          TEXT NOT NULL DEFAULT '',
	last_status      TEXT NOT NULL DEFAULT '',          -- ok, retrying, failed; empty before the first attempt
	last_code        INTEGER NOT NULL DEFAULT 0,
	last_error       TEXT NOT NULL DEFAULT ''
);

CREATE TABLE webhook_secrets (
	name       TEXT PRIMARY KEY,
	value      TEXT NOT NULL,
	updated_at TEXT NOT NULL
);

CREATE TABLE webhook_deliveries (
	id            INTEGER PRIMARY KEY AUTOINCREMENT,
	webhook_id    TEXT NOT NULL REFERENCES webhooks(id) ON DELETE CASCADE,
	at            TEXT NOT NULL,
	event         TEXT NOT NULL,
	attempt       INTEGER NOT NULL,
	status        TEXT NOT NULL,            -- ok, retrying, failed
	duration_ms   INTEGER NOT NULL DEFAULT 0,
	response_code INTEGER NOT NULL DEFAULT 0,
	response_body TEXT NOT NULL DEFAULT '',
	error         TEXT NOT NULL DEFAULT ''
);
CREATE INDEX webhook_deliveries_hook ON webhook_deliveries(webhook_id, id);

CREATE TABLE push_settings (
	id            INTEGER PRIMARY KEY CHECK (id = 1),
	vapid_public  TEXT NOT NULL DEFAULT '',
	vapid_private TEXT NOT NULL DEFAULT '',
	enabled       INTEGER NOT NULL DEFAULT 1,
	quiet_start   TEXT NOT NULL DEFAULT '',
	quiet_end     TEXT NOT NULL DEFAULT '',
	tz            TEXT NOT NULL DEFAULT '',
	events        TEXT NOT NULL DEFAULT '["job.failed","job.completed","disk.low","server.down","queue.finished"]'
);
INSERT INTO push_settings(id) VALUES (1);

CREATE TABLE push_subscriptions (
	id         TEXT PRIMARY KEY,            -- first 16 hex characters of SHA-256 of the endpoint
	endpoint   TEXT NOT NULL UNIQUE,
	p256dh     TEXT NOT NULL,
	auth       TEXT NOT NULL,
	device     TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL,
	last_at    TEXT NOT NULL DEFAULT '',
	last_ok    INTEGER NOT NULL DEFAULT 0,
	last_error TEXT NOT NULL DEFAULT ''
);
