-- GONZBD-183: the address family a server is reached over ('auto', 'ipv4' or
-- 'ipv6') and an optional SOCKS5 proxy for this server only
-- (socks5://[user:password@]host:port; '' = use the global news server proxy,
-- if any). The proxy URL can carry credentials, so backups seal it.
ALTER TABLE servers ADD COLUMN ip_version TEXT NOT NULL DEFAULT 'auto';
ALTER TABLE servers ADD COLUMN proxy TEXT NOT NULL DEFAULT '';
