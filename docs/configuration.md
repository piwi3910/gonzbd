# Configuration reference

gonzbd has two kinds of configuration:

- **Startup configuration**: environment variables (`GONZBD_*`) and an
  optional JSON file. Needs a restart to change. Listed below.
- **Runtime settings**: stored in the database and changed in the web UI
  (Settings view) or the native API: Usenet servers and their connection
  limits, categories, API keys, the bandwidth limit and schedules, history
  retention, what happens to files when a job is cancelled, and the admin
  password. They are part of a backup ([backup.md](backup.md)).

## Precedence

Defaults, then the JSON file, then environment variables (later wins).
`gonzbd serve` validates everything before it opens anything and exits with
an error naming the key when a value is wrong. Unknown keys in the JSON file
are rejected. A configured directory that does not exist is created; one
that exists must be a writable directory.

## The JSON config file

Optional. Pass it with `gonzbd serve -config /path/config.json` or the
`GONZBD_CONFIG` environment variable (it is also read by the offline
`backup` and `restore` commands). In the container, mount it read-only and
set the variable:

```yaml
environment:
  GONZBD_CONFIG: /etc/gonzbd/config.json
volumes:
  - ./config.json:/etc/gonzbd/config.json:ro
```

```json
{
  "base_url": "/gonzbd",
  "trusted_proxies": ["172.16.0.0/12"],
  "shutdown_timeout": "45s",
  "repair_workers": 1,
  "extract_workers": 2
}
```

Every key below has the JSON name in the first column. Environment
variables exist for each key except where noted.

## Startup settings

Defaults are those of the container image, which sets the four directory
variables. Where the bare binary differs it is stated.

### Network and logging

| Key (JSON)         | Environment variable      | Default       | Meaning                                                                                                                                                                             |
| ------------------ | ------------------------- | ------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `listen`           | `GONZBD_LISTEN`           | `:8080`       | Address and port to serve on (`host:port`, port 1-65535).                                                                                                                           |
| `base_url`         | `GONZBD_BASE_URL`         | empty         | URL path prefix when served under a sub-path, for example `/gonzbd`. Must start with `/`, no trailing `/`. See [reverse-proxy.md](reverse-proxy.md).                                |
| `trusted_proxies`  | `GONZBD_TRUSTED_PROXIES`  | none          | CIDRs or bare IPs of reverse proxies whose `X-Forwarded-For` / `X-Forwarded-Proto` are believed. Env: comma-separated. For any other peer the headers are ignored.                  |
| `log_level`        | `GONZBD_LOG_LEVEL`        | `info`        | `debug`, `info`, `warn` or `error`.                                                                                                                                                 |
| `log_format`       | `GONZBD_LOG_FORMAT`       | `json`        | `json` (one object per line) or `text` (`key=value`, for a terminal). Both redact secrets.                                                                                          |
| `metrics_enabled`  | `GONZBD_METRICS`          | `false`       | Starting value of the `/metrics` switch; Settings changes it at run time and the stored value wins. See [metrics.md](metrics.md).                                                   |
| `shutdown_timeout` | `GONZBD_SHUTDOWN_TIMEOUT` | `30s`         | Bound on a graceful shutdown (final checkpoints, stopping workers). `30s` style or seconds; 1s to 30m. Set the container stop grace period above it.                                |
| `trusted_origins`  | `GONZBD_TRUSTED_ORIGINS`  | none          | Extra `Origin` values (`scheme://host[:port]`) accepted on state-changing browser requests, for a proxy that rewrites `Host`. Env: comma-separated. Same-origin is always accepted. |
| `public_url`       | `GONZBD_PUBLIC_URL`       | none          | The address users reach gonzbd at (`scheme://host[:port]`). Passkeys use its host as the relying party id; behind a reverse proxy they need it. See [users.md](users.md).           |
| `secure_cookie`    | `GONZBD_SECURE_COOKIE`    | `false`       | Always set `Secure` on the session cookie. When false it still follows TLS or a trusted proxy's `X-Forwarded-Proto: https`.                                                         |
| `memory_budget`    | `GONZBD_MEMORY_BUDGET`    | `0` (256 MiB) | Bytes of decoded article data in flight or buffered; 16 MiB to 64 GiB. Also sizes the tuner's slot budget.                                                                          |

### Directories

