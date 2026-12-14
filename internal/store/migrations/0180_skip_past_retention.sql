-- Per-server option to not ask for articles older than the server's
-- retention (GONZBD-180). 0, the default, keeps today's behaviour: retention
-- only orders servers.
ALTER TABLE servers ADD COLUMN skip_past_retention INTEGER NOT NULL DEFAULT 0;
