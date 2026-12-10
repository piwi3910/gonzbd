-- Categories (GONZBD-70) and API keys with scopes (GONZBD-60).
CREATE TABLE categories (
    name         TEXT PRIMARY KEY,           -- case-insensitive unique, stored as given
    dir          TEXT NOT NULL DEFAULT '',   -- destination relative to (or absolute under) the complete dir; '' = default
    priority     INTEGER NOT NULL DEFAULT 0, -- default job priority (-1 low, 0 normal, 1 high, 2 force)
    post_process INTEGER NOT NULL DEFAULT 3, -- SABnzbd pp: 0 none, 1 repair, 2 repair+unpack, 3 repair+unpack+delete
    position     INTEGER NOT NULL DEFAULT 0,
    created_at   TEXT NOT NULL,
    updated_at   TEXT NOT NULL
);
CREATE UNIQUE INDEX categories_name_nocase ON categories(name COLLATE NOCASE);

CREATE TABLE api_keys (
    scope      TEXT PRIMARY KEY CHECK (scope IN ('main', 'nzb')),
    key        TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
