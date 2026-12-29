-- A plugin's network grant (GONZBD-342). The http capability a manifest asks for is granted when it is
-- installed; an admin can revoke it afterwards and grant it again without a reinstall. 1 means revoked.
ALTER TABLE plugins ADD COLUMN network_revoked INTEGER NOT NULL DEFAULT 0;
