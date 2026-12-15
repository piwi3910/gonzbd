-- Who owns a job, and which categories a user may use (GONZBD-241, GONZBD-ADR-20).
--   jobs.owner_id      the user that added the job; 0 is "system": a job no person added (the
--                      watched folder, RSS, an app using a global API key). A user sees and
--                      changes only the jobs it owns; admins and viewers see every job. A
--                      user that is deleted leaves its jobs to the system.
--   user_categories    the categories an admin lets a user add jobs to ("*" is the default
--                      category). A user without a row can add to none. Output still goes to the
--                      category's folders, so library paths stay under admin control.
--
-- Existing jobs: nothing recorded who added a job, but via_api tells a job that another tool
-- added through a key (owned by the system, as the global keys are) from one a person added in
-- the interface. A person's job goes to the admin when the install has exactly one, because it
-- could only have been that admin (viewers cannot add, and users did not exist); with several
-- admins the adder is not known and the job stays with the system.
ALTER TABLE jobs ADD COLUMN owner_id INTEGER NOT NULL DEFAULT 0;
CREATE INDEX jobs_owner ON jobs(owner_id, state);

UPDATE jobs SET owner_id = (SELECT id FROM users WHERE role = 'admin')
WHERE via_api = 0
  AND NOT EXISTS (SELECT 1 FROM job_key k WHERE k.job_id = jobs.id)
  AND (SELECT COUNT(*) FROM users WHERE role = 'admin') = 1;

CREATE TABLE user_categories (
	user_id  INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	category TEXT NOT NULL COLLATE NOCASE,
	PRIMARY KEY (user_id, category)
);
