# Configuration reference

Gonzo has two kinds of configuration:

- **Startup configuration**: environment variables (`GONZO_*`) and an
  optional JSON file. Needs a restart to change. Listed below.
- **Runtime settings**: stored in the database and changed in the web UI
  (Settings view) or the native API: Usenet servers and their connection
  limits, categories, API keys, the bandwidth limit and schedules, history
  retention, what happens to files when a job is cancelled, and the admin
  password. They are part of a backup ([backup.md](backup.md)).

## Precedence

Defaults, then the JSON file, then environment variables (later wins).
`gonzod serve` validates everything before it opens anything and exits with
an error naming the key when a value is wrong. Unknown keys in the JSON file
are rejected. A configured directory that does not exist is created; one
that exists must be a writable directory.

## The JSON config file

Optional. Pass it with `gonzod serve -config /path/config.json` or the
`GONZO_CONFIG` environment variable (it is also read by the offline
`backup` and `restore` commands). In the container, mount it read-only and
set the variable:

```yaml
environment:
  GONZO_CONFIG: /etc/gonzo/config.json
volumes:
  - ./config.json:/etc/gonzo/config.json:ro
```

```json
{
  "base_url": "/gonzo",
  "trusted_proxies": ["172.16.0.0/12"],
  "shutdown_timeout": "45s",
  "repair_workers": 1,
  "extract_workers": 2
}
```

Every key below has the JSON name in the first column. Environment
variables exist for each key except where noted.

## Startup settings

