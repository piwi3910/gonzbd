-- Measured success per server and article age (GONZBD-204). One row per local day, server and age band
-- (0 <1 d, 1 <7 d, 2 <30 d, 3 <1 y, 4 <3 y, 5 older), written from in-memory counters at bounded
-- intervals, never per article. The ranking weighs recent days more (the half-life is in the code), and
-- Statistics sums them over a period. Rows older than the statistics retention are deleted.
--   found, missing, errors      what the server answered when it was the first one asked for an article:
--                               the availability the ranking compares. A missing article (430/423) and a
--                               transient error are counted apart.
--   fill_found, fill_missing,
--   fill_errors                 the same for lookups made after another server had failed to supply the
--                               article. fill_found is the articles this server supplied that another
--                               server could not: its unique contribution.
CREATE TABLE server_age_daily (
	day          TEXT    NOT NULL,
	server_id    TEXT    NOT NULL,
	band         INTEGER NOT NULL,
	found        INTEGER NOT NULL DEFAULT 0,
	missing      INTEGER NOT NULL DEFAULT 0,
	errors       INTEGER NOT NULL DEFAULT 0,
	fill_found   INTEGER NOT NULL DEFAULT 0,
	fill_missing INTEGER NOT NULL DEFAULT 0,
	fill_errors  INTEGER NOT NULL DEFAULT 0,
	PRIMARY KEY (day, server_id, band)
) WITHOUT ROWID;

CREATE INDEX server_age_daily_server ON server_age_daily(server_id, day);
