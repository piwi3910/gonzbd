-- Settings imports from other download clients (GONZBD-336). One row per
-- applied import of a client that uses the shared flow (SABnzbd keeps its own
-- table, sab_imports). summary is a masked description of what was imported
-- (no passwords, no complete keys); snapshot is the configuration the import
-- replaced, so it can be restored exactly. Only a client's newest import keeps
-- its snapshot: older ones are blanked when a new import is applied.
CREATE TABLE client_imports (
    id             TEXT PRIMARY KEY,
    client         TEXT NOT NULL,
    applied_at     TEXT NOT NULL,
    rolled_back_at TEXT NOT NULL DEFAULT '',
    summary        TEXT NOT NULL,
    snapshot       TEXT NOT NULL DEFAULT ''
);

CREATE INDEX client_imports_client ON client_imports (client, applied_at);
