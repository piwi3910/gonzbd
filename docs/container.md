# Running Gonzo in a container

The image is a single distroless container (linux/amd64 and linux/arm64)
holding one `gonzod` binary. It has no shell, no Node.js, no database server,
no message bus and no external archive or PAR2 tools.

## Quick start

```sh
docker run -d --name gonzo \
  --user 1000:1000 \
  --read-only \
  -p 8080:8080 \
  -v /srv/gonzo/config:/config \
  -v /srv/gonzo/downloads:/downloads \
  ghcr.io/piwi3910/gonzo:latest
```

Three probes exist: `GET /healthz/startup` (503 until startup is done), `GET
/healthz/live` (200 while the process serves) and `GET /healthz/ready` (200 once
startup reconciliation is done).
A complete, tested Compose setup, upgrades, recovery and the other operating
topics are in [operations.md](operations.md).

## Volumes

| Path         | Content                                                       |
| ------------ | ------------------------------------------------------------- |
| `/config`    | State directory: the SQLite database and settings.            |
| `/downloads` | `incomplete/`, `complete/` and `tmp/` (the default temp dir). |

Everything Gonzo writes lives under these two volumes, so `--read-only` needs
no tmpfs. If you point `GONZO_TEMP_DIR` at `/tmp`, add `--tmpfs /tmp`.
Incomplete and complete should stay on the same filesystem so publishing is an
atomic rename.

## Environment variables

Every variable, its default and meaning is in
[configuration.md](configuration.md). The image sets `GONZO_STATE_DIR`,
`GONZO_TEMP_DIR`, `GONZO_INCOMPLETE_DIR` and `GONZO_COMPLETE_DIR` to the
paths above; `PUID` and `PGID` are described below.

Logs are JSON on stderr (`GONZO_LOG_FORMAT=text` for a terminal) with secrets
redacted. `GONZO_METRICS=true` serves Prometheus metrics at `/metrics`, for a request
with a key that may read it or from the trusted network; see
[metrics.md](metrics.md).

## Choosing the user (UID/GID)

The container never runs as root. Without options it runs as the distroless
`nonroot` user, 65532:65532. Two ways to pick another identity:

1. `--user UID:GID` (preferred). The process starts as that user.
2. `PUID`/`PGID` (linuxserver style). Start as root and name the target ids:
   `--user 0:0 -e PUID=1000 -e PGID=1000`. Gonzo clears supplementary
   groups, switches to the given gid and uid before opening anything, and
   verifies it cannot get root back.

Rules:

- Running as root without `PUID` and `PGID` refuses to start with
  `refusing to run as root: set PUID and PGID or run with --user`.
- `PUID` and `PGID` must both be set, numeric and non-zero.
- When not started as root, `PUID`/`PGID` cannot switch identity. If they
  match the current ids nothing happens; otherwise a warning is logged and
  the process keeps its identity.

## Ownership of volumes

Gonzo does not chown the volumes. Host directories must be writable by the
chosen UID/GID. The one exception is the file ownership setting (Settings,
Storage and categories), which sets the owner of published files when the
process may change owners (see [configuration.md](configuration.md#storage-settings)). New Docker named volumes are seeded with the image user
(65532:65532), so they work with the default user as is; with another user,
chown the directories first.

## Read-only root filesystem

`--read-only` is supported with the volumes above. `TestImageHardening`
(`test/image`, run in CI on amd64 and arm64 with `GONZO_IMAGE=<image>`)
checks the user, read-only operation, the `--user` and `PUID`/`PGID` paths,
the root refusal and the absence of forbidden binaries.

## Third-party notices

The image carries the licence of every third-party component it includes at
`/usr/share/doc/gonzo/THIRD_PARTY_NOTICES.md`, the same file as
`THIRD_PARTY_NOTICES.md` in the repository. `scripts/gen-notices.sh` writes it;
`TestNoticesListEveryModule` fails when a Go module is missing from it. The image build copies
`third_party/llsqlite-stub` before `go mod download`, because `go.mod` replaces the torrent library's
SQLite adapter with that stub (a second copy of the SQLite C library would not link next to the one
Gonzo uses).

### IP-to-country database

The image carries the free DB-IP "IP to Country Lite" database
(`/usr/share/gonzo/geo/dbip-country-lite.mmdb`, read-only, about 8 MB: a 4 MB
download, so the image grows by that much compressed). It places an IP address
in a country without asking an outside service. IP geolocation by
[DB-IP](https://db-ip.com), licensed under
[CC BY 4.0](https://creativecommons.org/licenses/by/4.0/); the credit is in
`THIRD_PARTY_NOTICES.md`, on Settings, About and in the licence list of
`GET /api/v1/about`.

- The file is fetched at image build time, never at run time. `Dockerfile` pins
  one month (`GEO_MONTH`) and the SHA-256 of that month's `.mmdb.gz`
  (`GEO_SHA256`); the build fails when the checksum differs.
- A monthly workflow (`.github/workflows/geo-data.yml`) looks for the next
  month's file and opens a pull request that moves both pins. It never commits
  to `main`; the new month reaches users with the next release.
- Lookups read the file only and open no network connection. A binary or image
  without the file starts normally; `GET /api/v1/about` then reports
  `geo.available` as `false`. `GONZO_GEO_DB` points to a database elsewhere
  (see [Configuration](configuration.md)).
- The torrent peers by country (`GET /api/v1/torrents/peers/countries`) are placed with it; an address is looked
  up in memory and dropped, never stored or logged.
- The data is the lite edition: country accuracy is limited, and private,
  loopback and link-local addresses have no country.
