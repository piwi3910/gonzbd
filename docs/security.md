# Security

This page collects what Gonzo does and what you have to do. It links to the
detailed pages rather than repeating them.

## Authentication

- The first visit creates the admin account. There are **admins**, **users**
  who add downloads and see and manage only their own, and read-only
  **viewers**; the role check is one middleware, and the ownership filter that
  keeps a user to its own jobs is in the job store, not in each handler (see
  [Users and API keys](users.md)).
- Passwords are stored hashed. Failed sign-ins are rate limited per address.
- **TOTP** two-factor codes (RFC 6238) with one-time recovery codes, and
  **passkeys** (WebAuthn) are supported. Passkeys need a stable address: set
  `GONZO_PUBLIC_URL`.
- Sessions are listed and revocable; the idle timeout is a setting.
- **Kiosk users** sign in with a token only, for wall displays.

Details: [Users and API keys](users.md).

## API keys and scopes

- A **main key** for the SABnzbd-compatible API and an **NZB-only key** that
  can only add jobs. They are kept separate, also when imported from SABnzbd.
- **Client keys** per app, each with a scope (`full`, `add_only`, `read_only`,
  `own_jobs_only`, `metrics`, `widget`, `stream` or `mcp`; for example a
  `metrics` key reads `/metrics` and nothing else). Rotate or revoke one
  without touching the others. A key an admin gives to a user sees only that
  user's jobs.
- **Personal API tokens** (`gzt_...`, read, write or admin, optional expiry)
  act as the person who made them and never do more than the role allows.
