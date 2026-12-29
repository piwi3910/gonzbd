-- A notification event can carry a code and params instead of a sentence (GONZBD-327): the log keeps
-- them so a re-send and the web app have the values; both are empty for every older row.
ALTER TABLE notification_events ADD COLUMN code TEXT NOT NULL DEFAULT '';
ALTER TABLE notification_events ADD COLUMN params TEXT NOT NULL DEFAULT '';
