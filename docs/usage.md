# Using gonzbd

A tour of the web interface and the features behind it. Every screen is also
reachable from the command menu and the keyboard shortcuts.

## Queue and jobs

The queue lists jobs that are downloading or waiting, with progress, speed and
time left. You can pause and resume jobs or the whole queue, change priority
(Low, Normal, High, Force), reorder, cancel, and act on several jobs at once.
A job added while the same release is already queued or in history can be
flagged as a duplicate; the Add NZB dialog also shows a similar release (the
same episode or movie in another quality) with the original, a link to it and
the duplicate action that will apply to the new job. A pre-download **health check** estimates from a few
articles whether a job can be completed.

Open a job to see its files, per-server article counts, log, and an
explanation of its state (for example why it waits: a paused queue, a schedule,
or free space below the floor). Jobs with a password-protected archive take
the password in the job's details or in the NZB's metadata; failed jobs can be
retried.

## Status in the tab and on the app icon

While gonzbd runs in a browser, minimised or behind other windows, the tab shows
what the queue is doing:

- **Downloading:** the title reads `↓ <rate> · 3 queued · 61% — Queue · gonzbd`
  (the unit follows your speed-unit preference; the percentage is the progress of
  the whole queue), the icon gets a blue progress ring around the logo, and the
  badge shows 3.
- **Paused:** `⏸ Paused · 3 queued — Queue · gonzbd`, an amber ring with a pause
  mark, and the badge shows 3.
- **Only post-processing:** `⚙ Extracting 40% — Queue · gonzbd`, a violet ring, and
  the badge shows the jobs being processed.
- **Idle:** the normal title and icon, and the badge is cleared.

The numbers come from the event stream the page already has open, so a
background tab keeps up to date without polling, and the title, icon and badge
change at most once a second. The icon is drawn at the screen's pixel density.

The number on the taskbar or dock icon uses the Badging API, which exists for an
**installed** app (Settings, Phone and desktop app) in Chromium browsers: Chrome,
Edge and Brave show it on the taskbar on Windows, in the dock on macOS and in the
launcher on Linux that supports badges. Firefox and Safari have no Badging API
for web apps, so they show the title and the icon only; nothing breaks there.

Turn it off under Settings, Appearance, **Show download status in the browser
tab and app icon**. It is on by default, kept in this browser for your account
(each user of a shared computer has their own choice), and the plain title and
icon come back at once. Viewers see it too.

## Adding NZBs

- the **Add** button (upload, URL or paste),
- the **watched folder** (`GONZBD_WATCH_DIR`): drop `.nzb` files into it; a
  sub-folder name selects the category; handled files move to `.processed/` or
  `.failed/` ([Configuration](configuration.md)),
- the **SABnzbd-compatible API**, used by Sonarr, Radarr and similar tools
  ([Sonarr and Radarr](sonarr-radarr.md)),
- the native API (`POST /api/v1/jobs`, see [API](api.md)).

A zip, 7z or rar that holds several NZBs, dropped in the watched folder or
uploaded, becomes one job per NZB, named after the NZB file (folders inside the
archive are dropped) and filed in the category of the sub-folder or upload.
Other files in the archive are ignored. The archive is refused as a whole when
it is password protected, holds another archive, has an entry that is a link or
would leave its folder, holds more than 100 files or more than 256 MiB
uncompressed, or holds an NZB over the size limit. Duplicates are judged for
each NZB on its own, by the duplicate action of its category: an NZB that is an
exact copy of a job (or of another NZB of the archive) is skipped under the
action refuse and listed, in the upload result, in a `<name>.refused.txt` beside
the archive in `.processed/` and in the activity log, and the other NZBs are
added. An archive of nothing but copies goes to `.failed/`. The jobs are
recorded together in one step, and a watched archive that is seen again after a
crash adds nothing twice.

### A list of links

The **Link list** tab of the Add dialog takes many links at once: paste them,
one per line, or choose a `.txt` file. Blank lines and lines that start with
`#` are skipped. A list holds at most **100 links**; a longer one is refused
before anything is fetched, so split it. Each link becomes its own job, and the
category, priority, post-processing level, archive password, output folder and
"paused" choice of the dialog apply to all of them. The category is the one you
chose; with "Auto" each job is filed by its category aliases, its NZB's category
tag and the category match names, as for any other submission. A single NZB name
cannot apply to a list, so renaming is off on this tab.

