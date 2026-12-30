<p align="center"><img src="gonzo-logo-square.png" alt="Gonzo logo" width="120"></p>

# Gonzo

[![ci](https://github.com/piwi3910/gonzo/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/piwi3910/gonzo/actions/workflows/ci.yml?query=branch%3Amain)
[![Sonarr/Radarr](https://github.com/piwi3910/gonzo/actions/workflows/arr.yml/badge.svg?branch=main)](https://github.com/piwi3910/gonzo/actions/workflows/arr.yml?query=branch%3Amain)
[![fault suite](https://github.com/piwi3910/gonzo/actions/workflows/fault.yml/badge.svg?branch=main)](https://github.com/piwi3910/gonzo/actions/workflows/fault.yml?query=branch%3Amain)
[![docs](https://github.com/piwi3910/gonzo/actions/workflows/docs.yml/badge.svg?branch=main)](https://piwi3910.github.io/gonzo/)
[![release](https://img.shields.io/github/v/release/piwi3910/gonzo?sort=semver)](https://github.com/piwi3910/gonzo/releases/latest)
[![release date](https://img.shields.io/github/release-date/piwi3910/gonzo)](https://github.com/piwi3910/gonzo/releases/latest)
[![container](https://img.shields.io/badge/container-ghcr.io%2Fpiwi3910%2Fgonzo-2496ED?logo=docker&logoColor=white)](https://github.com/piwi3910/gonzo/pkgs/container/gonzo)
[![platforms](https://img.shields.io/badge/platforms-linux%2Famd64%20%7C%20linux%2Farm64-informational)](docs/install-docker.md)
[![Go version](https://img.shields.io/github/go-mod/go-version/piwi3910/gonzo)](go.mod)
[![last commit](https://img.shields.io/github/last-commit/piwi3910/gonzo/main)](https://github.com/piwi3910/gonzo/commits/main)
[![Licence: Apache-2.0](https://img.shields.io/badge/licence-Apache--2.0-blue.svg)](LICENSE)

**Gonzo is a self-hosted multi-protocol downloader, Usenet first**, with a web
interface and a SABnzbd-compatible API. It downloads NZBs from your Usenet
providers, verifies and repairs them with PAR2, extracts the archives and hands
the result to the tools that asked for it, such as Sonarr and Radarr. Besides
Usenet it downloads over HTTP(S) and Metalink, from remote files (FTP, FTPS,
SFTP, WebDAV, S3), through debrid services and with BitTorrent.

Documentation: **<https://piwi3910.github.io/gonzo/>**. Moving an existing install to this version: [Upgrading to Gonzo](docs/upgrading-to-gonzo.md).

## Quick start

```sh
docker compose -f deploy/docker-compose.yml up -d --wait
```

Open `http://localhost:8080`, create the admin account, add a Usenet server,
then add Gonzo to Sonarr or Radarr as a **SABnzbd** download client
([guide](docs/sonarr-radarr.md)). More ways to run it are under
[Deployment options](#deployment-options).

## Protocols

Usenet is first and unchanged: the NNTP engine, PAR2, extraction and the
SABnzbd-compatible API. The others use the same queue, post-processing and
history ([overview](docs/protocols/index.md)).

- [Usenet](docs/protocols/usenet.md): NZBs from your providers, for Sonarr and Radarr.
- [HTTP(S) and Metalink](docs/protocols/http.md): direct HTTP(S) downloads with resume and checksums, and Metalink with mirrors.
- [Remote files](docs/protocols/remote-files.md): FTP, FTPS, SFTP, WebDAV and S3 sources, with a watched folder.
- [Debrid services](docs/protocols/debrid.md): Real-Debrid, AllDebrid, Premiumize and TorBox.
- [BitTorrent](docs/protocols/bittorrent.md): torrent downloads and seeding in Gonzo, a qBittorrent-compatible API for Sonarr, Radarr and Prowlarr, and a [network kill switch](docs/torrents-network.md).

What you download or share over BitTorrent or a debrid service is your
responsibility. The benchmarks below cover Usenet only.

## Why it exists

SABnzbd is the download client most Sonarr and Radarr setups use. Gonzo is a
modern replacement for that role, built around a few constraints:

- **One container, one process.** A single Go binary serves the React web
  interface and the APIs. State is one SQLite database. There is no external
  database, no message bus and no Node.js at runtime.
- **Everything built in.** PAR2 repair and RAR, ZIP, 7z and tar extraction are
  part of the binary and run in supervised worker processes: no external
  `par2`, `unrar`, `7z` or `unzip` to install or keep in sync.
- **Safe by construction.** It survives crashes and restarts, publishes output
  only after validation, runs as non-root with a read-only root filesystem and
  keeps credentials out of logs.
- **Adaptive.** The connection counts you configure are ceilings; Gonzo tunes
  actual usage per provider and shows what it changed.

## Drop-in replacement for SABnzbd

Gonzo implements the SABnzbd API at `/api` and `/sabnzbd/api`, so anything
that can use SABnzbd as a download client can use Gonzo: add a **SABnzbd**
download client, enter Gonzo's host and port and its API key, and pick the
category. No plugin is needed.

## Two public APIs

Both APIs are public and supported. The SABnzbd-compatible API stays a
compatibility layer, shaped by SABnzbd and the apps that use it. Gonzo's own
native API (`/api/v1`, described in [api/openapi.yaml](api/openapi.yaml))
covers everything the web interface does, including features SABnzbd does not
have. Scripts and tools call it with a personal API token or a per-app key, with
a documented versioning and deprecation policy and a per-credential rate limit.
See [the API docs](docs/api.md) and the [API reference](docs/api-reference.md).

- **Supported modes:** `version`, `auth`, `translate`, `get_config`,
  `get_cats`, `fullstatus`, `server_stats`, `warnings`, `addfile`,
  `addlocalfile`, `addurl`, `addid`, `change_cat`, `queue` (list, delete,
  pause, resume, priority, purge), `history` (list, delete,
  `mark_as_completed`), `pause`, `resume`, `switch`, `retry` and `rss_now`.
  Output is JSON, or XML with `output=xml`.
- **Validated** against real Sonarr v4 and Radarr v5 in CI (see the
  [compatibility matrix](docs/compatibility-matrix.md) for the versions and
  the modes they used). It is a compatibility layer, not full parity: other
  modes (scripts, sorting, ...) answer `not implemented`; `rss_now` fetches
  every RSS feed.
  The full inventory is in [docs/compatibility.md](docs/compatibility.md#6-sabnzbd-api-internalsabapi).
- **Two keys**, as in SABnzbd: a main key and an NZB-only key that can only add
  jobs. Per-app keys with scopes are available too.
- **Migrating:** import a SABnzbd configuration (servers, credentials, API
  keys, categories, paths) with a preview before anything is applied and a
  rollback copy. It never imports the queue, partial downloads or history, and
  never runs imported scripts ([guide](docs/sabnzbd-migration.md)).

## Features

**Downloading**

- Multiple providers with priorities, fallback for missing articles, TLS,
  per-server connection ceilings and shared allowances for entries on one
  account. A server can have alternative addresses (other hosts or ports for
  the same account) used for failover or load balancing within one connection
  limit.
- Provider hours: Gonzo learns at which hours a provider is slow or failing
  and can lower its priority then (suggest-only by default).
- Adaptive tuning of connections and pipelining per provider, with an undo.
- Speed limit presets, a scheduler (pause, limit, per category) with
  overrides, and per-server quota forecasts.
- Add jobs by upload, URL, paste, a watched folder, RSS feeds or the API;
  duplicate detection and a pre-download health check.
- A propagation delay that holds back very new posts until every server has
  them, and a per-server option to skip articles past the server's retention.
- RSS feeds with ordered accept, reject and require rules, a preview of what
  every rule does and an import of the feeds and filters of a SABnzbd
  configuration ([RSS feeds](docs/rss.md)).
- Speeds shown and typed in bytes or bits, as you choose per user.
- Discover: search of your Newznab indexers, with a Prowlarr sync or search
  ([Indexers](docs/indexers.md)).

**Post-processing**

- PAR2 verify and repair, and extraction of RAR, ZIP, 7z (multi-volume,
  AES-encrypted) and tar, tar.gz and tar.xz archives (multi-volume, nested,
  password-protected), direct unpack while downloading and cleanup, in
  supervised worker processes. Archive paths are guarded against traversal and
  symlink writes ([formats](docs/archive-formats.md)).
- Renaming of obfuscated files without PAR2 data, from the archive headers, the
  NZB subject and the file type, and removal of sample and proof files.
- A password list tried on encrypted archives, unwanted extensions (block or
  allow, checked before and after extraction) and a choice of what happens
  when no password opens an archive: continue, pause or fail.
- Per-category destination, priority and post-processing level.
- Free-space floors: work waits instead of failing; output is published
  atomically.

**Interface**

- Overview, downloads, history (search, CSV export, retention), job detail with
  per-server figures and an explanation of the job's state, statistics, a
  command menu and keyboard shortcuts, light and dark themes.
- Live updates over server-sent events, aggregated rather than per article.
- Thirteen interface languages ([Translations](docs/translations.md)); an installable
  phone app with a share target (share-to-gonzo) ([Mobile](docs/mobile.md)) and a browser
  extension ([Browser extension](docs/browser-extension.md)).
- Play media while it downloads ([Streaming](docs/streaming.md)), a read-only
  MCP server for assistants ([MCP](docs/mcp.md)), MQTT and Home Assistant
  ([MQTT and widgets](docs/mqtt-widgets.md)) and signed plugins
  ([Plugins](docs/plugins.md)).

**Operations**

- Crash recovery from checkpoints; graceful shutdown that leaves no orphan
  processes.
- Backup and restore (CLI and UI) with an encrypted secrets part.
- Prometheus metrics, a Grafana dashboard, structured redacted logs, a
  diagnostics view with a support bundle and a built-in benchmark.
- Outbound notifications through 26 kinds of channel (chat, push, email, Home
  Assistant and Kodi messages, and Apprise) and web push, with a notification
  log of every event and delivery and a resend for failed ones
  ([Notifications](docs/notifications.md)). Ready-made 3rd-party integrations
  (Sonarr, Radarr, Lidarr, Readarr, Plex, Jellyfin, Emby, Kodi, Home Assistant,
  custom webhooks) run actions on triggers
  ([Integrations](docs/integrations.md)).
- Settings panes for API access (keys, per-app keys, path mapping), 3rd-party integrations,
  Phone and desktop app and Metrics.

**Security**

- Admin, user and viewer roles (a user owns its jobs, with download
  allowances (quotas) and a fair order between users), passwords, TOTP, passkeys,
  kiosk tokens, API keys with scopes, rate-limited sign-in, trusted-proxy
  handling behind a reverse proxy ([Reverse proxy](docs/reverse-proxy.md)).

**Deployment**

- Docker (linux/amd64 and linux/arm64), Kubernetes manifests, or a binary you
  build yourself. See below.

## Performance

These are measurements, not general claims. In a benchmark of Gonzo at commit
478ea93 (code-identical to release 0.17.0: the release commit only changed the
changelog and the version pins),
SABnzbd 5.1.3 and NZBGet 26.3 on one TrueNAS SCALE server (amd64, Xeon
W-1250, data directories on a ZFS RAIDZ2 pool of twelve hard disks), against a
synthetic local NNTP provider and a generated corpus (not real Usenet
providers), with the same settings, three runs each and equivalent
post-processing, Gonzo had the lowest median time until the data was on disk
in ten of 16 scenarios and SABnzbd in six, but in six of the ten the
ranges of the runs overlap with SABnzbd's. Median durable seconds:

| Scenario                          | Gonzo | SABnzbd | NZBGet |
| --------------------------------- | ----: | ------: | -----: |
| Healthy download (2 GiB)          |  14.8 |    13.1 |   17.3 |
| One large file (4 GiB)            |   9.9 |    13.4 |   15.4 |
| Many small files (2000 files)     |   1.3 |     5.5 |  139.2 |
| Missing articles, fallback server |   8.4 |     3.9 |    7.7 |
| PAR2 repair                       |   4.8 |     5.4 |   10.5 |
| PAR2 repair, heavy damage         |   8.2 |     8.9 |   13.0 |
| PAR2 verify                       |   6.6 |     4.4 |    8.8 |
| RAR extraction                    |   3.5 |     4.9 |    9.0 |
| ZIP extraction                    |   5.8 |     5.6 | failed |
| High latency (80 ms per response) |   4.6 |     7.5 |   13.8 |
| Large queue with restarts         |  16.8 |    31.0 |  135.7 |

The table shows eleven of the 16 scenarios; the rest, with the minimum and
maximum of every run, are in the
[benchmark report](docs/benchmarks/README.md). Run-to-run spread on this server
is large (the healthy runs of Gonzo and SABnzbd together went from 6.6 to 17 s), so
a difference counts only where the three runs of two clients do not overlap.
Gonzo is ahead of SABnzbd beyond the spread in four scenarios (high latency,
many small files, RAR extraction and the large queue with restarts) and behind
it beyond the spread in one, 7z extraction (6.0 s against 3.6 s). Missing
articles with a fallback server (8.4 s against 3.9 s) is also a loss: the ranges
overlap by 0.13 s, but two of Gonzo's three runs are slower than all of
SABnzbd's. In the other eleven the ranges overlap, which makes them ties.
Against its own results at unreleased main commit 2b7092e on the same server
it was faster beyond the spread in four scenarios and slower in two. The large
queue with restarts (24.3 to 16.8 s) is the one clear improvement; it fits the
batching writer and the batched activity rows, but the benchmark does not
isolate them. The other three are narrow (under a second). The healthy download
(7.7 to 14.8 s) was measured first, on the busiest stretch of the host, and
SABnzbd and NZBGet were slower there too, so it is not read as a change in
Gonzo and not ruled out; PAR2 repair is beyond the spread by 0.04 s only. Only
the beyond-the-spread rows count as a change; the
[performance page](docs/performance.md) lists them. Gonzo writes the data
while it receives it, so its receive phase is longer than SABnzbd's on these
disks in the larger scenarios, while SABnzbd reports done before its data is on
disk, which is why the durable time is the one compared. In the healthy
download Gonzo's peak anonymous memory was 38 MiB against 98 (SABnzbd) and 5
(NZBGet), with 4.3, 4.5 and 10.4 CPU seconds
([report](docs/benchmarks/README.md)). The numbers cannot be turned into a
statement about real-world download speed. Earlier sets from an arm64 board
with a tmpfs are kept as history and are not comparable
([history](docs/benchmarks/arm64-emmc-history.md)).

## Deployment options

The release image is `ghcr.io/piwi3910/gonzo` for linux/amd64 and
linux/arm64. `latest` follows the newest release; pin a version tag such as
`v0.22.1` to keep a setup from changing by itself.

The quick start uses the Compose file in the repository. To build the image yourself instead:

```sh
docker build -t gonzo:local .
GONZO_IMAGE=gonzo:local docker compose -f deploy/docker-compose.yml up -d --wait
```

Other ways to run it: [Docker](docs/install-docker.md),
[Kubernetes](docs/install-kubernetes.md) (manifests in
[`deploy/kubernetes/`](deploy/kubernetes)) and a
[standalone binary](docs/install-standalone.md) with a systemd unit.

## Documentation

The site at <https://piwi3910.github.io/gonzo/> covers getting started,
installation (standalone, Docker, Kubernetes), configuration, usage, the
SABnzbd and native APIs, SABnzbd migration, operations (backup, upgrades,
metrics, troubleshooting), security, architecture and contributing. The
sources are in [docs/](docs/).

## Roadmap

Planned work is tracked as milestones in the project backlog; nothing there is
a promise of a feature or a date. Features that are not merged are not listed
above.

## Develop

cgo is required (a C and C++ toolchain). See [AGENTS.md](AGENTS.md) for the
layout and constraints and [docs/contributing.md](docs/contributing.md).

```sh
make web     # build the frontend into internal/web/dist
make build   # bin/gonzod
make test    # go test -race ./... and the frontend tests
make lint
```

## Licence and third-party notices

Gonzo is licensed under the [Apache License 2.0](LICENSE); see
[NOTICE](NOTICE). The licences of every bundled third-party component are in
[THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md), which the container image
also carries at `/usr/share/doc/gonzo/THIRD_PARTY_NOTICES.md`.

IP geolocation uses the free IP to Country Lite database by [DB-IP](https://db-ip.com), licensed under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) (IP Geolocation by DB-IP, https://db-ip.com).
