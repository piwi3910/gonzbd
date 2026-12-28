# Install: Docker

The image is one distroless container (linux/amd64 and linux/arm64) holding
the `gonzod` binary. It runs as a non-root user, works with a read-only root
filesystem and needs no other container.

> **Image.**
> The release workflow (`.github/workflows/release.yml`) builds both
> architectures, runs the cross-architecture tests, and on a version tag
> (`v*`) pushes a multi-arch manifest to `ghcr.io/piwi3910/gonzo`. `latest`
> follows the newest release; pin a version tag such as `v0.21.1` for a setup
> you do not want to change by itself. To build the image yourself instead,
> run `docker build -t gonzo:local .` and use that name below.

## docker run

```sh
docker run -d --name gonzo \
  --user 1000:1000 \
  --read-only --cap-drop ALL --security-opt no-new-privileges \
  --stop-timeout 45 \
  -p 8080:8080 \
  -v /srv/gonzo/config:/config \
  -v /srv/gonzo/downloads:/downloads \
  ghcr.io/piwi3910/gonzo:latest
```

The host directories must be writable by the chosen user. Open
`http://localhost:8080` for the [setup wizard](getting-started.md).

## Docker Compose

The repository ships
[`deploy/docker-compose.yml`](https://github.com/piwi3910/gonzo/blob/main/deploy/docker-compose.yml)
(named volumes, read-only root, dropped capabilities, health check). A
variant with host directories:

```yaml
services:
  gonzo:
    image: ghcr.io/piwi3910/gonzo:latest # or pin a version, e.g. :v0.21.1
    restart: unless-stopped
    user: "1000:1000"
    read_only: true
    cap_drop: [ALL]
    security_opt: ["no-new-privileges:true"]
    stop_grace_period: 45s
    ports:
      - "8080:8080"
      - "51413:51413" # torrent listening port, TCP and UDP (only for torrents)
      - "51413:51413/udp"
    volumes:
      - /srv/gonzo/config:/config
      - /srv/downloads:/downloads
    environment:
      GONZO_LOG_FORMAT: json
      GONZO_PUBLIC_URL: https://gonzo.example.com
      GONZO_TORRENT_PORT: "51413" # must match both sides of the mapping above
    healthcheck:
      test: ["CMD", "/usr/local/bin/gonzod", "healthcheck"]
      interval: 30s
      timeout: 5s
      start_period: 60s
      retries: 3
```

## The torrent port

A container cannot see how its ports are mapped, so Gonzo cannot know which port the outside reaches it
on. Set `GONZO_TORRENT_PORT` to the port you publish, and publish it on both sides of the mapping, TCP and
UDP (`51413:51413` and `51413:51413/udp`, or `50000:50000` for 50000). Gonzo then listens and announces on
that port, the Listening port field on the BitTorrent page is read-only with a note saying so, and the
stored setting is ignored. Without the variable the port is the setting (51413 by default) and you map it
yourself. Skip all of this if you do not use torrents.

## Volumes

| Path         | Content                                                        |
| ------------ | -------------------------------------------------------------- |
| `/config`    | The SQLite database and settings. Local disk, not NFS.         |
| `/downloads` | `incomplete/`, `complete/` and `tmp/`. One filesystem for all. |

Everything Gonzo writes is under these two volumes, so `--read-only` needs
no tmpfs. The apps that import the output must see the same path: mount the
same host directory at the same container path (see
[Sonarr and Radarr](sonarr-radarr.md#3-paths-sonarr-and-radarr-must-see-the-output)).

## PUID and PGID

Without options the container runs as `65532:65532`. Choose another identity
with `--user UID:GID` (preferred), or start as root and let Gonzo drop
privileges, linuxserver style: `--user 0:0 -e PUID=1000 -e PGID=1000`. Gonzo
never keeps root. Details: [Image details](container.md).

## Health check

The image declares a `HEALTHCHECK` that runs `gonzod healthcheck`, which probes
`/healthz/ready` (the distroless image has no shell or curl). `/healthz/live`
answers as long as the process does; `/healthz/ready` answers 200 once startup
reconciliation is done. `docker compose up --wait` waits for it.

## Behind a reverse proxy

Terminate TLS at a proxy and set:

- `GONZO_TRUSTED_PROXIES` to the proxy's address range, so `X-Forwarded-*` is
  believed,
- `GONZO_PUBLIC_URL` to the address people use (passkeys need it),
- `GONZO_BASE_URL` only if you serve under a sub-path such as `/gonzo`.

Examples for nginx, Caddy and Traefik: [Reverse proxy](reverse-proxy.md).

## Upgrades

Take a backup ([Backup and restore](backup.md)), pull or build the new image
and recreate the container. State migrates on start; the rollback limits are
in [Operations](operations.md#9-upgrades).