| Key (JSON)       | Environment variable    | Default (image)         | Meaning                                                                                                           |
| ---------------- | ----------------------- | ----------------------- | ----------------------------------------------------------------------------------------------------------------- |
| `state_dir`      | `GONZBD_STATE_DIR`      | `/config`               | SQLite database (`gonzbd.db`) and lock file. The only place state is stored. Local disk.                          |
| `incomplete_dir` | `GONZBD_INCOMPLETE_DIR` | `/downloads/incomplete` | Per-job working directories: partial downloads, PAR2 and extraction work.                                         |
| `complete_dir`   | `GONZBD_COMPLETE_DIR`   | `/downloads/complete`   | Published output. Category folders live inside it. Keep on the same filesystem as `incomplete_dir`.               |
| `temp_dir`       | `GONZBD_TEMP_DIR`       | `/downloads/tmp`        | Scratch space. The bare binary's default is `/tmp/gonzbd`.                                                        |
| `watch_dir`      | `GONZBD_WATCH_DIR`      | empty (off)             | Folder polled for `.nzb` files; sub-folder name is the category. Handled files go to `.processed/` or `.failed/`. |

The state directory also holds `gonzbd.lock`: one instance per state
directory.

### Storage safety

| Key (JSON)            | Environment variable         | Default              | Meaning                                                                                                                |
| --------------------- | ---------------------------- | -------------------- | ---------------------------------------------------------------------------------------------------------------------- |
| `min_free_incomplete` | `GONZBD_MIN_FREE_INCOMPLETE` | `1073741824` (1 GiB) | Free-space floor in bytes on `incomplete_dir`. Below it, running jobs wait instead of failing. `0` disables the check. |
| `min_free_complete`   | `GONZBD_MIN_FREE_COMPLETE`   | `1073741824` (1 GiB) | Free space kept on `complete_dir` when output must be copied there (across filesystems). `0` disables the check.       |

### Post-processing

| Key (JSON)          | Environment variable       | Default | Meaning                                                                                                                                             |
| ------------------- | -------------------------- | ------- | --------------------------------------------------------------------------------------------------------------------------------------------------- |
| `cleanup_archives`  | `GONZBD_CLEANUP_ARCHIVES`  | `true`  | Remove archives and PAR2 files from a job's output after successful extraction and publication. `false` publishes them next to the extracted files. |
| `direct_unpack`     | `GONZBD_DIRECT_UNPACK`     | `true`  | Extract multi-volume RAR sets while the download runs, starting when the first volume is complete.                                                  |
| `max_extract_depth` | `GONZBD_MAX_EXTRACT_DEPTH` | `1`     | How many levels of archives inside an extracted archive are extracted as well, 0-5 (`1` is one nested level).                                       |
| `repair_workers`    | `GONZBD_REPAIR_WORKERS`    | `1`     | Concurrent PAR2 repair worker processes (at least 1).                                                                                               |
| `extract_workers`   | `GONZBD_EXTRACT_WORKERS`   | `2`     | Concurrent extraction worker processes (at least 1).                                                                                                |
| `worker_nice`       | `GONZBD_WORKER_NICE`       | `10`    | Nice value (0-19) workers run at; higher yields CPU to downloading and the UI.                                                                      |

Supported archive formats and what is refused are in
[archive-formats.md](archive-formats.md).

### Access and provisioning

| Key (JSON)                | Environment variable             | Default | Meaning                                                                                                                                                                                                                               |
| ------------------------- | -------------------------------- | ------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `api_key`                 | `GONZBD_API_KEY`                 | empty   | When set, replaces the stored main API key (SABnzbd-compatible API; `/metrics` accepts it too) at startup. Empty keeps the stored key, generated on first use. A secret: prefer Docker secrets or an env file with tight permissions. |
| `nzb_key`                 | `GONZBD_NZB_KEY`                 | empty   | Same for the NZB-only key, which may only add jobs.                                                                                                                                                                                   |
| `url_fetch_allow_private` | `GONZBD_URL_FETCH_ALLOW_PRIVATE` | `false` | Let NZB URLs resolve to loopback, private and link-local addresses (an indexer on your LAN). The runtime setting of the same name, once set, takes precedence.                                                                        |

### Variables that are not config keys

| Variable                 | Used by                      | Meaning                                                                                                 |
| ------------------------ | ---------------------------- | ------------------------------------------------------------------------------------------------------- |
| `GONZBD_CONFIG`          | `serve`, `backup`, `restore` | Path of the JSON config file (same as `-config`).                                                       |
| `GONZBD_BACKUP_PASSWORD` | `backup -url ...`            | Admin password for an online backup. Environment only, never a flag.                                    |
| `PUID`, `PGID`           | `serve`                      | Start as root and drop to these numeric, non-zero ids. Both required. See [container.md](container.md). |

