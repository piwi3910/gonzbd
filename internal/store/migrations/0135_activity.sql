-- Activity log and notification channels (GONZBD-135). The main process
-- writes activity rows for things that happen (a job finished, a server went
-- down, a setting changed), never per article; audit_log entries are mirrored
-- into it so the log shows both. Rows older than 90 days, and rows beyond the
-- newest 20000, are pruned. title and detail hold redaction-safe text only.
CREATE TABLE activity (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	at          TEXT NOT NULL,
	type        TEXT NOT NULL,                 -- job.completed, server.down, ...
	source      TEXT NOT NULL,                 -- job, server, storage, scheduler, settings, audit, ...
	level       TEXT NOT NULL DEFAULT 'info',  -- info, success, warn, error
	title       TEXT NOT NULL,
	detail      TEXT NOT NULL DEFAULT '',
	target_type TEXT NOT NULL DEFAULT '',
	target_id   TEXT NOT NULL DEFAULT '',
	actor       TEXT NOT NULL DEFAULT '',
	read        INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX activity_at ON activity(at);
CREATE INDEX activity_unread ON activity(read, id);

-- Where notifications go. config is a JSON object per channel kind; secrets
-- (webhook signing secret, SMTP password) live in it and are never returned
-- by the API. events lists the event types the channel receives; empty means
-- none.
CREATE TABLE notification_channels (
	id         TEXT PRIMARY KEY,
	kind       TEXT NOT NULL,   -- ntfy, webhook, email, apprise
	name       TEXT NOT NULL,
	enabled    INTEGER NOT NULL DEFAULT 1,
	config     TEXT NOT NULL DEFAULT '{}',
	events     TEXT NOT NULL DEFAULT '[]',
	position   INTEGER NOT NULL DEFAULT 0,
	last_at    TEXT NOT NULL DEFAULT '',
	last_ok    INTEGER NOT NULL DEFAULT 0,
	last_error TEXT NOT NULL DEFAULT ''
);
