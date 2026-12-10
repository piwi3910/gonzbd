CREATE TABLE servers (
	id                TEXT PRIMARY KEY,
	name              TEXT NOT NULL,
	host              TEXT NOT NULL,
	port              INTEGER NOT NULL,
	tls               INTEGER NOT NULL DEFAULT 1,
	username          TEXT NOT NULL DEFAULT '',
	password          TEXT NOT NULL DEFAULT '',
	max_conns         INTEGER NOT NULL,
	pipeline_depth    INTEGER NOT NULL DEFAULT 1,
	priority          INTEGER NOT NULL DEFAULT 0,
	role              TEXT NOT NULL DEFAULT 'primary',
	enabled           INTEGER NOT NULL DEFAULT 1,
	retention_days    INTEGER NOT NULL DEFAULT 0,
	account           TEXT NOT NULL DEFAULT '',
	account_max_conns INTEGER NOT NULL DEFAULT 0,
	quota_bytes       INTEGER NOT NULL DEFAULT 0,
	quota_period      TEXT NOT NULL DEFAULT 'none',
	quota_reset_day   INTEGER NOT NULL DEFAULT 0,
	created_at        TEXT NOT NULL,
	updated_at        TEXT NOT NULL
);

-- Cumulative per-server article counters, flushed in batches.
CREATE TABLE server_stats (
	server_id TEXT PRIMARY KEY REFERENCES servers(id) ON DELETE CASCADE,
	bytes     INTEGER NOT NULL DEFAULT 0,
	ok        INTEGER NOT NULL DEFAULT 0,
	missing   INTEGER NOT NULL DEFAULT 0,
	failed    INTEGER NOT NULL DEFAULT 0
);

-- Bytes downloaded per server per quota period. period_start is the local
-- period start (RFC 3339), or '' for servers without a quota period.
CREATE TABLE server_usage (
	server_id    TEXT NOT NULL REFERENCES servers(id) ON DELETE CASCADE,
	period_start TEXT NOT NULL,
	bytes        INTEGER NOT NULL DEFAULT 0,
	PRIMARY KEY (server_id, period_start)
);
