-- 3rd-party integrations (GONZBD-211): an integration is a connection to an app plus the actions
-- it runs on triggers. Custom webhooks are the kind "custom"; Plex, Emby and Jellyfin library
-- refreshes, which were notification channels, are integrations of their own kinds.
--   integrations      config holds the fields that are not secret (a custom webhook keeps url, method,
--                     headers and payload_template there), secrets the ones that are (sealed in backups),
--                     rules the trigger-to-action pairs: [{"trigger":"job.completed","action":"rescan"}].
--   integration_runs  one row per attempt of an action, newest 200 kept per integration. It carries
--                     the delivery history webhooks and library channels had in notification_deliveries.
-- Only the main process writes these tables. webhook_secrets stays: custom webhook headers refer to it.
CREATE TABLE integrations (
	id          TEXT PRIMARY KEY,
	kind        TEXT NOT NULL,
	name        TEXT NOT NULL,
	enabled     INTEGER NOT NULL DEFAULT 1,
	position    INTEGER NOT NULL DEFAULT 0,
	config      TEXT NOT NULL DEFAULT '{}',
	secrets     TEXT NOT NULL DEFAULT '{}',
	categories  TEXT NOT NULL DEFAULT '[]',
	rules       TEXT NOT NULL DEFAULT '[]',
	last_at     TEXT NOT NULL DEFAULT '',
	last_status TEXT NOT NULL DEFAULT '',
	last_code   INTEGER NOT NULL DEFAULT 0,
	last_error  TEXT NOT NULL DEFAULT ''
);

CREATE TABLE integration_runs (
	id               INTEGER PRIMARY KEY AUTOINCREMENT,
	integration_id   TEXT NOT NULL,
	integration_name TEXT NOT NULL DEFAULT '',
	kind             TEXT NOT NULL DEFAULT '',
	trigger          TEXT NOT NULL DEFAULT '',
	action           TEXT NOT NULL DEFAULT '',
	at               TEXT NOT NULL,
	attempt          INTEGER NOT NULL DEFAULT 1,
	status           TEXT NOT NULL,            -- ok, retrying, failed, skipped
	reason           TEXT NOT NULL DEFAULT '',
	duration_ms      INTEGER NOT NULL DEFAULT 0,
	http_method      TEXT NOT NULL DEFAULT '',
	target           TEXT NOT NULL DEFAULT '',
	signed           INTEGER NOT NULL DEFAULT 0,
	request          TEXT NOT NULL DEFAULT '',
	response_code    INTEGER NOT NULL DEFAULT 0,
	response_body    TEXT NOT NULL DEFAULT '',
	error            TEXT NOT NULL DEFAULT '',
	job_id           TEXT NOT NULL DEFAULT '',
	job_name         TEXT NOT NULL DEFAULT ''
);
CREATE INDEX integration_runs_integration ON integration_runs(integration_id, id);

-- Webhooks become custom integrations, unchanged: same id, name, url, method, headers, payload
-- template, signing secret, category filter and switch. Each subscribed event becomes a trigger
-- that runs the action "request".
INSERT INTO integrations(id, kind, name, enabled, position, config, secrets, categories, rules, last_at, last_status, last_code, last_error)
SELECT w.id, 'custom', w.name, w.enabled, w.position,
       json_object('url', w.url, 'method', w.method, 'headers', w.headers, 'payload_template', w.payload_template),
       CASE WHEN w.signing_secret = '' THEN '{}' ELSE json_object('signing_secret', w.signing_secret) END,
       w.categories,
       COALESCE((SELECT json_group_array(json_object('trigger', j.value, 'action', 'request')) FROM json_each(w.events) j), '[]'),
       w.last_at, w.last_status, w.last_code, w.last_error
  FROM webhooks w ORDER BY w.position, w.rowid;

-- The library refresh channels of Plex, Emby and Jellyfin become integrations.
INSERT INTO integrations(id, kind, name, enabled, position, config, secrets, categories, rules, last_at, last_status, last_code, last_error)
SELECT c.id, c.kind, c.name, c.enabled,
       (SELECT COUNT(*) FROM webhooks) + c.position,
       CASE c.kind
         WHEN 'plex' THEN json_object('url', COALESCE(json_extract(c.config, '$.fields.url'), ''), 'section', COALESCE(json_extract(c.config, '$.fields.section'), ''))
         ELSE json_object('url', COALESCE(json_extract(c.config, '$.fields.url'), ''))
       END,
       CASE c.kind
         WHEN 'plex' THEN json_object('token', COALESCE(json_extract(c.config, '$.fields.token'), ''))
         ELSE json_object('api_key', COALESCE(json_extract(c.config, '$.fields.api_key'), ''))
       END,
       '[]',
       CASE WHEN c.events LIKE '%"job.completed"%' THEN '[{"trigger":"job.completed","action":"refresh"}]' ELSE '[]' END,
       c.last_at, CASE WHEN c.last_at = '' THEN '' WHEN c.last_ok = 1 THEN 'ok' ELSE 'failed' END, 0, c.last_error
  FROM notification_channels c WHERE c.kind IN ('plex', 'emby', 'jellyfin') ORDER BY c.position, c.rowid;

-- Their history moves along.
INSERT INTO integration_runs(integration_id, integration_name, kind, trigger, action, at, attempt, status, reason, duration_ms,
                             http_method, target, signed, request, response_code, response_body, error)
SELECT d.target_id, d.target_name, CASE d.kind WHEN 'webhook' THEN 'custom' ELSE d.method END, d.event,
       CASE d.kind WHEN 'webhook' THEN 'request' ELSE 'refresh' END,
       d.at, d.attempt, d.status, d.reason, d.duration_ms, d.http_method, d.target, d.signed, d.request, d.response_code, d.response_body, d.error
  FROM notification_deliveries d
 WHERE d.kind = 'webhook'
    OR (d.kind = 'channel' AND d.target_id IN (SELECT id FROM notification_channels WHERE kind IN ('plex', 'emby', 'jellyfin')))
 ORDER BY d.id;
DELETE FROM notification_deliveries
 WHERE kind = 'webhook'
    OR (kind = 'channel' AND target_id IN (SELECT id FROM notification_channels WHERE kind IN ('plex', 'emby', 'jellyfin')));
DELETE FROM notification_channels WHERE kind IN ('plex', 'emby', 'jellyfin');
DROP TABLE webhooks;
