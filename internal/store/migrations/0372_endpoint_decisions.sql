-- Endpoint order changes made by the adaptive tuner (GONZBD-247). Like the
-- connection decisions they carry the numbers behind them in reason and
-- figures (JSON), and the order before and after (JSON lists of endpoint ids)
-- so the change can be undone. undone is set once Undo restored the order.
CREATE TABLE endpoint_decisions (
	id           INTEGER PRIMARY KEY AUTOINCREMENT,
	server_id    TEXT NOT NULL REFERENCES servers(id) ON DELETE CASCADE,
	at           TEXT NOT NULL,
	kind         TEXT NOT NULL,
	reason       TEXT NOT NULL,
	order_before TEXT NOT NULL,
	order_after  TEXT NOT NULL,
	figures      TEXT NOT NULL DEFAULT '[]',
	undone       INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX endpoint_decisions_server ON endpoint_decisions (server_id, id);
