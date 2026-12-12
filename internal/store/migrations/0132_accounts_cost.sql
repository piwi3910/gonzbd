-- Shared provider accounts and server costs (GONZBD-132).
--
-- An account owns the connection allowance its member servers share. It
-- replaces the account name and allowance that each server row used to repeat:
-- the legacy servers.account and servers.account_max_conns columns stay in
-- the table for old databases but are no longer read or written.
CREATE TABLE accounts (
	id        TEXT PRIMARY KEY,
	name      TEXT NOT NULL UNIQUE,
	max_conns INTEGER NOT NULL
);

ALTER TABLE servers ADD COLUMN account_id TEXT NOT NULL DEFAULT '';
ALTER TABLE servers ADD COLUMN cost_amount REAL NOT NULL DEFAULT 0;
ALTER TABLE servers ADD COLUMN cost_currency TEXT NOT NULL DEFAULT '';
ALTER TABLE servers ADD COLUMN cost_per TEXT NOT NULL DEFAULT ''; -- '', 'block' or 'month'

-- One account per distinct legacy account name, with the largest allowance any
-- of its entries stated, and the entries joined to it.
INSERT INTO accounts (id, name, max_conns)
	SELECT lower(hex(randomblob(8))), account, MAX(1, MAX(account_max_conns))
	FROM servers WHERE account <> '' GROUP BY account;
UPDATE servers SET account_id = (SELECT id FROM accounts WHERE accounts.name = servers.account)
	WHERE account <> '';
