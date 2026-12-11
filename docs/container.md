# Running gonzbd in a container

The image is a single distroless container (linux/amd64 and linux/arm64)
holding one `gonzbd` binary. It has no shell, no Node.js, no database server,
no message bus and no external archive or PAR2 tools.

## Quick start

```sh
docker run -d --name gonzbd \
  --user 1000:1000 \
  --read-only \
  -p 8080:8080 \
  -v /srv/gonzbd/config:/config \
  -v /srv/gonzbd/downloads:/downloads \
  gonzbd:latest
```

Readiness is `GET /healthz/ready` (200 once startup reconciliation is done).

## Volumes

| Path         | Content                                                       |
| ------------ | ------------------------------------------------------------- |
| `/config`    | State directory: the SQLite database and settings.            |
| `/downloads` | `incomplete/`, `complete/` and `tmp/` (the default temp dir). |

Everything gonzbd writes lives under these two volumes, so `--read-only` needs
no tmpfs. If you point `GONZBD_TEMP_DIR` at `/tmp`, add `--tmpfs /tmp`.
Incomplete and complete should stay on the same filesystem so publishing is an
atomic rename.

## Environment variables

| Variable                | Default                 |
| ----------------------- | ----------------------- |
| `GONZBD_LISTEN`         | `:8080`                 |
| `GONZBD_STATE_DIR`      | `/config`               |
| `GONZBD_TEMP_DIR`       | `/downloads/tmp`        |
| `GONZBD_INCOMPLETE_DIR` | `/downloads/incomplete` |
| `GONZBD_COMPLETE_DIR`   | `/downloads/complete`   |
| `GONZBD_LOG_LEVEL`      | `info`                  |
| `GONZBD_LOG_FORMAT`     | `json`                  |
| `GONZBD_METRICS`        | `false`                 |
| `GONZBD_BASE_URL`       | empty                   |
| `PUID`, `PGID`          | unset (see below)       |

Logs are JSON on stderr (`GONZBD_LOG_FORMAT=text` for a terminal) with secrets
redacted. `GONZBD_METRICS=true` serves Prometheus metrics at `/metrics` behind
the main API key; see [metrics.md](metrics.md).

## Choosing the user (UID/GID)

The container never runs as root. Without options it runs as the distroless
`nonroot` user, 65532:65532. Two ways to pick another identity:

1. `--user UID:GID` (preferred). The process starts as that user.
2. `PUID`/`PGID` (linuxserver style). Start as root and name the target ids:
   `--user 0:0 -e PUID=1000 -e PGID=1000`. gonzbd clears supplementary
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

gonzbd does not chown anything. Host directories must be writable by the
chosen UID/GID. New Docker named volumes are seeded with the image user
(65532:65532), so they work with the default user as is; with another user,
chown the directories first.

## Read-only root filesystem

`--read-only` is supported with the volumes above. `TestImageHardening`
(`test/image`, run in CI on amd64 and arm64 with `GONZBD_IMAGE=<image>`)
checks the user, read-only operation, the `--user` and `PUID`/`PGID` paths,
the root refusal and the absence of forbidden binaries.