- The **qBittorrent-compatible API** (`/api/v2`, for Sonarr, Radarr and Prowlarr as torrent
  clients) signs in with any user name and an API key as the password (no password of its own, GONZBD-290), with the same scopes
  as the SABnzbd API (the NZB key and the `widget`, `metrics`, `mcp` and `stream` keys do not
  sign in). Its sessions are in memory, last an hour from the last request and end with
  their credential. Five failed logins ban the address for five minutes, every credential is
  rate limited like the native API, a request with an `Origin` of another site is refused,
  and every login and every call that changes something is in the audit log with the
  credential's name and prefix, never the secret ([Input compatibility, section
  7](compatibility.md#7-qbittorrent-api-internalqbitapi)). It can be switched off.
- Each token and per-app key on `/api/v1` is rate limited (20 requests a
  second, bursts of 60, by default; `GONZO_API_RATE`, `GONZO_API_BURST`).
- The **MCP server** is read-only and off by default; it takes a Bearer key
  only and validates the `Origin` header ([MCP server](mcp.md)). Links to
  stream a job's media are signed and expire ([Streaming](streaming.md)).
- Keys are masked in the UI. Masking is not encryption. The API tokens of debrid
  accounts (GONZBD-227) are keys too: masked in the API, kept out of logs, errors
  and diagnostics, sent only to the host of their own service (the calls go
  through the outbound proxy and the address policy, and a redirect to another
  host is refused), and blanked in the database snapshot of a backup. The magnet
  link, `.torrent` file or hoster link a debrid job sent to its service can carry
  a tracker passkey or a token and is handled the same way; the job shows only the
  info hash of a magnet link. TorBox documents its download-address call with the
  token as a query parameter; that request address is never logged or put into an
  error. A category's TorBox Usenet route (GONZBD-296) sends the NZB and the job's
  name to TorBox, and nothing else of the job; an NZB names newsgroups and article
  ids and often what the release contains, so the route is off unless a category
  turns it on ([TorBox Usenet](usage.md#torbox-usenet)). What a debrid service is
  asked for, and what you download through it, is
  your responsibility and subject to the service's terms. The addresses of web
  file downloads (they may carry a login or a token) and the headers and cookies
  stored per site for them are treated as keys. Web file downloads go through the
  outbound proxy and the address policy like every other fetch, and a site's
  credentials are sent to that host only, also after a redirect. In a backup,
  keys and provider passwords are in a separately encrypted part
  ([Backup and restore](backup.md)); the database itself is not encrypted.
- Credentials, API keys and sensitive URL parameters are redacted from logs
  and diagnostics bundles.

## Network exposure and reverse proxy

Gonzo speaks plain HTTP. Put it behind a TLS-terminating reverse proxy if it
is reachable beyond a trusted network, and:

- list the proxy in `GONZO_TRUSTED_PROXIES`, so forwarded client addresses
  and schemes are believed only from it,
- set `GONZO_PUBLIC_URL` and, if the proxy rewrites `Host`,
  `GONZO_TRUSTED_ORIGINS` (state-changing browser requests check `Origin`),
- keep `/metrics` behind its key, and turn the trusted-network switch on only
  when the proxy is listed in `GONZO_TRUSTED_PROXIES`.

See [Reverse proxy](reverse-proxy.md). Without a proxy Gonzo can serve HTTPS
itself with a Let's Encrypt certificate (off by default, HTTP-01 or DNS-01); its keys are
owner-only files under the state directory, left out of backups and masked in
logs, and the DNS provider token is a secret like the other credentials (masked,
redacted, in a backup only in the encrypted entry) (see [Gonzo's own HTTPS](reverse-proxy.md#gonzos-own-https-lets-encrypt)).

Names that Gonzo looks up itself (news servers, indexers, debrid, web downloads,
webhooks, push services, e-mail, the update check) are resolved at the DNS servers set in Settings, Network (`dns_servers`) when there are any, else the system resolver. The
BitTorrent client never uses them, so no lookup of torrent traffic leaves the
chosen interface or SOCKS5 proxy; see [Torrent network](torrents-network.md).

The IPv6 setting of Settings, Network (`ipv6`: `enabled`, `prefer_ipv4`, `disabled`) applies to the same outbound connections, and not to the BitTorrent client or to the listener.

## Process and file safety

- Runs as non-root, works with a read-only root filesystem and needs no
  capabilities ([Docker](install-docker.md), [Kubernetes](install-kubernetes.md)).
- Only the main process writes the database. Repair and extraction run as
  supervised subprocesses that never touch it; the whole process group is
  killed on cancel or shutdown.
- Archive entries are guarded against path traversal, symlink and absolute-path
  writes ([Archive formats](archive-formats.md)). NZBs, file names and
  user-provided destinations are validated. URL fetches refuse private
  addresses unless you allow them.
- Cleanup only touches files owned by the job. Unsupported input fails clearly
  instead of producing corrupt output.

## Torrents

A torrent is a peer-to-peer download: the peers and the trackers of a torrent
see the address of the server Gonzo runs on (and the listening port), and what
you download and share is your responsibility. Use a [debrid
service](usage.md#debrid-services) when that address must not be shown, or bind the
torrent traffic to a VPN interface or a SOCKS5 proxy, which stops it when that path
is down ([Torrent network, VPN and kill switch](torrents-network.md)). **By
default no path is chosen and torrent traffic uses the default route, which
exposes the address;** the settings page says so. Legal responsibility for what
is downloaded and shared stays with the user.

- The torrent client exists only while a torrent job runs, and a torrent is added
  from the web interface, the native API (search results included) and an RSS
  feed whose **Take torrents** switch you turned on (it is off for every feed
  until you do), never from any other feed or the SABnzbd API. The watched folder takes torrents only from the folder you set up. Port mapping (UPnP, NAT-PMP) is off unless
  switched on, and then applies to the direct route only.
- A `.torrent` file and the metadata that arrives for a magnet link are untrusted:
  their file paths are held to the rules of archive extraction (no `..`, no
  separator or control character in a name, no link, no two files at one place,
  bounded length and depth), a torrent with more than 20000 files or more than
  8 TiB is refused, and a refused torrent writes nothing.
- Web seeds, WebTorrent and the `xs`/`as` sources of a magnet link are off, since
  they make the server fetch an address the torrent names. The requests to HTTP
  trackers go through the outbound proxy and the address policy (private addresses
  are refused unless `url_fetch_allow_private` allows them). Peer connections, the
  DHT and UDP trackers cannot go through an HTTP proxy and connect directly,
  unless a torrent network path is chosen.
- **A torrent network path** (an interface or a SOCKS5 proxy) binds every torrent
  socket to it, switches off what cannot be bound (the DHT, uTP and UDP trackers
  through SOCKS5; nothing listens there) and closes the client when the path goes
  down. With the path down at start the client does not start. The SOCKS5 address
  holds a login, so it is a secret: masked in the API and the page (masking is not
  encryption), blanked in the database snapshot of a backup and carried in its
  sealed secrets entry, and never logged. The reachability check of the port is
  local: no outside service is called. The optional test from the internet (GONZBD-287) is the one
  exception: only on a button, only after the user confirmed the service's host, through the
  torrent route, and it reveals the public address and the port to that service ([what it
  reveals](torrents-network.md#test-from-the-internet)).
- A magnet link and a `.torrent` file can carry a tracker passkey: they are secrets
  (blanked in the database snapshot of a backup, sealed in its secrets entry) and
  the job shows only the info hash. The torrent library's own log is not kept. The tracker
  list a person makes of a torrent (GONZBD-249) is a secret the same way: its addresses can hold
  a passkey, so the column is blanked in the database snapshot of a backup, the job's tracker list
  shows every address with the passkey, the login and the secret parameters replaced, the same
  goes for the error of a tracker, and no address is logged. Only the job's owner and admins can
  read or change the list.

## Certificate checks for selected outbound calls

Every outbound call verifies the server's certificate. For a self-signed
indexer, webhook target or remote source, **Settings, Network, Certificate
checks** (`verify_tls` of `PUT /api/v1/settings/network`) can switch the check
off for one of three classes: `indexers` (searches, caps and Prowlarr calls to
a saved indexer or Prowlarr address, and the NZB download from a saved
indexer's host), `webhooks` (the generic notification webhooks) and `remote`
(FTPS, WebDAV and S3 remote sources, their test and their watcher; a
certificate pinned on a source still has to match). All three verify by default.

The switch is narrow on purpose:

- **Only these three.** Debrid services, the update check, plugin installs and
  backup destinations carry credentials or code and have no class: no setting
  reaches them, and the API refuses any other class name.
- **One target at a time.** A call accepts any certificate only for the host it
  was made for. A redirect to another host, a feed or a link the user
  submitted, and any other host verify as usual.
- **Admin only, confirmed, audited.** Turning a class off needs
  `confirm_unverified_tls: true` in the same request (else 400,
  `unverified_tls_needs_confirmation`). Each change is one audit entry
  (`settings.verify_tls`) that Activity shows once, as a warning while any
  class is off.
- **Flagged while it lasts.** `GET /api/v1/settings/network` lists the classes
  that are off in `unverified_tls`, the Network pane shows a warning, and
  Diagnostics reports `tls_verify_off`.
- **Failures say what was presented.** With the check on, a self-signed target
  fails with the code `tls_untrusted` and the certificate's SHA-256
  fingerprint (a search reports it as the indexer's `code` and `params`).
- **Redaction is unchanged.** The unverified call still encrypts, and
  credentials in addresses, headers and answers are redacted from logs and
  results exactly as for a verified call.

An unverified call can be read or changed by anyone on the path, including the
keys it carries. Prefer pinning or installing the target's certificate.

## Remote sources

The saved servers that remote files are downloaded from (FTP, FTPS, SFTP,
WebDAV, S3; [Adding a remote file or folder](usage.md#adding-a-remote-file-or-folder))
reuse the clients of the remote backup destinations.

- **Credentials** (a password, an SSH private key and its passphrase, an S3
  secret key) are secrets like the other ones: masked in the API and the page
  (masking is not encryption), blanked in the database snapshot of a backup and
  carried in its sealed secrets entry, scrubbed from error messages, test
  results and logs. A job holds only the id of its source and a path, never an
  address with a login. A pasted address with a password in it is refused, not
  stored, and its text is not repeated in the error.
- **Hosts are pinned.** An SFTP source needs its host key pinned, which the first
  connection test shows; FTPS, WebDAV over https and S3 verify the certificate
  against the system roots, or against one pinned certificate.
- **Paths stay inside the source.** A path with `..`, a backslash or a control
  character is refused; the files of a folder are listed within limits (16
  levels, 10,000 files); a symbolic link is never followed; a name that is not a
  plain name fails the job instead of being written anywhere else. Files are
  written under the job's own folder only.
- **Deleting the remote copy is the one place Gonzo deletes anything on your
  server.** It is off unless you switch it on for a watched folder; it happens
  only after the job's output was published (the job is completed), only for the
  files of that job by the paths they were fetched from, never for a folder,
  and only while a file still has the size and time it had when it was fetched.
  A failed or cancelled job deletes nothing, and what was not fetched is never
  touched.
- Remote sources are an admin's. The servers are ones you entered; the address
  policy that keeps URL fetches off private addresses does not apply to them.

## Plugins

A plugin is code someone else wrote, so it gets nothing by default. It never runs until
an admin enables it, it reaches Gonzo only through a host API in which every call needs a
capability its manifest declared, its HTTP goes only to the hosts it listed (a private,
loopback or link-local address only when named, never through a wildcard), and its time
and memory per call are limited. A remote plugin's API key reaches the jobs, queue and
history and nothing else, read-only unless it declared `job.write`. A plugin that fails
five times in a row is switched off. What a plugin can and cannot do, and what you
trust when you install one, is in [Plugins](plugins.md#security-model).

## Reporting a vulnerability

Please do not open a public issue with exploit details. Use the repository's
[Security tab](https://github.com/piwi3910/gonzo/security) to report it
privately, or contact the maintainer through their GitHub profile.
