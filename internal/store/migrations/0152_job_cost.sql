-- Fallback lookups per job and server (GONZBD-152).
--
-- A job's per-server bytes were already saved at the engine's checkpoints in
-- job_servers; its cost is bytes times the server's price at read time. These
-- two counters say why a fallback (block) server was asked: articles this
-- server failed (timeouts, errors after retries, corrupt) and that a fallback
-- server then delivered, and articles it answered missing that a fallback
-- server then delivered. They are attributed to the server that did not
-- deliver, are saved with the same bounded checkpoint as the bytes, and feed
-- the "Lower block use" advice of the Statistics screen.
ALTER TABLE job_servers ADD COLUMN pushed_failed  INTEGER NOT NULL DEFAULT 0;
ALTER TABLE job_servers ADD COLUMN pushed_missing INTEGER NOT NULL DEFAULT 0;

-- The advice and the most expensive job look at job_servers by time.
CREATE INDEX idx_job_servers_updated ON job_servers(updated_at);
