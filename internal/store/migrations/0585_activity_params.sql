-- Parameters of an activity entry (GONZBD-305). An entry that a client words in the user's language
-- carries a code (its type) and the values for the text as one JSON object; empty for the entries that
-- only have a title. Existing rows keep the empty value.
ALTER TABLE activity ADD COLUMN params TEXT NOT NULL DEFAULT '';
