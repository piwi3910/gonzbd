# Install: Docker

The image is one distroless container (linux/amd64 and linux/arm64) holding
the `gonzbd` binary. It runs as a non-root user, works with a read-only root
filesystem and needs no other container.

> **Image.**
> The release workflow (`.github/workflows/release.yml`) builds both
> architectures, runs the cross-architecture tests, and on a version tag
> (`v*`) pushes a multi-arch manifest to `ghcr.io/piwi3910/gonzbd`. `latest`
> follows the newest release; pin a version tag such as `v0.18.0` for a setup
> you do not want to change by itself. To build the image yourself instead,
> run `docker build -t gonzbd:local .` and use that name below.

## docker run

```sh
docker run -d --name gonzbd \
  --user 1000:1000 \
  --read-only --cap-drop ALL --security-opt no-new-privileges \
  --stop-timeout 45 \
  -p 8080:8080 \
  -v /srv/gonzbd/config:/config \
  -v /srv/gonzbd/downloads:/downloads \
  ghcr.io/piwi3910/gonzbd:latest
```

The host directories must be writable by the chosen user. Open
`http://localhost:8080` for the [setup wizard](getting-started.md).

## Docker Compose

The repository ships
[`deploy/docker-compose.yml`](https://github.com/piwi3910/gonzbd/blob/main/deploy/docker-compose.yml)
(named volumes, read-only root, dropped capabilities, health check). A
variant with host directories:

```yaml
services:
  gonzbd:
    image: ghcr.io/piwi3910/gonzbd:latest # or pin a version, e.g. :v0.18.0
    restart: unless-stopped
    user: "1000:1000"
    read_only: true
    cap_drop: [ALL]
    security_opt: ["no-new-privileges:true"]
    stop_grace_period: 45s
    ports:
      - "8080:8080"
    volumes:
      - /srv/gonzbd/config:/config
      - /srv/downloads:/downloads
    environment:
      GONZBD_LOG_FORMAT: json
      GONZBD_PUBLIC_URL: https://gonzbd.example.com
    healthcheck:
      test: ["CMD", "/usr/local/bin/gonzbd", "healthcheck"]
      interval: 30s
      timeout: 5s
      start_period: 60s
      retries: 3
```

## Volumes

| Path         | Content                                                        |
| ------------ | -------------------------------------------------------------- |
| `/config`    | The SQLite database and settings. Local disk, not NFS.         |
| `/downloads` | `incomplete/`, `complete/` and `tmp/`. One filesystem for all. |

Everything gonzbd writes is under these two volumes, so `--read-only` needs
no tmpfs. The apps that import the output must see the same path: mount the
same host directory at the same container path (see
[Sonarr and Radarr](sonarr-radarr.md#3-paths-sonarr-and-radarr-must-see-the-output)).

## PUID and PGID

Without options the container runs as `65532:65532`. Choose another identity
with `--user UID:GID` (preferred), or start as root and let gonzbd drop
privileges, linuxserver style: `--user 0:0 -e PUID=1000 -e PGID=1000`. gonzbd
never keeps root. Details: [Image details](container.md).

## Health check

The image declares a `HEALTHCHECK` that runs `gonzbd healthcheck`, which probes
`/healthz/ready` (the distroless image has no shell or curl). `/healthz/live`
answers as long as the process does; `/healthz/ready` answers 200 once startup
reconciliation is done. `docker compose up --wait` waits for it.

## Behind a reverse proxy

Terminate TLS at a proxy and set:

- `GONZBD_TRUSTED_PROXIES` to the proxy's address range, so `X-Forwarded-*` is
  believed,
- `GONZBD_PUBLIC_URL` to the address people use (passkeys need it),
- `GONZBD_BASE_URL` only if you serve under a sub-path such as `/gonzbd`.

Examples for nginx, Caddy and Traefik: [Reverse proxy](reverse-proxy.md).

## Upgrades

Take a backup ([Backup and restore](backup.md)), pull or build the new image
and recreate the container. State migrates on start; the rollback limits are
in [Operations](operations.md#9-upgrades).
