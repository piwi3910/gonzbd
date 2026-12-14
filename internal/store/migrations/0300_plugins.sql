-- Plugins (GONZBD-197, GONZBD-ADR-16): one row per plugin directory under <config>/plugins that the
-- admin has seen. A plugin is never run until an admin enables it.
--   enabled          1 while the plugin receives events and may be called.
--   disabled_reason  why it is off when it was not the admin's choice ("" otherwise): the auto-disable
--                    after repeated failures writes it here, so it survives a restart.
--   failures         the failures in a row; reset by a call that succeeds.
--   last_error       the latest failure, scrubbed of secrets.
-- Only the main process writes this table.
CREATE TABLE plugins (
	id              TEXT PRIMARY KEY,
	enabled         INTEGER NOT NULL DEFAULT 0 CHECK (enabled IN (0, 1)),
	disabled_reason TEXT NOT NULL DEFAULT '',
	failures        INTEGER NOT NULL DEFAULT 0,
	last_error      TEXT NOT NULL DEFAULT '',
	last_call_at    TEXT NOT NULL DEFAULT '',
	updated_at      TEXT NOT NULL
);
