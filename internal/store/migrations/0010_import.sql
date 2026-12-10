-- SABnzbd configuration import (GONZBD-66, -67, -68).
-- One row per applied import. summary is a masked description of what was
-- imported (no passwords, no complete keys); snapshot is the configuration the
-- import replaced, so it can be restored exactly. Only the newest import keeps
-- its snapshot: older ones are blanked when a new import is applied.
CREATE TABLE sab_imports (
    id             TEXT PRIMARY KEY,
    applied_at     TEXT NOT NULL,
    rolled_back_at TEXT NOT NULL DEFAULT '',
    summary        TEXT NOT NULL,
    snapshot       TEXT NOT NULL DEFAULT ''
);
