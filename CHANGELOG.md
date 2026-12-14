# Changelog

All notable changes to gonzbd are recorded here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses
[Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added

- History: Mark as completed turns a failed job into a completed one by hand
  (job detail, history row and bulk). The job reports as Completed through the
  SABnzbd API (`mode=history&name=mark_as_completed`); its files and recorded
  output are left alone, the job folder is shown as its path when nothing was
  published, and the change is audited. It is not a download completion, so no
  job.completed event is sent and no statistics are counted.
- History archive: finished jobs older than a set age (Settings, History, off
  by default) move to an Archive view in History that is searchable and
  filterable. As in SABnzbd 4.x the SABnzbd history lists only the archive when
  `archive=1` is sent and leaves archived jobs out otherwise, and
  `mode=history&name=delete` archives finished jobs unless `archive=0` asks for
  a permanent delete (a job still post-processing is always deleted). The
  native API gets an additive `archived` filter (`false`, `true`, `all`) on
  the history list, summary, export and delete, the `archived` and
  `marked_completed` row fields, `history_archive_days` on the retention
  settings and the bulk actions `mark_completed`, `archive` and `unarchive`.
  A delete without `archive=0` therefore archives instead of removing the row.
  The switch Keep deleted jobs in the archive (Settings, History, on by
  default, `history_keep_deleted`) is SABnzbd's `disable_archive` inverted: off
  makes every delete permanent, and the SABnzbd import maps `disable_archive`
  to it.
  Unlike SABnzbd, Mark as completed never removes the job's incomplete folder.

- Required servers (downloads pause while one is unreachable), optional servers
  (skipped for a growing back-off after repeated connection failures) and
  provider groups (an article one entry reports missing is not asked of the
  group's other entries). The SABnzbd import maps the required and optional
  switches.
- Quota alerts: a server with a quota raises the event Server quota once per
  quota period at 75, 90 and 100 percent. The percentages can be changed or
  turned off in Settings, Notifications.
- 3rd-party integrations (Settings, 3rd-party integrations, replacing
  Webhooks): ready-made connections for Sonarr, Radarr, Lidarr, Readarr, Plex,
  Jellyfin, Emby, Kodi and Home Assistant, each with typed fields, secrets
  sealed in backups, a path mapping, a category filter, rules that pair a
  trigger (job added, completed or failed, queue finished, disk low, server
  down) with an action, a read-only connection test and a delivery history with
  re-run. See [3rd-party integrations](https://github.com/piwi3910/gonzbd/blob/main/docs/integrations.md).

- Ready-made integrations for Audiobookshelf, Komga, Kavita, Navidrome and
  Autoscan. Tautulli has no action for a finished download and is not offered.
- Queue paused and Queue resumed are activity entries with the reason (manual,
  timed, schedule rule, vacation mode), integration triggers and notification
  events.
- The Add NZB dialog shows a similar release (the same episode or movie in
  another quality) with the original, a link to it and the duplicate action that
  will apply.
- A download retry says how many articles are kept and how many will download,
  or that everything downloads again, in its answer (also for the SABnzbd API's
  retry) and in the notice.
- The SABnzbd import maps the global IPv6 switch to the servers' address family.

### Deprecated

- The activity types `status.paused` and `status.resumed` of v0.1.0. New
  entries are `queue.paused` and `queue.resumed`; the old names still work in
  the `type` filter of `/api/v1/activity`.

### Changed

- Plex's library scan is sent as `POST`, the method Plex's API documentation
  lists.
- Webhooks are now the integration kind Custom webhook; existing ones were
  converted with everything they had. The Plex, Emby and Jellyfin library
  refresh notification channels were converted to integrations. The endpoints
  under `/api/v1/webhooks` moved to `/api/v1/integrations`.

## [0.1.0] - 2026-12-14

First release.

### Added

#### Downloading

- Multiple Usenet providers with priorities, fallback for missing articles,
  TLS, per-server connection ceilings and shared allowances for several
  entries on one account.
- Adaptive tuning of connections and pipelining per provider, with a record of
  what it changed and an undo.
- Speed limit presets, a scheduler (pause, limit, per category) with overrides,
  and per-server quota forecasts.
- Jobs from upload, URL, paste, a watched folder, RSS feeds or the API, with
  duplicate detection and a pre-download health check.
- A propagation delay that holds back very new posts until every server has
  them, and a per-server option to skip articles past the server's retention
  (a job whose files are all past it fails with `past_retention`).
- RSS feeds with ordered accept, reject and require rules, a preview of what
  every rule does to each item, per-feed memory of what was added and the
  SABnzbd API's `rss_now` mode.
- Speeds shown and entered in bytes or in bits, chosen per user in
  Settings, General.

#### Post-processing

- PAR2 verify and repair and archive extraction in supervised worker
  processes, with no external `par2`, `unrar`, `7z` or `unzip`: RAR, ZIP, 7z
  (multi-volume, AES-encrypted) and tar, tar.gz and tar.xz, multi-volume and
  nested sets, with archive paths guarded against traversal, symlink and
  absolute-path writes.
- Direct unpack of RAR sets while the download runs.
- Renaming of obfuscated files without PAR2 data, from the archive headers,
  the NZB subject and the file type, and removal of sample and proof files;
  both can be set per category.
- A password list tried on encrypted archives, unwanted extensions (block or
  allow, checked against the NZB and the extracted files) and an encrypted
  archive action (continue, pause or fail), also per category.
- Output published only after validation, atomically on one filesystem and
  by staging across filesystems; free-space floors make work wait instead of
  fail.

#### SABnzbd API and migration

- The SABnzbd API at `/api` and `/sabnzbd/api`, covering what Sonarr v4 and
  Radarr v5 use, validated against real Sonarr and Radarr in CI. It is a
  compatibility layer, not full parity.
- A main key and an NZB-only key as in SABnzbd, and per-app keys with scopes,
  all in Settings, API access.
- Import of a SABnzbd configuration (servers, credentials, API keys,
  categories, paths and RSS feeds and filters) with a preview and a rollback
  copy. The queue, partial downloads and history are never imported and
  imported scripts are never run.

#### Interface

- Dashboard, queue, history (search, CSV export, retention), job detail with
  per-server figures and an explanation of the job's state, statistics, a
  command menu, keyboard shortcuts, light and dark themes and live updates
  over server-sent events.
- Settings panes: General, Downloads, Storage and categories,
  Post-processing, API access, Notifications, Webhooks, Phone and desktop app,
  Metrics, Watched folder, RSS feeds, Users, Network and proxy, Backup and
  import, Appearance and About and updates.
- A server-side folder browser behind a Browse button on every path field.

#### Notifications

- 29 kinds of channel (chat, push, email, home and media servers, Apprise and
  webhooks), a notification log of every event with each delivery attempt and
  a resend for failed ones, signed outbound webhooks with a delivery history
  and web push. The URL of a webhook or Apprise channel is stored as a secret
  and returned masked.

#### Operations and security

- Crash recovery from checkpoints and a graceful shutdown that leaves no
  orphan processes.
- Backup and restore (CLI and UI) with an encrypted secrets part.
- Prometheus metrics, a Grafana dashboard, structured redacted logs, a
  diagnostics view with a support bundle and a built-in benchmark.
- Admin and viewer roles, passwords, TOTP, passkeys, kiosk tokens, rate-limited
  sign-in and trusted-proxy handling.
- A container image for linux/amd64 and linux/arm64 that runs as non-root with
  a read-only root filesystem, Kubernetes manifests and a MkDocs
  documentation site.
- A comparative benchmark against SABnzbd and NZBGet; its method, results and
  limits are in [docs/benchmarks/](https://github.com/piwi3910/gonzbd/blob/main/docs/benchmarks/README.md). The figures
  describe one synthetic setup and make no general claim.

### Security

- Credentials, API keys and sensitive URL parameters are redacted from logs and
  diagnostics. The addresses of RSS feeds and the URLs of webhook and Apprise
  channels are secrets: masked in API answers and revealed only to admins where
  a reveal exists.

[Unreleased]: https://github.com/piwi3910/gonzbd/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/piwi3910/gonzbd/releases/tag/v0.1.0
