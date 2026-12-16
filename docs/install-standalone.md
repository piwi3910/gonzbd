# Install: standalone binary

gonzbd is one Go binary with the web interface embedded. It needs no
database server, no Node.js, and no external `par2`, `unrar` or `7z`: PAR2
repair and RAR, ZIP, 7z and tar extraction are built in. It starts its own repair
and extract worker processes from the same binary.

> **No release binaries.**
> The release workflow publishes a container image only (see
> [Docker](install-docker.md)); there are no prebuilt binaries. Build from
> source as below.

## Build from source

cgo is required (the PAR2 and archive code is C and C++), so you need a C and
C++ toolchain (`build-essential` on Debian and Ubuntu, the Xcode command line
tools on macOS), Go (the version in `go.mod`) and Node.js with npm for the
frontend.

```sh
git clone https://github.com/piwi3910/gonzbd.git
cd gonzbd
make web      # builds the frontend into internal/web/dist (embedded)
make build    # writes bin/gonzbd
bin/gonzbd version
```

## Run it

The bare binary defaults to `/config` for state, `/downloads/incomplete` and
`/downloads/complete` for downloads and `/tmp/gonzbd` for scratch space (the
container image sets scratch space to `/downloads/tmp`). Set all four
explicitly on a host:

```sh
export GONZBD_STATE_DIR=/var/lib/gonzbd
export GONZBD_INCOMPLETE_DIR=/srv/downloads/incomplete
export GONZBD_COMPLETE_DIR=/srv/downloads/complete
export GONZBD_TEMP_DIR=/srv/downloads/tmp
bin/gonzbd serve
```

Configured directories that do not exist are created; existing ones must be
writable. `gonzbd serve -config /etc/gonzbd/config.json` reads the optional
JSON file. Every setting is in [Configuration](configuration.md).

## User, folders and permissions

Run gonzbd as a dedicated, unprivileged user. It refuses to run as root unless
`PUID` and `PGID` name the user to drop to.

```sh
sudo useradd --system --home-dir /var/lib/gonzbd --shell /usr/sbin/nologin gonzbd
sudo install -d -o gonzbd -g gonzbd -m 0750 /var/lib/gonzbd
sudo install -d -o gonzbd -g media -m 2775 /srv/downloads /srv/downloads/incomplete /srv/downloads/complete /srv/downloads/tmp
sudo install -m 0755 bin/gonzbd /usr/local/bin/gonzbd
```

Give the apps that import the output (Sonarr, Radarr) read access, for example
through the shared group `media`. Keep the state directory on local disk
(SQLite) and the incomplete and complete folders on one filesystem.

## systemd unit

`/etc/systemd/system/gonzbd.service`:

```ini
[Unit]
Description=gonzbd Usenet downloader
After=network-online.target
Wants=network-online.target

[Service]
User=gonzbd
Group=gonzbd
SupplementaryGroups=media
UMask=0002
Environment=GONZBD_STATE_DIR=/var/lib/gonzbd
Environment=GONZBD_INCOMPLETE_DIR=/srv/downloads/incomplete
Environment=GONZBD_COMPLETE_DIR=/srv/downloads/complete
Environment=GONZBD_TEMP_DIR=/srv/downloads/tmp
Environment=GONZBD_LISTEN=127.0.0.1:8080
EnvironmentFile=-/etc/gonzbd/gonzbd.env
ExecStart=/usr/local/bin/gonzbd serve
# Shutdown writes final checkpoints within GONZBD_SHUTDOWN_TIMEOUT (30s).
TimeoutStopSec=45
KillMode=control-group
Restart=on-failure
RestartSec=5
NoNewPrivileges=true
ProtectSystem=strict
ProtectHome=true
PrivateTmp=true
ReadWritePaths=/var/lib/gonzbd /srv/downloads

[Install]
WantedBy=multi-user.target
```

```sh
sudo systemctl daemon-reload
sudo systemctl enable --now gonzbd
journalctl -u gonzbd -f
```

Logs are JSON lines on stderr with secrets redacted (`GONZBD_LOG_FORMAT=text`
for reading). Put a TLS reverse proxy in front if the port is reachable from
outside: [Reverse proxy](reverse-proxy.md). Back up with `gonzbd backup`:
[Backup and restore](backup.md).
