-- Priority lowerings and holds the provider-hours tuner made, and their end
-- (GONZBD-243). They carry the numbers behind them in reason and figures
-- (JSON) so the change can be explained and undone. undone is set once Undo
-- lifted the adjustment.
CREATE TABLE hour_decisions (
	id        INTEGER PRIMARY KEY AUTOINCREMENT,
	server_id TEXT NOT NULL REFERENCES servers(id) ON DELETE CASCADE,
	at        TEXT NOT NULL,
	kind      TEXT NOT NULL,
	weekday   INTEGER NOT NULL,
	hour      INTEGER NOT NULL,
	reason    TEXT NOT NULL,
	figures   TEXT NOT NULL DEFAULT '{}',
	undone    INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX hour_decisions_server ON hour_decisions (server_id, id);