Environment variable values for booleans accept `true`/`false` (and the
other forms Go's `strconv.ParseBool` reads, such as `1` and `0`).

## General, Network and proxy, Appearance, About

These Settings panes store their values in the database. A value the
environment or the config file sets (the table above) wins over a stored one
and is shown read-only in the pane.

| Pane              | Setting                                                                                | Applies                                                                                           |
| ----------------- | -------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------- |
| General           | Instance name (the end of the browser tab title)                                       | At once                                                                                           |
| General           | Time zone: the **same** setting as the Scheduler's time zone, not a second one         | At once                                                                                           |
| General           | Base URL (`base_url`)                                                                  | After a restart; the pane says so until the running and the saved value agree                     |
| Network and proxy | Trusted proxies (`trusted_proxies`) and public URL (`public_url`)                      | After a restart, with the same notice. A value set by the environment is read-only in the pane    |
| Network and proxy | Listen address (`listen`)                                                              | Shown, not editable: set `GONZBD_LISTEN`; needs a restart                                         |
| Network and proxy | Outbound proxy (`http://`, `https://` or `socks5://`, optionally `user:password@host`) | At once, for NZB URL fetches, webhooks and the update check. Usenet connections do not use it     |
| Appearance        | Theme and density of the signed-in user                                                | At once; saved in that user's preferences, other users keep their own                             |
| About and updates | Version, commit, build date, Go version and the licences of built-in components        | Read-only. `commit` and the build date are empty for a build that was not stamped by the Makefile |
| About and updates | Check for new releases                                                                 | Off by default                                                                                    |

The stored base URL, public URL and trusted proxies are read before the
listener starts. A stored value that no longer validates is ignored with a
warning in the log.

### Outbound proxy

NZB URL fetches normally connect straight to the target and refuse private,
loopback and link-local addresses unless `url_fetch_allow_private` is on. With
an outbound proxy set the connection goes to the proxy, so the check is made
on the target the fetch asks for before the request: a literal address, or
every address its name resolves to on this host. A name this host cannot
resolve is left to the proxy. The proxy address itself may be on a private
network. Webhook calls use the proxy when one is set, else the proxy of the
environment (`HTTPS_PROXY`) as before. The password in the proxy address is
shown as `********` and is kept when the pane saves the masked form back.

### Update check

Off until an admin turns it on under About and updates. When on, gonzbd asks
`https://api.github.com/repos/piwi3910/gonzbd/releases/latest` at most once a
day (the attempt counts even when it fails, so a failure is retried a day
later), through the outbound proxy. The request carries the user agent
`gonzbd/<version>` and nothing else that identifies the installation or the
user. A failed check is quiet: no error is shown, only "could not be reached"
next to the time of the last check. A release newer than the running version
is shown in the pane and recorded once as an activity entry of type
`update.available`, which notification channels, webhooks and push devices can
subscribe to as the event "Update available". Pre-releases and drafts are
ignored.

## Go runtime memory limit

With a cgroup v2 memory limit (Docker `--memory`, compose `deploy.resources.limits.memory`), `serve` sets the Go soft memory limit (`GOMEMLIMIT`) to nine tenths of that limit. Set `GOMEMLIMIT` yourself to override.

## Commands

`gonzbd <command>`; the image's default is `serve`.

| Command                              | Purpose                                                                                                                                                                |
| ------------------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `serve [-config file]`               | Run the downloader, web UI and APIs.                                                                                                                                   |
| `backup -o file.tar.gz ...`          | Write a backup archive: online with `-url http://host:port -user admin` and `GONZBD_BACKUP_PASSWORD`, or offline with the state directory. See [backup.md](backup.md). |
| `restore [-config file] file.tar.gz` | Restore an archive into the state directory (offline only).                                                                                                            |
| `healthcheck [-probe ready]`         | Probe the local instance (exit 0 when the probe answers 200). The image's `HEALTHCHECK` runs it.                                                                       |
| `version`                            | Print the version.                                                                                                                                                     |
| `bench`                              | Benchmark the download engine against synthetic servers (diagnostic; see [spikes/benchmarks.md](spikes/benchmarks.md)).                                                |
| `repair`, `extract`                  | Worker modes that gonzbd starts itself. Not for manual use.                                                                                                            |

## Runtime settings in the UI

| Settings section        | What it controls                                                                                                                                              |
| ----------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Servers and credentials | Usenet providers: host, port, TLS, credentials, role, priority, connection ceiling, pipeline depth, retention, shared account limits, quota, tuning overrides |
| Storage                 | Read-only view of the directories above with free space and floors                                                                                            |
| Categories              | Name, destination folder inside `complete_dir`, default priority, post-processing level                                                                       |
| Scheduling              | A link to the Scheduler page (below)                                                                                                                          |
| Downloads               | History retention and what happens to files when a job is cancelled                                                                                           |
| API keys                | Main key and NZB-only key: reveal, regenerate                                                                                                                 |
| Import                  | SABnzbd configuration import ([sabnzbd-migration.md](sabnzbd-migration.md))                                                                                   |
| Backup                  | Download a backup archive                                                                                                                                     |

A server's retention (days, 0 = unknown or unlimited) decides order, it never
forbids a server: for an article whose NZB file is dated before a server's
retention, gonzbd asks the servers that reach it first and this one after
them. If no server's retention reaches the article, the servers are asked in
their normal order, because providers often keep articles longer than they
advertise. An NZB file without a date is never reordered.

Each job records the bytes every server delivered for it, saved at the
download checkpoints. A job's cost is those bytes over the server's quota
times its block price; a monthly price is not attributed to a job. The
Statistics quota card names the most expensive job of the month and, when
fallback servers were asked for many articles a primary had failed (timeouts
or errors, not "missing"), suggests how to lower block use.

Connection counts configured per server are ceilings, not targets: adaptive
tuning decides the connections actually used and shows its decisions in the
Servers view.
A cold-started server (no measured value saved) begins at 4 connections and
doubles every 3 s while each step raises goodput roughly in proportion, so a
download lasting seconds still gets its useful connection count. At the first
step that gains less it stops doubling and continues with small steps judged
over 10 s windows. Servers that were tuned before keep their saved value.

### Scheduler

The Scheduler page (`#/scheduler`) holds the rules that change speed and
pausing by time of day. A rule has a name, days, `from` and `until`, an action
(pause or resume downloads, limit the speed or run at full speed, pause or
resume post-processing), optional categories, a "let Force-priority jobs ignore
this rule" flag and an on/off switch. Times are read in the schedule's time
zone, including daylight saving. An `until` at or before `from` runs overnight.
A rule without `until` holds until the next rule for the same setting starts,
which is how rules saved before windows existed behave. Where rules for one
setting overlap, the one later in the list wins. "Pause schedule" switches every
rule off without deleting them.

What holds a setting, highest first:

1. A manual change (top bar, queue page, API, SABnzbd API). It holds until the
   next time a rule for that setting starts or ends.
2. A timed pause or limit (`pause_until`, `limit_until` on `PUT /api/v1/status`).
   Rule boundaries do not lift it. When it ends, the rule in force for that
   setting takes over again.
3. The rule in force.

Vacation mode (below) sits between the manual change and the rest: it outranks
timed changes and rules, a manual pause made while it runs still wins.

`GET /api/v1/schedules/effective` returns the resolved week, the rule in force
now and the next change; `GET /api/v1/status` reports `limit_source: "rule"`
while a rule set the limit. The `schedule` event topic reports rules starting
and ending.

#### Rules for categories

A rule with categories holds for the jobs of those categories only (names are
matched without regard to case; `*` is the default category):

- A pause rule holds back the queued and running jobs of those categories.
  Other categories keep downloading. A running job that is held gives up its
  download slot, so the jobs of other categories are not starved; it takes a
  slot again when the pause ends. The queue names the rule that holds a job.
- A bandwidth rule caps the combined speed of the jobs of its categories. The
  global limit still applies to everything, and jobs of other categories share
  what is left of it.
- A post-processing pause holds back repair and extraction for those categories.

For one category and one setting the rule later in the list wins, so a resume
rule for the category ends a pause rule for it. A rule without `until` holds
until a later rule for the same setting starts for one of its categories. A
manual change of the setting, a timed change and vacation mode outrank category
rules like they outrank global ones. The week grid keeps showing the global
state; an hour in which a category rule holds carries a dot, and the rule in
force and the next change name the categories.

"Let Force-priority jobs ignore this rule" only matters for a pause rule:
forced jobs run through a pause, and with the box cleared
`POST /api/v1/jobs/{id}/force` answers 409 (`schedule_rule`) while that rule is
in force, for a rule with categories for jobs of those categories.

#### Overrides

The Overrides card of the Scheduler page holds three switches, read and
written with `GET` and `PUT /api/v1/schedule/overrides` (writes need an
administrator):

- **Vacation mode** runs everything at full speed, day and night, until the end
  of a chosen day in the schedule's time zone (at most 366 days ahead). It
  overrides every timed and rule-based pause and limit, rules for categories
  included. A manual pause made during vacation mode still wins. When the day
  has passed it switches itself off, records an entry in the activity log and
  the rules take over again.
- **Pause when disk is below** is a free-space threshold (0 or an empty box is
  off). Before each job starts, the incomplete and the complete folder are
  checked; while either has less free space than the threshold no new job
  starts. The waiting jobs show the reason in the queue and the activity log
  records when the hold starts and ends. Jobs that are already running are not
  stopped by it, they keep to the free-space floor of the incomplete folder
  (`min_free_incomplete`). A forced job does not start either.
- **Lower worker priority while you use the NAS** gives repair and extraction
  children that start inside a window of the day a nice value (default 15, from
  08:00 to 23:00, off until switched on). The window is read in the schedule's
  time zone, and a child keeps the value it started with. The nice value is
  never lower than `worker_nice`. Nice value and hours can be changed through
  the API (`worker_priority` in the overrides).

Both the vacation date and the threshold are checked when saved: a 400 names
the field, for example `vacation.until`.
