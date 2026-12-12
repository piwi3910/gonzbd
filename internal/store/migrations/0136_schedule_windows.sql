-- Schedule rules become windows with a name, categories and an on/off switch
-- (GONZBD-136). "time" stays the start of a rule (the API calls it "from").
-- Existing rules keep their meaning: an empty until_time makes a rule
-- open-ended, holding until the next rule for the same setting, which is how
-- point-in-time rules always behaved. They stay enabled and keep letting
-- Force-priority jobs through, as before.
ALTER TABLE schedules ADD COLUMN name         TEXT    NOT NULL DEFAULT '';
ALTER TABLE schedules ADD COLUMN until_time   TEXT    NOT NULL DEFAULT '';
ALTER TABLE schedules ADD COLUMN categories   TEXT    NOT NULL DEFAULT '[]'; -- JSON array of category names
ALTER TABLE schedules ADD COLUMN ignore_force INTEGER NOT NULL DEFAULT 1;
ALTER TABLE schedules ADD COLUMN enabled      INTEGER NOT NULL DEFAULT 1;
