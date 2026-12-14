# gonzbd

[![ci](https://github.com/piwi3910/gonzbd/actions/workflows/ci.yml/badge.svg)](https://github.com/piwi3910/gonzbd/actions/workflows/ci.yml)

A self-hosted Usenet downloader: Go backend, React web UI, one Docker
container, one process, SQLite for state. It is built to replace SABnzbd as
the download client for Sonarr and Radarr.

Status: in development. `gonzbd-spec.md` is the original product spec; the
backlog and decisions are tracked in the project's Orbit backlog (see
`AGENTS.md`).

## Quick start

```sh
docker build -t gonzbd:local .
docker compose -f deploy/docker-compose.yml up -d --wait
```

Open `http://localhost:8080`, create the admin account, add a Usenet server,
then connect Sonarr/Radarr as a **SABnzbd** download client
([guide](docs/sonarr-radarr.md)). The compose file, its variables, volumes,
health check and the tested upgrade, backup and restore commands are in
[docs/operations.md](docs/operations.md).

## What it does

- Downloads NZBs from one or more Usenet providers, with adaptive connection
  tuning per provider, bandwidth limits and schedules.
- Verifies and repairs with PAR2 and extracts RAR, ZIP, 7z and tar (tar.gz, tar.xz) archives itself, in
  supervised worker processes (no external `unrar`, `par2` or `7z`).
- Exposes the part of the SABnzbd API that Sonarr v4 and Radarr v5 use,
  validated against real Sonarr and Radarr
  ([compatibility matrix](docs/compatibility-matrix.md)).
- Imports a SABnzbd configuration (servers, keys, categories, paths), never
  the queue or history.
- Recovers from crashes: jobs resume from checkpoints, output is published
  only after validation.
- Runs as non-root with a read-only root filesystem, structured redacted logs
  and optional Prometheus metrics.

Performance: no speed claims are made. The only measurements so far are
synthetic loopback runs of gonzbd's own engine
([docs/spikes/benchmarks.md](docs/spikes/benchmarks.md)).

## Documentation

| Read                                                   | For                                                                                             |
| ------------------------------------------------------ | ----------------------------------------------------------------------------------------------- |
| [docs/operations.md](docs/operations.md)               | Volumes, port, resource limits, ownership, health checks, recovery, upgrades and rollback, logs |
| [docs/configuration.md](docs/configuration.md)         | Every environment variable and config key with defaults                                         |
| [docs/reverse-proxy.md](docs/reverse-proxy.md)         | HTTPS proxy, base path, trusted proxies                                                         |
| [docs/sonarr-radarr.md](docs/sonarr-radarr.md)         | Download client settings, categories, path mapping                                              |
| [docs/sabnzbd-migration.md](docs/sabnzbd-migration.md) | Importing a SABnzbd configuration                                                               |
| [docs/users.md](docs/users.md)                         | Users and roles, sign-in with TOTP and passkeys, API keys per client, reset-password            |
| [docs/backup.md](docs/backup.md)                       | Backup format, restore, secrets                                                                 |
| [docs/metrics.md](docs/metrics.md)                     | Prometheus metrics, logs, diagnostics                                                           |
| [docs/container.md](docs/container.md)                 | Image details: user, PUID/PGID, read-only root                                                  |
| [docs/compatibility.md](docs/compatibility.md)         | What input is accepted or refused (NNTP, NZB, yEnc, SABnzbd API)                                |
| [docs/archive-formats.md](docs/archive-formats.md)     | Supported archive formats and extraction safety                                                 |

## Develop

cgo is required (a C and C++ toolchain). See `AGENTS.md` for the layout and
constraints.

```sh
make web     # build the frontend into internal/web/dist
make build   # bin/gonzbd
make test    # go test -race ./... and the frontend tests
make lint
```
