-- Several debrid accounts at once, with failover (GONZBD-295, GONZBD-ADR-19).
--
-- A category names a group of debrid accounts in priority order: categories.debrid_accounts is a JSON
-- array of account ids. A category that named one account (debrid_account, GONZBD-227) is a group of
-- one: the id is copied into the array here, and debrid_account keeps the first member so that older
-- clients and exports still read it. '' and 'none' (follow the default, use no account) stay as they
-- were, with an empty array.
ALTER TABLE categories ADD COLUMN debrid_accounts TEXT NOT NULL DEFAULT '[]';
UPDATE categories SET debrid_accounts = json_array(debrid_account) WHERE debrid_account NOT IN ('', 'none');

-- slots: how many jobs of an account may be running at the service at once; 0 is no limit of Gonzo's.
-- expiry_notified: the premium expiry (a date) the user was told about once, so a premium that is
-- about to end raises one notification, not one per check.
ALTER TABLE debrid_accounts ADD COLUMN slots INTEGER NOT NULL DEFAULT 0;
ALTER TABLE debrid_accounts ADD COLUMN expiry_notified TEXT NOT NULL DEFAULT '';

-- A debrid job remembers the group it was routed with (group_ids, in priority order), the accounts it
-- has tried (tried) and whether its transfer has started (started: the first file's address was
-- handed to the downloader). A job whose account fails before the transfer starts moves to the next
-- account of its group; after it started, the usual retry and resume rules apply.
ALTER TABLE job_debrid ADD COLUMN group_ids TEXT NOT NULL DEFAULT '[]';
ALTER TABLE job_debrid ADD COLUMN tried TEXT NOT NULL DEFAULT '[]';
ALTER TABLE job_debrid ADD COLUMN started INTEGER NOT NULL DEFAULT 0;
