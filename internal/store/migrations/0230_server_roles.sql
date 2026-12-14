-- Required and optional servers and provider groups (GONZBD-179).
-- required: downloads pause while the server is unreachable. optional: the
-- server is skipped for a back-off period after repeated connection failures.
-- provider_group: entries with the same non-empty name are one provider, so an
-- article one of them reported missing is not asked of the others.
ALTER TABLE servers ADD COLUMN required INTEGER NOT NULL DEFAULT 0;
ALTER TABLE servers ADD COLUMN optional INTEGER NOT NULL DEFAULT 0;
ALTER TABLE servers ADD COLUMN provider_group TEXT NOT NULL DEFAULT '';
