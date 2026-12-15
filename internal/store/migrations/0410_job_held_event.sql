-- The job.held notification event (GONZBD-256). A held job's push offers Resume only for some
-- reasons (see docs/notifications.md), so the log keeps the kind of hold an event was about:
-- a delivery sent again from the log must offer the same buttons as the first one.
ALTER TABLE notification_events ADD COLUMN hold TEXT NOT NULL DEFAULT '';

-- Web push has the event on by default; a channel subscribes to it in Settings, Notifications.
-- Everyone's other choices are kept.
UPDATE push_settings SET events = json_insert(events, '$[#]', 'job.held')
 WHERE events NOT LIKE '%"job.held"%';