The chart history (31 days of telemetry, in three resolutions) needs no setting: it is kept in the database and loaded at startup ([Series for charts](metrics.md#series-for-charts)).

Defaults are those of the container image, which sets the four directory
variables. Where the bare binary differs it is stated.

### Network and logging

| Key (JSON)          | Environment variable     | Default         | Meaning                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| ------------------- | ------------------------ | --------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `listen`            | `GONZO_LISTEN`           | `:8080`         | Address and port to serve on (`host:port`, port 1-65535).                                                                                                                                                                                                                                                                                                                                                                                                                  |
| `base_url`          | `GONZO_BASE_URL`         | empty           | URL path prefix when served under a sub-path, for example `/gonzo`. Must start with `/`, no trailing `/`. See [reverse-proxy.md](reverse-proxy.md).                                                                                                                                                                                                                                                                                                                        |
| `trusted_proxies`   | `GONZO_TRUSTED_PROXIES`  | none            | CIDRs or bare IPs of reverse proxies whose `X-Forwarded-For` / `X-Forwarded-Proto` are believed. Env: comma-separated. For any other peer the headers are ignored.                                                                                                                                                                                                                                                                                                         |
| (none)              | `GONZO_TORRENT_PORT`     | unset           | Pins the torrent listening port (1024 to 65535, TCP and UDP). The stored `torrent_listen_port` is then ignored and the BitTorrent page and the API do not change it. Publish the same number on both sides of the container's port mapping. See [torrents-network.md](torrents-network.md#the-listening-port-and-the-reachability-check). Environment only; a value that is not a port stops startup.                                                                      |
| `log_level`         | `GONZO_LOG_LEVEL`        | `info`          | `debug`, `info`, `warn` or `error`.                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| `log_format`        | `GONZO_LOG_FORMAT`       | `json`          | `json` (one object per line) or `text` (`key=value`, for a terminal). Both redact secrets.                                                                                                                                                                                                                                                                                                                                                                                 |
| `metrics_enabled`   | `GONZO_METRICS`          | `false`         | Starting value of the `/metrics` switch; Settings changes it at run time and the stored value wins. See [metrics.md](metrics.md).                                                                                                                                                                                                                                                                                                                                          |
| `profiling_enabled` | `GONZO_PROFILING`        | `false`         | Serves admin-only pprof profiles at `/api/v1/debug/pprof/{name}`. See [diagnostics.md](diagnostics.md).                                                                                                                                                                                                                                                                                                                                                                    |
| `shutdown_timeout`  | `GONZO_SHUTDOWN_TIMEOUT` | `30s`           | Bound on a graceful shutdown (final checkpoints, stopping workers). `30s` style or seconds; 1s to 30m. Set the container stop grace period above it.                                                                                                                                                                                                                                                                                                                       |
| `fsync_lag`         | `GONZO_FSYNC_LAG`        | `5s`            | A finished download segment is recorded by a checkpoint only after this long, so the file system has written its bytes by itself before the fsync that makes the record safe. `0` turns it off; 0 to 5m. A crash re-downloads the segments of the last lag and checkpoint interval, and up to the dirty bound described in the architecture (two fifths of `zfs_dirty_data_max` on ZFS, at most 4 GiB) when the disk fell behind the download; a graceful stop loses none. |
| `trusted_origins`   | `GONZO_TRUSTED_ORIGINS`  | none            | Extra `Origin` values (`scheme://host[:port]`) accepted on state-changing browser requests, for a proxy that rewrites `Host`. Env: comma-separated. Same-origin is always accepted.                                                                                                                                                                                                                                                                                        |
| `public_url`        | `GONZO_PUBLIC_URL`       | none            | The address users reach Gonzo at (`scheme://host[:port]`). Passkeys use its host as the relying party id; behind a reverse proxy they need it. See [users.md](users.md).                                                                                                                                                                                                                                                                                                   |
| `secure_cookie`     | `GONZO_SECURE_COOKIE`    | `false`         | Always set `Secure` on the session cookie. When false it still follows TLS or a trusted proxy's `X-Forwarded-Proto: https`.                                                                                                                                                                                                                                                                                                                                                |
| `memory_budget`     | `GONZO_MEMORY_BUDGET`    | `0` (automatic) | Bytes of decoded article data in flight or buffered; 16 MiB to 64 GiB. `0` sizes it automatically (see below); a value above 0 is a fixed budget that never changes by itself. Also sizes the tuner's slot budget.                                                                                                                                                                                                                                                         |
| `api_rate`          | `GONZO_API_RATE`         | `0` (20)        | Requests a second each API token or per-app key may make on `/api/v1`; over it the answer is `429` with `Retry-After`. Browser sessions are not limited. See [API](api.md).                                                                                                                                                                                                                                                                                                |
| `api_burst`         | `GONZO_API_BURST`        | `0` (60)        | How many requests one token or key may make at once before `api_rate` applies.                                                                                                                                                                                                                                                                                                                                                                                             |

### Memory budget

With `memory_budget` at `0` (the default) Gonzo sizes the download buffer
budget itself, so more connections or a deeper pipeline never leave the
buffers full while memory sits unused:

- **What it is sized for.** The requests in flight: the sum over the enabled
  servers of the connection ceiling times the pipeline depth in effect (the
  automatic pipelining check may lower the depth), times the typical decoded
  article size seen so far (750 kB until enough articles were seen), with 25 %
  headroom and at least 1 MiB a request, which is what the connection tuner
  counts per slot. Entries of one provider account count the account's shared
  allowance once.
- **Its limits.** At least 256 MiB, and at most a quarter of the memory limit:
  the cgroup `memory.max` (cgroup v2) or `memory.limit_in_bytes` (cgroup v1)
  of the container, or the physical memory when there is no limit. The rest is
  left to Gonzo itself and the PAR2 and extract workers. When no limit can
  be read the ceiling is 1 GiB.
- **How it follows.** It is recomputed when the server settings change and
  every 15 seconds. It moves in steps of a quarter of the budget, at least
  32 MiB, and never goes below what the buffers hold at that moment.
- **Where to see it.** The pipeline card in Diagnostics says whether the
  budget is automatic or fixed and why it has its size;
  `gonzo_memory_budget_automatic`, `gonzo_memory_budget_max_bytes`,
  `gonzo_memory_budget_wanted_bytes` and `gonzo_memory_limit_bytes` carry the
  same figures ([Metrics](metrics.md)). When the budget is full at its ceiling
  while the connections are not, Diagnostics says so and names the two ways
  out.

Set a fixed value (a size in bytes in `memory_budget`, or
`GONZO_MEMORY_BUDGET`) when you want a budget that does not depend on the
servers and the container, or when the container can spare more than a quarter
of its limit. A fixed value is used as it is; the connection tuner's
slot budget follows it as before (1 MiB a slot).

### Directories

| Key (JSON)       | Environment variable   | Default (image)         | Meaning                                                                                                                                                                                                                                                                                                                                                                                                                       |
| ---------------- | ---------------------- | ----------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `state_dir`      | `GONZO_STATE_DIR`      | `/config`               | SQLite database (`gonzo.db`) and lock file. The only place state is stored. Local disk.                                                                                                                                                                                                                                                                                                                                       |
| `incomplete_dir` | `GONZO_INCOMPLETE_DIR` | `/downloads/incomplete` | Per-job working directories: partial downloads, PAR2 and extraction work.                                                                                                                                                                                                                                                                                                                                                     |
| `complete_dir`   | `GONZO_COMPLETE_DIR`   | `/downloads/complete`   | Published output. Category folders live inside it. Keep on the same filesystem as `incomplete_dir`.                                                                                                                                                                                                                                                                                                                           |
| `temp_dir`       | `GONZO_TEMP_DIR`       | `/downloads/tmp`        | Scratch space. The bare binary's default is `/tmp/gonzo`.                                                                                                                                                                                                                                                                                                                                                                     |
| `watch_dir`      | `GONZO_WATCH_DIR`      | empty (off)             | Folder polled for downloads: NZB files (also zipped or compressed), `.torrent`, `.magnet`, `.metalink`, `.meta4`, `.url` and `.txt` link files ([Watched folder](usage.md#watched-folder)); other files are left alone. Sub-folder name is the category. Handled files go to `.processed/` or `.failed/`. The starting value: a folder saved in Settings, Watched folder wins, and an empty saved path turns the watcher off. |
| `geo_db`         | `GONZO_GEO_DB`         | empty (the image file)  | Path of the IP-to-country database (MMDB) that places torrent peers in a country. Empty uses `/usr/share/gonzo/geo/dbip-country-lite.mmdb`, the DB-IP file the image carries. A missing or unreadable file only turns the country lookup off ([Third-party notices](container.md#third-party-notices)).                                                                                                                       |

`incomplete_dir`, `complete_dir` and the two free-space floors below are the
initial values of the storage settings: once they are saved in Settings,
Storage (or set through a SABnzbd import's Map paths) the stored values win and
these variables are no longer read for them. See
[Storage settings](#storage-settings).

The state directory also holds `gonzo.lock`: one instance per state
directory.

### Storage safety

| Key (JSON)            | Environment variable        | Default              | Meaning                                                                                                                |
| --------------------- | --------------------------- | -------------------- | ---------------------------------------------------------------------------------------------------------------------- |
| `min_free_incomplete` | `GONZO_MIN_FREE_INCOMPLETE` | `1073741824` (1 GiB) | Free-space floor in bytes on `incomplete_dir`. Below it, running jobs wait instead of failing. `0` disables the check. |
| `min_free_complete`   | `GONZO_MIN_FREE_COMPLETE`   | `1073741824` (1 GiB) | Free space kept on `complete_dir` when output must be copied there (across filesystems). `0` disables the check.       |

### Post-processing

| Key (JSON)          | Environment variable      | Default | Meaning                                                                                                                                                                             |
| ------------------- | ------------------------- | ------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `cleanup_archives`  | `GONZO_CLEANUP_ARCHIVES`  | `true`  | Remove archives and PAR2 files from a job's output after successful extraction and publication. `false` publishes them next to the extracted files.                                 |
| `direct_unpack`     | `GONZO_DIRECT_UNPACK`     | `true`  | Extract multi-volume RAR sets, and 7z and ZIP sets (see `direct_unpack_archives` in the settings table below), while the download runs, starting when the first volume is complete. |
| `max_extract_depth` | `GONZO_MAX_EXTRACT_DEPTH` | `1`     | How many levels of archives inside an extracted archive are extracted as well, 0-5 (`1` is one nested level).                                                                       |
| `repair_workers`    | `GONZO_REPAIR_WORKERS`    | `1`     | Concurrent PAR2 repair worker processes (at least 1).                                                                                                                               |
| `extract_workers`   | `GONZO_EXTRACT_WORKERS`   | `2`     | Concurrent extraction worker processes (at least 1).                                                                                                                                |
| `worker_nice`       | `GONZO_WORKER_NICE`       | `10`    | Nice value (0-19) workers run at; higher yields CPU to downloading and the UI.                                                                                                      |

Supported archive formats and what is refused are in
[archive-formats.md](archive-formats.md).

### Access and provisioning

| Key (JSON)                | Environment variable            | Default | Meaning                                                                                                                                                                                                                               |
| ------------------------- | ------------------------------- | ------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `api_key`                 | `GONZO_API_KEY`                 | empty   | When set, replaces the stored main API key (SABnzbd-compatible API; `/metrics` accepts it too) at startup. Empty keeps the stored key, generated on first use. A secret: prefer Docker secrets or an env file with tight permissions. |
| `nzb_key`                 | `GONZO_NZB_KEY`                 | empty   | Same for the NZB-only key, which may only add jobs.                                                                                                                                                                                   |
| `url_fetch_allow_private` | `GONZO_URL_FETCH_ALLOW_PRIVATE` | `false` | Let NZB URLs resolve to loopback, private and link-local addresses (an indexer on your LAN). The runtime setting of the same name, once set, takes precedence.                                                                        |

### Variables that are not config keys

| Variable                                | Used by                      | Meaning                                                                                                                         |
| --------------------------------------- | ---------------------------- | ------------------------------------------------------------------------------------------------------------------------------- |
| `GONZO_CONFIG`                          | `serve`, `backup`, `restore` | Path of the JSON config file (same as `-config`).                                                                               |
| `GONZO_BACKUP_PASSWORD`                 | `backup -url ...`            | Admin password for an online backup. Environment only, never a flag.                                                            |
| `GONZO_BACKUP_PASSPHRASE`               | `backup`, `restore`          | Passphrase that seals the secrets of a backup instead of the backup key, or opens them on restore. Environment only.            |
| `GONZO_BACKUP_KEY`                      | `restore`                    | The backup key (64 hexadecimal characters) of the instance that made the backup, to restore its secrets here. Environment only. |
| `PUID`, `PGID`                          | `serve`                      | Start as root and drop to these numeric, non-zero ids. Both required. See [container.md](container.md).                         |
| `GONZO_PLUGIN_SIGNING_KEY`              | `plugin sign`                | The private key that signs a plugin package, instead of a key file. Environment only.                                           |
| `TZ`                                    | `serve`                      | The host time zone, which the Scheduler and the automatic backup follow while Settings, General uses the host's.                |
| `GOMEMLIMIT`                            | `serve`                      | Go soft memory limit; overrides the one derived from the cgroup memory limit (below).                                           |
| `HTTP_PROXY`, `HTTPS_PROXY`, `NO_PROXY` | `serve`                      | Proxy for webhook calls and S3 and WebDAV backup destinations when no outbound proxy is saved in Settings.                      |

Environment variable values for booleans accept `true`/`false` (and the
other forms Go's `strconv.ParseBool` reads, such as `1` and `0`).

## General, Network and proxy, Appearance, About

These Settings panes store their values in the database. A value the
environment or the config file sets (the table above) wins over a stored one
and is shown read-only in the pane.

| Pane              | Setting                                                                                                                                                                                       | Applies                                                                                                                                                                                                                                                                      |
| ----------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| General           | Instance name (the end of the browser tab title)                                                                                                                                              | At once                                                                                                                                                                                                                                                                      |
| General           | Time zone (the Scheduler's, not a second one) or the host's (`TZ`, `/etc/localtime`)                                                                                                          | At once                                                                                                                                                                                                                                                                      |
| General           | Base URL (`base_url`)                                                                                                                                                                         | After a restart; the pane says so until the running and the saved value agree                                                                                                                                                                                                |
| Network and proxy | Trusted proxies (`trusted_proxies`) and public URL (`public_url`)                                                                                                                             | After a restart, with the same notice. A value set by the environment is read-only in the pane                                                                                                                                                                               |
| Network and proxy | Listen address (`listen`)                                                                                                                                                                     | Shown, not editable: set `GONZO_LISTEN`; needs a restart                                                                                                                                                                                                                     |
| Network and proxy | Web requests proxy (`http://`, `https://` or `socks5://`, optionally `user:password@host`)                                                                                                    | At once, for fetching links, webhooks and the update check. Usenet connections do not use it                                                                                                                                                                                 |
| Network and proxy | News server proxy (`socks5://[user:password@]host:port`)                                                                                                                                      | At once, for news server connections unless a server has its own SOCKS5 proxy. TLS stays end to end. The server form also sets the address family: automatic, IPv4 only or IPv6 only                                                                                         |
| Network and proxy | Certificate checks (`verify_tls` per class: indexers, webhooks, remote sources)                                                                                                               | At once. On for every class by default; turning one off needs a confirmation, is audited and shows a warning. Debrid, the update check, plugin installs and backup destinations always verify. See [security.md](security.md#certificate-checks-for-selected-outbound-calls) |
| Network and proxy | Traffic marking (DSCP): a switch, off by default, and a value per class (`usenet`, `download`, `api`, `web`): a name (CS0 to CS7, AF11 to AF43, EF, LE) or a number 0 to 63; stored as `dscp` | At once, for new connections; open ones keep their value. Downloads suggest CS1. See [network-qos.md](network-qos.md)                                                                                                                                                        |
| Appearance        | Theme, density and **Choose the files when adding a torrent** (`show_torrent_files`, on by default) of the signed-in user                                                                     | At once; saved in that user's preferences, other users keep their own. Off: Add download shows no file tree and adds every file, minus the unwanted extensions, as the API does                                                                                              |
| About and updates | Version, commit, build date, Go version and the licences of built-in components                                                                                                               | Read-only. `commit` and the build date are empty for a build that was not stamped by the Makefile                                                                                                                                                                            |
| About and updates | Data credits: IP Geolocation by DB-IP (link to db-ip.com, licence CC BY 4.0) and whether this build has the country database                                                                  | Read-only. The database is a file of the image ([IP-to-country database](container.md#ip-to-country-database))                                                                                                                                                               |
| About and updates | Check for new releases                                                                                                                                                                        | Off by default                                                                                                                                                                                                                                                               |

The stored base URL, public URL and trusted proxies are read before the
listener starts. A stored value that no longer validates is ignored with a
warning in the log.

### Outbound proxy

NZB URL fetches normally connect straight to the target and refuse private,
loopback and link-local addresses unless `url_fetch_allow_private` is on. With
an outbound proxy set the connection goes to the proxy, so the check is made
on the target the fetch asks for before the request: a literal address, or
every address its name resolves to on this host. A name this host cannot
resolve is left to the proxy. The proxy address itself may be on a private
network. Webhook calls use the proxy when one is set, else the proxy of the
environment (`HTTPS_PROXY`) as before. The password in the proxy address is
shown as `********` and is kept when the pane saves the masked form back.

### HTTPS certificate (Let's Encrypt)

Off by default; Settings, Network, HTTPS certificate in the web app, or
`GET`/`PUT /api/v1/settings/network/acme` (stored as the setting `acme`) let Gonzo get and renew a certificate for its own HTTPS port through
ACME (HTTP-01, or DNS-01 with Cloudflare or RFC 2136 for a host that no inbound port
reaches and for wildcard names), as an alternative to a reverse proxy. A saved change applies
without a restart. The fields, the ports to map, the staging directory, the
renewal window and the failure backoff are described in
[reverse-proxy.md](reverse-proxy.md#gonzos-own-https-lets-encrypt). The account
key, certificate and key live under `<state_dir>/acme`, owner-only (`0600`). The DNS
provider credential of DNS-01 is the secret setting `acme_dns_secret`: masked in
the API and logs, and in a backup only in its encrypted entry.

### Update check

Off until an admin turns it on under About and updates. When on, Gonzo asks
`https://api.github.com/repos/piwi3910/gonzo/releases/latest` at most once a
day (the attempt counts even when it fails, so a failure is retried a day
later), through the outbound proxy. The request carries the user agent
`gonzo/<version>` and nothing else that identifies the installation or the
user. A failed check is quiet: no error is shown, only "could not be reached"
next to the time of the last check. A release newer than the running version
is shown in the pane and recorded once as an activity entry of type
`update.available`, which notification channels, integrations and push devices can
subscribe to as the event "Update available". Pre-releases and drafts are
ignored.

When a newer release is found, About shows its version, a link to the release
notes, the time of the last check and **Back up now**, which makes the same
backup as the Backup pane (with the same option to seal the secrets with a
passphrase) and labels it `before-<version>`. That is all Gonzo does: it never
downloads, installs or starts a new version, so the read-only, one-image
container stays as it is. You redeploy the new image yourself (see
[operations.md](operations.md#9-upgrades)). With the check off, About shows none
of this.

## Go runtime memory limit

With a cgroup v2 memory limit (Docker `--memory`, compose `deploy.resources.limits.memory`), `serve` sets the Go soft memory limit (`GOMEMLIMIT`) to nine tenths of that limit. Set `GOMEMLIMIT` yourself to override.

## Commands

`gonzo <command>`; the image's default is `serve`.

| Command                                     | Purpose                                                                                                                                                               |
| ------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `serve [-config file]`                      | Run the downloader, web UI and APIs.                                                                                                                                  |
| `backup -o file.tar.gz ...`                 | Write a backup archive: online with `-url http://host:port -user admin` and `GONZO_BACKUP_PASSWORD`, or offline with the state directory. See [backup.md](backup.md). |
| `restore [-config file] file.tar.gz`        | Restore an archive into the state directory (offline only).                                                                                                           |
| `healthcheck [-probe ready]`                | Probe the local instance (`-probe ready`, `live` or `startup`; exit 0 when the probe answers 200). The image's `HEALTHCHECK` runs it.                                 |
| `reset-password [-user name] [-reset-totp]` | Set a new password for a user: the way back in when locked out. See [users.md](users.md#locked-out-gonzod-reset-password).                                            |
| `plugin keygen`, `pack`, `sign`, `verify`   | Make keys, pack and sign plugin packages. Does not touch a running Gonzo. See [plugins.md](plugins.md).                                                               |
| `version`                                   | Print the version.                                                                                                                                                    |
| `bench`                                     | Benchmark the download engine against synthetic servers (diagnostic; see [spikes/benchmarks.md](spikes/benchmarks.md)).                                               |
| `repair`, `extract`                         | Worker modes that Gonzo starts itself. Not for manual use.                                                                                                            |

## Sources

One **Sources** item in the main navigation holds one list of every source (Usenet servers, debrid
accounts, remote sources, web sites with a login, the torrent network) and the editor of the selected
one at its right. The settings of a protocol are on its sources, not in Settings. `GET /api/v1/sources`
feeds the list and `PATCH /api/v1/sources/{id}` switches a Usenet server and renames a server, a debrid
account or a remote source.

| Source          | Its pane holds                                                                                                                                                           |
| --------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Usenet server   | The server card, its editor, adaptive tuning and its log, hours of the day, the tuning of its addresses; the accounts below ("Protocol settings") hold shared allowances |
| Debrid account  | Token, slots, test, health, and the routing order of debrid and BitTorrent                                                                                               |
| Torrent network | Route, VPN or proxy, kill switch, port, "Seeding torrents", and a button to the qBittorrent API that Sonarr and Radarr use (Settings, API access)                        |
| Remote source   | FTP, FTPS, SFTP, WebDAV or S3 source, with its watched folder                                                                                                            |
| Web site        | The headers and cookie of one site                                                                                                                                       |

"Protocol settings" under the list holds, for Usenet, the shared connection allowances, the volume and
ranking of the servers, "Hold back very new posts" (the propagation delay) and "Fail jobs that cannot
complete", and, for web files, the connections per host. The Newznab and Torznab indexers
([Indexers](indexers.md)) are listed under Discover.

The foot of the sidebar and the phone's Overview list the protocols in use, one line each,
from `GET /api/v1/protocols/health` ([API](api.md#protocol-health), [Using Gonzo](usage.md#sources)):
Usenet servers up, the BitTorrent network, debrid accounts and remote sources by the last
result of their test, and the number of web sites. A line in trouble links to the list of its protocol.

The Overview uses the same answer to decide which protocol sections it draws below the cards that count
every protocol: a protocol that is neither configured nor used by a job has no section
([Overview](usage.md#overview)). The Overview cards (the preferences `dashboard.layouts`, one list for each screen size: compact, regular and wide, with `dashboard.cards` as the shared layout of a size never edited) are the
protocol-neutral ones and, for each protocol, its own; the Overview's edit mode (Customize) shows, hides, orders, resizes and adds any of them. The **Peers by country** card (`peers-map`) is off by default too: add it under Customize; it lists the countries of the live torrent peers with their counts (a table is one button away) and shows an empty state while no torrent runs. The **Discover feed** card (`discover-feed`) is off by default: add it under Customize. It lists the newest items of your RSS feeds that matched a rule and were not added, and the dashboard does not show it while no RSS feed or indexer exists.

A protocol that has no source shows a prompt that says what to add. A protocol counts as set up
when it has a server (Usenet), a Torznab indexer or a torrent network bound to an interface or proxy
(BitTorrent), an account (Debrid), a source (Remote sources) or a site with its own headers or cookie
(Web sites). Web files download without one. The old addresses `#/usenet`, `#/bittorrent`, `#/debrid`,
`#/remote-sources`, `#/web-sites`, `#/servers` and `#/settings/indexers` open the list filtered by
their protocol (`#/sources/<protocol>`); the selected source is `?source=<id>`.

## Runtime settings in the UI

The panes below are the older names. Settings now has twelve panes: Downloads is **Protocols**, API access is
**Sonarr and Radarr**, Notifications, 3rd-party integrations and the phone app are **Notifications and webhooks**,
Appearance is a section of **General**, Sorting and Watched folder are sections of **Categories and storage**,
Metrics is a section of **Network and proxy**. The old addresses (`#/settings/downloads` and so on) open the new
pane at that section ([Using Gonzo](usage.md#where-the-settings-are)).

| Settings pane          | What it controls                                                                                                                                                                                                                                                                                                                                                                                       |
| ---------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| General                | Instance name, time zone (also the Scheduler's), base URL, your speed units (bytes or bits, saved as soon as you pick one) and the reset of the server statistics                                                                                                                                                                                                                                      |
| Downloads              | What every protocol shares: the bandwidth limit, the speed limits per protocol, what happens to files when a job is cancelled, jobs downloaded at once and history retention                                                                                                                                                                                                                           |
| Storage and categories | The incomplete and complete folders, the pause-intake threshold, the extraction reserve, the weekly orphan scan, the warning for output nobody imported, the owner and mode of published files ([below](#storage-settings)), the health check and the categories                                                                                                                                       |
| Post-processing        | Direct unpack, renaming of obfuscated files, sample removal, hard links, the password list and its sources, unwanted extensions, the duplicate action and the encrypted archive action ([Using Gonzo](usage.md#post-processing))                                                                                                                                                                       |
| Sorting                | The sorters that place finished output into folders by name patterns                                                                                                                                                                                                                                                                                                                                   |
| API access             | The main and NZB-only keys, per-app keys with scopes and the path mapping for the apps that use the SABnzbd API                                                                                                                                                                                                                                                                                        |
| Notifications          | The 26 kinds of channel and the notification log (the events a channel can tick include **Seeding goal reached**, **Torrent kill switch** and **Source down or back**), where an event about a job shows its protocol badge ([Notifications](notifications.md))                                                                                                                                        |
| 3rd-party integrations | Apps Gonzo calls on triggers (Sonarr, Radarr, Prowlarr, Plex, Home Assistant, MQTT, custom webhooks) and their delivery history ([Integrations](integrations.md), [MQTT and widgets](mqtt-widgets.md))                                                                                                                                                                                                 |
| Phone and desktop app  | Web push devices, the install code and quiet hours                                                                                                                                                                                                                                                                                                                                                     |
| Metrics                | The Prometheus `/metrics` endpoint, its trusted-network switch, the Grafana address and the read-only MCP server ([Metrics and logs](metrics.md), [MCP](mcp.md))                                                                                                                                                                                                                                       |
| Watched folder         | The folder whose NZB, torrent, magnet, Metalink and link files are added as jobs, how often it is scanned (1 to 3600 seconds, default 10) and whether a sub-folder names the category. A path saved here wins over `GONZO_WATCH_DIR`                                                                                                                                                                   |
| RSS feeds              | Feeds (with the per-feed switch to take torrents), their ordered rules and the preview ([RSS feeds](rss.md))                                                                                                                                                                                                                                                                                           |
| Plugins                | Installed plugins, their approval and settings ([Plugins](plugins.md))                                                                                                                                                                                                                                                                                                                                 |
| Users                  | Accounts (admin, user, viewer and token-only kiosk), sign-in methods, the idle timeout and download allowances ([Users](users.md))                                                                                                                                                                                                                                                                     |
| Network and proxy      | The outbound proxy, trusted proxies and TLS                                                                                                                                                                                                                                                                                                                                                            |
| Backup and import      | Automatic backups, the backup folder and key, remote destinations, restore, and the settings import from other clients, SABnzbd, qBittorrent, NZBGet and Transmission ([backup.md](backup.md), [sabnzbd-migration.md](sabnzbd-migration.md), [qbittorrent-migration.md](qbittorrent-migration.md), [nzbget-migration.md](nzbget-migration.md), [transmission-migration.md](transmission-migration.md)) |
| Appearance             | Theme and density, per user                                                                                                                                                                                                                                                                                                                                                                            |
| About and updates      | Version, build, the opt-in update check and the licences of bundled components                                                                                                                                                                                                                                                                                                                         |

Usenet providers are Usenet servers of Sources: host, port, TLS,
credentials, role, priority, connection ceiling, pipeline depth, retention,
shared account limits, quota, alternative addresses and tuning overrides. The
Scheduler has its own page, described below.

### Stored settings

These settings live in the database, are changed in Settings (or through the
API named in the last column) and are part of a backup. A value the
environment sets wins where the section above says so.

| Setting                                                                                                                                             | Pane                          | Default                                              | API                                                                         |
| --------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------- | ---------------------------------------------------- | --------------------------------------------------------------------------- |
| Instance name                                                                                                                                       | General                       | empty                                                | `/api/v1/settings/general`                                                  |
| Time zone (`use_host`, `time_zone`)                                                                                                                 | General                       | the host's zone                                      | `/api/v1/settings/general`                                                  |
| Base URL                                                                                                                                            | General                       | empty (needs a restart)                              | `/api/v1/settings/general`                                                  |
| Start new downloads paused (`start_paused_default`)                                                                                                 | General                       | off                                                  | `/api/v1/settings/general`                                                  |
| Allow unsigned plugins (`allow_unsigned_plugins`)                                                                                                   | General                       | off                                                  | `/api/v1/settings/general`                                                  |
| Cross-protocol retry (`cross_protocol_retry`)                                                                                                       | General                       | off                                                  | `/api/v1/settings/general`                                                  |
| Trusted proxies, public URL                                                                                                                         | Network and proxy             | empty (needs a restart)                              | `/api/v1/settings/network`                                                  |
| Outbound proxy, news server proxy                                                                                                                   | Network and proxy             | none                                                 | `/api/v1/settings/network`                                                  |
| IPv6 for outbound connections (`ipv6`: `enabled`, `prefer_ipv4`, `disabled`)                                                                        | Network and proxy             | `enabled`                                            | `/api/v1/settings/network`                                                  |
| DNS servers (`dns_servers`)                                                                                                                         | Network and proxy             | the system resolver                                  | `/api/v1/settings/network`                                                  |
| Release check                                                                                                                                       | About and updates             | off                                                  | `/api/v1/settings/updates`                                                  |
| Speed units, theme, density, language (per user)                                                                                                    | General, Appearance           | bits (a new install), system, comfortable, automatic | `/api/v1/me/preferences`                                                    |
| File choice when adding a torrent (`show_torrent_files`, per user)                                                                                  | Appearance                    | on                                                   | `/api/v1/me/preferences`                                                    |
| What a cancelled job does with its files (`cancel_policy`)                                                                                          | Downloads                     | `retain`                                             | `/api/v1/settings/downloads`                                                |
| Jobs downloaded at once (`max_active_jobs`)                                                                                                         | Downloads                     | 1 (1 to 8)                                           | `/api/v1/settings/downloads`                                                |
| Propagation delay (`propagation_delay_minutes`)                                                                                                     | Downloads                     | 0 (off)                                              | `/api/v1/settings/downloads`                                                |
| Fail jobs that cannot complete (`fail_hopeless_jobs`)                                                                                               | Downloads                     | on                                                   | `/api/v1/settings/downloads`                                                |
| Global bandwidth limit, timed pause and limit                                                                                                       | top bar, Downloads, Scheduler | no limit                                             | `/api/v1/status`                                                            |
| Queue order (`placement`, `small_first`, `small_seconds`, `owner_order`)                                                                            | Downloads                     | `priority`, off, 60 seconds, `position`              | `/api/v1/queue/order`                                                       |
| History retention (days, count, keep failed, archive days, keep deleted)                                                                            | Downloads                     | keep everything; archive off; keep deleted on        | `/api/v1/history/retention`                                                 |
| Incomplete and complete folder, pause intake, extraction reserve, orphan scan, file ownership                                                       | Storage and categories        | from the environment; reserve 1.1                    | `/api/v1/storage/settings`                                                  |
| Health check on intake, sample rate, fail early threshold, incomplete action                                                                        | Post-processing               | off, 0.02 (at least 50 articles), 0.9, `fail`        | `/api/v1/settings/postprocess`                                              |
| Direct unpack, rename obfuscated files, remove samples, hard links                                                                                  | Post-processing               | on (`GONZO_DIRECT_UNPACK`), on, off, off             | `/api/v1/settings/postprocess`                                              |
| Direct unpack of 7z and ZIP sets (`direct_unpack_archives`)                                                                                         | Post-processing               | on                                                   | `/api/v1/settings/postprocess`                                              |
| Password list, passwords tried per archive                                                                                                          | Post-processing               | empty, 10                                            | `/api/v1/settings/postprocess`                                              |
| Unwanted extensions (`unwanted_mode`, `unwanted_action`)                                                                                            | Post-processing               | `off`, `pause`                                       | `/api/v1/settings/postprocess`                                              |
| Encrypted archive action, duplicate action                                                                                                          | Post-processing               | `fail`, `refuse`                                     | `/api/v1/settings/postprocess`                                              |
| Watched folder, scan interval, category from sub-folder                                                                                             | Watched folder                | `GONZO_WATCH_DIR`, 10 seconds, on                    | `/api/v1/settings/watch`                                                    |
| Automatic backup time, days kept, backup folder                                                                                                     | Backup and import             | off, 14 days, `<state_dir>/backups`                  | `/api/v1/settings/backup`                                                   |
| `/metrics` switch, trusted network, Grafana address                                                                                                 | Metrics                       | off, off, empty                                      | `/api/v1/settings/metrics`                                                  |
| MCP server                                                                                                                                          | Metrics                       | off                                                  | `/api/v1/settings/mcp`                                                      |
| Report failed jobs to the SABnzbd API, path mappings, extra local folders for `addlocalfile`                                                        | API access                    | on, none, none                                       | `/api/v1/settings/integrations`                                             |
| Automatic provider ranking                                                                                                                          | Servers                       | off                                                  | `/api/v1/servers/ranking`                                                   |
| Scheduler rules, vacation mode, low-disk pause, worker priority                                                                                     | Scheduler                     | none                                                 | `/api/v1/schedules`, `/api/v1/schedule/overrides`                           |
| Download allowance, priority weight                                                                                                                 | Users                         | none, weight 1                                       | `/api/v1/quotas/{user_id}`                                                  |
| A category's TorBox Usenet route (off, fallback, always) and the TorBox account that fetches its NZBs                                               | Categories                    | off, automatic                                       | `/api/v1/categories` (`torbox_usenet`, `torbox_account`)                    |
| Debrid accounts (name, service, API token, slots, a test, health) and a category's group of debrid accounts and cache policy                        | Downloads, Categories         | none, none, send anyway                              | `/api/v1/settings/debrid-accounts`, `/api/v1/categories` (`debrid_account`) |
| Debrid routing rules (category, size, indexer, tracker and kind conditions; accounts or direct; only when cached; longest wait at an uncached item) | Debrid                        | none, wait unlimited                                 | `/api/v1/settings/debrid-rules`                                             |
| Debrid premium warning (days before the end of a premium that the warning is raised, once)                                                          | Notifications                 | 7                                                    | `/api/v1/notifications/debrid-expiry`                                       |
| Web files: connections per host, logins per site                                                                                                    | Downloads                     | 4, none                                              | `/api/v1/settings/downloads`, `/api/v1/settings/http-sites`                 |
| Remote sources (FTP, FTPS, SFTP, WebDAV, S3): address, login, start folder, parallel transfers, watched folder                                      | Downloads                     | none, 2 transfers, off                               | `/api/v1/remote-sources`                                                    |
| Speed limits per protocol and their alternative values, the alternative speeds switch                                                               | Downloads, top bar            | none, off                                            | `/api/v1/settings/speed-limits`                                             |

The speed unit applies to every speed in the app, including the limit fields, the examples in hints and placeholders, and the labels of the charts; screen readers say the unit in full. Each quantity (download speed, wire speed, write speed, per server) has one source and shows the same figure on every screen; see [Which speed is which](usage.md#which-speed-is-which).

#### Protocols on and off

Each protocol (Usenet, web files, remote files, debrid, BitTorrent) has an on switch, on by default
(`GET`/`PUT /api/v1/settings/protocols`, GONZBD-308). Switching a protocol off stops it without deleting
anything: new jobs of it are refused with the reason `protocol_disabled` (the SABnzbd and qBittorrent
compatible APIs answer their usual failure and write the reason to the log), its queued and downloading jobs
are paused with that reason and keep their files, and its sources show as disabled in the sources list.
Switching it on again resumes exactly the jobs the switch paused; a job you paused yourself stays paused.
Jobs that are already in post-processing run on to their publish, and a torrent that is seeding keeps seeding
until you stop it in the seeding list. The switch is stored with the other settings, so it survives a
restart and is part of a backup. Both the change and the number of jobs it moved show in Activity.

#### Pausing one protocol

A protocol can be paused on its own (`paused_protocols` of `PUT /api/v1/status`, GONZBD-311), for instance
torrents only, to free the line for Usenet. It is not the switch above: a paused protocol keeps taking new jobs,
and they wait. Its downloading jobs are paused with the reason `protocol_paused`, its queued jobs are held, and the
other protocols keep running. Resuming the protocol resumes exactly the jobs its pause paused; a job you paused
yourself stays paused. A pause can end by itself at a time you give (`protocol_pause_until`). The global pause still
wins over it and is the only one the SABnzbd and qBittorrent compatible APIs report. The state is stored with the other
settings, so it survives a restart and is part of a backup.

#### Pausing seeding

`seeding_paused` of `PUT /api/v1/status` (GONZBD-312) stops uploading for a while without stopping downloads, for
instance for a video call or a backup: no torrent sends data while it is set, the ones that seed and the ones that
download. The time of the pause does not count toward a seed time goal, so a torrent is not stopped by a pause. It is
separate from the downloads pause, is stored with the other settings, survives a restart and is part of a backup.

#### Speed limits

There is one **global limit** over everything that downloads (`bandwidth_limit`, the one in the top bar,
the Downloads page and the Scheduler), and under it a limit for each protocol and one for the BitTorrent
upload (GONZBD-251, GONZBD-306, GONZBD-ADR-19). All are in bytes per second, 0 is no limit, and
all are set under Settings, Downloads (the speed menu of the top bar has the global, Usenet, direct and
BitTorrent ones):

| Limit               | Key                          | Applies to                                                                                                       |
| ------------------- | ---------------------------- | ---------------------------------------------------------------------------------------------------------------- |
| Global              | `bandwidth_limit`            | every download of every protocol together                                                                        |
| Usenet              | `bandwidth_limit.usenet`     | NZB jobs (source kind `nzb`)                                                                                     |
| Direct              | `bandwidth_limit.direct`     | web files, remote files and debrid downloads together: a ceiling over the next three, one budget for all of them |
| Web files           | `bandwidth_limit.http`       | web file downloads (source kind `http`)                                                                          |
| Remote files        | `bandwidth_limit.remote`     | remote file downloads (FTP, FTPS, SFTP, WebDAV, S3; source kind `remote`)                                        |
| Debrid              | `bandwidth_limit.debrid`     | debrid downloads (source kind `debrid`)                                                                          |
| BitTorrent download | `bandwidth_limit.torrent`    | all torrents together                                                                                            |
| BitTorrent upload   | `bandwidth_limit.torrent_up` | all torrents together, seeding included; the global limit does not cap it, it is a download limit                |

How they combine, for a download:

- The **global limit is one budget shared by every protocol**. Usenet, web, remote and debrid reads take
  from it directly. A protocol limit sits under it and can never exceed it: a protocol limit above the
  global limit in force is brought down to it, and a protocol without a limit is limited by it. The
  `PUT` does not refuse such a value; it is kept as set and `effective` shows what applies.
- Web files, remote files and debrid each have a limit of their own, and **Direct stays a ceiling over
  the three**: their traffic is held to its own protocol's limit and, together with the other two, to the
  direct limit. A limit of one of the three above the direct limit is brought down to it, and one without
  a limit is limited by it. The limit of one protocol does not slow another down. `effective` shows the
  limit of each protocol in force, and `effective_source` where it comes from.
- The torrent library moves the bytes itself and cannot take from the shared budget, so the torrents
  get a share of it that is worked out a few times a second: what the other protocols leave of the
  global limit, never less than half of it. What the torrents receive is also booked on the shared
  budget, so the other protocols wait for it. When only torrents download they may use all of it; when
  Usenet or direct downloads take more than half, the torrents keep half. This is a bound, not
  an exact split: the torrent client's rates are set a few times a second.
- A job's own limit, its category's limit and a schedule rule for categories apply on top, as before:
  the lowest holds.
- Each of the limits has an **alternative value** (`alt`). While the **alternative speeds** are on
  (`alt_active`, the switch in the speed menu and in Settings, Downloads, or an `alt_speed` rule of
  the Scheduler), a limit with an alternative value above 0 uses it instead of its normal value; a limit
  without one keeps its normal value. The alternative global value takes the place of the global limit,
  so it also caps the groups.
- A change by hand holds against the rule of the Scheduler for that limit until the rule's next start
  or end, like a change of the global limit does.

`GET` and `PUT /api/v1/settings/speed-limits` carry the limits, the alternative values, `alt_active`,
`effective` and `effective_source`; `GET /api/v1/status` carries the same document as `speed`. `bandwidth_limit` in the status
stays the stored global limit (which can be a percent of the line speed, and a timed limit).

**Upgrading to separate web, remote and debrid limits (GONZBD-306).** Nothing is migrated: the three new
limits start at 0 (none), so web files, remote files and debrid downloads still share the stored direct
limit and behave as before. Set one to hold that protocol under the direct limit.

**Upgrading from the earlier limits (GONZBD-251).** The earlier separate limits are merged by a migration, so every download stays within the limit it
had. `bandwidth_limit.http`, `.remote` and `.debrid` become the one direct limit: the lowest
of those that were set (a value of 0 is unlimited and does not count), which also applies to a protocol
that had no limit of its own. `bandwidth_limit.torrent`, which held for the download and the upload,
stays the download limit and also becomes the upload limit. The global limit keeps its value and now also
caps the torrents together with the other protocols. The fields `http_bandwidth_limit`,
`remote_bandwidth_limit` and `torrent_bandwidth_limit` of `/api/v1/settings/downloads` are gone (the
endpoint answers 400 for them); use `/api/v1/settings/speed-limits`. In the SABnzbd API the speed limit
is the Usenet limit ([Compatibility](compatibility.md)).

Web file downloads and the downloads of files a debrid service serves count their own bytes for the
statistics of their protocol and obey the same per-host connection limit and address policy. Web file
downloads reach private addresses only where URL fetching may (`url_fetch_allow_private`). The connections a web file download opens to one host at once, across all jobs, are
`http_connections_per_host` (1 to 16, default 4); it is a ceiling that a server may lower by refusing
connections. Web file downloads use the outbound proxy. The headers and the cookie sent to one site are
kept per host (`/api/v1/settings/http-sites`) and are secrets: masked in the API and blanked in the
database snapshot of a backup.

The torrent downloads (`torrent`, GONZBD-228) apply the BitTorrent limits above: the download limit and the
upload limit cap all torrents together, and the share of the global limit described there applies to the
download; the job's own and its category's limit cap one job. The limits are handed to the torrent library
as rates a few times a second. The client listens on
`torrent_listen_port` (1024 to 65535, default 51413, TCP and UDP) only while a
torrent job runs; port mapping (UPnP, NAT-PMP) is off unless `torrent_port_mapping`
is switched on, so a router must forward the port for incoming peers (downloading
works without). A change of the port takes effect by restarting the client, within
a few seconds. `GONZO_TORRENT_PORT` fixes the port instead (see the environment table above).

The peers of the torrent client (GONZBD-346) are settings of the same torrent network:
`torrent_max_peers` (1 to 500, default 50, the most peers one torrent connects to; the job's own limit
overrides it and a change reaches running torrents at once), `torrent_encryption` (`prefer`, the default:
encryption asked for, plain peers still accepted; `require`: a peer without encryption is refused;
`disable`: plain connections only) and `torrent_dht` and `torrent_pex` (both `true` by default). A
private torrent never uses the DHT or peer exchange whatever the two switches say, so a private tracker
needs neither switched off. Encryption, DHT and PEX apply when the client starts next, which is after
the last torrent job has left it; the settings answer `restart_required` until then. The defaults are
what the client did before these settings existed. They are part of every backup like other settings.

Where torrent traffic goes is set in the pane of the torrent network on Sources
(GONZBD-230): `torrent_net_mode` is `direct` (the default: the default route, the
address is exposed), `interface` (bound to `torrent_net_interface`, for example a
VPN device) or `socks5` (through `torrent_net_proxy`, `socks5://[user:password@]host:port`,
a secret: masked, sealed in backups). With an interface or a proxy chosen, a path
that is down stops the torrent client and keeps it from starting, and the torrent
jobs wait, to continue by themselves when the path is back. Port mapping applies
to the direct mode only. The optional "Test from the internet" button asks the service of
`torrent_port_check_url` (default `https://ifconfig.co/port/{port}`) whether the port is open,
once the host is confirmed (`torrent_port_check_confirmed`); it is never called otherwise. See [Torrent network, VPN and kill switch](torrents-network.md). A torrent job's state
is kept in `<state dir>/torrent/`, one file per job, which Gonzo removes when the
job is cancelled, or published and not seeding, or once it stopped seeding. The files and size a torrent may hold are limited
to 20000 files and 8 TiB.

Finished torrents keep seeding (GONZBD-229): `seeding_enabled` (default on),
`seed_ratio_limit` (0 to 1000, default 1, 0 for none) and `seed_minutes_limit`
(minutes after the publish, default 0 for none) in `/api/v1/settings/downloads`,
also in the pane of the torrent network, Seeding torrents. A category overrides the two
limits with `seed_ratio` and `seed_minutes` (null follows the global value, 0 is
no limit of that kind; Settings, Storage and categories). Seeding ends at the first
limit reached; the job's own folder in the incomplete folder is then removed, and
the published output never is. See [Usage](usage.md#seeding-finished-torrents). The upload of the seeding
torrents is limited by the BitTorrent upload limit like the upload of the downloading ones.

The qBittorrent-compatible API (GONZBD-231, `/api/v2`) is on by default and is switched under Settings,
API access (next to the SABnzbd API values), or with `GET` and `PUT /api/v1/settings/qbittorrent`:
`enabled` is the only field. It has no user name and password of its own (GONZBD-290): an application
signs in with any user name and an API key as the password, the main key or a per-app key, whose scope
limits what it may do. A user name and password stored by an earlier version are removed at the first
start, and Activity says so once. The address to enter in Sonarr, Radarr or Prowlarr is the host and port of
Gonzo and `GONZO_BASE_URL` as the URL base ([integrations](integrations.md#sonarr-radarr-and-prowlarr-as-torrent-clients)).
Its requests are limited per credential by `GONZO_API_RATE` and `GONZO_API_BURST`, like the native API. What the
applications read as limits comes from the seeding settings above and the categories'; the paths it
reports follow the path mappings of Settings, Integrations.

The remote file downloads (`remote`, GONZBD-226) apply the direct limit together with the global limit. Each remote source has
its own **parallel transfers** (`max_parallel`, 1 to 8, default 2): the
connections its downloads have open at once, across all jobs; it is a ceiling,
and a server may lower it by refusing connections. A source may watch a folder
(`watch`: the folder relative to the source's start folder, a category, how often
to look in seconds from 10 to 86400 with 60 as the default, and whether to delete
the remote copy after the download is published, off by default). FTP, FTPS and
SFTP connect directly; WebDAV and S3 use the outbound proxy, like the remote
backup destinations whose clients the sources reuse. The address policy of URL
fetching does not apply to remote sources: the server they name is one you
entered yourself in Settings. Remote sources, like the backup destinations, are an
admin's: a user of the user role cannot add remote downloads.

A server's **Enabled** switch and name can also be changed with `PATCH /api/v1/sources/{id}` (id `server:<id>`), the
same call that renames a debrid account or a remote source ([Changing a source](api.md#changing-a-source)). It makes the
same change as saving the server with the switch off: the server leaves the pool the engine fetches from and its
connections are let go. Each change is recorded once in Activity.

### Server endpoints

A provider with a US and an EU front end is one server entry with two
**endpoints**: the same account reached at another host name or port. An
endpoint is a host, a port, TLS on or off and an optional label such as `US`
or `EU`; the first is the primary and the server's own host, port and TLS
mirror it. The login, the connection ceiling, the retention, the quota and the
shared account stay on the server, so the ceiling holds for all endpoints
together and a shared account's allowance counts every endpoint of every entry
on it. A server has at most 8 endpoints. Servers, Add an alternative address
adds one; **Test** checks every endpoint, one after the other, and shows
latency, TLS and sign-in for each. Existing servers have one endpoint, their own
host and port, and behave as before. A SABnzbd import maps each SABnzbd server
to one endpoint of one entry and leaves the alternatives you added alone.

The **mode** says how the endpoints share the server's connections:

- **Failover** (default): every connection goes to the most preferred healthy
  endpoint. A request that cannot reach it (connection refused or timed out, a
  TLS or login error) is tried on the next endpoint within the same call, so
  the article is not lost. After 3 failures in a row of the connection itself
  within 30 seconds (one timeout is not enough, and an answered request ends
  the streak), or at once for a refused login or an invalid certificate, the
  endpoint is marked down and gets no requests. Nothing is marked down when
  the failures look like a problem of this machine or its network: the other
  endpoint of the server is failing too, there is no other healthy endpoint,
  or other servers fail at the same moment. A down endpoint is not brought back
  by an answered request either. At most one down/up pair per endpoint is
  recorded in Activity per 10 minutes; the next entry says how many
  transitions it skipped. A down state held back by the limit is reported when the 10 minutes are over, if the endpoint is still down. It is probed on a back-off (15 seconds,
  doubling to 5 minutes) with a real connection that takes a slot of the
  server's ceiling. It takes its traffic back only after 3 probes in a row
  succeeded across at least a minute. An endpoint that went down again within
  10 minutes of returning (a flap) must prove itself for longer: 2 more probes
  and another minute per flap, up to 4. A probe that fails restarts the count,
  so an endpoint that comes and goes is not brought back.
- **Load balance**: connections are spread over the healthy endpoints. A
  request goes to the endpoint furthest below its share, where the share is the
  endpoint's measured transfer speed per connection relative to the best one,
  lowered by its error rate; all endpoints weigh the same until measured. A
  down endpoint gets none until a probe succeeds, as above.

The server's connection ceiling, and a shared account's allowance, hold at
every moment, also while connections move between endpoints: a connection of
one endpoint is closed (and the provider has seen it hang up) before another
endpoint dials beyond the ceiling.

An article one endpoint reports missing (`430`, `423`, `411`, `451`) is not
asked again on another endpoint of the same server, because the endpoints are
the same account and the same spool. Turn on "The addresses hold different
articles" when they are separate stores, and a missing article is asked on the
others too.

**Tuning and the order.** The adaptive tuner measures, per endpoint, the
requests answered, the errors, the bytes and the transfer time (a connection's
speed while it transfers), the missing-article answers, and how often and how
long the endpoint was down. In both modes it may move an alternative to the
front of the order. It takes a sample every 5 minutes; an alternative
overtakes the preferred endpoint only when one of these holds in each of the
last 3 samples, which span at least 15 minutes:

| Rule      | Holds when                                                                                                                                                                                         |
| --------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Stability | the preferred endpoint went down, or was down for a fifth of the sample, while the alternative stayed up and answered 50 requests                                                                  |
| Errors    | both answered at least 50 requests and the preferred endpoint's error rate is at least 2 percentage points above the alternative's                                                                 |
| Speed     | both answered at least 50 requests, a connection to the alternative transferred at 1.25 times the speed of one to the preferred endpoint or more, with an error rate no more than 0.5 points above |

After a move the server's endpoints are left alone for 6 hours. Each move is
a tuning decision with the numbers behind it (requests, error rates, speeds,
downs), shown in the pane of a Usenet server on Sources and in Activity (`tuning.endpoint_order`),
and published on the event stream topic `tuner`. **Undo** restores the order
before the move and turns the server's switch "Let tuning reorder the
addresses" off, so the same move is not made again; the switch (default on) can
also be turned off up front, and `GET /api/v1/servers/{id}/endpoints/tuning`
and `POST /api/v1/servers/{id}/endpoints/tuning/undo` do the same through the
API. A down endpoint carries no traffic, so tuning judges it by its downs and
probes, not by speed.

The server statistics are saved every few seconds without waiting for the
disk to confirm the log, so a power failure can lose the last few seconds of
counts; they are not lost in a restart or a crash of Gonzo.

Server statistics, the replies a server gave, the job detail's per-server
view, the diagnostics bundle and the Prometheus metrics say which endpoint
served what: `GET /api/v1/servers/{id}/stats` has `endpoints` (state, data,
article answers, latency and replies per endpoint) and every reply carries its
`endpoint`. The metrics keep their per-server series and add the
`gonzo_server_endpoint_*` series with an `endpoint` label
([Metrics and logs](metrics.md)). Down and back transitions of an endpoint are
activity entries (`server.endpoint_down`, `server.endpoint_up`), one per
transition.

A server's retention (days, 0 = unknown or unlimited) decides order, it never
forbids a server: for an article whose NZB file is dated before a server's
retention, Gonzo asks the servers that reach it first and this one after
them. If no server's retention reaches the article, the servers are asked in
their normal order, because providers often keep articles longer than they
advertise. An NZB file without a date is never reordered.

A server can also be set to not be asked for articles past its retention
(Servers, the "Skip articles older than retention" option, off by default).
That server is then never asked for such an article, even when no other server
has it. A job whose files are all older than the retention of every eligible
server, each set this way, fails at once with the code `past_retention` and
requests nothing. A server without the option, a server without a retention
and a file without a date keep a job downloading as before.

A server can be **required** or **optional** (Servers, "When it is unreachable").
After the same three consecutive connection failures that mark any server down,
a required server pauses all downloads: the queue shows the reason, the SABnzbd
API reports the queue as Paused with a `pause_reason`, and downloads resume by
themselves when a probe reaches the server. An optional server is skipped for a
back-off that starts at one minute and doubles up to fifteen, and no article
waits for it; the pane of the server on Sources shows when it is asked again. A sole optional
server is never skipped. A SABnzbd import maps both switches (a server with both
set becomes required).

Entries that name the same **provider group** (Servers, "Provider group") are
one provider: an article one of them reported missing is not asked of the
others. Entries on one shared account are grouped already. The group is wider
than an account: one provider may have several accounts, each with its own
connection allowance, that all hold the same articles.

The propagation delay (Sources, Protocol settings, Usenet, minutes, 0 = off) holds a queued
job whose newest NZB file was posted less than that many minutes ago, so every
server has it before the download starts. The queue shows the job as waiting
for propagation with the time it starts, the SABnzbd API lists it as
`Propagating`, and the job starts by itself when the time comes, also after a
restart: the time is worked out from the post date stored with the job. A held
job does not block the jobs behind it, and the force priority or Force start
skips the delay. An NZB without file dates is never held.

Jobs downloaded at once (Settings, Downloads, 1 to 8, default 1;
`max_active_jobs` of `/api/v1/settings/downloads`) is how many jobs download at
once, in queue order. Only jobs that use connections count: a job whose workers
took no article for 3 seconds (every remaining article was already tried on its
servers, or waits for another server) is stalled and stops counting until it
takes one again, so there are always up to that many productive jobs, however
many are stalled. At most 16 jobs run at once, stalled ones included. One slow or stalled job never blocks the
queue whatever the number: when a server's connections sit idle for 3 seconds
because the running jobs have nothing left to fetch from it (every remaining
article was already tried there, or waits for another server), the next
queued job starts and uses them. That is how SABnzbd (`nzbqueue.py`,
`get_articles`, `top_only` off by default) and NZBGet (`QueueCoordinator.cpp`,
`GetNextArticle`) behave: both take the next article from the next job when
the top one has none for a free connection. The connection limits of every
server hold for all jobs together, the job ahead in the queue gets a freed
connection first (by priority, then start order), and a healthy job keeps all
connections busy, so a queue behind it does not start early. A speed limit, a pause
and a servers-down state never count as idle.

A protocol can have a cap of its own (`max_active_jobs_by_protocol` of
`/api/v1/settings/downloads`: a map of `nzb`, `http`, `remote`, `debrid` or
`torrent` to 1 to 8, where 0 or a missing protocol means no cap), so a flood of
torrents does not take every slot from the Usenet jobs. The caps come on top of
the number above: a job starts only when a slot is free and its protocol is
below its cap. A queued job whose protocol is at its cap waits and shows
`held_by` with the kind `protocol_full` and the params `protocol` and `limit`;
it takes no slot, so jobs of other protocols behind it keep starting, and the
order inside a protocol stays the queue order and priority. Lowering a cap never
stops a job that is running; it only holds new ones until the protocol is below
the cap again. A changed cap reaches the queue within a second.

Jobs that cannot complete (Sources, Protocol settings, Usenet, "Fail jobs that cannot
complete", on by default, the `fail_hopeless_jobs` field of
`/api/v1/settings/downloads`) are stopped early. When the articles missing on
every server (a 430, 423, 411 or 451 from each of them) lie in files that
PAR2 does not cover and number more than five, Gonzo stops downloading and
fails the job with `download.cannot_complete`, instead of fetching the rest.
Articles in files PAR2 covers are not counted here: they follow the recovery
block rule, which stops a job once more blocks are damaged than the NZB
offers. Errors, servers that are down and corrupt articles never count, only
the servers' own "not there" answers. The files downloaded so far stay for a
retry. This is SABnzbd's `fail_hopeless_jobs` (`nzb/object.py`,
`remove_article`, with `MAX_BAD_ARTICLES = 5`); the SABnzbd import carries the
switch over. Where SABnzbd compares a byte ratio against its
`req_completion_rate` (100.2 %), Gonzo uses its exact PAR2 coverage.

Each job records the bytes every server delivered for it, saved at the
download checkpoints. A job's cost is those bytes over the server's quota
times its block price; a monthly price is not attributed to a job. The
Statistics quota card names the most expensive job of the month and, when
fallback servers were asked for many articles a primary had failed (timeouts
or errors, not "missing"), suggests how to lower block use.

Connection counts configured per server are ceilings, not targets: adaptive
tuning decides the connections actually used and shows its decisions in the
Servers view.
A server begins at its ceiling: a download lasts seconds to minutes, and a start at 4
connections that doubled every 3 s spent the first seconds of it below the speed the server
allows. From there the tuner keeps the count where the goodput needs it: a count that does not
raise goodput is trimmed in small steps judged over 10 s windows, and a rising error rate lowers
it at once. A fallback server starts at 2 connections and is raised when the primaries lack
articles. Servers that were tuned before keep their saved value.

The pipeline depth of a new server is 8 requests per connection (set it per server; 1 turns
pipelining off). Bytes in flight are connections x depth x article size, so on a provider that is
not next door the depth, not the connection count, decides the speed. A server that does not take
pipelining is detected and Gonzo falls back to depth 1 for it by itself: when pipelined
connections are reset or closed with several requests outstanding, at three distinct moments
within 5 minutes, that address (hosts of one server can differ) runs at depth 1 and the
configured depth stays its ceiling. Those resets are not failures: the requests go back to the
queue without a try used, and nothing counts toward an address or server being down, error
replies or the tuner. The Usenet tab of Sources shows the depth in use per address with the reason, and
the configured depth is tried again after 24 hours. "Test connection" sends three harmless
commands at once and reports "Pipelining: supported (depth used: N)" or "not supported".

### Provider hours

Gonzo keeps, per server and UTC hour, the bytes delivered, the time the server was moving
them and the answers (delivered, not found, failed), for 8 weeks. From the last 4 weeks it learns
which weekday and hour a server is clearly worse at, in the schedule's time zone (a daylight-saving
change moves the hours with the clock). One occurrence of a weekday and hour with at least 50
articles answered is an observation. A weekday and hour is **marked** when it has at least 3
observations and, over them together and in at least 3 of them one by one, either the speed while
the server moved bytes was at most half of the server's typical speed (_slow_), or the share of
failed articles (errors other than "not found") was at least 5 points and twice above the typical
share (_failing_). The typical figures are the medians over the server's weekdays and hours with
at least 3 observations. With less than 21 days of history, or fewer than 6 such weekdays and hours,
nothing is marked and the page says there is not enough data.

The Usenet tab of Sources shows the map per server with the reason and numbers of every marked hour. A
server's mode is **off**, **suggest only** (the default) or **apply**. In apply, a marked hour
lowers the server's priority for new articles (it is asked after the other servers of its kind), or
holds it when "Hold this server in bad hours" is on. The change starts with the hour and ends when
the hour is over; each start and end is a tuning decision with its numbers, an activity entry
(`tuning.hour_lower`, `tuning.hour_hold`, `tuning.hour_restore`) and can be undone, which lifts
it at once and sets the server to suggest only. Nothing is changed when no other enabled server of
the same kind, not itself marked at that hour, could take over, and a held server is still asked
for any article every other server has reported missing. "Turn into a scheduler rule" adds a
`disable_server` rule for the marked hours to the schedule. The API is
`GET`/`PUT /api/v1/servers/{id}/hours`, `POST /api/v1/servers/{id}/hours/undo` and
`POST /api/v1/servers/{id}/hours/schedule-rule`; they are admin routes like the other server routes.

### Scheduler

The Scheduler page (`#/scheduler`) holds the rules that change speed and
pausing by time of day. A rule has a name, days, `from` and `until`, an action
(pause or resume downloads, limit the speed or run at full speed, pause or
resume post-processing), optional categories, a "let Force-priority jobs ignore
this rule" flag and an on/off switch. Times are read in the schedule's time
zone, including daylight saving. An `until` at or before `from` runs overnight.
A rule without `until` holds until the next rule for the same setting starts,
which is how rules saved before windows existed behave. Where rules for one
setting overlap, the one later in the list wins. "Pause schedule" switches every
rule off without deleting them.

One action is an event, not a setting: **Refresh password lists** fetches every
enabled password list source ([Password list sources](usage.md#password-list-sources))
at the rule's `from` time on its days, once. It takes no `until`, value or
categories, never changes pausing or speed, and a time that passed while Gonzo
was not running is not made up for (the sources also refresh on their own
interval). In the API it is the action `refresh_passwords`.

A bandwidth rule sets the global limit, or with a **target** (GONZBD-251) one of the other limits of the
[speed limits](#speed-limits): `usenet`, `direct` (web files, remote files and debrid together), `http` (web files), `remote`
(remote files), `debrid`, `torrent` (the BitTorrent download) or `torrent_up` (the BitTorrent upload), each
in bytes per second. A rule for a target
takes no percent and no categories, never changes another limit, and the limit goes back to none when the
window of its last rule ends. Each target is a setting of its own (`bandwidth.usenet`, `bandwidth.direct`, `bandwidth.http`,
`bandwidth.remote`, `bandwidth.debrid`, `bandwidth.torrent`, `bandwidth.torrent_up` in `overrides`), so a manual change of one does not end the
rule of another. The action **Alternative speeds** (`alt_speed`) switches the alternative speeds on for its
window and off when no such rule holds any more; it takes no value, percent or categories, and the
alternative value of each limit is set under Settings, Downloads. The week grid shows the global limit; the
rules for a target and for the alternative speeds are in the rule list. Vacation mode turns them back to no
limit and the alternative speeds off, but only where one of these rules has held them. Tests:
`TestScheduleProtocolLimit`, `TestScheduleBandwidthTargetNewProtocols`.

A pause or resume rule can take a **target** too (GONZBD-321): one protocol, `nzb` (Usenet), `http`, `remote`, `debrid` or
`torrent`. While the window of a pause rule is open only that protocol is paused, as if you had paused it from the top
bar, and the others run on; when the window ends the protocol resumes. It takes no categories, and no other action takes
a target. A rule never undoes a pause of yours: a protocol you paused by hand before the window stays paused after it,
and a rule that finds the protocol paused does not take it over. What you do by hand wins until the next boundary of the
rules: resume the protocol during the window and it stays resumed, pause it again and the pause is yours and outlives the
window. A resume rule with a target likewise lifts only a pause a rule set. The global pause is separate and still wins.
Where rules for one protocol overlap the one later in the list wins, like for the other settings, and the effective week
lists the rule that lost. The week grid still shows the global state; the protocol rules are listed with their target
beside it. Tests: `TestRuleTargetPauseResume`, `TestScheduledProtocolPause`, `TestRuleOverlapWithTargets`.

The action **Pause seeding** (`pause_seeding`, GONZBD-322) stops uploading for the window of the rule and lets it go on
at the end, as the pause of seeding in the top bar does ([Seeding](usage.md#seeding-finished-torrents)). It needs an `until` and takes no value,
percent, target or categories, and downloads are not affected. The seed time of a torrent leaves the window out, like any
pause of seeding, so the goal is not reached while uploading was stopped. A rule never undoes a pause of yours: if you
paused seeding by hand before the window it stays paused after it, and if you resume or pause it by hand inside the
window that holds until the next boundary of the rules (a pause by hand is yours from then on). The week grid shows the
state of the downloads; the hours of the pause are listed with it. Tests: `TestPauseSeedingRule`,
`TestPauseSeedingRuleKeepsManualPause`, `TestPauseSeedingWindowNotCounted`.

What holds a setting, highest first:

1. A manual change (top bar, Downloads page, API, SABnzbd API). It holds until the
   next time a rule for that setting starts or ends.
2. A timed pause or limit (`pause_until`, `limit_until` on `PUT /api/v1/status`).
   Rule boundaries do not lift it. When it ends, the rule in force for that
   setting takes over again.
3. The rule in force.

Vacation mode (below) sits between the manual change and the rest: it outranks
timed changes and rules, a manual pause made while it runs still wins.

`GET /api/v1/schedules/effective` returns the resolved week, the rule in force
now and the next change; `GET /api/v1/status` reports `limit_source: "rule"`
while a rule set the limit. The `schedule` event topic reports rules starting
and ending.

#### Rules for categories

A rule with categories holds for the jobs of those categories only (names are
matched without regard to case; `*` is the default category):

- A pause rule holds back the queued and running jobs of those categories.
  Other categories keep downloading. A running job that is held gives up its
  download slot, so the jobs of other categories are not starved; it takes a
  slot again when the pause ends. The queue names the rule that holds a job.
- A bandwidth rule caps the combined speed of the jobs of its categories. The
  global limit still applies to everything, and jobs of other categories share
  what is left of it.
- A post-processing pause holds back repair and extraction for those categories.

For one category and one setting the rule later in the list wins, so a resume
rule for the category ends a pause rule for it. A rule without `until` holds
until a later rule for the same setting starts for one of its categories. A
manual change of the setting, a timed change and vacation mode outrank category
rules like they outrank global ones. The week grid keeps showing the global
state; an hour in which a category rule holds carries a dot, and the rule in
force and the next change name the categories.

"Let Force-priority jobs ignore this rule" only matters for a pause rule:
forced jobs run through a pause, and with the box cleared
`POST /api/v1/jobs/{id}/force` answers 409 (`schedule_rule`) while that rule is
in force, for a rule with categories for jobs of those categories.

#### Overrides

The Overrides card of the Scheduler page holds three switches, read and
written with `GET` and `PUT /api/v1/schedule/overrides` (writes need an
administrator):

- **Vacation mode** runs everything at full speed, day and night, until the end
  of a chosen day in the schedule's time zone (at most 366 days ahead). It
  overrides every timed and rule-based pause and limit, rules for categories
  included. A manual pause made during vacation mode still wins. When the day
  has passed it switches itself off, records an entry in Activity and
  the rules take over again.
- **Pause when disk is below** is a free-space threshold (0 or an empty box is
  off). It is the same setting as **Pause intake below** in Settings, Storage:
  a change in either shows in the other, there is no second value
  ([Storage settings](#storage-settings)). Before each job starts, the
  incomplete and the complete folder are checked; while either has less free
  space than the threshold no new job starts. The waiting jobs show the reason
  in the queue and Activity records when the hold starts and ends. Jobs
  that are already running are not stopped by it, they wait in
  `waiting_for_space` when the incomplete folder is below the threshold and go
  on when space returns. A forced job runs down to the hard floor, a quarter of
  the threshold.
- **Lower worker priority while you use the NAS** gives repair and extraction
  children that start inside a window of the day a nice value (default 15, from
  08:00 to 23:00, off until switched on). The window is read in the schedule's
  time zone, and a child keeps the value it started with. The nice value is
  never lower than `worker_nice`. Nice value and hours can be changed through
  the API (`worker_priority` in the overrides).

Both the vacation date and the threshold are checked when saved: a 400 names
the field, for example `vacation.until`.

### Password list sources

Settings, Post-processing holds the sources of archive passwords
([Using Gonzo](usage.md#password-list-sources)). Their bounds and where they
are kept:

| What                        | Value                                                                                                                                  |
| --------------------------- | -------------------------------------------------------------------------------------------------------------------------------------- |
| Sources                     | At most 20, each an https address or a file in the config folder (`GONZO_STATE_DIR`, `/config` in the container)                       |
| Size of one list            | At most 1 MiB and 10,000 passwords of up to 256 characters; plain UTF-8 text, one per line, `#` comments and blank lines ignored       |
| Refresh interval            | Hourly, every 6 hours, daily or weekly, checked every minute; "Refresh now", the Scheduler action and the API refresh at any time      |
| Passwords tried per archive | One limit for all lists (Post-processing, default 10, at most 100); the hand-kept list is tried first, then the subscribed lists       |
| Retry after a refresh       | Off by default; retries once the jobs that failed with `unpack.encrypted` or `unpack.password_missing` in the last 7 days              |
| Storage                     | The address, the header value, the fetched passwords and the passwords that opened an archive are secrets: redacted, sealed in backups |

The API is under `/api/v1/settings/postprocess/password-sources` (admin only).

### Storage settings

Settings, Storage holds the settings below, read and written with `GET` and
`PUT /api/v1/storage/settings` (writes need an administrator). The environment
(`GONZO_INCOMPLETE_DIR`, `GONZO_COMPLETE_DIR`, `GONZO_MIN_FREE_INCOMPLETE`,
`GONZO_MIN_FREE_COMPLETE`) gives the initial values; the first save stores them
all and from then on the stored values win. Each folder is checked when saved.

- **Incomplete folder and complete folder.** A folder that changes must be an
  absolute path without `..`, must exist and be writable (a probe file proves
  it, which also catches a read-only mount), and the two must be separate
  folders, neither inside the other. With a read-only root filesystem both
  folders must be on mounted volumes. The change applies at once: **new jobs
  use the new folders, jobs that are running keep the folder their files are
  in.** Gonzo never moves or deletes a running job's files because the setting
  changed: the earlier incomplete folder is remembered (up to eight), a job
  whose directory is in it keeps using it until it is published, and the
  orphan scan looks in it too without counting a job's directory as an orphan.
  Output is published into the complete folder as it is when publishing
  starts; categories keep their folders relative to it.
- **Pause intake below.** The free space, as a size (`20 GB`) or a share of the
  volume (`8%`), under which intake pauses on the incomplete folder: new jobs
  wait, jobs that run go to `waiting_for_space` and nothing fails or is deleted.
  When both a size and a share are stored, the larger applies. This is the same
  value as the scheduler's "Pause when disk is below" (`low_disk.min_free_bytes`
  of `/api/v1/schedule/overrides`): writing either writes the one stored
  threshold, a size written by the scheduler clears the share. An install that
  had two different values before takes the larger.
  While intake is paused the queue shows the disk-full panel with **Resume
  anyway** (intake goes on down to the hard floor, a quarter of the threshold,
  until free space is above the threshold again), **Clean N GB of orphans**
  (lists the files no job owns, removes them only after you confirm) and
  **Change threshold**.
- **Reserve for extraction.** The factor (1 to 10, default 1.1) multiplied by
  the archive size when the unpacked size is not known, for the space an
  extraction is admitted against and for the forecast.
- **Clean up orphaned files.** A scan, once a week, for files no job owns (see
  `POST /api/v1/storage/cleanup`). It records what it found and writes an
  activity entry. With "Remove what the scan finds without asking"
  (`orphan_cleanup`) it also removes them; only entries no job owns are ever
  removed, a job's directory is never touched, failed jobs included.
- **Warn about output nobody imported.** Minutes a finished download's output
  folder may stay in place before the job is marked **Not imported**
  (`unimported_after_minutes`, 0 to 43200, default 120, 0 is off). The check is a
  periodic look at whether the folder exists, in batches, for jobs another app
  added through the SABnzbd API in a category an API key named within the last
  7 days; it never deletes or moves anything. `GET /api/v1/storage` reports the
  total (`unimported`), History filters with `not_imported=true`. See
  [Output nobody imported](usage.md#output-nobody-imported).
- **File ownership.** Owner (`uid:gid`) and mode (`0664`) for published files,
  applied to the output before it is published, so it never appears with the
  wrong ones. Directories get the mode plus execute wherever read is set;
  symbolic links are never followed. The mode always applies. The owner
  applies only when Gonzo may change owners: running as root or holding
  `CAP_CHOWN` (`docker run --cap-add CHOWN`). Gonzo drops root at start, so
  without the capability the owner is stored, not applied, and says so: the
  pane and the `PUT` reply (`warnings`) name it and the log notes it. Use
  `--user` with the owner you want, or the capability.
