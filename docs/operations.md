# Operating Gonzo

How to run Gonzo in production: where its data lives, what it needs, how it
behaves when things go wrong, and how to upgrade it. The runnable example is
[`deploy/docker-compose.yml`](https://github.com/piwi3910/gonzo/blob/main/deploy/docker-compose.yml); the tested
details of the image are in [container.md](container.md).

Related guides:

| Topic                                         | Document                                               |
| --------------------------------------------- | ------------------------------------------------------ |
| Every setting and environment variable        | [configuration.md](configuration.md)                   |
| Reverse proxy, base path, trusted proxies     | [reverse-proxy.md](reverse-proxy.md)                   |
| Sonarr and Radarr download client, categories | [sonarr-radarr.md](sonarr-radarr.md)                   |
| Moving from SABnzbd                           | [sabnzbd-migration.md](sabnzbd-migration.md)           |
| Moving from qBittorrent                       | [qbittorrent-migration.md](qbittorrent-migration.md)   |
| Moving from NZBGet                            | [nzbget-migration.md](nzbget-migration.md)             |
| Moving from JDownloader                       | [jdownloader-migration.md](jdownloader-migration.md)   |
| Moving from Transmission                      | [transmission-migration.md](transmission-migration.md) |
| Backup format, restore, secrets               | [backup.md](backup.md)                                 |
| Prometheus metrics, logs, Diagnostics view    | [metrics.md](metrics.md)                               |
| User, PUID/PGID, read-only root filesystem    | [container.md](container.md)                           |

## 1. Quick start with Docker Compose

```sh
docker compose -f deploy/docker-compose.yml up -d --wait
```

Open `http://localhost:8080`. The first visit asks you to create the admin
account (an admin; the password needs at least 8 characters). Admins
add users and viewers later ([Users](users.md)). Then add
a Usenet server under **Servers** and, for Sonarr/Radarr, follow
[sonarr-radarr.md](sonarr-radarr.md).

The compose file runs Gonzo as `65532:65532` with a read-only root
filesystem, all capabilities dropped, two named volumes and a graceful
shutdown window of 45 seconds. Variables: `GONZO_IMAGE` (default
`ghcr.io/piwi3910/gonzo:latest`; pin a version tag such as `v0.22.1`, or set
your own build), `GONZO_PORT` (default `8080`), `GONZO_USER` (default
`65532:65532`). Settings go under `environment:` (see
[configuration.md](configuration.md)).

`deploy/compose-smoke.sh` is the proof that this works as written. It builds
nothing itself; run it after `docker build -t gonzo:local .` (it uses
`gonzo:local` unless `GONZO_IMAGE` says otherwise). It brings the
stack up, waits for readiness, fetches the UI, creates the admin account,
takes an online backup the way section 6 describes, restarts, stops (exit
code 0 on SIGTERM) and removes everything. CI runs it for changes under
`deploy/` or `docs/operations*` (`.github/workflows/compose.yml`).

## 2. Volume layout

| Container path | Holds                                                                                      | Needs                                        |
| -------------- | ------------------------------------------------------------------------------------------ | -------------------------------------------- |
| `/config`      | **State**: `gonzo.db` (SQLite, WAL), `gonzo.lock`, `acme/` (HTTPS keys), restore leftovers | Local, durable disk; backed up (section 6)   |
| `/downloads`   | `incomplete/`, `complete/`, `tmp/` (default temp dir), optional `watch`                    | Large; `incomplete` and `complete` on one fs |

- **State** (`state_dir`, `GONZO_STATE_DIR`, `/config`): settings, servers
  and their passwords, API keys, the admin account, jobs, download
  checkpoints and history. SQLite uses WAL journaling with
  `synchronous=FULL` (the counters, the final checkpoint of a download and the
  stage and attempt records on a job's way to its publication commit without
  waiting for the log, see Architecture, Durability), so keep it on a local filesystem with
  working file locking and `fsync` (a local disk or a Docker volume). Do not put it on NFS
  or SMB shares: they are not suitable for SQLite locking. Exactly one Gonzo
  may use a state directory; a second instance refuses to start on the lock.
- **Incomplete** (`incomplete_dir`, `/downloads/incomplete`): one directory
  per job holding partial files, PAR2 files and extraction work. It is what
  makes a download resumable. Source files needed for a retry stay here until
  the output is published.
- **Complete** (`complete_dir`, `/downloads/complete`): published output,
  optionally in a sub-folder per category. This is the path Sonarr and Radarr
  import from; see [sonarr-radarr.md](sonarr-radarr.md).
- **Temp** (`temp_dir`, `GONZO_TEMP_DIR`, `/downloads/tmp`): scratch space.
  It defaults to a folder on the downloads volume so a read-only root
  filesystem needs no `tmpfs`. Pointing it at `/tmp` also works if you add a
  `tmpfs` there (the compose file already does).
- **Watch folder** (`watch_dir`, `GONZO_WATCH_DIR`, off by default): polled
  for NZB, torrent, magnet, Metalink and link files every 10 seconds (Settings, Watched folder: 1 to 3600
  seconds). The folder saved in Settings, Watched folder wins over the
  variable, which is only the starting value; an empty saved path turns the
  watcher off. A file directly in the folder becomes a
  job without a category; a file in `<watch_dir>/<category>/` gets that
  category. Handled files are moved to `.processed/`, rejected ones to
  `.failed/` with a `<name>.reason.txt`; nothing is deleted. A file is picked
  up only after its size and modification time stayed the same across two
  scans, and files above 64 MiB are rejected. The folder must exist or be
  creatable (Gonzo creates a missing one) and be writable by Gonzo, and
  its path must be inside a volume you mounted.

Keep `incomplete` and `complete` on the **same filesystem** (as the default
`/downloads` layout does). Publishing is then an atomic rename. Across
filesystems Gonzo stages a copy, validates it and then publishes it, which
needs free space on the destination (`min_free_complete`) and takes longer.

Free-space floors (`min_free_incomplete`, `min_free_complete`, default
1 GiB each, `0` disables): below the floor on the incomplete directory,
running jobs wait (state `waiting_for_space`, shown as paused to
Sonarr/Radarr) instead of failing; they continue when space returns. The
Settings view, **Storage and categories**, shows free space and the floors.

`POST /api/v1/jobs/{id}/force` starts a job despite the global pause, the
active-job limit or the floor. A forced job still stops when free space falls
below the hard floor, a quarter of `min_free_incomplete`, and the request is
refused with `409` and the reason `disk_hard_floor` when the job's remaining
bytes would not fit above that floor.

`GET /api/v1/storage/forecast` projects free space per volume (directories on
one filesystem share a volume) from the queue order, the current download
speed and the extraction reserve, and says when the floor would be crossed;
`GET /api/v1/storage` adds `projected_need_bytes` and the floor per volume.
Finished torrents that keep seeding hold their own files in the incomplete
directory (GONZBD-229): `seeding_bytes` per volume and `seeding` in all say how
much, counted once. Their published output is a hard link to the same bytes on one
filesystem and adds nothing (a copy on another one, which the forecast counts),
and the forecast of a queued torrent that will seed does not hand its downloaded
files back after the publish. The free-space floors read the real free space, so
they include the seeding files; they are removed when the seeding ends, and the
orphan cleanup never lists them (a job owns its directory while it seeds). The
event stream carries topic `storage` when free space crosses a floor or the
forecast starts or stops crossing it.

The intake pause and resume follow the actual free space at once. The forecast
events are damped so a projection that hovers around the floor does not toggle
them: the forecast has to cross the floor for 2 minutes before
`forecast_crossing` is announced, and to clear it the lowest point of the
projection has to stay at least 5 % of the floor above the floor for 2 minutes
before `forecast_cleared` follows. A volume is announced at most once per 30
minutes; a crossing inside that interval is not announced, nor is the clear that
ends it, so notification channels hear about a low-space forecast once per
crossing. The values are fixed, not settings.

`POST /api/v1/storage/cleanup` finds files no job owns, as a dry run that
removes nothing and then, for the paths you pick from that list, removes
exactly those if they are still orphans. It looks at unknown entries in the
incomplete directory (a job owns its directory in every state, failed ones
included, because their files are kept for a retry), at Gonzo's own leftovers
(`gonzo-*`, `.gonzo-*`) older than an hour in the temp directory, and at
interrupted publish staging (`.gonzo-staging-*`) in the complete directory.
It never lists or touches anything else, and never follows symlinks. Do not
point the incomplete directory at a directory that holds other data.

### Ownership

Gonzo never runs as root and never chowns the volumes. Whatever UID/GID it
runs as must be able to write all mounted directories. The one exception is
the optional owner and mode for published files (Settings, Storage and
categories), applied when the process may change owners; see
[Storage settings](configuration.md#storage-settings).

- Named Docker volumes are seeded with the image user (`65532:65532`), so the
  compose file works as is.
- With bind mounts, or with `user: "1000:1000"` (`GONZO_USER=1000:1000`),
  prepare the host directories first:
  `sudo install -d -o 1000 -g 1000 /srv/gonzo/config /srv/gonzo/downloads`.
  Docker creates missing bind-mount directories as root, which Gonzo then
  cannot write to.
- LinuxServer-style `PUID`/`PGID` also work: start as root
  (`user: "0:0"`) with `PUID` and `PGID` set; Gonzo drops to those ids
  before opening anything. Running as root without them refuses to start.
  Details and the tested edge cases are in [container.md](container.md).
- Sonarr and Radarr should run as the same UID/GID or share a group with
  write access, so they can read the output and clean up after import. Gonzo
  creates files with the process umask; set the group and permissions you
  need on the mounted directories.
- The **read-only root filesystem** is supported: Gonzo writes only under
  `/config` and `/downloads`. `read_only: true` and `--read-only` need no
  `tmpfs` unless you move the temp directory to `/tmp`.

## 3. Container port

One TCP port, `8080` inside the container (`GONZO_LISTEN`, default
`:8080`; the image `EXPOSE`s 8080). It serves the web UI, the native API
(`/api/v1/...`), the SABnzbd-compatible API (`/api` and `/sabnzbd/api`), the
health probes (`/healthz/...`) and, when enabled, `/metrics`. Publish it with
`-p 8080:8080` or `GONZO_PORT` in compose.

There is no TLS in Gonzo: put it behind a reverse proxy for HTTPS (see
[reverse-proxy.md](reverse-proxy.md)) and do not expose the port to the
internet directly. Outbound it needs the NNTP ports of your Usenet providers
and, for NZB URLs, HTTP(S) to the sites you submit.

## 4. Resource limits

Gonzo is one Go process plus short-lived worker subprocesses (`Gonzo
repair` for PAR2, `gonzod extract` for archives) that it starts itself.
Worker processes count toward the container's CPU and memory limits.

**CPU.** The binary is built with a Go toolchain whose runtime sets
`GOMAXPROCS` from the container CPU quota (cgroup), so `cpus:` /
`--cpus` is respected without configuration. Repair and extraction run in
separate processes at nice value 10 (`worker_nice`), so downloading and the
UI keep priority over them. `repair_workers` (default 1) and
`extract_workers` (default 2) cap how many run at once. Lowering them
reduces peak CPU and memory, and post-processing then takes longer.

**Memory.** Decoded article data in flight is bounded by a memory budget.
By default (`memory_budget` 0) Gonzo sizes it from the requests in flight and
the container's memory limit, between 256 MiB and a quarter of the limit
([Configuration](configuration.md#memory-budget)); a value in `memory_budget` /
`GONZO_MEMORY_BUDGET` (bytes) fixes it. That budget is not a limit on the
process: measured resident memory on a synthetic benchmark was about 62 MiB
plus about 0.8 MiB per active connection slot (see
[spikes/memory-tuning.md](spikes/memory-tuning.md); synthetic loopback
numbers, not a sizing guarantee). The adaptive tuner caps its total slots by
the budget, so many servers with high connection counts do not grow memory
without bound. RAR extraction and PAR2 repair workers use additional memory
while they run, and large RAR dictionaries (the limit is 1024 MiB) can need
a lot. A starting point is a memory limit of 1 GiB; watch
`gonzo_cgroup_memory_current_bytes` against `gonzo_cgroup_memory_max_bytes`
(see [metrics.md](metrics.md)) and raise it if workers get OOM-killed.

What Gonzo does under limits:

- With a cgroup v2 memory limit, Gonzo sets the Go runtime's soft memory
  limit to 90% of it at startup (logged), so the garbage collector works
  harder before the kernel's OOM killer is reached. An explicit `GOMEMLIMIT`
  environment variable always wins. Worker processes (repair, extract) are
  not covered by it. If the container is still OOM-killed, Docker restarts it
  (`restart: unless-stopped`) and recovery works exactly as after a crash
  (section 7).
- A CPU quota slows decoding, repair and extraction; downloads stay
  correct. `gonzo_cgroup_cpu_throttled_seconds_total` shows time spent
  throttled, and the Diagnostics view shows whether CPU, network or storage
  is the bottleneck.
- A worker that is killed or fails marks its job's stage as failed with an
  explanation. The job can be retried from History; source files are kept.
- Connection counts are ceilings, not targets; the tuner decides actual use
  and can be overridden per server (Servers view).
- When the tuner lowers a server's connections because of errors, a toast
  says so ("Bravo US slowed down") with **Undo**. Undo restores the count the
  server had before and pins it there (`POST
/api/v1/servers/{id}/tuning/undo`), so the tuner leaves the server alone.
  The pin lasts until you clear it (the toast's **Clear pin**, or Auto in the
  Servers view) or edit the server, which releases a pin that Undo set; a pin
  you set by hand is not released by an edit. A restart keeps the pin as an
  ordinary pin. Pinning a count the provider cannot serve brings the errors
  back, so clear the pin once the cause is gone.
- Diagnostics offers four benchmark modes, and what each costs a running
  download is stated beside the choice. Full: the network probe, the decode
  probe (every core briefly) and up to 64 MiB written, and it names the
  limit. Provider only: the network probe alone, the same bandwidth and
  connections. Disk only: up to 64 MiB written and synced in the incomplete
  folder, no network. par2 repair, 1 GB: no network; it writes about 2.5 GB
  into a temporary folder under the incomplete folder, damages 1 percent of a
  synthetic set and repairs it with half of the cores, then removes it; it
  does not run when that much space is not free. Only the full run names a
  bottleneck; the others report their own figures. The Write stage of the
  pipeline shows the bytes per second the writer put into files
  (`gonzo_written_bytes_total`), not the decoded rate.
- Post-processing stage counts (runs, failures, mean time) and cross-device
  copies (publishes that copied because the complete folder is on another
  filesystem) of the last 30 days are kept in the database, one row per day
  and stage, and survive restarts; rows older than 35 days are removed.
- A server that fails to connect three times in a row is marked down: while
  another server can serve, articles are routed around it and it is probed
  once per cool-off (2 s, doubling to 60 s). The Servers view shows a Down
  badge with the last connection error (credentials redacted) and when the
  next probe happens; `GET /api/v1/servers/{id}/stats` carries the same as a
  `down` object (`since`, `next_retry`, `last_error`,
  `consecutive_failures`), absent while the server is up. The view polls it
  every 2 s. `gonzo_server_down` is the metric.

Do not size a container from any speed number in this repository: the only
measurements are synthetic loopback runs (see
[spikes/benchmarks.md](spikes/benchmarks.md)); comparisons with other
downloaders are a separate, planned measurement.

Speed tests (GONZBD-349) take no part in startup or in the database: the last results are kept in memory, are gone
after a restart, and a test never takes a connection that a download holds (see
[Speed tests](usage.md#speed-tests)).

## 5. Health checks

All probes are `GET`, unauthenticated, return JSON `{"status": "..."}`, and
work at the root and, when `base_url` is set, also under it
(`/healthz/ready` and `/gonzo/healthz/ready`).

| Probe              | 200 when                                                                                               | 503 when                                                                                                     | Use it for                       |
| ------------------ | ------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------ | -------------------------------- |
| `/healthz/live`    | The process answers HTTP. Depends on nothing else.                                                     | never (no answer means the process is gone or wedged)                                                        | Restart decisions                |
| `/healthz/startup` | The HTTP listener is up (`"ok"`).                                                                      | `{"status":"starting"}` before that                                                                          | Slow-start grace period          |
| `/healthz/ready`   | Startup finished: database open, migrations applied, reconciliation done, components running (`"ok"`). | `{"status":"not_ready"}` during startup, migrations and reconciliation, and again as soon as shutdown begins | Gating traffic and Sonarr/Radarr |

Liveness and startup turn 200 as soon as the listener is up, which is before
the database is opened and migrated. Only readiness covers migrations and
startup reconciliation; point orchestrators at `/healthz/ready` to wait for
a usable instance. Sonarr/Radarr and the UI cannot use the API until
readiness is 200.

During shutdown readiness turns 503 first, writes get `503` (uploads, URL
submissions, SABnzbd add modes) while reads, probes and the event stream
keep working, and the process then checkpoints and exits (section 8).

**Docker.** The image is distroless (no shell, no `curl`), so it probes
itself: its `HEALTHCHECK` runs `gonzod healthcheck`, which reads the same
configuration as `serve` (port, base path) and requests `/healthz/ready` on
loopback (`-probe live|startup` selects another probe). `docker compose up
--wait` waits for it and `docker ps` shows the state. Successful probe
requests are logged at debug level only. Docker does not restart a container
for failing health, so treat it as visibility; use the orchestrator below
for automatic action.

**Kubernetes** (not required, for reference): `startupProbe` and
`livenessProbe` on `/healthz/live`, `readinessProbe` on `/healthz/ready`
(as in `deploy/kubernetes/deployment.yaml`),
`terminationGracePeriodSeconds` above `shutdown_timeout`. Gonzo is a
single instance with one state volume; do not run replicas.

## 6. Backup and restore

State is one SQLite database, so a backup is a consistent snapshot of it
(SQLite's online backup API, while downloads run). Downloaded files are not
part of a backup. The full format and guarantees are in
[backup.md](backup.md). Every backup holds the secrets (provider passwords,
API keys), encrypted with the instance backup key, `backup.key` in the state
directory; Settings, Backup and import shows it while you are signed in. Keep
a copy of the key somewhere other than the host: with the state directory
lost, the secrets of a backup cannot be recovered without it. A backup on
request may be sealed with a passphrase instead. The rest of a backup is not
encrypted; keep it private.

Online, from the container (this is what the smoke test runs):

```sh
docker compose -f deploy/docker-compose.yml exec \
  -e GONZO_BACKUP_PASSWORD='the admin password' gonzo \
  /usr/local/bin/gonzod backup -url http://127.0.0.1:8080 -o /config/backup.tar.gz
docker compose -f deploy/docker-compose.yml cp gonzo:/config/backup.tar.gz ./gonzo-backup.tar.gz
```

The archive is written inside the container, so write it to a mounted
volume (`/config` here) and copy it out; it stays in the volume until you
remove it, so do not leave old archives there. Settings, **Backup and import** in the UI
downloads the same archive through the browser, which is the simplest way to
keep a copy off the host. Under a base path include it in `-url`
(`http://127.0.0.1:8080/gonzo`).

Restore is offline. Stop Gonzo, put the archive on a mounted volume, restore
into the state volume, start again:

```sh
docker compose -f deploy/docker-compose.yml stop
docker compose -f deploy/docker-compose.yml cp ./gonzo-backup.tar.gz gonzo:/config/restore.tar.gz
docker compose -f deploy/docker-compose.yml run --rm --no-deps gonzo restore /config/restore.tar.gz
docker compose -f deploy/docker-compose.yml up -d --wait
```

Restore verifies the archive (manifest, SHA-256, SQLite integrity check,
schema version), keeps the previous database as `gonzo.db.pre-restore`,
signs every browser out and refuses while an instance is running. A restore
into a fresh volume works the same way; downloaded data is not part of the
archive, so jobs whose partial files are gone download again.

Back up before every upgrade and on a schedule that matches how much queue
and history you can afford to lose. For a disaster-recovery copy of the
whole state directory, stop Gonzo first; copying a live `gonzo.db` alone
is not a backup (WAL).

### Settings imports and rollback copies

Every settings import (SABnzbd and the other clients) makes a backup first when the server can, and keeps one rollback copy of the servers, accounts, categories, API keys and folders it can change (and the speed and seeding limits and torrent port the qBittorrent import sets, and the http speed limit and jobs-at-once cap the JDownloader import sets): the newest import of each client keeps its copy, older ones are blanked, and a rollback restores it once. The copies are in the database, so they are part of every backup. See [Settings import](api.md#settings-import).

### Queue order, line speed and folder import

- **Queue order** (Downloads page, `GET/PUT /api/v1/queue/order`): new jobs go
  by priority then oldest (the default), to the bottom, to the top, or by size
  with the smallest first. "Start small jobs first" lets a job that finishes
  within the set time at the measured line speed start ahead of the larger jobs
  of its priority. "Between users" (`owner_order`) is `position` (the
  queue as it is) or `users`: one job per user in turn, weighted by each user's
  priority weight (see [Users](users.md)).
- **Measured line speed** (`GET /api/v1/line-speed`): Gonzo takes the 90th
  percentile of the average rate of recent sustained 10 second windows of
  downloading, leaves out idle windows and windows held back by the bandwidth
  limit, and blends it into a stored figure that survives a restart. The first
  figure needs three sustained windows. Until then a limit given as a percent
  of the line speed (Downloads speed limit, or a schedule rule) does nothing, and
  the page says so; it takes effect when the figure arrives and follows it as
  it moves.
- **Import NZB folder** (`POST /api/v1/queue/import-folder`): reads a folder
  on the server through the same intake as the watched folder (stable files,
  size cap, duplicate and NZB checks). The path must be absolute, without `..`
  and readable by the Gonzo process. The files stay where they are; only the
  watched folder itself moves what it took into `.processed`.
- **Schedule rule "Disable a server"**: turns the chosen servers off for the
  rule's window (the rule needs an end time) and puts each back as it was when
  the window ends. A server that was off before the window stays off, and one
  you switch on during the window stays on. The state to restore is stored, so
  a restart inside the window does not lose it.

## 7. Recovery behaviour

Spec section 14: the application owns all database writes, state changes are
transactions, and progress is checkpointed at bounded intervals. After a
crash, an OOM kill, a power loss or a forced stop, Gonzo reconciles at start.
Readiness stays 503 until that is done. The result is logged as one
`startup reconciliation` line (counts of requeued, failed and recovered
jobs, missing outputs, orphan directories).

| What was interrupted                                                   | What happens at the next start                                                                                                                                                                                                                                                                                                                 |
| ---------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| A submission                                                           | An NZB upload, URL or SABnzbd add is acknowledged only after the job is recorded in the database, so an acknowledged job is never lost; a job that was not acknowledged may not exist.                                                                                                                                                         |
| Downloading                                                            | Job goes back to `queued` and continues from its checkpoints. Checkpoints are written about every 5 seconds and on clean shutdown, so after a crash the work since the last checkpoint is downloaded again (a few seconds of articles per job, not the whole job).                                                                             |
| Fetching the NZB from a URL                                            | Requeued if the NZB was stored, otherwise failed with an explanation (submit it again).                                                                                                                                                                                                                                                        |
| Downloading, with its last article written and the final fsync running | Post-processing may already have run on the data (verify, repair, extract), but nothing about it is recorded before the final checkpoint commits: after a power loss or a crash the job is `downloading` with the previous bitmap, goes back to `queued`, downloads what the bitmap does not claim and is post-processed again from the start. |
| Verifying, repairing or extracting                                     | The interrupted stage runs again from its start on the data in the incomplete directory. If that data is gone the job fails with an explanation. Worker processes never write to the database; a half-finished stage leaves nothing published.                                                                                                 |
| Publishing (`finalizing`)                                              | Output is published only after processing and validation succeed. If the final rename already happened the job is completed; otherwise the publish runs again from the data in the incomplete directory, without the job passing through `failed` (it fails with an explanation if the data is gone).                                          |
| A completed job whose output has gone missing                          | Left as is and reported in the `startup reconciliation` log line (`missing_output`); Gonzo never invents or re-creates a completion.                                                                                                                                                                                                           |
| A torrent that seeds (`completed`, seeding recorded)                   | Start-up reconciliation keeps its directory and its piece state, and seeding resumes from them once the client is up; if the files are gone it ends as `missing`. A crash between the publish and the seeding record leaves the output published and the job completed, without seeding.                                                       |
| Directories in `incomplete` that match no job                          | Reported as `orphans`, never deleted. Remove them yourself if they are leftovers.                                                                                                                                                                                                                                                              |
| Worker subprocesses                                                    | Started and supervised by Gonzo in their own process group. On shutdown the group gets SIGTERM, then SIGKILL after a 5 second grace, and is reaped, so none outlive Gonzo. After a hard kill of the whole container nothing survives, as the container's processes die with it.                                                                |

Rules that make this safe: cleanup only touches files a job owns; source
files for a retry are kept until the output is published.

Cross-protocol retry (GONZBD-319) keeps its attempts in the database, one per
failed job and protocol, so a restart never repeats a search that was made. A
search a stop interrupted is marked failed at the next start and is not run
again; the failed job it was for is left as it is.

Not recoverable by design: anything not yet acknowledged, the contents of a
database that was lost without a backup, and the incomplete files of a job
whose directory was deleted (the job is downloaded again, or fails if its
NZB is no longer stored).

### Removing history

The History screen removes finished jobs by selection or, with Clear failed,
by filter (`DELETE /api/v1/history`). Only the rows go by default; published
output stays on disk. With "Also delete the files on disk" (`delete_files`)
Gonzo deletes the job's published output, but only when it lies inside the
complete folder or a category folder, and the job's own folder in the
incomplete directory. A job whose files cannot be deleted keeps its history
row, so the request can be repeated. `GET /api/v1/history/export.csv` streams
the same filters as CSV; cells that start with `=`, `+`, `-` or `@` get a
leading quote so spreadsheets do not run them.

## 8. Graceful shutdown

On SIGTERM (`docker stop`, `docker compose stop`, Kubernetes pod deletion)
Gonzo:

1. turns readiness to 503 and answers writes with 503;
2. stops accepting new work (intake, watch folder);
3. writes a final checkpoint for every running download (files synced, then
   the progress in one transaction);
4. cancels post-processing and workers (SIGTERM to each worker's process
   group, SIGKILL after 5 seconds) and waits for them to exit;
5. stops the HTTP server and closes the database.

`shutdown_timeout` (default `30s`, `GONZO_SHUTDOWN_TIMEOUT`, 1s to 30m)
bounds steps 3 and 4. If it expires, Gonzo logs an error and exits non-zero;
the next start recovers as in section 7. Set the container's stop grace
period above it: `stop_grace_period: 45s` in the compose file, because
Docker's default of 10 seconds is shorter than the default shutdown timeout.

## 9. Upgrades

1. **Back up** (section 6). When the update check is on and a newer release
   is found, About offers **Back up now** for exactly this step. Migrations are forward-only. Gonzo also writes a
   "Before upgrade" backup by itself on the first start of a new version,
   before migrations run (see [backup.md](backup.md#before-an-upgrade)), but
   a copy you took and stored elsewhere is the one that survives a lost volume.
2. Read the release notes for the new version.
   When Gonzo starts, an instance name still at the old pre-rename default is changed
   to `Gonzo` (see [upgrading-to-gonzo.md](upgrading-to-gonzo.md)); a name you chose is kept.
3. Pull or build the new image, then `docker compose up -d --wait`. Compose
   stops the old container gracefully (section 8) and starts the new one.
4. On start Gonzo applies any pending schema migrations, each in its own
   transaction, before reporting ready (readiness is 503 meanwhile). Check
   `docker compose logs gonzo` for the `ready` line.

`gonzod version` (for example `docker compose run --rm --no-deps gonzo
version`) prints the version of an image.

Schema 0460 gives every job a source kind (`jobs.kind`): the jobs already in the
database become `nzb`, and the daily byte and job counts of the statistics are
copied into the new per-protocol rollup as `nzb`. An older version does not
read the new column and ignores the new table.

Schema 0615 adds `stats_debrid_cache`, one row per debrid cache check (time, account,
`cached`, `not_cached` or `unknown`) for the cache hit rate. A statistics reset and the
13-month retention delete the rows; an older version ignores the table.

Schema 0585 adds `activity.params` (the values of an activity entry that a client words itself, empty for the
entries that have none); an older version does not read the column.
Schema 0595 adds `notification_events.code` and `params` (the code and values of a notification event that carries no sentence, `seeding.goal_reached` and `torrent.killswitch`; empty for every older row); an older version does not read them.
Schema 0600 adds the table of the jobs a PAR2 repair saved (`stats_repair_save`, one row per
job) and fills it from the jobs that finished after a repair. An older version ignores it.

### Rollback limits

- **Downgrading is not supported after a migration ran.** Migrations only go
  forward. An older binary that finds a newer schema refuses to start with
  `database schema version N is newer than this binary supports; upgrade
Gonzo` and does not touch the database.
- To go back: stop Gonzo, start the **old** image, and restore the backup
  you took before the upgrade (section 6, using the old image's
  `gonzod restore`). Anything done after that backup (queue changes, new
  history, settings) is lost; restore only brings back the state of the
  backup. An archive from a newer Gonzo than the running binary is refused
  at restore; an older archive is migrated at the next start.
- If the new version fails to start before it migrated anything, plain
  rollback to the old image is fine; check the logs for a migration error. A
  migration runs in a transaction, so a failed one leaves the previous
  schema in place.
- A restored database keeps `gonzo.db.pre-restore`: to undo a restore, stop
  Gonzo and move it back to `gonzo.db`.
- Pin the image to a version tag instead of `latest` so an upgrade is always
  a conscious change.

## 10. Logs

Logs are one JSON object per line on stderr (`docker compose logs`), with
credentials, API keys and sensitive URL parameters redacted. For a terminal
set `GONZO_LOG_FORMAT=text`. `GONZO_LOG_LEVEL` is `debug`, `info`
(default), `warn` or `error`. The startup line logs the effective
configuration with secrets masked. Per-request lines record method, path
(never the query's secrets), status and duration. Successful routine polls
(health probes, read-only SABnzbd API calls such as `mode=queue` and
`mode=history` without a `name` action, and GETs of the JSON API) are logged
at `debug`; changes, errors and requests that take a second or more are logged at
`info`. Set `GONZO_LOG_LEVEL=debug` to see every request. See
[metrics.md](metrics.md#logs) for the format and what is redacted. Use
Docker's log driver options (`max-size`, `max-file`) to cap their size.

## 11. Metrics

`GONZO_METRICS=true` serves Prometheus text at `/metrics`, including
container CPU and memory figures when cgroup v2 is available. A request needs
a key with the `metrics` scope or the main API key
(`Authorization: Bearer <key>`), or must come from the trusted network when
that switch is on. The switch can also be set in Settings, Metrics, and the
stored value wins. It is off by default (404). The Diagnostics view and `GET /api/v1/metrics` work either way. The
metric reference and a scrape configuration are in [metrics.md](metrics.md).

## 12. Security notes for operators

- The first visitor to a new instance creates the admin account: do not
  expose a fresh instance to an untrusted network before doing it.
- The SABnzbd-compatible API authenticates with API keys, not the session.
  Keep the main key private; give anything that only submits NZBs the
  NZB-only key. Rotate keys in Settings, **API access**.
- NZB URL submission fetches `http`/`https` URLs and refuses loopback,
  private and link-local addresses unless you set
  `GONZO_URL_FETCH_ALLOW_PRIVATE=true` (needed if your indexer is on your
  LAN).
- Masking in the UI is not encryption. Secrets are stored in the database
  in the clear, protected only by file permissions and the state volume;
  in backups they are encrypted with the backup key (`backup.key`, beside
  the database), so the key protects a backup copied away, not the instance's
  own disk. TLS to providers and NZB URLs is validated.
- Behind a proxy, set `GONZO_TRUSTED_PROXIES` correctly; see
  [reverse-proxy.md](reverse-proxy.md).
