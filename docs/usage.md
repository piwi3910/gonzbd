# Using gonzbd

A tour of the web interface and the features behind it. Every screen is also
reachable from the command menu and the keyboard shortcuts.

## Queue and jobs

The queue lists jobs that are downloading or waiting, with progress, speed and
time left. You can pause and resume jobs or the whole queue, change priority
(Low, Normal, High, Force), reorder, cancel, and act on several jobs at once.
A job added while the same release is already queued or in history can be
flagged as a duplicate. A pre-download **health check** estimates from a few
articles whether a job can be completed.

Open a job to see its files, per-server article counts, log, and an
explanation of its state (for example why it waits: a paused queue, a schedule,
or free space below the floor). Jobs with a password-protected archive take
the password in the job's details or in the NZB's metadata; failed jobs can be
retried.

## Adding NZBs

- the **Add** button (upload, URL or paste),
- the **watched folder** (`GONZBD_WATCH_DIR`): drop `.nzb` files into it; a
  sub-folder name selects the category; handled files move to `.processed/` or
  `.failed/` ([Configuration](configuration.md)),
- the **SABnzbd-compatible API**, used by Sonarr, Radarr and similar tools
  ([Sonarr and Radarr](sonarr-radarr.md)),
- the native API (`POST /api/v1/jobs`, see [API](api.md)).

A submission is acknowledged only after it is stored durably.

## Post-processing

After the download gonzbd verifies and repairs with PAR2, extracts RAR and
ZIP archives (including multi-volume and nested sets, within the safety
rules in [Archive formats](archive-formats.md)), can extract RAR sets while
the download runs (direct unpack), deobfuscates file names, cleans up archives
and PAR2 files, and publishes the result into the complete folder. Repair and
extraction run in supervised worker processes. Output is published only after
validation. The level of post-processing is set per category or job.

## Categories

A category has a destination folder inside the complete directory, a default
priority and a post-processing level. Create one per app (for example `tv`,
`movies`). Jobs without a category use the default; unknown names fall back
to the default.

## History

History lists finished jobs with status, size, time taken and the output path.
Filter, search, retry failed jobs, delete entries (optionally with their
files) and export to CSV. Retention can be set so history does not grow without
bound. Statistics (volume per day, per server and category, durations,
failures, a heat map) are on the **Statistics** screen.

## Speed limit and scheduler

The header has a speed limit menu with presets. The **Scheduler** applies
rules by day and time: pause, limit speed, or restrict categories, with
temporary overrides. Quotas per server can be forecast. See
[Configuration](configuration.md#scheduler).

## Servers and tuning

**Servers** holds your providers with priorities, connection ceilings, TLS
and a login test. Adaptive tuning adjusts the number of connections it really
uses and pipeline depth per server within the ceiling you set, shows what it
changed and can undo it. Missing articles fall back to the next server.

## Notifications

Under **Settings, Notifications**: channels (ntfy, email, webhook
and Apprise), signed outbound **webhooks** with delivery log and test, and **web
push** notifications to browsers. The activity log records what happened.

## Users, sign-in and API access

Admins and viewers, passwords, TOTP, passkeys, kiosk users with a token only,
and per-app API keys with scopes: see [Users and API keys](users.md) and
[Security](security.md).

## Backup and restore

Settings, servers, users, jobs and history are one SQLite database. Back it up
from the UI or with `gonzbd backup`; restore with `gonzbd
restore`. Secrets are in a separately encrypted part. See
[Backup and restore](backup.md).

## Diagnostics

The **Diagnostics** screen shows the likely limit of the current download
(network, decode, disk, CPU), per-stage figures, a small built-in benchmark
and a redacted support bundle you can attach to a bug report. Logs are
available live in the UI and as JSON lines on stderr. Prometheus metrics and a
Grafana dashboard are described in [Metrics and logs](metrics.md).
