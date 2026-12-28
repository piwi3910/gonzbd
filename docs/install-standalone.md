# Install: standalone binary

Gonzo is one Go binary with the web interface embedded. It needs no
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
git clone https://github.com/piwi3910/gonzo.git
cd gonzo
make web      # builds the frontend into internal/web/dist (embedded)
make build    # writes bin/gonzod
bin/gonzod version
```

`go install github.com/piwi3910/gonzo/cmd/gonzod@latest` does not work, and neither does it for the
plugins in this repository: `go.mod` has a `replace` line, which `go install` refuses. The line keeps
a second copy of SQLite out of the binary (see `third_party/llsqlite-stub/VENDORED.md`), so build from
a clone as above, or use the container image.

## Run it

The bare binary defaults to `/config` for state, `/downloads/incomplete` and
`/downloads/complete` for downloads and `/tmp/gonzo` for scratch space (the
container image sets scratch space to `/downloads/tmp`). Set all four
explicitly on a host:

```sh
export GONZO_STATE_DIR=/var/lib/gonzo
export GONZO_INCOMPLETE_DIR=/srv/downloads/incomplete
export GONZO_COMPLETE_DIR=/srv/downloads/complete
export GONZO_TEMP_DIR=/srv/downloads/tmp
bin/gonzod serve
```

Configured directories that do not exist are created; existing ones must be
writable. `gonzod serve -config /etc/gonzo/config.json` reads the optional
JSON file. Every setting is in [Configuration](configuration.md).

## User, folders and permissions

Run Gonzo as a dedicated, unprivileged user. It refuses to run as root unless
`PUID` and `PGID` name the user to drop to.

```sh
sudo useradd --system --home-dir /var/lib/gonzo --shell /usr/sbin/nologin gonzo
sudo install -d -o gonzo -g gonzo -m 0750 /var/lib/gonzo
sudo install -d -o gonzo -g media -m 2775 /srv/downloads /srv/downloads/incomplete /srv/downloads/complete /srv/downloads/tmp
sudo install -m 0755 bin/gonzod /usr/local/bin/gonzod
```

Give the apps that import the output (Sonarr, Radarr) read access, for example
through the shared group `media`. Keep the state directory on local disk
(SQLite) and the incomplete and complete folders on one filesystem.

## systemd unit

`/etc/systemd/system/gonzo.service`:

```ini
[Unit]
Description=gonzo Usenet downloader
After=network-online.target
Wants=network-online.target

[Service]
User=gonzo
Group=gonzo
SupplementaryGroups=media
UMask=0002
Environment=GONZO_STATE_DIR=/var/lib/gonzo
Environment=GONZO_INCOMPLETE_DIR=/srv/downloads/incomplete
Environment=GONZO_COMPLETE_DIR=/srv/downloads/complete
Environment=GONZO_TEMP_DIR=/srv/downloads/tmp
Environment=GONZO_LISTEN=127.0.0.1:8080
EnvironmentFile=-/etc/gonzo/gonzo.env
ExecStart=/usr/local/bin/gonzod serve
# Shutdown writes final checkpoints within GONZO_SHUTDOWN_TIMEOUT (30s).
TimeoutStopSec=45
KillMode=control-group
Restart=on-failure
RestartSec=5
NoNewPrivileges=true
ProtectSystem=strict
ProtectHome=true
PrivateTmp=true
ReadWritePaths=/var/lib/gonzo /srv/downloads

[Install]
WantedBy=multi-user.target
```

```sh
sudo systemctl daemon-reload
sudo systemctl enable --now gonzo
journalctl -u gonzo -f
```

Logs are JSON lines on stderr with secrets redacted (`GONZO_LOG_FORMAT=text`
for reading). Put a TLS reverse proxy in front if the port is reachable from
outside: [Reverse proxy](reverse-proxy.md). Back up with `gonzod backup`:
[Backup and restore](backup.md).
