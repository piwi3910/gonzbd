<p align="center"><img src="gonzbd-logo-square.png" alt="gonzbd logo" width="120"></p>

# gonzbd

[![ci](https://github.com/piwi3910/gonzbd/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/piwi3910/gonzbd/actions/workflows/ci.yml?query=branch%3Amain)
[![Sonarr/Radarr](https://github.com/piwi3910/gonzbd/actions/workflows/arr.yml/badge.svg?branch=main)](https://github.com/piwi3910/gonzbd/actions/workflows/arr.yml?query=branch%3Amain)
[![fault suite](https://github.com/piwi3910/gonzbd/actions/workflows/fault.yml/badge.svg?branch=main)](https://github.com/piwi3910/gonzbd/actions/workflows/fault.yml?query=branch%3Amain)
[![docs](https://github.com/piwi3910/gonzbd/actions/workflows/docs.yml/badge.svg?branch=main)](https://piwi3910.github.io/gonzbd/)
[![release](https://img.shields.io/github/v/release/piwi3910/gonzbd?sort=semver)](https://github.com/piwi3910/gonzbd/releases/latest)
[![release date](https://img.shields.io/github/release-date/piwi3910/gonzbd)](https://github.com/piwi3910/gonzbd/releases/latest)
[![container](https://img.shields.io/badge/container-ghcr.io%2Fpiwi3910%2Fgonzbd-2496ED?logo=docker&logoColor=white)](https://github.com/piwi3910/gonzbd/pkgs/container/gonzbd)
[![platforms](https://img.shields.io/badge/platforms-linux%2Famd64%20%7C%20linux%2Farm64-informational)](docs/install-docker.md)
[![Go version](https://img.shields.io/github/go-mod/go-version/piwi3910/gonzbd)](go.mod)
[![Go Report Card](https://goreportcard.com/badge/github.com/piwi3910/gonzbd)](https://goreportcard.com/report/github.com/piwi3910/gonzbd)
[![last commit](https://img.shields.io/github/last-commit/piwi3910/gonzbd/main)](https://github.com/piwi3910/gonzbd/commits/main)
[![Licence: Apache-2.0](https://img.shields.io/badge/licence-Apache--2.0-blue.svg)](LICENSE)

**gonzbd is a self-hosted Usenet downloader** with a web interface and a
SABnzbd-compatible API. It downloads NZBs from your Usenet providers, verifies
and repairs them with PAR2, extracts the archives and hands the result to the
tools that asked for it, such as Sonarr and Radarr.

Documentation: **<https://piwi3910.github.io/gonzbd/>**

## Quick start

```sh
docker compose -f deploy/docker-compose.yml up -d --wait
```

Open `http://localhost:8080`, create the admin account, add a Usenet server,
then add gonzbd to Sonarr or Radarr as a **SABnzbd** download client
([guide](docs/sonarr-radarr.md)). More ways to run it are under
[Deployment options](#deployment-options).

## Why it exists

SABnzbd is the download client most Sonarr and Radarr setups use. gonzbd is a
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
- **Adaptive.** The connection counts you configure are ceilings; gonzbd tunes
  actual usage per provider and shows what it changed.

## Drop-in replacement for SABnzbd

gonzbd implements the SABnzbd API at `/api` and `/sabnzbd/api`, so anything
that can use SABnzbd as a download client can use gonzbd: add a **SABnzbd**
download client, enter gonzbd's host and port and its API key, and pick the
category. No plugin is needed.

## Two public APIs

Both APIs are public and supported. The SABnzbd-compatible API stays a
compatibility layer, shaped by SABnzbd and the apps that use it. gonzbd's own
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
- Provider hours: gonzbd learns at which hours a provider is slow or failing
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
- Search of your Newznab indexers, with a Prowlarr sync or search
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

- Dashboard, queue, history (search, CSV export, retention), job detail with
  per-server figures and an explanation of the job's state, statistics, a
  command menu and keyboard shortcuts, light and dark themes.
- Live updates over server-sent events, aggregated rather than per article.
- English and Dutch ([Translations](docs/translations.md)); an installable
  phone app with a share target (share-to-gonzbd) ([Mobile](docs/mobile.md)) and a browser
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

These are measurements, not general claims. In a benchmark of gonzbd, SABnzbd
5.1.3 and NZBGet 26.3 on the same machine (an 8-core ARM64 node with eMMC
storage, run on 2026-12-16 at commit `281f741`), against a synthetic local
NNTP provider and a generated corpus (not real Usenet providers), with the
same settings, three runs each and equivalent post-processing, gonzbd took
less time than both other clients in 12 of 13 scenarios and longer than
SABnzbd in one. Median wall time in seconds:

| Scenario                               | gonzbd | SABnzbd | NZBGet |
| -------------------------------------- | -----: | ------: | -----: |
| Healthy download (10 files, 2 GiB)     |    2.8 |     4.1 |    4.8 |
| One large file (4 GiB)                 |    5.4 |     7.8 |    8.4 |
| Many small files (2000 files)          |    1.1 |     5.3 |   12.4 |
| Missing articles, fallback server      |    1.7 |     2.7 |    3.1 |
| PAR2 repair                            |    4.0 |     6.5 |    5.5 |
| RAR extraction                         |    1.6 |     3.0 |    2.9 |
| Obfuscated RAR extraction              |    2.0 |     3.1 |    3.1 |
| Two providers                          |    2.8 |     4.3 |    4.9 |
| High latency (80 ms per response)      |    4.1 |     6.5 |    7.6 |
| Slow storage (50 MBps writes)          |   21.1 |    19.1 |   22.3 |
| Constrained container (1 CPU, 512 MiB) |    2.9 |     4.0 |    7.9 |
| Download while post-processing         |    1.9 |     3.2 |    4.0 |
| Large queue with restarts (60 jobs)    |   16.9 |    20.0 |  105.3 |

On the healthy download, gonzbd's median output rate was 773 MB/s against 525
(SABnzbd) and 451 (NZBGet), with 5.9, 7.0 and 12.1 CPU seconds and peak
anonymous memory of 25, 118 and 5 MiB. The provider, the clients and the
meter shared one machine, the data directories were on tmpfs (except in the
slow-storage scenario), the machine was not idle, and disk-bound numbers on
that node are noisy. The numbers cannot be turned into a statement about
real-world download speed. All scenarios, the spread of the runs, the method
and the raw files are in the
[benchmark report](docs/benchmarks/README.md); a second set measured on a ZFS
pool of hard disks is in [docs/benchmarks/real-storage.md](docs/benchmarks/real-storage.md).

## Deployment options

The release image is `ghcr.io/piwi3910/gonzbd` for linux/amd64 and
linux/arm64. `latest` follows the newest release; pin a version tag such as
`v0.1.0` to keep a setup from changing by itself.

The quick start uses the Compose file in the repository. To build the image yourself instead:

```sh
docker build -t gonzbd:local .
GONZBD_IMAGE=gonzbd:local docker compose -f deploy/docker-compose.yml up -d --wait
```

Other ways to run it: [Docker](docs/install-docker.md),
[Kubernetes](docs/install-kubernetes.md) (manifests in
[`deploy/kubernetes/`](deploy/kubernetes)) and a
[standalone binary](docs/install-standalone.md) with a systemd unit.

## Documentation

The site at <https://piwi3910.github.io/gonzbd/> covers getting started,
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
make build   # bin/gonzbd
make test    # go test -race ./... and the frontend tests
make lint
```

## Licence and third-party notices

gonzbd is licensed under the [Apache License 2.0](LICENSE); see
[NOTICE](NOTICE). The licences of every bundled third-party component are in
[THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md), which the container image
also carries at `/usr/share/doc/gonzbd/THIRD_PARTY_NOTICES.md`.
