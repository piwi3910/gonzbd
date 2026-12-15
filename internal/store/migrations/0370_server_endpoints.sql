-- Server endpoints (GONZBD-247). A server is one entry with one login, one
-- connection ceiling, one retention and one quota; the addresses it can be
-- reached at are its endpoints, in order of preference (position 0 is the
-- primary). servers.host, servers.port and servers.tls keep mirroring the
-- first endpoint, so everything that reads a server's address keeps working.
--
--   label                    what the user calls it ("EU", "US"), may be empty
--   endpoint_mode            'failover' (all connections on the most preferred
--                            healthy endpoint) or 'balance' (spread over the
--                            healthy endpoints)
--   endpoint_tuning          1 lets the adaptive tuner reorder the endpoints
--   endpoint_distinct_spools 1 when the endpoints do not hold the same
--                            articles, so a missing article is asked on the
--                            others too
ALTER TABLE servers ADD COLUMN endpoint_mode TEXT NOT NULL DEFAULT 'failover';
ALTER TABLE servers ADD COLUMN endpoint_tuning INTEGER NOT NULL DEFAULT 1;
ALTER TABLE servers ADD COLUMN endpoint_distinct_spools INTEGER NOT NULL DEFAULT 0;

CREATE TABLE server_endpoints (
	id        TEXT NOT NULL,
	server_id TEXT NOT NULL REFERENCES servers(id) ON DELETE CASCADE,
	position  INTEGER NOT NULL,
	host      TEXT NOT NULL,
	port      INTEGER NOT NULL,
	tls       INTEGER NOT NULL DEFAULT 1,
	label     TEXT NOT NULL DEFAULT '',
	PRIMARY KEY (server_id, id)
);
CREATE INDEX server_endpoints_order ON server_endpoints (server_id, position);

-- Every existing server becomes one primary endpoint with its own address.
INSERT INTO server_endpoints (id, server_id, position, host, port, tls, label)
	SELECT lower(hex(randomblob(8))), id, 0, host, port, tls, '' FROM servers;
