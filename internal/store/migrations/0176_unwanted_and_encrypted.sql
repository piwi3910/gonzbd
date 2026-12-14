-- Unwanted extensions and the encrypted archive action (GONZBD-176).
--
--   jobs.hold            why a paused job waits for the user, set when
--                        post-processing or intake paused it: "unwanted" (a
--                        file the extension list refuses) or "encrypted" (an
--                        archive no password opens). Empty for a job paused by
--                        hand.
--   jobs.hold_released   holds the user resumed past ("unwanted,"): resuming a
--                        job paused for an unwanted file accepts it, so the
--                        check does not pause the job again.
--   categories.encrypted_action
--                        "continue", "pause" or "fail" for the category's
--                        jobs; empty follows the global default.
ALTER TABLE jobs ADD COLUMN hold          TEXT NOT NULL DEFAULT '';
ALTER TABLE jobs ADD COLUMN hold_released TEXT NOT NULL DEFAULT '';
ALTER TABLE categories ADD COLUMN encrypted_action TEXT NOT NULL DEFAULT '';