Every link goes through the same URL fetch as the **From URL** tab and
`POST /api/v1/jobs`: only `http` and `https` links, the address policy
(private, loopback and link-local targets stay blocked unless
`url_fetch_allow_private` is on), the outbound proxy, the redirect, size and time
limits, NZB validation, category aliases and the **duplicate action of the
category**. A link is fetched and checked before its
job is recorded, so a bad link leaves no failed job behind.

Fetches are paced: at most 4 links are fetched at once (the same limit as
background URL fetches), and the jobs of a group are recorded in list order
before the next group is fetched, so the first of two identical NZBs is the
original and memory holds at most four NZBs. The dialog shows that it is working and
answers when every link has been handled. A link that repeats an
earlier line is not fetched twice.

The answer lists every line, in order:

| Result            | Meaning                                                                                                                                                                                                                                                         |
| ----------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Added             | A job was recorded (its name links to the job).                                                                                                                                                                                                                 |
| Duplicate         | The NZB is a copy of an existing job or of an earlier line. With the action `refuse` the line is skipped and the original is named; with `allow`, `pause`, `fail` or `backup` a job is added and handled as the action says; the answer names the action taken. |
| Invalid           | The reason is given: a scheme other than http or https, an address that is blocked, an HTTP error, a response that is not a supported NZB, an NZB over the size limit, a timeout.                                                                               |
| Not supported yet | A magnet link or a `.torrent` link. Torrents are not downloaded yet; the line is reported and nothing is fetched.                                                                                                                                               |

Secrets in a link's query string (`apikey`, `r`, tokens) are redacted in the
answer, the job's source and the log. The native API takes the same list:
`POST /api/v1/jobs/links` with JSON `{"links": [...]}` or `{"text": "..."}` plus
the options `category`, `priority`, `post_process`, `password`, `output_dir`,
`start_paused` and `allow_duplicate`, and answers per line (see
[API](api.md) and `api/openapi.yaml`).

A submission is acknowledged only after it is stored durably.

## Post-processing

After the download gonzbd verifies and repairs with PAR2, extracts RAR, ZIP,
7z (multi-volume and AES-encrypted) and tar, tar.gz and tar.xz archives
(including multi-volume and nested sets, within the safety rules in
[Archive formats](archive-formats.md)), can extract RAR sets while the
download runs (direct unpack), cleans up archives and PAR2 files, and
publishes the result into the complete folder. Repair and extraction run in
supervised worker processes. Output is published only after validation. The
level of post-processing is set per category or job.

**Settings, Post-processing** also holds:

- **Rename obfuscated files.** A file with a hash-like name, also in a release
  without PAR2 data, gets its real name from the archive headers, the NZB
  subject or the file type, and the largest media file is named after the job.
  Extensions can be left alone. Every rename is listed in the job's log and
  stays inside the job's own folder. A category can override the switch.
- **Remove sample files.** Files named sample or proof that are below 5% of
  the largest video file are deleted, with the folders that leaves empty. The
  only video file is never removed. A category can override the switch.
- **Hard links while downloading.** A file that is complete and verified is
  hard-linked into the job's output folder while the rest still downloads, as
  NZBGet 26 does, so a media app can start on it. Only files that are not
  archive volumes, PAR2 files or obfuscated names are linked, and only after
  every PAR2 slice of the file matched (or, without PAR2 data, every article
  matched its size and CRC). The final publish keeps the links. If the job
  fails or is cancelled, the links gonzbd made are removed and the job's own
  copy stays for a retry. The incomplete and the complete folder must be on
  one filesystem; the switch is refused with the reason otherwise. A category
  can override the switch.
- **Password list.** Passwords tried in order on an encrypted archive after
  the job's own password sources (the submission, the job name, the NZB meta
  tag). The number tried per archive is bounded (10 by default) and the list
  is a secret that only admins can read.
