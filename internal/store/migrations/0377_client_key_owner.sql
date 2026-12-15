-- A per-app key a user owns (GONZBD-241, GONZBD-ADR-20). client_keys.owner_id is the user whose key
-- it is: the jobs the key adds belong to that user, and the key sees and changes only those jobs
-- (on the native API, the SABnzbd API and MCP), whatever its scope. NULL is an admin-owned key,
-- global like the two SABnzbd keys. The key ends with its user.
-- The scope list of the CHECK (0331, 0333, 0336) is unchanged, so the table is not rebuilt.
ALTER TABLE client_keys ADD COLUMN owner_id INTEGER REFERENCES users(id) ON DELETE CASCADE;
CREATE INDEX client_keys_owner ON client_keys(owner_id);