- **Password list sources.** Lists of archive passwords that gonzbd fetches
  for you and refreshes on a schedule; see
  [Password list sources](#password-list-sources) below.
- **Unwanted extensions.** A block or allow list of extensions (with `*` and
  `?` wildcards), checked against the file names of a new job's NZB and again
  against everything extracted from its archives. A job with an unwanted file
  is paused with the reason on it, or failed with the code
  `unwanted_extension`.
- **When no password opens an archive.** Continue (publish the archive as it
  is), pause until you add a password, or fail with the code
  `encrypted_no_password` (the default). A category can choose its own.

### Password list sources

**Settings, Post-processing, Password list sources** subscribes to lists of
archive passwords. gonzbd ships with no list address: you choose the sources.
A source is one of:

- **An https address.** Fetched through the outbound proxy (Settings, Network
  and proxy) under the same address rules as an NZB link, so an address that
  resolves to a private network is refused unless you allowed that. It can send
  one header, for example `Authorization: Bearer ...` or `X-Token: ...`. The
  address, its query string and the header value are stored as secrets, the
  screen shows the address as `https://host/path?REDACTED` and the header value
  as `********`, and logs and the activity log never hold the query string.
- **A file in the config folder** (`/config` in the container). Give the path
  relative to that folder (`passwords/my-list.txt`) or an absolute path inside
  it. A path with `..`, a symbolic link that leads out of the folder, the
  database, the backup key and the `backups` and `plugins` folders are refused.

Each source has a refresh interval (hourly, every 6 hours, daily or weekly), a
switch, a **Refresh now** button, and shows when it was last fetched, how many
passwords it holds and the last error. A new or changed source is fetched at
once.

A list is plain text, one password per line, in UTF-8. Blank lines and lines
whose first character (after spaces) is `#` are ignored; a password keeps its
spaces, and a repeated line counts once. See
[`passwords.example.txt`](passwords.example.txt) for the format, with fake
passwords. At most 1 MiB and 10,000 passwords are read from one source. An
answer that is larger, is not text (a web page, binary data), has no password
or has a line longer than 256 characters is refused with that reason.

**A refresh never empties the list.** When a fetch fails or its answer is
refused, the last good copy stays in use, the source shows the error, and the
activity log gets one entry per source per day, not one per try.

**The order.** On an encrypted archive gonzbd tries, in this order: the job's
own password (the submission, the job name, the NZB meta tag), the hand-kept
list, then the subscribed lists in the order of the sources, without trying a
password twice. Within the hand-kept list and within each subscribed list, a
password that opened an archive before is tried first. **The number tried per
archive counts all of them**: with the default of 10, a subscribed password
that would be the 11th is never tried, so raise "Passwords tried per archive"
when you subscribe to a long list. Every try is an extraction attempt, so a
long list makes a job that no password opens take longer to give up.

A release that carries its password in the NZB meta tag needs none of this:
check that your indexer fills the `password` meta tag of the NZBs it serves, and
a password list is rarely needed.

**Retry after a refresh** (off by default). With the switch on, a refresh that
added passwords retries once the jobs that failed in the last 7 days with
`unpack.encrypted` or `unpack.password_missing` and still have their files. A
job is retried at most once this way.

**Refresh from the scheduler or the API.** The Scheduler has the action
"Refresh password lists": a rule with it runs a refresh of every enabled source
at its time on its days. It takes no end time. `POST
/api/v1/settings/postprocess/password-sources/refresh` does the same (admin
only; see the [API reference](api-reference.md)).

The subscribed passwords are secrets like the hand-kept list: only admins can
change the sources, no answer of the API, no log line, no diagnostics file and
no MCP answer holds them, and an encrypted backup carries them
([Backup](backup.md)). Masking in the screen is not encryption.

## Categories

A category has a destination folder inside the complete directory, a default
priority and a post-processing level. Create one per app (for example `tv`,
`movies`). Jobs without a category use the default; unknown names fall back
to the default.

## History

History lists finished jobs with status, size, time taken and the output path.
Filter, search, retry failed jobs (the notice says how many articles are kept
from the earlier run and how many will download, or that everything downloads
again), delete entries (optionally with their
files) and export to CSV. Retention can be set so history does not grow without
bound. Statistics (volume per day, per server and category, durations,
failures, a heat map) are on the **Statistics** screen.

## CPU and memory in the header

On wide screens the header shows gonzbd's CPU and memory beside the current
transfer rate, as a CPU readout and a RAM readout. The CPU readout is the share of the
processors the container may use (the CPU limit of the container, else every
core), so a full share means fully busy; it covers gonzbd and its repair and extract
workers. Memory is the container's memory use when cgroup v2 is mounted, else
the process's resident memory; with a memory limit set it turns to the warning
colour when it nears the limit (above 85 percent of it). Point at a readout for the breakdown (gonzbd
process, workers, cores available, throttling, memory limit, Go heap); click it
to open **Diagnostics**. The figures come from the metrics digest the live
stream already pushes, so the header adds no requests. Every user, viewers
included, can turn the readouts off under **Settings, Appearance, Show CPU and
memory in the top bar**. The phone layout has no speed readout and no CPU and
memory either.

## Speed limit and scheduler

The header has a speed limit menu with presets. The **Scheduler** applies
rules by day and time: pause, limit speed, or restrict categories, with
temporary overrides. Quotas per server can be forecast. See
[Configuration](configuration.md#scheduler).

### A speed limit for one job

A job's row menu, and the **Speed limit** entry in the Details card of its page,
limit that one job: **No limit**, the same presets as the header menu, or a
value of your own in the unit you chose. The queue row says "limited to ..."
while it is set. The limit sits under the global limit, the category limit and
the schedule: the lowest of them holds. It is kept with the job, so it survives
a restart, and it applies to the running job within a second.

A job held back by its own limit leaves its connections idle on purpose. They go
to the next job in the queue the way connections a stalled job leaves idle do,
so a limited background download does not keep the rest of the queue waiting,
and the line stays busy. A limited job does not count against "jobs downloaded
at once" while its limit holds it back. A user of the **user** role limits its
own jobs only. The SABnzbd API has no per-job limit, so it neither shows nor
sets one.

**Settings, General, Speed units** shows and accepts every speed in bytes
(KiB/s, MiB/s, GiB/s) or in bits (Kbit/s, Mbit/s, Gbit/s), whichever your line
is sold in. It is your own preference, saved as soon as you change it, and
does not change anyone else's view. A new installation starts with bits
(Mbit/s); an installation set up before version 0.8.1 keeps bytes for every
user who has not chosen.

## RSS feeds

**Settings, RSS feeds** polls RSS and Atom feeds of NZB links and adds the
items that ordered accept, reject and require rules take, with a preview of
what each rule does to each item. A SABnzbd configuration's feeds and filters
can be imported. See [RSS feeds](rss.md).

## Servers and tuning

**Servers** holds your providers with priorities, connection ceilings, TLS
and a login test. Adaptive tuning adjusts the number of connections it really
uses and pipeline depth per server within the ceiling you set, shows what it
changed and can undo it. Missing articles fall back to the next server.

## Notifications

Under **Settings, Notifications** there are 26 kinds of channel (chat,
push, email, Home Assistant and Kodi messages, and Apprise) and a notification
log that shows every event with each delivery attempt and its result, with a
resend for a failed one. **Settings, 3rd-party integrations** connects Sonarr, Radarr,
Lidarr, Readarr, Plex, Jellyfin, Emby, Kodi, Home Assistant and custom webhooks,
with the action each runs on which trigger, a test and a delivery history (see
[3rd-party integrations](integrations.md)); **Settings, Phone and desktop app** holds
web push, the install code and quiet hours; **Settings, Metrics** turns the
Prometheus endpoint on. See [Notifications](notifications.md). The activity
log records what happened.

## Users, sign-in and API access

**Settings, API access** holds the main and NZB-only keys, the per-app keys
with scopes and the path mapping for the apps that use the SABnzbd API.
**Settings, Users** holds admins, users (who add and manage their own downloads
in the categories allowed to them) and viewers, passwords, TOTP, passkeys and
kiosk users with a token only: see [Users and API keys](users.md) and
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
