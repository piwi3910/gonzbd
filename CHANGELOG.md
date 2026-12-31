# Changelog

All notable changes to Gonzo are recorded here. Until 0.19.0 the product was called gonzbd; the entries of those releases keep the old name. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses
[Semantic Versioning](https://semver.org/).

## [Unreleased]

### Fixed

- A speed limit stopped downloads instead of slowing them: setting 100 Mbit/s while downloading at about 800 Mbit/s dropped the speed to 0 within half a minute, and it stayed there. Every article fetch charges the limiter before it waits, and a fetch waited until the whole balance was out of debt, so it also waited for every fetch that charged after it; with many fetches at once the debt never ended. Each fetch now waits only for the debt ahead of it, and the speed holds at the limit.
- Every queued or downloading job showed a Doubtful forecast. PAR2 volume names in the range style (`x.vol001-003.par2`, first exponent to exclusive end) were not read, so the NZB counted as having no PAR2; names with no count (`x.vol-01.par2`) now make the PAR2 coverage unknown, not zero, with the reason `par2_unknown` (`par2_unknown` in `GET /api/v1/jobs/{id}/forecast`), and the forecast assumes a typical 5 %. The health check on intake also got no sample on a busy queue (no spare connection was not retried) and never on a server with several endpoints (they could not be probed); both are fixed. A downloading job whose missing articles are covered by PAR2 no longer shows a Doubtful or Unlikely badge in the queue list beside a row that says PAR2 covers them.

### Added

- A Peers by country card for the dashboard (GONZBD-335). The card id `peers-map` is accepted by `/api/v1/me/preferences` and is off by default; Customize adds it. It ranks the countries of the live torrent peers with their counts (names in the language of the interface), has a table as the alternative, an empty state while no torrent runs, and the DB-IP credit. No map and no peer address.
- Jobs saved by repair in the statistics (GONZBD-326). `GET /api/v1/stats/summary` has `repairs_saved`, the jobs that finished after a PAR2 repair in the range, and `repaired_bytes`, what they downloaded. A job counts once, on the day it finished, also when it was retried or run again; a job whose repair failed does not count. The counts survive a restart and are cleared by a statistics reset. Jobs that finished after a repair before this version are counted from their history, on the day they finished (UTC). `repaired` is unchanged.
- A Discover feed card for the dashboard (GONZBD-331). The card id `discover-feed` is accepted by `/api/v1/me/preferences` and is off by default; Customize adds it. `GET /api/v1/dashboard/discover` (read scope, `limit` 1..25, default 10) lists the newest items of the RSS feeds that are on that matched a rule of the feed and were not added (the first fetch of a feed takes its items as the past, and an item that cannot be taken, such as a torrent from a feed without torrents, stays), with `kind`, `title`, `size`, `indexer` (the feed), `at` and `age_seconds`. It reads what the feeds stored (migration 0591 adds the size, date and kind to the memory of a feed) and calls no indexer. `available` is false while no indexer and no feed exists, and then the dashboard does not show the card. The card has a loading, an empty and an error state in all twelve languages. Saved searches do not exist in Gonzo yet, so only feeds are listed.
- Speeds follow the bytes/bits setting everywhere (GONZBD-354). The Scheduler's example speed in the limit field and its hint, the header and Queue limit menus (the Gbit/s preset) and the custom limit placeholder were typed as "MiB/s" or "Mbit/s"; they now come from the unit table, so they switch with **Settings, General, Speed units**, and a test (`noHardcodedSpeedUnits.test.ts`) fails on any speed unit written into a component or a catalogue string. A screen reader now hears the unit in full ("mebibytes per second", "megabits per second") for the speed in the top bar, the queue rows, the dashboard and statistics cards and the chart labels. Web only: the API still sends bytes and bytes per second.
- Source down and source up for debrid accounts, remote sources and sites (GONZBD-329). `source.down` is raised when one of them goes to `down` in `GET /api/v1/sources` and `source.up` when it works again, once for each change, with `kind`, `id`, `name` and the reason code (`token_refused`, `premium_expired`, `service_down`, `unreachable`) as params and no sentence. A source that stays down says nothing more, one that is switched off says nothing, and how things are when Gonzo starts is not announced. One notification event, **Source down or back** (`source.down`), is listed with the others for channels, webhooks and web push. Usenet servers keep `server.down` and the torrent network keeps `torrent.killswitch`. A site has no health of its own yet, so it is never down in the list and raises nothing until it does.
- Debrid premium expiry is a coded event with a warning period (GONZBD-328). `debrid.premium_expiring` is raised once for each end date when the remaining time crosses the warning period (7 days by default, 1 to 90 with `PUT /api/v1/notifications/debrid-expiry`) and once more when the premium has ended; it carries `account_id`, `name`, `service`, `expires_at`, `days_left` and `state` (`expiring`, `ended`) as params and no sentence, worded by the web app in all twelve languages. A service that does not return an end date raises nothing and the Debrid tab says the end is unknown. The event key stays `debrid.premium_expiring`, so existing channel and webhook subscriptions keep working.
- Notification events for a seeding goal and the torrent kill switch (GONZBD-327). `seeding.goal_reached` is sent once when a torrent stops seeding because its ratio or time goal was reached (not for a seed you stopped), and `torrent.killswitch` once when the torrent network path goes down and once when it is up again, never for each check of a path that stays down. Both are listed with the other events for channels, webhooks and web push and respect each channel's own choice. They carry a code and params and no sentence: the Activity entry, the notification log (`code`, `params`, new columns) and a webhook body hold `type`/`code` with `params`, and the web app words them in all twelve languages; channels that need words (ntfy, e-mail, chat, push) get an English text made at the moment of sending. The kill switch entries `torrent.path_down` and `torrent.path_up` of the Activity log are now `torrent.killswitch` with `params.state`. Payloads of the other events are unchanged; a payload template can use `{{code}}`.
- Peer limit, encryption, DHT and PEX as torrent settings (GONZBD-346). `GET`/`PUT /api/v1/settings/torrent-network` have `max_peers_per_torrent` (1 to 500, default 50), `encryption` (`prefer`, `require` or `disable`, default `prefer`) and the switches `dht` and `pex` (on by default); an out-of-range value or an unknown mode answers 400 for the field. The peer limit reaches running torrents at once and a job's own limit still wins; encryption, DHT and PEX apply when the client starts next, and the answer has `restart_required` until then. `require` refuses a peer without encryption. A private torrent never uses the DHT or peer exchange, whatever the switches say. The defaults equal the former behaviour, so existing installs change nothing.
- Pause or resume one protocol by schedule (GONZBD-321). A `pause` or `resume` rule takes a `target` of `nzb`, `http`, `remote`, `debrid` or `torrent` (any other action with a target is still refused, and so is a target with categories). While the window of a pause rule is open only that protocol is paused, like `paused_protocols` of `PUT /api/v1/status`, and it resumes when the window ends. A rule lifts only the pause it set: a protocol paused by hand stays paused after the window, and a change of the protocol by hand holds against the rule until its next boundary and makes the pause the user's. Rules without a target are the global pause as before. `GET /api/v1/schedules/effective` gives `target` in `in_force` and `next`, `protocols` in the grid cells, and `shadowed` (the rules that lose to the rule in force, the one later in the list winning); the dimensions it reports now include `bandwidth.<target>` and `protocolpause.<protocol>`. No migration: the rule's `target` column exists, and which pauses the schedule owns is one setting, kept in backups. It builds on GONZBD-311.
- Pause seeding by schedule (GONZBD-322). A rule with the action `pause_seeding` (it needs `until`, and takes no value, percent, target or categories) sets the pause of uploading (`seeding_paused`) for its window and lifts it at the end; downloads are not affected and the window does not count toward seed time goals. A rule lifts only a pause it set: a pause by hand before the window stays after it, and a change of `seeding_paused` by hand holds against the rule until its next boundary. `GET /api/v1/schedules/effective` lists the rule in `in_force` and `next` (dimension `seeding`) and gives `seeding_paused` in the grid cells. No migration: which pause the schedule set is one setting, kept in backups. It builds on GONZBD-312.
- Pause and resume seeding at runtime (GONZBD-312). `PUT /api/v1/status` takes `seeding_paused`, and `GET /api/v1/status` and the `status` event carry it. While it is true no torrent uploads (the ones that seed, the ones that download and a torrent that starts seeding), downloads go on and `downloads_paused` behaves as before. The time of the pause does not count toward a seed time goal, and the ratio goal cannot be reached by a pause. The flag survives a restart and is kept in backups; the paused time of each seeding job is stored in the new column `job_seed.paused_seconds` (migration 0645). It builds on GONZBD-311.
- Pause one protocol (GONZBD-311). `PUT /api/v1/status` takes `paused_protocols` (a list of `nzb`, `http`, `remote`, `debrid` and `torrent`, replacing the list in force) and `protocol_pause_until` (a time per protocol, `null` for no end), and `GET /api/v1/status`, the `status` event and `queue.summary` (so the browser tab status) carry `paused_protocols`. A paused protocol still takes new jobs: its downloading jobs are paused with `paused_reason` `protocol_paused`, its queued jobs wait with `held_by.kind` `protocol_paused`, and the other protocols run on. Resuming it resumes exactly the jobs its pause paused, not jobs paused by hand. Timed pauses end by themselves and survive a restart, and `downloads_paused` stays the global pause that wins; the SABnzbd and qBittorrent compatible APIs still report the global flag only. No migration: the state is one setting, kept in backups. It builds on GONZBD-308.
- Debrid cache hit rate (GONZBD-325). Every torrent or magnet that is checked against a debrid account now records whether the service had it (`cached`, `not_cached` or `unknown`) with the account and the time, whatever route it then takes, also when it is refused. `GET /api/v1/stats/protocols` answers `cache_hits`, `cache_checks`, `cache_unknown` and `cache_rate` over the chosen range; unknown answers (Real-Debrid and AllDebrid have no cache check, a check can fail, a torrent can lack an info hash) are left out of the rate, and a range without an answered check has `cache_rate` null, not 0. The counts are kept in the database across restarts, removed by a statistics reset and by the 13-month retention. Torrents sent to a named account, or in a category that asks nothing, are not checked and not counted.
- Import the settings of Transmission (GONZBD-339). `POST /api/v1/import/transmission/preview` takes `settings.json` (or a zip of the configuration folder) and lists, each as supported, unsupported or changed: the download and incomplete directories (the complete and incomplete folders), the speed limits and the alternative speeds (kB/s in the file, bytes per second here; a limit that is switched off is left out), the alternative speed schedule as an item of the new kind `schedule` that adds one `alt_speed` rule to the scheduler (days from Transmission's day mask, start and end times; it can be left out in the preview, and a rollback restores the scheduler's rules), the ratio and idle seeding limits, the peer port, the peer limits as unsupported (there is no such setting here yet) and the RPC user name. The salted `rpc-password` hash is removed before anything reads the file: the preview says with a code that a new API key is needed. The `torrents/` and `resume/` folders, `.torrent` and resume files are never opened, and the `script-*` hooks are never read or run. Moving from Transmission is described in a new docs page.
- HTTPS from a Let's Encrypt certificate (GONZBD-350). Gonzo can get and renew a certificate for its own web server through the ACME protocol (HTTP-01 challenge), for an operator without a reverse proxy; a reverse proxy stays the usual setup and nothing changes while it is off, which is the default (no extra listener, no contact with a certificate authority). `GET`/`PUT /api/v1/settings/network/acme` (read and admin scope) take `enabled`, `domains`, `email`, `directory` (`production`, `staging` or an ACME directory URL), `accept_terms`, `https_listen` (default `:8443`) and `challenge_listen`; turning it on without `accept_terms` or a domain answers 400 naming the field, and a saved change applies without a restart. The certificate is requested ahead of time, never from a TLS handshake, and renewed from 30 days before it expires; after a failed attempt the authority is asked again after 15 minutes, doubling up to 12 hours (the `Retry-After` of a rate limit is honoured), and the wait survives a restart. A failed issue or renewal raises one Activity entry (`acme.issue_failed` or `acme.renew_failed`, with the reason, the attempt and `retry_at` as params) and plain HTTP keeps working; a success is `acme.issued` or `acme.renewed`. The account key, the certificate and its key are files under `<state dir>/acme`, owner-only, the only place the feature writes; they are not in backups (the certificate is requested again after a restore) and they are scrubbed from logs. Wildcard names need DNS-01 and are refused for now.
- Switch certificate verification off for selected calls (GONZBD-345). `PUT /api/v1/settings/network` takes `verify_tls`, an object `{indexers, webhooks, remote}` of booleans that are all true by default, and `GET` shows it with `unverified_tls`, the classes that are off. Turning one off needs `confirm_unverified_tls: true` in the same request (else 400, reason `unverified_tls_needs_confirmation`); any other class name is refused, because debrid services, the update check, plugin installs and backup destinations always verify. A class that is off applies to one target at a time: an indexer's, webhook's or remote source's own host, not a redirect or any other host. A failed check reports the code `tls_untrusted` with the certificate's SHA-256 fingerprint (an indexer search status gets it as `code` and `params`). Each change is one audit entry that Activity shows once; Settings, Network shows a warning while any class is off and System health reports `tls_verify_off`. Credentials stay redacted in logs as for verified calls.
- HTTPS certificate section in Settings, Network (GONZBD-352). The setting of GONZBD-350 and GONZBD-351 in the web app: off by default, a note that a reverse proxy remains the usual setup, the names, issuer and expiry of the certificate in place, and the last failure worded from its code in the language in force. Turning it on asks first, with the authority's terms link, the terms to accept and staging as the suggested first try. Errors of the API are shown from their `reason` code, in all twelve languages. `status.issuer` is new in `GET /api/v1/settings/network/acme`.
- DNS-01 challenge for the HTTPS certificate (GONZBD-351). `PUT /api/v1/settings/network/acme` takes `challenge` (`http-01`, the default, or `dns-01`), which needs no inbound port and is the only way to a wildcard name such as `*.example.com`. The TXT record at `_acme-challenge.<name>` is made through a DNS provider, Cloudflare (`dns_secret` is an API token, `dns_zone` optional) or RFC 2136 (`dns_server`, `dns_zone`, `dns_key_name`, `dns_key_algorithm`, base64 TSIG `dns_secret`), and removed again after success and after failure; there are no command hooks. The credential is a secret: it is stored apart from the setting, the API shows `********` and never the value (sending the mask keeps it, an empty value removes it), logs mask it, and a backup holds it only in its encrypted entry. A provider that refuses is the failure `dns_provider_failed` (params `provider`, `op`, `status`, `detail`). A 400 on this setting now also carries a stable `reason` code (for example `invalid_domain`, `dns_secret_missing`). A changed credential or provider is tried at once instead of waiting out a backoff. Fixed: restoring a backup did not write back the secrets stored in settings rows (the proxy addresses, the password list, the push signing secret) except one.
- Back up now before you upgrade (GONZBD-341). `POST /api/v1/backups` takes an optional `label` (at most 40 characters: letters, digits, dash and underscore; anything else answers 400 for the field `label`) that is stored in the backup's manifest and returned by `GET /api/v1/backups`; the kind stays `manual`. When the update check is on and a newer release exists, About shows its version, the release notes link, the time of the last check and a **Back up now** action (with the passphrase option of the Backup pane) that labels the backup `before-<version>`. Gonzo still installs nothing itself: no self-update, no channel and no installer, which would break the read-only, one-image container. The check stays off by default.
- Plugin permissions (GONZBD-342). `PUT /api/v1/plugins/{id}/network` (admin scope) revokes and grants again the `http` capability of a plugin without a reinstall (`network` in the plugin answer shows `granted` and the `hosts` allow-list; a revoke refuses the plugin's `http.fetch` from the next call and survives a restart). New instance setting `allow_unsigned_plugins` (Settings, General, **Allow unsigned plugins**; off until set): while off, a package not signed by a trusted key cannot be installed or updated (403, reason `unsigned_plugins_not_allowed`), and plugins installed earlier keep running. Both changes are one audit entry and one Activity entry (`audit.plugin.network`, `audit.plugin.allow_unsigned`, with `params`).
- Turn a protocol off (GONZBD-308). `GET`/`PUT /api/v1/settings/protocols` hold an `enabled` switch for each of `nzb`, `http`, `remote`, `debrid` and `torrent` (all on until switched off). A new job of a protocol that is off is refused: the native API answers 422 with the reason `protocol_disabled` and the param `protocol` (a line of a link list is `invalid` with `reason_code` `protocol_disabled`, the other lines go on), and the SABnzbd and qBittorrent compatible APIs answer their usual failure and log the reason. The queued and downloading jobs of the protocol are paused with `paused_reason` `protocol_disabled` (the queue row says which protocol is off), keep their files, and are resumed when the protocol is switched on, without any job the user paused. A job that comes back to the queue meanwhile waits with `held_by.kind` `protocol_disabled`; torrents that are seeding keep seeding. The sources of the protocol list as `disabled` with `state_reason` `protocol_disabled`, and each switch is one audit and Activity entry (`audit.protocol.enabled`, params `protocol`, `enabled`, `jobs`). No migration: the switches are one setting, kept in backups.
- Uploaded bytes and ratio in the statistics (GONZBD-323). A torrent that stops seeding keeps what it uploaded and its ratio on its history row: `GET /api/v1/history` rows of torrents have `uploaded_bytes` and `ratio` (absent for other kinds, for a torrent still seeding, and `ratio` for a seed whose size was not recorded). `GET /api/v1/stats/protocols` has `uploaded_bytes` and `avg_ratio` per protocol (the mean over the seeds that ended in the range; seeds without a ratio are skipped, not counted as 0) and `GET /api/v1/stats/summary` has `uploaded_bytes` for the range. The upload is counted as torrents download and seed, survives a restart and is cleared by a statistics reset. Seeds that ended before this version are counted from their seeding records, on the day they ended (UTC).
- Seed time and ratio goals met in the statistics (GONZBD-324). A finished seed keeps `seed_seconds`, the time it really seeded (time held while the torrent network path was down, while seeding was paused, or while Gonzo was stopped, is left out), next to the reason it ended; `seeding` of a job has `seed_seconds`. The `torrent` row of `GET /api/v1/stats/protocols` has `goal_met_count` (seeds that ended on the ratio or time limit) and `avg_seed_seconds` over the range. Seeds that ended before this version count their whole time from start to end.
- A dashboard layout for each screen size (GONZBD-330). `/api/v1/me/preferences` keeps one card list per size class in `dashboard.layouts`: `compact` (up to 1100 px wide), `regular` (up to 1599 px) and `wide` (1600 px and more). A read has all three; `dashboard.cards` stays as the shared layout that a size without its own uses, so a layout saved before is used for all sizes until one is edited, and a client that knows no sizes keeps working. A write names the sizes in `dashboard.layouts`; `dashboard.reset` (`compact`, `regular`, `wide` or `all`) puts the default back. Unknown cards are dropped and the cards of a newer layout version are added in every list. The dashboard shows the layout of the current size and Customize edits it; resizing the window switches without a reload. A document over 8 KiB is refused with a message that names the size and the limit.
- An IPv6 switch for outbound connections (GONZBD-344). `PUT /api/v1/settings/network` takes `ipv6`: `enabled` (default), `prefer_ipv4` (IPv4 addresses are tried first, IPv6 after) or `disabled` (no connection Gonzo opens uses tcp6, udp6 or an IPv6 address), for networks where IPv6 is broken. It applies to the next connection without a restart, to news servers, indexers, debrid, web downloads, remote sources, webhooks, push, e-mail, plugins, backup targets and the update check. The BitTorrent client keeps following `/settings/torrent-network` and the listener is not changed. The settings screen does not show the field yet.
- Your own DNS servers for Gonzo's outbound connections (GONZBD-343). `PUT /api/v1/settings/network` takes `dns_servers`, up to four IP addresses with an optional port (empty means the system resolver), and `GET` returns them with `dns_status`, the last outcome per server as a code (`dns_timeout`, `dns_unreachable`, `dns_servfail`). News servers, indexers, debrid, web downloads, webhooks, push services, e-mail and the update check look names up there, in order; a server that does not answer falls through to the next, and when none does the lookup fails (the system resolver is not used behind your back). A name that does not exist is an answer and ends the lookup. A change applies to the next lookup, without a restart, and nothing is written outside the state directory. The torrent client never uses these servers: bound to an interface or a SOCKS5 proxy it keeps resolving through that route, so no lookup leaves the chosen path or the kill switch. The settings screen does not show the field yet.
- Cross-protocol retry setting and rules (GONZBD-318). `GET`/`PUT /api/v1/settings/general` carry `cross_protocol_retry` (`enabled`, off until turned on; `from` and `to` protocols; `max_attempts`; `compat_jobs`), validated with the field named. Only a job that failed for good (hopeless, articles missing beyond repair, an unusable NZB) is eligible; a paused, cancelled or user-retried job is not. A job added through the SABnzbd or qBittorrent API is eligible only with `compat_jobs`, because Sonarr and Radarr run their own retry, and a category can switch the retry off with `cross_retry_off`. The search for another release follows in a later release; with the setting off nothing changes. Migration `0605` records which compatible API added a job.
- A cap of jobs at once for each protocol (GONZBD-307). `GET`/`PUT /api/v1/settings/downloads` has `max_active_jobs_by_protocol`, a map of `nzb`, `http`, `remote`, `debrid` or `torrent` to 1 to 8 (0 or absent: no cap), so a flood of torrents does not starve the Usenet jobs. `max_active_jobs` stays the global limit and applies on top. A queued job whose protocol is at its cap waits without taking a slot and shows `held_by.kind` `protocol_full` with `code` and `params` `{protocol, limit}` (worded in the queue row in all twelve languages); jobs of other protocols keep starting, the order inside a protocol is unchanged, and lowering a cap never stops a running job. No migration: the map is one setting, kept in backups.

- Torrent peers by country (GONZBD-333, GONZBD-334). `GET /api/v1/torrents/peers/countries` (read scope) answers `countries` (`country` as an ISO 3166-1 code, `peers`, `up_bps`, `down_bps`, most peers first, at most 300) and the `attribution` of the DB-IP data, and the event stream carries the same as one `torrents.peer_countries` item about every 2 seconds, only when it changed and only while a client is connected. The live peers of the torrent client are counted and placed in memory with the bundled country database (GONZBD-332) and the address is dropped in the same step: no peer record or address is stored, logged or returned, the memory is bounded by the number of countries, and peers that cannot be placed are counted under the empty country. The list is empty while no torrent runs and while the torrent network path is down. Country names are rendered by the web app, never the server. A user account (own jobs only) does not get this overview. No screen shows it yet.
- The DB-IP country database in the image (GONZBD-332). The image carries the free DB-IP "IP to Country Lite" database (CC BY 4.0) at `/usr/share/gonzo/geo/dbip-country-lite.mmdb`, so an IP address can be placed in a country without an outside service (the peer map of later releases builds on it). It adds about 8 MB to the image (4 MB compressed). The `Dockerfile` pins one month and the SHA-256 of its file and the build fails when the checksum differs; the file is never fetched at run time, and a monthly workflow (`geo-data.yml`) opens a pull request for the next month, never committing to `main`. A binary or image without the file starts normally. `GET /api/v1/about` has a `geo` object (`available`, `source`, `source_url`, `licence`, `built`) and its `licences` list the data; Settings, About credits "IP Geolocation by DB-IP" with a link to db-ip.com, and `THIRD_PARTY_NOTICES.md`, the README and the docs carry the CC BY 4.0 credit. `GONZO_GEO_DB` (`geo_db`) points to another database file.
- A speed test per protocol (GONZBD-349). `POST /api/v1/speedtests` takes a `protocol` and a `target`: `usenet` (a server id, the existing server test), `http` (an address you type: one timed fetch through the client, proxy, address policy and saved logins of web downloads) and `remote` (a remote source id: a timed read of the largest file in its folder). `debrid` and `torrent` have no honest test and answer 400 with the code `speedtest_not_supported`. A test takes only what the protocol's own limit has free (one connection of the host, one transfer of the source, up to four connections of the server's account), never waits for it and ends as `speedtest_slots_busy` when jobs hold it all; it writes nothing and is not counted in the statistics, quotas or history. Results have `bytes`, `seconds` and `bytes_per_sec`, and `GET /api/v1/speedtests` adds the last `http` test and the last test of each remote source (`remotes`). A test asked for by protocol answers with codes and parameters only (`error_code`, `error_params`, `note_code`; 400s have `code` and `params`), which the web app words in all twelve languages; the older `kind` requests keep their English texts next to the new codes. Diagnostics, Speed tests has a card for each new test and shows the speed in the unit of the bytes/bits setting. No address is chosen for you: the web address field starts empty.
- Find another release of a failed download and add it (GONZBD-319). With `cross_protocol_retry` on, a job that failed for good makes Gonzo search the indexers, once per failed job and protocol and spaced five seconds apart, for the same release (title, a size within 15 percent, the protocol) and add the best one as a new job through the normal add path: category, duplicate check, destination and, for a torrent, the category's route list (a debrid account only through a listed debrid step, a refusing list refuses) and the torrent network path. A search that finds nothing, fails or finds no matching release leaves the failed job, its files and its history untouched and records why as a code with params. `GET /api/v1/jobs/{id}/cross-retry` shows the attempts of a failed job and the failed job a retry was added for. Migration `0620`.
- Check the torrent path for a DNS leak (GONZBD-348). `GET /api/v1/diagnostics/dns-leak` (read scope) lists the resolvers the name lookups of the torrent client ask and whether the packets to each leave by the torrent interface or proxy: `ok`, `leak` (with the interface they leave by) or `unknown` per resolver and for the whole, `not_applicable` in direct mode. It is local only: it reads the resolver list of the machine and asks the kernel for the route, so it opens no connection and contacts no outside service. In interface mode each resolver is judged for the lookups sent from the interface's address and for those of the system resolver (UDP tracker names, which cannot be bound); in SOCKS5 mode the proxy resolves. A custom DNS server set for the app does not apply to torrent lookups. States, reasons and uses are codes for the web app to word.
- Check all trackers of the active torrents (GONZBD-347). `POST /api/v1/diagnostics/trackers/check` (admin scope) tries every tracker host of the torrents in the client once and `GET /api/v1/diagnostics/trackers` (read scope) returns the kept result: per scheme, host and port the number of torrents and `reachable`, `timed_out`, `refused`, `unresolved`, `failed` or `not_checkable`, with the hosts that do not answer first, never the announce path or passkey. The tries use the torrent network path (the bound interface, or the SOCKS5 proxy where UDP trackers are `not_checkable`; the default route only in direct mode) under the address policy, and send nothing while the kill switch holds (`state` `skipped`, reason `path_down`). At most 8 hosts are tried at a time, 64 per check, and a check within 30 seconds of the last one answers the kept result (`cached`). States, reasons and results are codes for the web app to word.
- Show the retry chain and stop retry loops (GONZBD-320). A job the cross-protocol retry added is linked to the failed job it replaces and back: `GET /api/v1/jobs/{id}` (under `detail`) and every row of `GET /api/v1/history` carry `retry_of` and `retried_as`, each a link with a `code` and `params` that the web app words in every language, shown on the job page, in the history details and in the activity log (`job.retry_added`, `job.retry_none`). The links of a chain count against `max_attempts`, and a protocol already tried for the release is never tried again (recorded as `protocol_tried`), so two protocols never retry each other in a loop. Deleting either job of a chain deletes neither the other nor the link, which then names the deleted job. The job that is added belongs to the owner of the failed one. The statistics count a chain once as failed then recovered: `recovered` in `GET /api/v1/stats/summary` and `/stats/categories`. Migration `0640`.
- Cached debrid results in search (GONZBD-317). A torrent result of `GET /api/v1/indexers/search` has `cached` (`cached`, `not_cached` or `unknown`) for the debrid account named by the new `account` parameter, or the account of `category`, or of the default category (`debrid_account` in the answer names it, without the token). A search never waits for the service: it answers `unknown` unless an earlier answer is known, and the new `GET /api/v1/indexers/results/cached?ids=...` (read scope) asks the service for all given result ids in one call. Hashes go out in requests of at most 100, answers are kept for 10 minutes, a failed check for 30 seconds, and an account gets at most 12 requests a minute. Services without a cache check (Real-Debrid, AllDebrid), failed checks and expired ids are `unknown`.
- The routes of each inspected item (GONZBD-315). `POST /api/v1/jobs/inspect` gives every inspected item `routes`: the routes it could take in the order they are tried, each with `available`, a `reason` (a code with params), `selected` for the one a submission would take, and `cached` (`cached`, `not_cached`, `unknown`) on the two that depend on the cache check of a debrid service. A torrent lists the steps of its route list exactly as set (the first matching routing rule, else the category, else the default): a torrent goes to debrid only through a debrid step, `refuse` refuses, and the BitTorrent route is unavailable with `torrent_path_down` while the kill switch holds. An NZB lists `usenet` and, with TorBox Usenet set for its category and a TorBox account, `torbox_usenet`. The cache question is one request per account for the whole call, given up after 5 seconds, so a slow service leaves `cached` unknown and never delays the response. The call takes an optional `category`; without it each item's category guess is used.
- Import the settings of NZBGet (GONZBD-338). `POST /api/v1/import/nzbget/preview` takes `nzbget.conf` and lists, each as supported, unsupported or changed: the news servers (host, port, encryption, user name, password, connections, retention, level as primary or fallback, group as provider group, active, optional, address family; the shipped placeholder server is skipped and a server with the same host, port and user is merged, never added twice), the categories with their folder and whether they unpack, the complete (`DestDir`) and intermediate (`InterDir`) folders with `${MainDir}`-style variables and relative paths resolved against `MainDir`, and the download speed limit (`DownloadRate`, kept as the Usenet limit). `ControlPassword` is never read: the preview says with a code that a new API key is needed. The watch folder, the article cache and direct-write options, the schedule (`Task1..`), the RSS feeds and every script and extension are listed as not imported and are never read or run; the queue, partial downloads and history are never imported. Apply and rollback are the shared ones. Moving from NZBGet is described in a new docs page.
- Import the settings of JDownloader (GONZBD-340). `POST /api/v1/import/jdownloader/preview` takes the JSON files of JDownloader's `cfg` folder (several `file` parts, one file with them joined, or a zip of the folder) and lists, each as supported, unsupported or changed: the default download folder (the complete folder, only when it exists here and can be written to), the download speed limit (the http protocol limit; a limit that is switched off is no limit) and the maximum simultaneous downloads (the http jobs-at-once cap of GONZBD-307; more than 8 is brought down to 8 with the new `import.value_clamped` message). The accounts and Usenet servers JDownloader stores encrypted are never decrypted: they come back as unsupported with the code `import.encrypted_not_imported`, and so do the package-name rules. The download list and the link grabber list (`downloadList*.zip`, `linkcollector*.zip`) are never opened. Apply and rollback are the shared ones; the rollback also restores the http cap. Moving from JDownloader is described in a new docs page.
- Import the settings of qBittorrent (GONZBD-337). `POST /api/v1/import/qbittorrent/preview` takes `qBittorrent.conf` and `categories.json` (two `file` parts, one file with both, or a zip of the configuration folder; versions 4.6 and 5.0 are tested) and lists, each as supported, unsupported or changed: the categories with their save paths (kept as folders inside the complete folder here, so a path outside the default save path is dropped with a message), the default save path (the complete folder), the global and the alternative download and upload limits, the share ratio and seeding time limits, the listening port, and the web login's user name. The password hash is never read: the preview says with a code that a new API key is needed. An existing category keeps its priority and post-processing and is only changed in its folder, and only when you ask to overwrite. Apply and rollback are the shared ones of GONZBD-336 and now also save and restore the speed limits, seeding limits and port that an import sets. Torrents, fast-resume data and `BT_backup` are never read, and the autorun program is never read or run. Moving from qBittorrent is described in a new docs page.
- One search list of NZB and torrent results (GONZBD-316). `GET /api/v1/indexers/search` gives every result a `kind` (`nzb` or `torrent`), `age_seconds` and a `popularity` (`{kind, value}`: grabs of an NZB, seeds of a torrent, left out when the indexer does not report it), and `sort=popularity` orders both kinds together, a result without the figure last (so does `sort=age` for a result without a date). A result shows its `health` when a health check of the release was made in the last 45 minutes, also in later searches; a search never starts or waits for a check. An indexer that does not answer is reported with a `code` (`timeout`, `rate_limit`, `http_status`, `indexer_error`, `search_unsupported`, `categories_unsupported`, `failed`) and `params`, next to its English `error`, and does not hide the results of the others.
- Start new downloads paused by default (GONZBD-313). Settings, General has a **Start new downloads paused** switch (off until set; `start_paused_default` of `GET`/`PUT /api/v1/settings/general`). While it is on, a download added from the web app, the browser extension or the native API (`POST /api/v1/jobs`, `POST /api/v1/jobs/links`, adding a search result) is recorded paused when the request leaves `start_paused` (`paused` for a search result) out; a request that says `false` starts the download as before. The Add dialog starts its **Start paused** box from the default and always sends the choice. Downloads added through the SABnzbd and qBittorrent compatible APIs (Sonarr, Radarr), RSS feeds and the watched folder are not affected, because their apps expect a download to start. A job recorded paused at intake carries `paused_reason` `start_paused` in the job and queue answers, and the queue row says "Added paused: resume to start" until it is resumed.

- One flow for importing the settings of other download clients (GONZBD-336). Preview, apply with a rollback copy, rollback and cancel are the same calls for every client: `POST /api/v1/import/{client}/preview`, `apply`, `cancel`, `rollback` and `GET /api/v1/import/{client}`, plus `GET /api/v1/import/clients` (admin scope). A client plugs in with one parser that maps its settings file to servers, credentials, API keys, categories and folders; each is marked supported, unsupported or changed (it differs from what is here, with a conflict) and a preview, valid for 15 minutes, changes nothing. Apply saves a rollback copy of what it can change (and a backup first), writes in one transaction and leaves the configuration as it was when it fails; the rollback restores the copy. Passwords are never returned, keys are masked to their last four characters, and no secret reaches a log or the activity feed. Warnings and unsupported items are a code with parameters that the web app words in all twelve languages. As for SABnzbd, only settings are imported: the queue, partial downloads, history and torrents (with or without resume data) never are, and scripts are never read or run. SABnzbd's own import moved onto the same routes, upload reader and token store without changing what `/api/v1/import/sabnzbd/*` answers.
- Route downloads to debrid by rules, not only by category (GONZBD-294). On the Debrid tab, **Routing rules** is an ordered list on top of the category settings: each rule matches on the category, a size range, the indexer or feed, a tracker and the kind of download (`.torrent` file, magnet link, link to a hoster) and sends the download to a group of debrid accounts, to none (direct), or only when the service has it cached (the cache check of the cached-only setting, one request). The first matching rule wins; a download no rule matches is routed by its category as before, and a link to a hoster goes to debrid only when a rule says so. A rule can set the longest wait for an item the service has not cached (`uncached_max_wait`, also as a default): after it the item is deleted at the service and the job takes the next step of its list, which makes it a torrent job of the BitTorrent client, or fails with the reason when no step is left. A `torrent` step is skipped while the torrent network path is down (the kill switch), the next listed step is tried and the reason (`torrent_path_down`) is recorded; if that step is `refuse` or the list ends the torrent is refused with the reason. This applies to a `torrent` step that cannot be taken for any reason (a feed without torrents, the SABnzbd API, a build without the client): only the steps of the list are used, so a torrent goes to a debrid service only if a debrid step is in its list. This changes the behaviour of the cached-only setting (GONZBD-293), which sent such a torrent to the service; the built-in list is unchanged. A sample download can be tested against the rules without saving anything. The job's details and the history show the rule that picked its route. `GET`/`PUT /api/v1/settings/debrid-rules` (read and admin scope) and `POST /api/v1/settings/debrid-rules/test`; the rules are part of every backup.
- All sources from one endpoint (GONZBD-304). `GET /api/v1/sources` (read scope) lists every Usenet server, debrid account, remote source, site with credentials and the torrent network with one id (`server:3`, `debrid:2`, `remote:7`, `site:files.example.org`, `torrent:network`; unique across kinds and stable over restarts), one state (`healthy`, `slow`, `down`, `idle` or `disabled`), the speed in bytes per second, connections (peers for the torrent network), a quota and the last error. Reasons and errors are a code with parameters, never text, for the client to word in the user's language; a source that is switched off, or the torrent network of a build without a torrent client, is listed as disabled. Usenet servers carry their role (primary or fallback). The endpoints the list is made from answer what they did.
- Switch a source on or off and rename it with one call (GONZBD-305). `PATCH /api/v1/sources/{id}` (admin scope) takes `enabled` and/or `name` for the id that `GET /api/v1/sources` gives, whatever the kind: a Usenet server has both (switching it off takes it out of the servers Gonzo fetches from, like the switch of `PUT /api/v1/servers/{id}`), a debrid account and a remote source a name, a site and the torrent network neither. A field the kind does not have answers 400 with the reason `source_field_unsupported` and the params `field` and `kind`, and a refused call changes nothing; an unknown id answers 404. Every change is one audit entry and one Activity entry (`audit.source.enabled`, `audit.source.renamed`, with the kind, the id and `params`), and the Activity events gain an optional `params` object.
- Inspect pasted or dropped items without adding them (GONZBD-314). `POST /api/v1/jobs/inspect` takes files, links or pasted text (up to 200 items) and answers per item its kind (NZB, torrent, web file, remote), name, size when known, the file list of a torrent and the duplicate answer of `/jobs/check-duplicates`, without creating a job. An http(s) link is fetched once under the guards of a URL submission, reading the body only of an NZB, a Metalink or a `.torrent` file; a magnet link's metadata is looked up in the swarm only when `fetch_metadata` is set, and an item whose metadata does not arrive in time is `metadata_pending` with what is known. An item that `POST /jobs` would refuse has the same reason code and params (`kind_not_supported` with `kind`, and now `params` on that 422 too); items the 30-second deadline did not reach are `pending`. It needs the scope that adds a job, and no debrid service is asked.
- A speed limit for each protocol (GONZBD-306). Web files, remote files and debrid downloads now have limits of their own (`http`, `remote`, `debrid` in `limits` and `alt` of `/api/v1/settings/speed-limits`, shown in Settings, Downloads), next to Usenet and BitTorrent. The direct limit stays a ceiling over the three, a protocol limit never exceeds the global limit, and a Scheduler bandwidth rule can target `http`, `remote` or `debrid`. `effective_source` says where each limit in force comes from: manual, a rule or the alternative speeds. Nothing is migrated: the new limits start at none, so the stored direct limit still holds all three.
- Upload and ratio on the rows of torrent jobs (GONZBD-309). `GET /api/v1/queue` gives a torrent job `upload_speed`, `uploaded_bytes`, `ratio`, `ratio_limit` and `minutes_limit` (the category's seed goal, else the global one), and the `job` and `jobs` events carry them in the existing batches; the rows of other jobs omit them. `GET /api/v1/queue?include=seeding` also returns the torrents that seed as rows with state `seeding`; without it the queue, and the SABnzbd- and qBittorrent-compatible APIs, answer as before.
- Row facts as codes, not text (GONZBD-310). Every row of `GET /api/v1/queue` and `GET /api/v1/history` carries `facts`, the secondary line of the row as an array of `{code, params}` per protocol: `servers` and `articles_ok_percent` (Usenet), `seeds` and `peers` (BitTorrent), `service` and `cached` (debrid), `mirrors` (web files), `host` (remote files). The server writes no sentence; the web app renders each code in the interface language, in all twelve languages, and ignores one it does not know. Facts come from what the page already reads, in a fixed number of queries and none per row. Each code and its params is listed in the API reference.
- Several debrid accounts at once, with failover (GONZBD-295). A category can name a group of debrid accounts in priority order (`debrid_accounts` of the category API; the Edit category form adds fallback accounts below the first one). A new torrent goes to the first account that is working and has a free slot; an account whose token was refused, whose premium ended, whose service is failing or rate-limiting (until its back-off is over) or whose slots are all in use is skipped. A job whose account fails before its transfer starts moves to the next account of its group, with the reason in the activity log (`debrid.failover`) and the accounts it left on its source card; a job that already started stays on its account and follows the usual retry and resume rules. A category with one account is a group of one: stored settings are migrated and `debrid_account` is still read and written. An account has a **Slots** limit (jobs at once; 0 is no limit of Gonzo's). The Debrid tab shows each account's health (token, premium days left, slots in use, recent errors, back-off), Gonzo checks the accounts about every 30 minutes, the sidebar's debrid line counts skipped accounts and premiums ending soon, and a premium ending within 7 days raises one **Debrid premium ending** notification (`debrid.premium_expiring`) for each end date. The selection is one function, `Manager.PickAccount`, for the routing rules to come.
- A category can hand its NZBs to the Usenet downloader of a TorBox account (GONZBD-296): **TorBox Usenet** is off (the default), a fallback or always. With the fallback, a job that would fail because its articles are missing on every own server, or that starts with no Usenet server available, is sent to TorBox instead; TorBox fetches it and Gonzo downloads the files over HTTPS, then verifies, repairs, extracts and publishes as usual. With always, the NZB goes straight to TorBox. It is one job with one history entry that shows both attempts (the job detail and history have a TorBox Usenet section), and the SABnzbd-compatible API reports it as one job that is never failed in between, so Sonarr and Radarr see a normal completion. The NZB and its name are sent to TorBox, and nothing else. The native API has `torbox_usenet` and `torbox_account` on categories and `detail.torbox` on jobs.
- Debrid is used only when the item is cached, if you want (GONZBD-293). Before a torrent goes to a debrid account, Gonzo can ask the service whether it already has it. The routing of such torrents is an ordered list of routes tried in turn: `debrid_cached`, `torrent` (Gonzo's own BitTorrent client, under the torrent network settings and the kill switch), `debrid_uncached` and `refuse`, as a global default and per category (`GET`/`PUT /api/v1/settings/routing`, `debrid_routes` on categories) with a separate list for a torrent the check cannot place, which is otherwise treated as not cached. The default list sends everything to the service, as before. Settings, Categories offers the usual orders. The check is one request that is given up after 15 seconds, so it never holds a job. Premiumize (`cache/check`) and TorBox (`torrents/checkcached`) have a cache call; Real-Debrid removed its `instantAvailability` call and AllDebrid documents none, so their torrents count as unplaced. The job records the route and why, shown in the job details, the history and the activity log. Sonarr and Radarr get an accepted job in every route but refuse, which answers `Fails.` with the reason in the log.

### Changed

- The pages have new names and addresses (GONZBD-353). Dashboard is **Overview** (`#/overview`), Queue is **Downloads** (`#/downloads`), Search is **Discover** (`#/discover`) and Activity log is **Activity** (`#/activity`, the address it already had). The menu, the page titles, the breadcrumbs, the command palette, the shortcut help, the empty states, the tab title, the web app manifest shortcut and the notification links use the new names in all twelve languages. Every old address (`#/dashboard`, `#/queue`, `#/search`, with a part after the page, a query string or a fragment) still opens the new page and is replaced in the address bar, so bookmarks, old notifications, plugins calling `navigate` and installed apps keep working; typing `queue` or `dashboard` in the command palette still finds the page. The keyboard shortcuts (`G D`, `G Q`) and the API paths, event types and metric names are unchanged.
- Customize edits the real dashboard in place. Clicking Customize turns the dashboard itself into edit mode: the same grid, the same live cards at the same sizes and places, instead of a separate three-column preview. Each card gets a drag handle, a width choice and Hide; drag a card to a new place and the grid reflows as you go (with the keyboard, focus the handle and press the arrow keys), and Add card lists every hidden card, the protocol cards included, with a description. Done saves, Cancel restores the layout from before, Reset to default brings the standard layout back. Saved layouts are unchanged, and the old Customize address opens the dashboard in edit mode.

### Added

- A category can hand its NZBs to the Usenet downloader of a TorBox account (GONZBD-296): **TorBox Usenet** is off (the default), a fallback or always. With the fallback, a job that would fail because its articles are missing on every own server, or that starts with no Usenet server available, is sent to TorBox instead; TorBox fetches it and Gonzo downloads the files over HTTPS, then verifies, repairs, extracts and publishes as usual. With always, the NZB goes straight to TorBox. It is one job with one history entry that shows both attempts (the job detail and history have a TorBox Usenet section), and the SABnzbd-compatible API reports it as one job that is never failed in between, so Sonarr and Radarr see a normal completion. The NZB and its name are sent to TorBox, and nothing else. The native API has `torbox_usenet` and `torbox_account` on categories and `detail.torbox` on jobs.
- Debrid is used only when the item is cached, if you want (GONZBD-293). Before a torrent goes to a debrid account, Gonzo can ask the service whether it already has it. The routing of such torrents is an ordered list of routes tried in turn: `debrid_cached`, `torrent` (Gonzo's own BitTorrent client, under the torrent network settings and the kill switch), `debrid_uncached` and `refuse`, as a global default and per category (`GET`/`PUT /api/v1/settings/routing`, `debrid_routes` on categories) with a separate list for a torrent the check cannot place, which is otherwise treated as not cached. The default list sends everything to the service, as before. Settings, Categories offers the usual orders. The check is one request that is given up after 15 seconds, so it never holds a job. Premiumize (`cache/check`) and TorBox (`torrents/checkcached`) have a cache call; Real-Debrid removed its `instantAvailability` call and AllDebrid documents none, so their torrents count as unplaced. The job records the route and why, shown in the job details, the history and the activity log. Sonarr and Radarr get an accepted job in every route but refuse, which answers `Fails.` with the reason in the log.

### Fixed

- The disk write probe of the health check no longer leaves a visible file in your incomplete, complete or temporary folder. It unlinks its `.gonzo-health-*` file as soon as it has it open, so it is not listed while it runs and a crash or kill during a probe cannot leave one behind (before, the file existed for the whole probe, and a restart could still show it next to a job). Files an older version left are still removed at startup.

## [0.22.1] - 2026-12-29

### Changed

- Showing or copying the Full API key or the NZB key works for as long as you are signed in. It used to need a sign-in within the last 10 minutes and asked you to sign in again after that. The request still needs the session's CSRF token.
- The backup key (Settings, Backup and import) is shown and copied the same way, for as long as you are signed in, without asking for your password or two-factor code again. A bearer token or API key still does not get it.
- The dashboard is more compact, so it takes less scrolling: smaller stat cards and panels, a denser grid (three small cards per row, four from 1600 px wide, and the page uses the width of a wide screen), a shorter throughput chart, and tighter protocol sections. Saved card layouts are unchanged.

### Fixed

- A request failed with `write: broken pipe` (or a reset) when the idle connections of a server had all died together, as after a provider restart or an idle timeout on the path, and the pool held as many of them as the three re-issues a request was allowed. Each re-issue found one dead connection and the request gave up before a fresh one was dialled; it is now re-issued once for every connection the pool may hold.
- The download speed, the throughput chart (and its history and longer ranges), the peak, average and downloaded totals, the tab title and the other speed figures counted only Usenet: with torrents, web files, remote files or debrid downloads running and no Usenet job they stayed at 0. They are now the sum over every protocol (network is what was received, decoded the payload written, which equals what was received outside Usenet); the per-protocol split is unchanged.
- The BitTorrent section of the Dashboard counted only torrents that seed. Peers, upload and the uploaded total now include torrents that still download, the share ratio is taken over every torrent with data, and the peers card names how many of the torrents seed. `GET /api/v1/seeding` gains a `totals` object for it.
- Adding a torrent from Sonarr or Radarr no longer fails with `disk I/O error: permission denied` in a container with a read-only root filesystem and no tmpfs. SQLite opened a temporary file for the statement that records the client of a torrent whose row outgrew a page, and no temporary directory was writable there. Every SQLite connection now keeps its temporary scratch space in memory, so only `/config` and the download directories have to be writable.
- A torrent job could start in the first moments after Gonzo started, before the VPN or SOCKS5 proxy it is bound to had been looked at once, because a path that was never looked at counted as up. Such a job showed as downloading, took a slot and waited for the path from there. Torrents now stay queued with the hold "the network path has not been checked yet" until the first look; the kill switch itself (no traffic without the path) was not affected.
- Copy buttons (API keys, links, paths, codes) work when Gonzo is opened over plain HTTP, where browsers hide the clipboard API: they fall back to the older copy command.

## [0.22.0] - 2026-12-28

### Added

- The watched folder takes every kind Gonzo can add (GONZBD-291), not only NZBs: `.torrent` files, `.magnet`
  files (one magnet link, as the Sonarr and Radarr torrent blackhole writes them), Metalinks (`.metalink`,
  `.meta4`), `.url` internet shortcuts and `.txt` link lists, besides NZBs. Each goes through the same intake as
  Add download, with the duplicate check of its kind and the category of its sub-folder. A file that is not what
  its name says goes to `.failed/` with the reason, also in the activity log; files of other names are left
  alone. New how-to: the Sonarr and Radarr torrent blackhole. A `.txt` file in a watched folder is now taken as
  a link list (or refused), where it used to be left alone.
- `GONZO_TORRENT_PORT` pins the torrent listening port from the container environment (GONZBD-289): a
  container cannot see its own port mapping, so the variable names the port the mapping publishes. With it
  set the client listens on that port and the stored setting is ignored; the BitTorrent page shows the
  Listening port read-only with a note that the container environment sets it; `GET
/api/v1/settings/torrent-network` answers `port_provisioned: true`, and `PUT` of that endpoint or of
  `/api/v1/settings/downloads` with another port is refused with `400` naming the variable. A value that is
  not a port from 1024 to 65535 stops startup. Unset, nothing changes.

### Changed

- The qBittorrent-compatible API signs in with the API keys only (GONZBD-290). The separate qBittorrent
  user name and password (`qbit.username`, `qbit.password_hash`, the "Save sign-in" form and the
  `username` and `password` fields of `PUT /api/v1/settings/qbittorrent`, which is now `enabled` only)
  are gone: an application signs in with any user name and the main or a per-app API key as the
  password, and the key's scope limits what it may do. The qBittorrent block moved from its own section
  into Settings, API access, next to the SABnzbd API values, with a copy button for the main key, and the
  setup apps step shows the same instruction. **Upgrading:** a stored qBittorrent sign-in is removed at
  the first start and the activity log says so once. Sonarr, Radarr or Prowlarr signed in with the old
  qBittorrent password must be changed to an API key as the password (or the key in their API key field);
  until then their login fails.
- The main menu has one **Sources** item instead of five protocol items (Usenet, BitTorrent, Debrid, Remote sources, Web sites), and so has the phone's More sheet. Its page has a tab for each protocol in a fixed order, holding what the protocol's page held; the **Not set up** mark is on the tab, and the Sources item shows one warning mark only when a protocol that is set up is in trouble. The sidebar health lines and the command palette open the tab of their protocol, `G` then `S` opens Sources, and the old addresses (`#/usenet`, `#/bittorrent`, `#/debrid`, `#/remote-sources`, `#/web-sites`, `#/servers`, `#/settings/indexers`) redirect to `#/sources/<protocol>`. The tabs follow the arrow keys, Home and End, and scroll sideways on a phone. Translated into all twelve languages.

### Fixed

- A temporary extraction file (`.gonzo-<id>.part`) could end up in a published folder after a kill and restart. A worker whose supervisor was killed kept running on platforms without a parent-death signal (macOS, the BSDs; Linux was not affected), wrote into the job's folder while the restarted app extracted the same archive again, and its half-written file was published with the rest. A worker now stops when its supervisor dies, and assembling the output never takes a temporary file of an interrupted extraction.
- An instance name still at the old default `gonzbd`, stored by an install that saved its General settings before the
  rename, is renamed to `Gonzo` once at startup, so the browser tab title no longer shows the old name. A name you
  chose is left alone.

## [0.21.1] - 2026-12-28

### Added

- Test from the internet whether the torrent port is open (GONZBD-287): an optional button on the BitTorrent
  page asks an outside service (default `https://ifconfig.co/port/{port}`, setting `torrent_port_check_url`)
  to connect back to the listening port, through the torrent route, and reads open, closed or could not be
  tested. Off until pressed, confirmed once per service host, off in SOCKS5 mode and refused while the path is
  down. New `POST /api/v1/settings/torrent-network/check-external`; `port_check_url` on the torrent network.

### Fixed

- Showing or copying a secret (the main and per-app API keys, the backup key, a job's password, a feed
  address) failed with "invalid CSRF token": the web app sent its CSRF token only on requests that change
  something, while these reveals are GET requests that require it. Every request now carries it.

## [0.21.0] - 2026-12-28

### Added

- A protocol-neutral Dashboard with a section per protocol in use (GONZBD-281): the top cards count every
  protocol (speed, remaining, active downloads by protocol, volume by protocol, storage), and below them
  Usenet, BitTorrent, Debrid and web and remote files each get a section with their own cards; the phone
  follows the same split. New `GET /api/v1/queue/protocols`. The dashboard layout has a version
  (`dashboard.version` of the preferences): a layout saved before the protocol cards gains them once, where
  the default layout has them, and a card removed afterwards stays removed.

- A protocol badge on every download (GONZBD-274): an icon and a short name (Usenet, BitTorrent, Debrid,
  HTTP, Remote files) in the queue, the history, the job page, the search results, the command palette
  and the notification log. `GET /api/v1/search` results of jobs and `GET /api/v1/notifications/log`
  events about a job carry `source_kind`.
- Filter the queue and the history by protocol (GONZBD-275): `kind` (repeatable; nzb, torrent, debrid,
  http, remote) on `GET /api/v1/queue`, `GET /api/v1/history`, its summary and export, and in the filter
  of the history removal; a name that is not a kind is a 400. Both lists answer `kinds`. The queue and the
  history have a Protocol filter that lists every protocol and is kept in the address.
- First-run setup for every protocol (GONZBD-285): after the account the wizard asks which protocols
  you will use (Usenet, BitTorrent, Debrid, Remote sources, Web sites) and gives each one chosen a step
  with the form of its page, so a BitTorrent-only or debrid-only setup is not asked for a Usenet server
  and can finish. The apps step shows the SABnzbd API values and, with BitTorrent, the qBittorrent API
  values (host, port, URL base, user name), each with a copy button. `GET /api/v1/setup/state` lists
  only the steps of the protocols chosen (new steps `protocols`, `torrent`, `debrid`, `remote`, `web`)
  and answers `protocols`; `PUT /api/v1/setup/state` accepts `protocols` and `confirmed`.

- A top-level page for every protocol (GONZBD-279): Usenet, BitTorrent, Debrid, Remote sources and Web
  sites replace the Servers item. Each holds its protocol's settings (servers and Newznab indexers;
  torrent network, seeding and Torznab indexers; debrid accounts; remote sources; web sites), and the
  Settings Downloads pane keeps what every protocol shares. A protocol that is not set up stays in the
  navigation with a "Not set up" mark. `#/servers` and `#/settings/indexers` redirect to the new pages.
- Sidebar health for every protocol in use (GONZBD-280): servers up, the torrent path (VPN, proxy, direct
  or down), valid debrid accounts, reachable remote sources and web sites; a line in trouble links to its
  page. New `GET /api/v1/protocols/health`.
- Job detail per protocol (GONZBD-276, GONZBD-277): a torrent's page shows peers, seeds, rates, ratio,
  availability and a piece map (`detail.torrent.live`) and no article, server or PAR2 cards; a web, remote
  or debrid job shows where it comes from and how it is going (`detail.http`, `detail.remote`,
  `detail.debrid`, with credentials and secret URL parameters masked).
- History details per protocol (GONZBD-278): what a torrent uploaded and how its seeding ended, which host
  or mirror served a web file and its checksum, the source and path of a remote file, the service and
  account of a debrid download, and failure texts in each protocol's terms.
- Statistics per protocol (GONZBD-282): headline cards and the daily volume count every protocol, a By
  protocol table shows volume, share, jobs and success rate, and the Usenet-only cards move into a Usenet
  section shown while Usenet is in use.
- One Add download dialog for every protocol (GONZBD-283): each row of mixed input (NZB, torrent file,
  magnet, Metalink, web link, remote path) carries the badge of the protocol that fetches it and only the
  options that apply to it. Torrent and Metalink files dropped anywhere, and magnet and remote links pasted
  anywhere, open the dialog. The manifest shortcut and the command palette say Add download.
- Duplicates per kind (GONZBD-284): a torrent matches by info hash (a `.torrent` file and a magnet link
  match each other) and a web or remote link by its normalised address; `check-duplicates`, the 409 and a
  job's `duplicate.reason` name the kind of match (`hash`, `info_hash`, `url`, `name`).

### Changed

- Texts, empty states and titles no longer assume Usenet, in all twelve languages (GONZBD-284,
  GONZBD-286); a catalogue check fails on Usenet words outside Usenet sections.
- The Add download dialog has no Paste NZB tab: an NZB document pasted into the link box is taken as a file.
- `go install` of the module is not supported (the `replace` in `go.mod` keeps a second SQLite copy out of
  the binary); build from a clone or use the image. The tagging plugin's page builds it with `make tagging`.

### Fixed

- The bytes a running checkpoint has taken over keep counting against the unsynced-data bound until its
  fsyncs return; a checkpoint that started late let the writers run to twice the bound.
- A torrent job's limits apply before it can receive a byte, not at the first tick of the download loop.
- The disk probe of the health checks stops with the app and is waited for at shutdown, so no probe file
  is left in the temp folder.

## [0.20.0] - 2026-12-28

### Changed

- gonzbd is now Gonzo (GONZBD-271, GONZBD-272). It is a clean break: the old names are not accepted
  next to the new ones, so an existing install changes the items below once. The step-by-step guide
  is "Upgrading to Gonzo" (`docs/upgrading-to-gonzo.md`). The SABnzbd and qBittorrent API addresses, the API
  keys, the users, the queue, the history and the settings are unchanged.
  - **Binary:** `gonzod` (it was `gonzbd`). The worker modes are `gonzod repair` and `gonzod extract`;
    the commands are `gonzod serve`, `backup`, `restore`, `reset-password`, `healthcheck`, `plugin` and
    `bench`. The Go module is `github.com/piwi3910/gonzo`, the plugin SDK package `gonzoplugin`.
  - **Image:** `ghcr.io/piwi3910/gonzo` (it was `ghcr.io/piwi3910/gonzbd`). The entry point is
    `/usr/local/bin/gonzod`; the volumes (`/config`, `/downloads`) and the user are unchanged. The
    repository is `github.com/piwi3910/gonzo` and the documentation `piwi3910.github.io/gonzo`.
  - **Environment variables:** every `GONZBD_*` variable is now `GONZO_*` (for example `GONZO_STATE_DIR`,
    `GONZO_API_KEY`). An old variable that is set is not read: Gonzo logs one error at startup that names
    the variable to use instead, and starts with the default. A variable without the prefix (`PUID`,
    `PGID`) is unchanged.
  - **Files:** the database is `gonzo.db` in the state directory (it was `gonzbd.db`; the lock file is
    `gonzo.lock`). Nothing is renamed for you: the guide says how to keep the data. The default temp
    directory is `/tmp/gonzo`. The files Gonzo makes for itself are named `gonzo-*` and `.gonzo-*`
    (for example `.gonzo-staging-*` and `.gonzo-dulinks`); old `gonzbd-*` and `.gonzbd-*` leftovers
    are no longer recognised as Gonzo's own and are not cleaned up. A backup is a `gonzo-backup` archive
    that holds `gonzo.db`: Gonzo restores and adopts only backups made by Gonzo, not those of 0.19.0
    and earlier (restore those with the old version), so make a new backup after the upgrade. The
    downloaded file is named `gonzo-backup-<time>.tar.gz`.
  - **Metrics:** the Prometheus prefix is `gonzo_` (it was `gonzbd_`), in `/metrics`, the JSON metrics and
    the Grafana dashboard (`deploy/grafana/gonzo.json`, uid `gonzo`). Dashboards and alert rules that use
    the old prefix show no data until they are changed.
  - **Wire names:** the webhook and plugin headers are `X-Gonzo-Signature`, `X-Gonzo-Event`,
    `X-Gonzo-Delivery` and `X-Gonzo-Plugin`, and the backup download headers `X-Gonzo-Backup-Secrets` and
    `X-Gonzo-Backup-Contains-Secrets`. The event bus events are `gonzo_<trigger>` (for example
    `gonzo_job_completed`). The session cookie is `gonzo_session`, so every browser signs in once more.
    The user agent is `gonzo`. The MQTT client id, base topic and Home Assistant device default to `gonzo`
    for a new setup (a saved one keeps its values). The MCP server is named `gonzo`.
  - **Plugins:** the manifest file is `gonzo-plugin.json` and its field `min_gonzo`; a WebAssembly plugin
    imports the module `gonzo`; the interface script is `gonzo-ui.js` with `window.gonzoUI`, and its
    messages carry the key `gonzo`. Plugins built for 0.19.0 and earlier must be rebuilt with the new
    SDK and signed again. The browser keeps its interface settings under `gonzo.*` keys, so each browser
    starts with the default theme and language once.
  - **Browser extension:** the Firefox add-on id is `gonzo-extension@piwi3910.github.io`, so Firefox
    treats it as a new add-on: remove the old one, install the new build and enter the address and key
    again.
  - **Name in the interface:** the product is called Gonzo in the web UI (in all twelve languages),
    its manifest and install prompt, the notifications, the API reference, the documentation and the
    default instance name. A new check, `go run ./scripts/namecheck`, fails the build when the old name
    appears outside a short allowlist.

### Fixed

- A speed limit is reached again when articles are missing on a server (GONZBD-263). An article that
  ended missing, went back to the queue or was turned away by a server that is down kept the share of
  the limit it took before its request, and was charged a second time on the server that delivered it.
  With a third of the articles missing on the primary server, downloads under a 1 MiB/s limit ran at
  about 73% of it; they now run at the limit.

## [0.19.0] - 2026-12-24

### Added

- Settings of one torrent (GONZBD-249). A torrent's detail has a **Trackers** tab: add, change and
  remove trackers (applied to the running torrent at once and kept with the job, so they survive a
  restart), **Re-announce**, and the state of each tracker (working, updating, not contacted or its
  error) with the peers, seeds and leechers the tracker answered. Tracker addresses are checked (http, https, udp) and shown with the
  passkey replaced, in the API, the logs and the errors; the list is blanked in a backup like the
  magnet link. A torrent can have its own upload limit and maximum of peers next to its download limit
  (the job's speed limit); the lowest of its own limit and the global, protocol and category limits
  holds. Every file has a priority (skip, low, normal, high) that can change while the torrent
  downloads, and the pieces of a higher priority file are asked for first; skip is the same choice as
  not selecting the file. New: `GET`, `POST`, `PATCH`, `DELETE /api/v1/jobs/{id}/torrent/trackers`,
  `POST /api/v1/jobs/{id}/torrent/reannounce`, and `file_priorities`, `upload_limit` and `max_peers` on
  `PATCH /api/v1/jobs/{id}/torrent`. The qBittorrent-compatible API gets `torrents/trackers`,
  `editTracker`, `setDownloadLimit`, `setUploadLimit`, `downloadLimit`, `uploadLimit` and `filePrio`
  for tools other than Sonarr, Radarr and Prowlarr, which call none of them.

- Speed limits per protocol (GONZBD-251). The global limit is now one budget for every protocol, torrents
  included (it capped a torrent's download before but was not shared with the Usenet jobs); under it
  there is a limit for Usenet, one for the direct downloads (web files, remote files and debrid together)
  and one for the BitTorrent download, and a BitTorrent upload limit. A protocol limit never exceeds the
  global limit in force. The torrent client takes what the other protocols leave of the global limit,
  never less than half of it, and what it receives is booked on the shared budget. Each limit has an
  alternative value used while the alternative speeds are on (a switch in the header speed menu and in
  Settings, Downloads, or a Scheduler rule). The header speed menu lists the limit of each protocol and
  changes them. Scheduler rules got a `target` (`usenet`, `direct`, `torrent`, `torrent_up`; empty is the
  global limit) and a new action `alt_speed`. New: `GET`/`PUT /api/v1/settings/speed-limits` and `speed`
  on `GET /api/v1/status`. The SABnzbd API gets `mode=speedlimit` and `speedlimit`, `speedlimit_abs` in
  the queue; they set and report the Usenet limit only, never the global one or another protocol's.
- Choose a torrent's files when adding it (GONZBD-250). **Add download** shows the file tree of a
  `.torrent` file at once, and of a magnet link once its metadata arrives from the swarm (with a
  wait indicator, a 3 minute timeout and a way to add without choosing): folders that fold, a box
  per file and folder, sizes, the selected size against the total, select all and none. The file
  list comes from `POST /api/v1/torrents/preview`; for a magnet link it goes through the torrent
  client on the configured network path, is held while the kill switch has the path down, requests
  no piece of any file, and lets the swarm go when the metadata is there, on timeout or on cancel.
  The metadata is kept for 15 minutes so the job does not fetch it again. The files whose
  extension the unwanted extension rules refuse are unselected and the row says which and why.
  Torrents added without a choice (the API, Sonarr and Radarr, feeds, Torznab grabs, or with the
  new per-user preference `show_torrent_files` off) take every file except the unwanted
  extensions, and are refused when all of their files are unwanted.

- Torznab indexers and torrent RSS feeds (GONZBD-232). An indexer has a type, Newznab or
  Torznab; a Torznab indexer is searched like a Newznab one (caps, `search`, `tvsearch`,
  `movie`, categories, the key sealed) and returns torrents with their seeders, peers, info
  hash and magnet link (`torznab:attr`, per the Torznab specification). The Search page lists
  usenet and torrent results together, with a protocol, seeders and peers column and a sort by
  seeders; a torrent found by two indexers under one info hash is one result. Adding a torrent
  result goes through the normal intake: a torrent job, or debrid when the category routes
  torrents there; the magnet link is used when the indexer gave one, else the `.torrent` file is
  fetched through the outbound proxy, and a download that redirects to a magnet link (as
  Prowlarr's does) is followed. Prowlarr's torrent indexers are synced, imported and searched as
  Torznab indexers (they were skipped before, and `skipped_torrent` is gone from the sync state).
  An RSS feed takes torrents only when its new **Take torrents** switch (`torrent`) is on, which
  it is for no existing feed: then magnet links, `.torrent` items, Torznab feeds and plain torrent
  feeds (`torrent:magnetURI`, `infoHash`) pass the same rules and make torrent jobs, one per info
  hash, under the same kill switch as any torrent. Without the switch a torrent item is not
  fetched or added, and the feed's history says why. New: `type` on `/api/v1/indexers`,
  `protocol`, `seeders` and `peers` on search results, `sort=seeders`, `torrent` on RSS feeds and
  the RSS preview.
- Every job has a source kind: `nzb`, `http`, `torrent`, `remote` or `debrid`
  (GONZBD-223, the foundation of the multi-protocol downloads). Jobs already in the
  database become `nzb`. The native API reports it as `source_kind` on every job; the
  SABnzbd-compatible API lists the `nzb` jobs only.
- Only NZBs have a downloader, so a magnet link, a `.torrent` file or link, or an ftp,
  sftp, webdav or s3 link is refused with 422 and the reason `kind_not_supported` ("not
  supported yet") instead of becoming a job that cannot run; an http or https URL is
  still fetched as an NZB (see the web file downloads below). The kinds got their
  downloaders one by one, torrents last (see the torrent downloads below).
- The statistics and the chart history are split by protocol: `GET /api/v1/stats/protocols`,
  `by=protocol` on `GET /api/v1/stats/volume` and `GET /api/v1/metrics/series/protocols`,
  with a By protocol table on the Statistics screen, a split of the speed and volume under
  the Dashboard chart, and a stored bandwidth limit per protocol (the Usenet limit is the
  existing one and does not change).

- Torrent network safety (GONZBD-230). Torrent traffic can be bound to a network interface (a
  VPN) or sent through a SOCKS5 proxy, in Settings, Downloads, "Torrent network". With an
  interface, every torrent socket (TCP and uTP listeners, outgoing peer connections, the DHT,
  HTTP and UDP trackers) is bound to its address and UPnP and NAT-PMP are off; with SOCKS5,
  peers and HTTP trackers go through the proxy and nothing listens, and the DHT, uTP and UDP
  trackers are off. A kill switch closes the torrent client when that path is down (interface
  gone, down or without an address; proxy not answering) and keeps it from starting; the
  torrents show "Paused: VPN or proxy down" in the queue and on the job and continue by
  themselves when the path is back. The default stays direct (the default route, the address
  is exposed), and the page says so. The SOCKS5 address is a secret (masked, sealed in
  backups). The listening port has a local check (no outside service is called) and a switch
  for UPnP and NAT-PMP, off by default. New page: Torrent network, VPN and kill switch.
- Torrent downloads (GONZBD-228). A magnet link, a `.torrent` file or the address of one,
  added in Add download, through the native API or the link list, is downloaded in gonzbd
  itself with the pure-Go engine anacrolix/torrent (MPL-2.0): DHT, peer exchange and the
  encrypted peer protocol. Every piece is checked against the torrent's hashes before it
  counts, and the progress is the verified part. The torrent client starts with the first
  torrent job and stops with the last; port mapping, web seeds and WebTorrent are off. The
  verified pieces are fsynced and written to the state folder at a bounded interval, a restart
  continues from them, and missing or inconsistent state is a full re-check of the data on
  disk. The paths a torrent names are held to the rules of archive extraction. A torrent can
  be added with only some of its files and downloaded in order (a switch in Add download and
  on the job, whose detail lists the files); a magnet link that gets no metadata in 3 minutes
  fails with that reason. The speed of all torrents is limited with `torrent_bandwidth_limit`
  (download and upload each) and the global limit; the port is `torrent_listen_port`. The
  SABnzbd API, the feeds and the watched folder still take no torrent, and a category that
  routes torrents to debrid still does. The server's address is visible to peers: see
  the Security page. Binding the traffic to an interface or a proxy comes later.
- Seeding of finished torrents (GONZBD-229). A finished torrent is published by hard
  link (a copy across filesystems) and completed at once, and keeps uploading from its
  own files in the job's folder until a ratio or a seed time limit, set globally
  (default ratio 1, no time limit) and per category, is reached, or until you stop
  it; then the torrent is stopped, only the job's own seeding files are removed and
  the published output is left alone. Post-processing does not touch the seeding
  files (no verify or repair for a torrent, extraction and sorting work on links or
  copies); the client stays up while any torrent seeds; seeding resumes after a
  restart from the verified-piece state. The queue has a Seeding tab, the job shows
  the upload, ratio and seed time with Stop buttons, Settings has the global limits
  and each category its own. The native API carries it: `GET /api/v1/seeding`,
  `POST /api/v1/jobs/{id}/seeding/stop`, `detail.torrent.seeding`, the `seed_*`
  settings and `seeding_bytes` in `GET /api/v1/storage`. The upload is limited by
  `torrent_bandwidth_limit` and counted in `gonzbd_protocol_upload_bytes_total`. The
  storage forecast does not hand back the downloaded files of a torrent that will seed
  and counts the hard-linked output once.

- A qBittorrent-compatible Web API (GONZBD-231, `/api/v2`), so Sonarr v4, Radarr v5 and
  Prowlarr take gonzbd for a qBittorrent download client and send it torrents. It answers
  what those applications call and read, as their source shows (the endpoints, fields,
  state mapping and source files are in `docs/compatibility.md`), and nothing more: login
  with the `SID` cookie, `app/webapiVersion` and `app/preferences` (the global seeding
  limits), `torrents/info` with the fields they read, `properties`, `files`, `add` (magnet
  links, `.torrent` addresses and files), `delete` with `deleteFiles`, categories,
  `setCategory`, pause and resume, tags. A torrent is the job of that info hash; it reads
  `uploading` while it seeds and `stoppedUP` once seeding is over, which is when Sonarr and
  Radarr import from `content_path` (the published output, with the path mappings of
  Settings, Integrations) and then remove it. Sign in with the user name and password of
  Settings, Integrations, "qBittorrent-compatible API" (`GET` and `PUT
/api/v1/settings/qbittorrent`, on by default, the password kept only as a hash) or with a
  main or per-app key as the password, with the scopes of the SABnzbd API; failed logins
  ban the address, each credential is rate limited and logins and changes are in the
  activity log. `test/arr` adds a torrent grab and import with real Sonarr and Radarr
  (`TestArrQbittorrent`).

- Direct HTTP(S) downloads (GONZBD-224). A job of kind `http` downloads a web file in
  gonzbd itself, through the outbound proxy and its address policy: with parallel byte
  ranges when the server allows them (at most `http_connections_per_host`, 4 by default,
  open to one host across all jobs), as one stream when not, and resumed from checkpoints
  after a restart while the remote file is the same (size, ETag or Last-Modified). A
  checksum is verified before anything is published: the one given with the job
  (`sha256:<hex>`), else the server's `Digest` / `Repr-Digest` / `Content-MD5`, else a
  `.sha256` or `.sha512` file beside the address; a mismatch fails the job with
  `download.checksum_mismatch`. File names come from `Content-Disposition` or the address,
  reduced to a plain name. Everything after the download is shared with Usenet jobs.
- A URL can be added as a web file: `kind=http` (or `auto`, which keeps an NZB response an
  NZB) and `checksum` on `POST /api/v1/jobs`, a **Download as a web file** switch and a
  checksum field on a link in Add download. The SABnzbd-compatible `addurl` stays NZB-only.
- Debrid services (GONZBD-227): Real-Debrid, AllDebrid, Premiumize and TorBox. A torrent,
  a magnet link, a `.torrent` file or a link to a file hoster sent to a debrid account is
  added at the service once (its id is recorded before the first poll, so a restart
  resumes it), the service's state and percent show in the queue while it works, and the
  resulting files are downloaded by the HTTP(S) downloader into the job folder and go
  through the usual post-processing. The item is deleted at the service after the job is
  published or cancelled. Accounts (name, service, API token) are under Settings,
  Downloads, Debrid accounts with a Test button; the token is a secret (masked, sent only
  to its service, kept out of logs and diagnostics, sealed in backups). A category can send
  its torrents and magnet links to an account instead of having them refused, the default
  category's choice applies to the rest, and Add download has a Send to a debrid service
  switch per row and a Debrid account choice. `POST /api/v1/jobs` takes `debrid`,
  `/api/v1/settings/debrid-accounts` manages the accounts, and a category has
  `debrid_account`. Without a route a torrent stays refused with `kind_not_supported`.
  What is downloaded is the user's responsibility and subject to each service's terms.
- Metalink downloads (GONZBD-225). A `.meta4` (RFC 5854) or `.metalink` (Metalink 3.0)
  file, dropped into Add download or given as a link (`kind=http` or `auto`), adds one
  web file job per file with its mirrors, priorities and hashes. The ranges are spread
  over the live mirrors of the best priority; a mirror that errors, answers 404 or 403,
  serves another size or serves bytes that do not match a piece hash is dropped and the
  piece is fetched from another mirror, and a job with no mirror left fails naming why
  each was dropped. Piece hashes are verified as the parts arrive and the strongest
  supported whole-file hash before publishing (`download.checksum_mismatch` on a
  mismatch); a Metalink with only hashes gonzbd cannot check is refused. Only `http` and
  `https` mirrors are used (`ftp`, magnet and torrent sources are skipped), a file name
  that leaves its folder is refused, and the verified parts and the mirrors dropped for
  good survive a restart. The SABnzbd-compatible API stays NZB-only.
- Headers and a cookie can be stored per site (`/api/v1/settings/http-sites`, Settings,
  Downloads) for sites that want a login; they go to that host only and are blanked in a
  backup's database snapshot. The connections per host and a speed limit for web files
  (`bandwidth_limit.http`, applied next to the global limit) are in the download settings.
  The web file bytes show in the By protocol statistics, the speed graph and
  `gonzbd_protocol_bytes_total`.
- Remote files over FTP, FTPS, SFTP, WebDAV and S3 (GONZBD-226). **Remote sources** (Settings,
  Downloads) are saved servers with their address, login, start folder and parallel transfers
  (1 to 8, 2 by default); they reuse the clients of the remote backups, and their credentials are
  sealed like the other secrets (masked in the API and the page, blanked in the backup snapshot,
  scrubbed from errors). A **Test connection** button connects and lists the folder without
  changing anything, and pins the SFTP host key. A job of kind `remote` names a source and a path:
  one file, or a folder as one job (at most 16 levels and 10,000 files; symbolic links are not
  followed and unsafe names fail the job). Files transfer in parallel, each on its own
  connection, resume after a restart from checkpoints (FTP `REST`, SFTP offset reads, WebDAV and
  S3 range requests) while the remote file is unchanged, and the size of each file is checked
  before anything is published. Add download has a **Remote** tab, and a pasted `ftp://`,
  `ftps://`, `sftp://`, `webdav(s)://` or `s3://` address is matched to the saved source of that
  server (an address with a password, or for an unknown server, is refused with 422 and a reason,
  never stored). The `remote` protocol has its own speed limit (`remote_bandwidth_limit`) and
  appears in the statistics and `gonzbd_protocol_bytes_total`.
- A source can watch a folder: each item that was the same at two checks in a row becomes a job
  (a file still being written is left alone), remembered across restarts. **Delete the remote
  copy once the download is published** is off by default and, when on, deletes only that job's
  files on the server, only after the output was published and only while they are unchanged.

### Changed

- The separate speed limits of web files, remote files, debrid and torrents are merged into the new
  speed limits (GONZBD-251), and a migration carries the stored values over so that every
  download stays within the limit it had. `bandwidth_limit.http`, `.remote` and `.debrid` become the one direct
  limit (`bandwidth_limit.direct`): the lowest of those that were set, so where web files and remote
  files had different limits, both now share the lower one. `bandwidth_limit.torrent`, which held for
  download and upload, stays the download limit and also becomes the upload limit
  (`bandwidth_limit.torrent_up`). The global limit keeps its value and now also caps the torrents
  together with the other protocols. `http_bandwidth_limit`, `remote_bandwidth_limit` and
  `torrent_bandwidth_limit` are gone from `/api/v1/settings/downloads` (400): use
  `/api/v1/settings/speed-limits`. The speed limit inputs moved from the web file, remote file and
  torrent sections to Settings, Downloads, Speed limits per protocol.
- Add NZB is now Add download. It detects the kind of each file and link before anything is
  added and shows torrents and magnet links as not supported yet; it takes `.torrent` files
  and magnet links in its list.

## [0.18.1] - 2026-12-23

### Changed

- The language picker no longer labels languages "machine draft", and the `reviewed` flag of `LANGUAGES` is gone: every language is listed by its own name.

## [0.18.0] - 2026-12-23

### Added

- Eleven more interface languages: German, French, Spanish, Italian, Brazilian Portuguese, Polish, Swedish, Czech, Simplified Chinese, Japanese and Russian (GONZBD-216). Each is complete in every key, including the texts of health findings, failure reasons, forecast reasons and sorting skips, and follows the browser (`pt` is Brazilian Portuguese; `zh-TW` and `zh-Hant` stay on English instead of showing Simplified Chinese) or the choice in Settings, General. They are machine drafts, labelled so in the language picker, until a native speaker reviews one and a pull request flips its `reviewed` flag. Plural forms, dates, numbers, sizes and speeds follow each locale through `Intl`. Chinese, Japanese and Cyrillic text uses system fonts; nothing loads from a network.
- The translations are kept in the repository without an external service (GONZBD-217): `npm run i18n -- export|import|check|status` keeps the TypeScript catalogues and one JSON file per language (`web/src/i18n/json/`) identical, adds a new English key to every language with the English text and lists it in `untranslated.json`, and removes a deleted key everywhere. CI fails when the two forms differ, and checks placeholders, plural categories, select branches and markup in every language. `docs/translations.md` explains translating and reviewing by pull request.

### Changed

- Wide translations no longer overlap in tables, setting rows and segmented controls: the queue, history and settings tables wrap their column heads, scroll inside their card on a phone, and a settings row drops its control below the text when they do not fit. Sentences the code joined from pieces (history failure notes, the storage forecast, the duplicate note when adding, the backup date) are whole messages or joined by the language's own rule.

### Fixed

- A request that never reached a connection no longer counts as a failed article. When the connection picked for a request had died before the request was sent (a burst of pipelined connections being reset by a server that does not take pipelining), the pool re-issued the request up to three times and then returned "connection closed before the request was sent", which the engine took for a failure of the server and gave up on the article ("N of M articles could not be fetched"). The request now goes back to the queue without a try used, like a request cut off by a pool that was closed or a pipelined connection that was lost.
- A connection that died while the reader had just started on a reply no longer hands the caller its error while the reader still writes into the caller's buffer or decoder.
- The low-space forecast no longer flaps between `storage.forecast_crossing` and `storage.forecast_cleared` when a projection hovers around the floor. A crossing is announced once it has held for 2 minutes, a clear needs the projection to stay 5 % of the floor above it for 2 minutes, and a volume is announced at most once per 30 minutes. The intake pause and resume are unchanged.

## [0.17.1] - 2026-12-22

### Changed

- A job's tail no longer waits for two synchronous steps between its last article and the final flush. The per-server missing counts and the healthy PAR2 state commit lazily (a lost row costs the counts in a failure report, or a full verify), and a download file the engine wrote itself is remembered as fsynced even when it was written within 100 ms of the fsync, because the engine's write counters prove no write was in flight or began after it; publish no longer fsyncs those files again. Files the engine did not write keep the 100 ms margin.

## [0.17.0] - 2026-12-22

### Changed

- The attempt record of a stage that ran ahead of the final checkpoint is a lazy commit when the attempt succeeded, as GONZBD-ADR-22 already says for the other stage records (it was a synchronous one, which cost 0.3 to 0.6 s per such stage on the NAS, twice for a ZIP job). A failed attempt still syncs the log.
- Publishing syncs the directories of the output while the destination record commits, and renames when both are done; the files are still on disk before the record starts. This overlaps two waits for the disk (0.2 to 0.5 s on the NAS).
- The extract worker reports the files it fsynced while extracting, with a stamp of each, and the main process remembers them like the download files a checkpoint fsynced, so publishing a 7z or ZIP output no longer fsyncs them a second time (0.4 to 0.57 s on the NAS). A file that changed since, or that the worker did not report, is still fsynced.
- The database writes of different jobs share commits. One batching writer collects the small writes of a job (state moves, submission, destination record, activity and notification logs, forecast, plugin claim) and commits them together, so jobs that run side by side share an fsync instead of paying one each; on a pool where an fsync takes 30 ms this was 98 % of a 60-job queue. A write that is acknowledged to someone still waits for the commit that holds it; a forecast outcome nobody waits on is committed within 50 ms, and a clean shutdown commits what is queued. No write is lazy, so the durability of an acknowledgement is unchanged.

- The activity log and the notification event log rows ride the next batch of the batching writer instead of each waiting for a commit: their ids are reserved up front, and what they announce (the live update, the notification deliveries, the plugin events) is announced once the batch holding the row has committed, up to about 50 ms after the event. Nothing is announced before it is stored, and a row whose commit fails announces nothing. The plugin `job.added` claim still waits for its commit when a plugin is to be called (a crash after the call must not repeat it), and rides the next batch when no plugin subscribes. On the NAS this took the WAL fsyncs of the queue-restarts scenario from 7.7 to 3.9 per job.

## [0.16.0] - 2026-12-21

### Changed

- Verify, repair and extract start when the last article of a download is written instead of after the final fsync of its files, which took 4.5 to 8.7 s on a PAR2 job on the NAS; the stages run on the data in the page cache while the fsync runs. The job keeps reading `downloading`, and no state change, attempt record or checkpoint row is written until the final checkpoint has committed; the publication also waits for it. Trade-off (GONZBD-ADR-22, accepted on 2026-12-21, amends GONZBD-ADR-10): a power loss or crash in that window leaves the job `downloading` with its previous bitmap, so it downloads again what that bitmap does not claim and is post-processed again from the start, where before it resumed after the fsync. A stage that fails ahead of the checkpoint is recorded as a failed attempt after it, and runs again.
- The stage entries of post-processing (verifying, repairing, extracting) and the start and end records of a successful stage attempt commit without waiting for the database log, like the finalize stage's already did. A job's way to its publication waits for the log for the destination record and the completion only. Decided by the user on 2026-12-21 as a durability trade-off (GONZBD-ADR-22, amends GONZBD-ADR-10): a power failure (not a restart or a crash of gonzbd) can drop those records; the job is then in an earlier state with its files on disk, startup reconciliation runs the stage again from its start, and a lost attempt record counts one attempt fewer. A failed attempt, a failure, the destination record before the publication and the completion still sync the log, which makes the earlier ones durable. The fault suite covers it.
- PAR2 repair transforms each source slice into the kernel's layout once and keeps the recovery buffers in that layout, instead of transforming every source again for each recovery buffer. On x86 that transform was over a third of the repair worker's CPU in the v0.15.0 profile; the repaired files are byte for byte the same. The portable and NEON paths are unchanged.
- Publishing no longer fsyncs a download file a second time when a checkpoint already fsynced it and nothing has changed it since (same inode, size, modification time, mode and owner, recorded in memory only). Directories are still synced and every other file still is. After a restart every file is synced as before.
- Post-processing reads before it closes interrupted stage attempts and writes only when there is one, which saves one database commit at the start of every stage.

## [0.15.0] - 2026-12-20

### Changed

- A job's tail waits for the database log twice instead of eight times: the final download checkpoint, the move into finalizing, the finalize stage's attempt records and the removal of the checkpoint rows commit without waiting for the disk, and so do the periodic saves of the usage counters and the server counters. The destination record before the publication and the completion still sync the log, and make the earlier ones durable. A power failure (not a restart or a crash of gonzbd) in that short stretch can drop those records; the job is then in an earlier state with its files on disk, and startup reconciliation resumes it from them, downloading again the segments the lost checkpoint recorded. The fault suite covers it. The data files are still fsynced before any checkpoint records them and the output before it is published.

### Fixed

- Deleting a job (native or SABnzbd API) at the moment its download ended could wait for the job's extract worker to end by itself, which with a long-running worker meant minutes: the delete cancelled post-processing before the hand-off and then waited for the run that started just after. The delete now cancels any run that starts while it waits.
- The writers of a download wait for a checkpoint at a bound derived from the memory the file system may hold dirty, not at a fixed 640 MiB: two fifths of `zfs_dirty_data_max` on ZFS, half of `vm.dirty_ratio` of the container's memory (at most a quarter of it) on a page-cache file system, never below 640 MiB or above 4 GiB. The data is still fsynced before a checkpoint records it. A crash can re-download the segments up to the new bound: up to 1.6 GiB on a ZFS pool with the default `zfs_dirty_data_max` of 4 GiB, against 640 MiB before.

## [0.14.0] - 2026-12-18

### Added

- Traffic marking (DSCP) per traffic class in Settings, Network and proxy, off by default: Usenet downloads, other outbound downloads, indexer and integration calls, and the web UI and API responses each take a class name (CS0 to CS7, AF11 to AF43, EF, LE) or a number from 0 to 63. gonzbd sets `IP_TOS` or `IPV6_TCLASS` on the sockets it opens or accepts, applies a change to new connections without a restart, and Diagnostics shows per class whether the mark took effect. New endpoint `GET`/`PUT /api/v1/settings/network/dscp` (additive). See Traffic marking and router QoS in the documentation.
- The download buffer budget is sized automatically when `memory_budget` is 0 (the default): from the requests in flight (connection ceilings times the pipeline depth in effect times the typical article size), at least 256 MiB and at most a quarter of the memory limit (cgroup `memory.max` or v1 `memory.limit_in_bytes`, else physical memory). It follows server and pipeline changes in bounded steps and never goes below what the buffers hold. Before, a deep pipeline on many connections (55 connections at depth 8) hit the fixed 256 MiB budget, which also capped the connection tuner's slots. A `memory_budget` above 0 stays a fixed budget. New metrics `gonzbd_memory_budget_automatic`, `gonzbd_memory_budget_max_bytes`, `gonzbd_memory_budget_wanted_bytes` and `gonzbd_memory_limit_bytes`; the metrics summary gains `memory_budget_auto`, `memory_budget_wanted_bytes`, `memory_budget_max_bytes` and `memory_limit_bytes`; `GET /api/v1/diagnostics/verdict` gains `findings`, which names the buffer budget as the limit when it is full at its ceiling while the connections are not. The Diagnostics pipeline card shows whether the budget is automatic or fixed and why. All additive.
- Direct unpack now covers 7z and ZIP, not only RAR: a multi-volume 7z (`.7z.001`, ...), a spanned ZIP (`.z01`, ..., `.zip`), a byte-split ZIP (`.zip.001`, ...) and single `.7z` and `.zip` files are extracted by the extract worker while the rest of the job downloads, each entry as soon as the volumes it lies in are complete. Both formats keep their index in the last volume, so when direct unpack is on for a job the engine downloads the last volume of a 7z or ZIP set first (RAR sets, single-file archives and jobs without such a set keep the NZB order). If a volume never completes, arrives damaged, the password is wrong or the job is cancelled, the worker is ended, what it extracted is removed and the extract stage takes over as before. See Archive formats in the documentation.
- The post-processing setting `direct_unpack_archives` (`GET`/`PUT /api/v1/settings/postprocess`, on until stored) turns direct unpack off for 7z and ZIP alone; RAR is unchanged and the existing `direct_unpack` switches (job, category, default) still decide whether a job unpacks early at all. The API change is additive.
- A warning for finished output nobody imported (GONZBD-261). A completed job another app added through the SABnzbd API, in a category an API key named within the last 7 days, whose output folder is still in place after `unimported_after_minutes` (storage settings, default 120, 0 is off) is marked "Not imported". The mark clears when the folder is moved or deleted; one activity entry and one `job.not_imported` notification go out for each job. History shows a badge with the size and an Import status filter, Settings, Storage and categories shows the total, and nothing is deleted or moved by gonzbd. API, all additive: `not_imported` on history rows and the `not_imported` filter of `GET /api/v1/history`, `unimported` on `GET /api/v1/storage`, `unimported_after_minutes` in `/api/v1/storage/settings`, and the `job.not_imported` event for channels, webhooks and web push.

### Fixed

- The memory budget in use shown in Diagnostics counted articles that had been claimed by a worker but were still waiting for a request slot. Every running job has a worker for each server slot, so with several jobs running the figure reached the budget (256 of 256 MiB) while far fewer requests were in flight. The budget is now held only while an article's request is in flight.
- 7z extraction now checks every entry's CRC-32. The 7z library checks the headers only and LZMA2 and the stored coder have no checksum of their own, so a damaged volume could be extracted and published with wrong bytes.
- A spanned ZIP (`.z01`, ..., `.zip`) whose set is larger than 4 GiB could not be opened: the end-of-directory record written for the rewritten central directory was two bytes short.

## [0.13.1] - 2026-12-17

### Added

- `gonzbd_workers_live`, the number of worker processes running now, and `workers_live` in the process part of the live metrics summary. The Dashboard's "Workers busy" counts these processes, not the jobs in repair or extract, so a worker that outlived its job shows.

### Fixed

- "Post-process again" on a job that had just failed could leave it in verifying with nothing running it until the next restart: the request was accepted while the run that failed the job was still winding down, so the new run found the job busy and did nothing. The request now waits for the failed run to end first.
- Deleting or cancelling a job no longer leaves its extract or repair worker running. The cancel and delete paths (native API, bulk cancel, SABnzbd queue and history delete) now stop the job's post-processing and direct unpack and wait until the worker's process group is gone (SIGTERM, SIGKILL after the grace period) before the job's files are removed. A supervisor check every 15 seconds kills, with a warning in the log, any worker whose job no longer exists or is no longer in the stage the worker belongs to.
- Direct unpack workers are now stopped when gonzbd shuts down (they were only stopped by a cancel of their job).
- The progress of an extraction of a multi-volume RAR set with one large file (an ISO inside the set) stayed at 0 until the file was done; it now follows the volumes consumed.
- Floating menus (such as the Add channel menu) stay attached to their trigger when the layout moves while they are open.

## [0.13.0] - 2026-12-17

### Added

- Pipelining is checked per address. "Test connection" sends three harmless `DATE` commands at once on a signed-in connection and reports "Pipelining: supported (depth used: N)" or "Pipelining: not supported (depth used: 1)", with what came back as evidence (`pipelining` in the test result). The Servers page shows the effective depth of each address and, after a fallback, the reason (`pipeline` in the server stats and per endpoint). The new metric `gonzbd_server_endpoint_pipeline_depth` gives the effective depth per address. After a fallback the configured depth is tried again after 24 hours; if the server resets connections again it falls back again.
- The chart history now reaches back 31 days. Next to the 10-second slots of the last 24 hours it keeps 1-minute rollups for 7 days and 10-minute rollups for 31 days (the mean of the finer slots), in the database, written by the same once-a-minute transaction, which prunes each tier. `GET /api/v1/metrics/series` takes a window of up to 744h and answers from the finest tier that covers it (`sample_interval_seconds` is the slot width used). The Dashboard range picker gains 30d and no longer clamps 7d to a day. With five servers the three tiers hold about 139,000 rows, roughly 8 MB, and 835 KB of memory for the global scope plus 557 KB per server. A peak is not kept in the coarser tiers: every channel is a mean. New migration `0430_series_rollups.sql`; the preference `time_range` accepts `30d`.
- Downloaded volume per server for the chosen range (1h, 6h, 24h, 7d, 30d) on the Dashboard and the Servers page: the total of each server and a stacked bar per bucket (1 minute, 5 minutes, 15 minutes, 1 hour, 1 day). It uses exact per-slot byte counters (summed, not rebuilt from averaged rates) of decoded bytes (what was actually downloaded) and network bytes; a gap counts as zero. New `GET /api/v1/metrics/series/servers`; `/api/v1/metrics/series` gains `decoded_bytes`, `network_bytes` and their totals.

### Fixed

- The speed in the browser tab title now always matches the speed in the top bar, and no longer lags. Both read one function (`speedOf`). The tab used to fall back to the queue summary's speed when no job reported live progress, so it kept showing a speed the top bar had already dropped to nothing; it was recomputed only when an event arrived, so progress that went stale was not aged out in between; and an update held back by the one-per-second limit showed the state of the moment it was asked, not of the moment it was applied. The tab now refreshes on the same one-second tick as the top bar, reads the state when it applies an update, and is still driven by events so a background tab keeps up.
- The charts keep moving in a tab that was in the background. A hidden tab's timers are throttled to once a minute or less, so the line stopped until a reload. The charts now refetch at once when the tab becomes visible or the window gets focus, poll at a pace that fits the range (10 s up to 1h, 30 s up to 6h, 60 s beyond), and for ranges up to 6h the newest point follows the two-second digest of the event stream between fetches; the next fetch replaces it.
- One figure for each speed, everywhere. The browser tab title, the top bar, the queue header, the Dashboard (desktop and phone) and the Servers card used different sources (the sum of the job speeds, the queue summary, the telemetry digest), so the same moment could read 825 Mbit/s in the tab and 853 Mbit/s on the Dashboard. The download speed is now the decoded rate of the engine's telemetry digest (all jobs, the figure the charts draw), falls back to the job sum when no digest arrived in the last 6 s, and is 0 while downloads are paused. The wire speed, the write speed and each server's speed come from the same digest through one module of selectors and are formatted by one function that follows the speed-unit preference. A test fails when a component reads a raw rate field or converts a rate itself.
- The charts of the Dashboard, Servers and Diagnostics views are no longer blank after a restart or an upgrade. The 24-hour telemetry history (speed, connections, CPU, memory, write backlog, and each server's series) is written to the database once a minute and at shutdown, and loaded back at startup. The time gonzbd was down shows as a break in the line, not a line to zero (the charts used to draw a missing stretch as zero or as the last value). The table is pruned to 24 hours in the same write and holds about 3 MB with five servers; a deleted server's history goes with it. New migration `0420_metric_series.sql`.
- A request cut off because gonzbd closed the connection itself (a server edit that rebuilds the pool, with pipelining on) is now reported as a closed pool, not as "use of closed network connection". The raw error counted as a failure of the endpoint and of the server (an endpoint "down", "marked down after 34 consecutive failures", error replies) and fed the tuner; now nothing is counted and the article goes back to the queue without a try used.
- A pipelined connection that the server resets or closes while several requests are outstanding no longer counts as a failure. Those requests go back to the queue without a try used and are not counted as failed articles, error replies, consecutive server failures (the server is no longer marked down), endpoint failures or tuner errors; the pool lowers that address to depth 1 and keeps the configured depth as the ceiling.
- A pipelined connection that the server reset after answering all but one of its requests, or that was lost after another connection had already switched the pool back to depth 1, counted its last request as a failed article. Such a request now goes back to the queue like the others, and the lost connection counts toward the fallback.
- Pipelining is now switched off for a server that resets pipelined connections now and then. The fallback needed two broken pipelined connections in a row, but every good reply on another connection ended the streak, so scattered resets (a provider answering with "connection reset by peer" every few seconds) never triggered it. Three pipelined connections lost at distinct moments within 5 minutes now switch it off for the life of the pool; a burst in one second counts once.
- A server's endpoint no longer flaps between down and back within seconds when this machine stalls. One read timeout used to count toward a streak of 2 and one answered request brought the endpoint back, so a NAS under load made every server move its connections to the other endpoint and back, each time closing and reopening them. An endpoint now goes down after 3 connection failures in a row within 30 seconds, and not at all when the other endpoint of the server is failing too, there is no other healthy endpoint, or other servers fail at the same moment (a fault of this machine or network, not of the endpoint). It comes back only after the probes have succeeded for the failback time, never on one answered request. The activity log records at most one down/up pair per endpoint per 10 minutes, and the next entry says how many transitions it skipped. A down state held back by that limit is reported when the 10 minutes are over if the endpoint is still down.

### Changed

- A download checkpoint records a segment only after it finished at least `fsync_lag` (`GONZBD_FSYNC_LAG`, default 5s, 0 turns it off) ago, so the file system has usually written its bytes already when the fsync before the record runs. The fsync still precedes every record, the final checkpoint records everything, and the unrecorded data of a job is held below 512 MiB (older segments are recorded early beyond it). A crash re-downloads the segments of the last lag and checkpoint interval. On a ZFS pool of hard disks a profiled 4 GiB download made 33 data fsyncs instead of 66, with the same cost per fsync; the pool's other tenants made the times of the runs too noisy to rank.

## [0.12.0] - 2026-12-17

### Fixed

- The completion forecast no longer calls a job unlikely or doubtful because of a success rate that rests on some of the servers only. A band where a single server had enough evidence, all of it from a taken-down NZB (0 %), gave 0 % and "Unlikely" to NZBs of that age that completed fine. The chance an article is on at least one server is now counted per article from what the servers supplied between them (servers that hold 70 % and 30 % of the articles give 100 %); without enough evidence for that, per-server rates are used only when every enabled server has evidence or the ones that have it already reach 80 %.
- A forecast made while no server could be asked no longer reports the number of articles picked as `sampled`; it reports 0 and the reason `sample_unavailable`.
- Adaptive tuning no longer probes, steps back or trims on windows whose speed was set by something other than the server. The engine now reports, as cumulative totals, the time download writers were held by the disk (the dirty-data wait), the time they waited for a speed limit, and the number of job starts and ends; a tuning window in which the held time reaches 10 % of the connection time, a limit held writers for 10 %, or a job started or ended makes no connection decision (only the article error back-off still applies). On a ZFS pool of hard disks the speed per window had followed the disk stalls, so the tuner stepped connections up and back every 12 s (33 decisions in a day on one server).
- An article whose fetch is cut off because the server's connection pool was replaced (a server edit, such as a new pipeline depth, closes the old pool) is put back in the queue without a try used and is not counted as a failed article or shown as a reply of the server. Before, every request in flight on the closed pool counted as a failure, the tuner read that as a high error rate, backed the server off again and again (40, 30, 22, 16 connections within two minutes at depth 8) and each back-off added more failures. Lowering the connection limit of a pool already lets busy connections finish their pipelined requests before they close; a test now holds that at depth 8.

### Changed

- A periodic download checkpoint commits its bitmaps and the job's server totals in one database transaction that does not wait for the write-ahead log, instead of two transactions that each synced it. The files are fsynced before the commit, so the ordering is unchanged and a power loss only drops the last bitmaps (the job resumes from an older one); the final checkpoint and every other commit still sync the log. On a ZFS pool of hard disks the checkpoint loop was saturated by its own syncs (the log commits were a quarter of the fsync time in a profiled 4 GiB run), and the download workers spent up to two thirds of their time held in the dirty-data throttle waiting for it. The throttle itself is unchanged, so another job's fsync is not queued behind this job's backlog.
- Extracted entries of 8 MiB or more are fsynced in the background while the archive goes on with the next entry, so the sync of the output before publishing has little left to do. On a ZFS pool of hard disks, interleaved three-round runs of the comparative harness gave a median durable time of 7.9 s instead of 11.8 s for the RAR scenario, 16.4 s instead of 23.4 s for 7z and 16.3 s instead of 19.2 s for ZIP (six runs each, ranges overlap in ZIP).

### Added

- `gonzbd bench` splits the wall time into downloading and finalize-and-publish, reports the durable time (the wall time plus a `syncfs` of the data volume) on Linux, and the engine's file-write and checkpoint totals, so a run limited by the disk can be told from one limited by the network.
- tar.bz2 (`.tar.bz2`, `.tbz2`) and tar.zst (`.tar.zst`, `.tzst`) archives are extracted, and a
  single `.gz`, `.xz`, `.bz2` or `.zst` file that is not a tar is decompressed to the file name
  without the extension, found by its magic bytes and written through the same name rules. These
  files now count as archives in a job directory, so they are also removed with the other
  archives when archive cleanup is on.
- Split ZIP archives are extracted: spanned sets (`.z01`, `.z02`, ..., `.zip`) and byte-split sets
  (`.zip.001`, `.zip.002`, ...), also when password-protected. The parts are read as one file
  without merging them on disk. A part missing from the set fails the job as a missing volume.
- Password-protected ZIP archives are extracted: traditional ZipCrypto and WinZip AES-128, -192
  and -256 (AE-1 and AE-2, authentication code checked). The job's password and the password list
  are tried as for RAR and 7z; a wrong password is `ErrWrongPassword`, a missing one is
  `ErrPasswordRequired`, and nothing is left behind in either case.
- ZIP archives with bzip2 (method 12), LZMA (14), zstd (93) and xz (95) entries are extracted.
  Each entry is checked against its CRC-32, LZMA, xz and zstd memory is bounded by `MaxDictMB`,
  and the plain stored and deflate path is unchanged. Deflate64 and PPMd entries still fail as
  unsupported before anything is written.
- Self-extracting RAR archives (an `.exe`, ELF or Mach-O stub with a RAR4 or RAR5 archive behind
  it) are extracted like any RAR archive. The stub is never run: the archive is found by its
  signature within the first 4 MiB, and discovery recognises an `.exe` that holds one.

### Security

- A 7z archive can no longer make gonzbd allocate an arbitrary LZMA, LZMA2 or PPMd dictionary: the
  size in the archive's header is checked against `MaxDictMB` (default 1024 MiB) before anything
  is extracted, and the archive fails as unsupported with the size named.

### Fixed

- A `500` reply to a `BODY` request no longer drops the connection or counts as a failure at once. The reply is a complete status line, so the connection is kept and the request is repeated on the same server; if `BODY` keeps drawing a 500, gonzbd asks `ARTICLE` and strips the headers (as SABnzbd does with `have_body`), and a server that answers 500 to `BODY` repeatedly is asked `ARTICLE` first until its connections are re-established. Only an article whose retries on a server run out counts as failed there and in the adaptive tuning, so a handful of random 500s (about 34 in 95,000 articles at one provider) no longer cuts the connection count. The server reply summary now names the request (`BODY <message-id>`) of each error reply (new `sample` field in the replies JSON, additive), and each one is logged at debug level.
- The memory limit of a JavaScript plugin is enforced when the process heap shrank during the
  call. Garbage that was on the heap when the call began and was collected meanwhile used to raise
  the bar the plugin had to clear before the limit was checked at all, so a plugin could hold far
  more than its limit (and run to its time limit) in a process that had just freed memory.

## [0.11.0] - 2026-12-16

### Added

- Opt-in profiling: with `GONZBD_PROFILING=true` (config key `profiling_enabled`) an admin can
  fetch Go pprof profiles at `GET /api/v1/debug/pprof/{name}`. Off by default; see
  `docs/diagnostics.md`.
- A docs check on every pull request: `docs/doc-map.yml` maps code to the pages that describe it,
  and the `docs-map` workflow fails a change to mapped code without one of its pages (or a
  `Docs: none — <reason>` line). `docs/features.yml` lists every shipped feature family, and a
  test keeps the README, `docs/index.md` and each family's page carrying it. The release
  checklist is in `docs/releasing.md`.
- The comparative benchmark (`test/compare`) times the post-processing steps on their own
  (raw result schema 5). Each run records `download_seconds` (to the last received byte, read by
  a 50 ms tail meter on the client's network counter), `postprocess_seconds` and
  `cpu_after_download_seconds`, measured the same way for gonzbd, SABnzbd and NZBGet, and, as a
  secondary figure, what each client reports itself (`client_reported`: download, post-processing,
  verify, repair and unpack seconds where it has them). New scenarios `par2-verify` (intact PAR2
  set, nothing to repair), `par2-repair-heavy` (6% of the articles missing), `zip-extract` and
  `7z-extract`; NZBGet 26.3 cannot unpack zip and its runs show as incorrect, with the reason.
  The report has a Post-processing section; schema 4 results stay readable and show an em dash
  for the new figures. No new benchmark numbers are published with this change.
- Download allowances per user (GONZBD-242). An admin gives a user an allowance of downloaded
  bytes per day, week (from Monday) or month in the server's time zone, a limit of its jobs
  downloading at once, and a priority weight (Settings, Users). Use counts decoded bytes at the
  checkpoint interval, never per article. A job that would not fit, or whose owner has used the
  allowance up, stays queued with the reason and the renewal time (`held_by.kind` `quota`; the
  SABnzbd API shows it as a paused job); a job that is downloading stops after saving its progress
  and goes back to the queue. The user is told once per period through the **Job held** notification
  (`job.held`, hold kind `quota`: a burst is one summary, its devices hear about its own jobs only,
  Open and never Resume). The hold ends when the period renews or when an admin lifts it. Users
  see their own use (`GET /api/v1/me/quota`), admins everyone's (`GET /api/v1/quotas`, then
  `PUT /api/v1/quotas/{user_id}` and `POST` or `DELETE /api/v1/quotas/{user_id}/lift`), and the
  statistics show use per user (`GET /api/v1/stats/users`). Additive API (ADR-18). Migrations
  0390 and 0391.
- Fair order between users (GONZBD-253). The Queue order setting `owner_order` is `position` (as
  before) or `users`: the jobs of different users start in turns, one job per user and then the
  next, weighted by each user's priority weight; Force and the Force priority still go first, a
  held user neither blocks nor loses a turn to anyone, and with one user nothing changes. The queue
  shows each queued job's place in the start order and why (`order`). Migration 0405.
- The queue scheduler picks the next job through admitters (`engine.Admitter`): the free-space,
  schedule-rule and propagation holds are admitters now, and the download allowance is added the
  same way.
- A speed limit for one job (GONZBD-252). A job's menu, its detail page and the queue row set a
  limit from the same presets as the header limit menu, or a value; the row shows it. The job's
  own token bucket nests under the global, category and schedule limits, so the lowest rate
  holds, and the limit is kept with the job across a restart. A limited job takes no connection
  or memory while it waits for its rate, so the connections it leaves idle go to the next job
  through the idle-connection rules, and a job held back by its limit does not count against
  "jobs downloaded at once" (the app-wide setting); it still counts against the jobs-at-once limit
  of its owner (GONZBD-242), so a user cannot start more jobs than its limit by slowing the first
  ones down. A job without a limit pays one atomic load per article. Additive API
  (ADR-18): `speed_limit` (bytes per second, 0 for none) on jobs and queue rows, and in the body of
  the job PATCH (0 or null clears it); a user sets it on its own jobs only. The SABnzbd API has no
  per-job limit, so it is unchanged. Migration 0400.
- Provider hours (GONZBD-243). gonzbd learns from the hourly per-server statistics at which
  weekdays and hours a server is clearly slower or fails more over the last 4 weeks, in the
  schedule's time zone, and can route around them. Per server a mode off, suggest only (the
  default) or apply; in apply a bad hour lowers the server's priority for new articles, or holds
  it when the admin allows holds for it. A server is never held when no other server could take
  its articles, and a held server is still asked for the articles every other server lacks.
  Settings, Servers shows a weekday-by-hour map with the numbers and reason, the changes with Undo,
  and turns a marked hour into a scheduler rule. Additive API:
  `GET`/`PUT /api/v1/servers/{id}/hours`, `POST /api/v1/servers/{id}/hours/undo` and
  `POST /api/v1/servers/{id}/hours/schedule-rule`; activity types `tuning.hour_lower`,
  `tuning.hour_hold` and `tuning.hour_restore`.
- Push notifications for held jobs, with Resume where it is safe (GONZBD-256). A new notification
  event **Job held** (`job.held`) is sent once when gonzbd holds a single job and says why: a
  missing archive password, a duplicate set to pause, an unwanted file, a health check that found
  the job incomplete, a full disk, and the download quotas that come with them. Channels, webhooks
  and web push subscribe to it as to any event; web push has it on by default. A burst of holds in
  a 15 second window is one summary. The push offers Resume only for a missing password and a
  duplicate to check; a full disk, a quota, an unwanted file and a health check offer Open only, and
  the server refuses a Resume for them. A user of the user role is told about its own held jobs
  only and may resume only those. The reasons are tabled in `docs/notifications.md`. Additive API
  (ADR-18): `job.held` in the channel and webhook event lists, `hold` in the webhook payload, and
  `resume` with a job id as target in `POST /api/v1/push/actions`. A job the health check pauses now
  carries the hold `health`. Migration 0410.

### Changed

- Lower idle memory: the OpenAPI document is scanned instead of parsed into a full model at
  startup, the disk check reuses one buffer, regular expressions compile on first use, the read
  pool keeps 8 idle connections instead of reopening them, and unused memory is returned to the
  system once after startup.
- Less CPU per job and per file: the hard-link decision is made once per job, post-processing
  settings are read in one query instead of 16, and the stored NZB moved out of the job row into
  its own table, so queue listings no longer read through it. Migration 0378.
- The comparative benchmark also measures when each client's output is on disk
  (`durable_seconds`), the same way for every client, and can publish a second result set on its
  own page (the real-storage run on a ZFS HDD pool, `docs/benchmarks/real-storage.md`).
- The output of a job is made durable before it is published. The extracted, repaired and
  assembled files were renamed into place without an fsync, so a crash right after the job was
  recorded as completed could leave a published file the disk had not got. Publish now syncs
  every file of the output together (one `syncfs` for 16 or more files, concurrent fsyncs
  otherwise), then each directory once, then renames. A sorted job (`PublishFiles`) does the same
  for its linked files and copies the cross-filesystem ones eight at a time. Measured with
  injected 20 ms fsyncs: 3 large files add 5 fsync calls and about 75 ms, 2,000 small files one
  fsync and one `syncfs` and about 55 ms.
- A checkpoint of sixteen or more files is made durable with one `syncfs` of the download file
  system instead of an fsync per file (falling back to the fsyncs where syncfs fails), and a
  cross-filesystem publish copies eight files at a time so their fsyncs share a log commit. A job
  of 2,000 files drops from about 2,800 fsync calls to about 120 plus 5 `syncfs` (strace, Linux
  container). Durability is unchanged: every file is durable before the bitmap that names it is
  committed. `gonzbd bench` gains `-ckpt-bytes` to measure the cost of the fsync interval on a
  given disk.
- Adding an NZB answers faster. The NZB was parsed twice before the job was recorded (once for the
  job, once to read its category meta) and the client name was written in a second durable
  transaction after the add. The NZB is parsed once now, a scanner for the plain shape indexers
  produce reads it about four times faster than `encoding/xml` (anything else, such as comments,
  CDATA, other entities or namespaces, still goes to the XML parser, and a differential fuzz test
  holds the two equal), and the client is stored in the transaction that creates the job. A
  2,000-file NZB takes 4 ms instead of 20 ms in `BenchmarkSubmitManySmall`, and the job start,
  retry, health check and unwanted-file check read their NZB the same way. Responses are unchanged.
- Lower peak memory while a download hands over to PAR2 repair or extraction. The repair worker's
  working buffers (one chunk of every block to rebuild) were bounded at 256 MiB, a bound a normal
  repair never reached, so they held the whole of the damaged blocks at once: about 21 MiB for 4% of a
  512 MiB release. They are bounded at 16 MiB now, spread evenly over as many passes as that takes,
  and the chunk never goes under 128 KiB however wide the damage (measured 3% slower at 128 KiB and
  13% at 64 KiB, so the limit grows with the damage instead). When the last running download ends,
  just before the job is handed to post-processing, the server collects twice and returns the freed
  pages (the download's chunk buffers and garbage) to the operating system, at most every 5 seconds,
  so the worker process does not add to them. Benchmark, same scenarios and hardware, medians of 6
  against the previous build: par2-repair peak memory 60 to 47 MiB, rar-extract 42 to 38, healthy
  30 to 29, wall time and CPU unchanged.
- Faster start of a download. A server now begins at its connection ceiling instead of 4
  connections that doubled every 3 s, so a download lasting seconds no longer spends its first
  seconds below the speed the server allows; the tuner trims a count the goodput does not need,
  as before (fallback servers still start at 2 and are raised when the primaries lack articles).
- The pipeline depth of a server added without one is 8 requests per connection (it was 1; the
  Add server form proposes 8). Bytes in flight are connections x depth x article size, so on a
  provider that is not next door the depth sets the speed (`BenchmarkHighLatencyDepth`, 80 ms:
  depth 2 to 8 is 2.6 times faster). A server that does not take pipelining still falls back to
  depth 1 by itself. Servers that were configured keep their depth.

- Faster job admission. The scheduler used to look at the queue every 250 ms, so with one job at
  a time each job waited up to a quarter second after the one before it released its place, and a
  submitted job waited as long before it started. A job entering the queue, or a download that
  releases its place, now wakes the scheduler at once; the tick stays as a safety net. A queue of
  60 small jobs no longer spends about 12 s on the waits, and each restart of a queue costs only
  the shutdown (a final checkpoint) and start-up of the process.
- A checkpoint fsyncs the files it covers together (up to 16 at once) instead of one after the
  other. A job of 2,000 small files paid 2,000 fsyncs in turn at its final checkpoint, which on a
  file system where an fsync is a log commit (ZFS without a separate log device) is seconds. Every
  file is still durable before the checkpoint commits, so the durability ordering is unchanged.
- Faster post-processing of a damaged release and of ZIP archives, and direct unpack of obfuscated
  RAR sets. (1) The verify stage no longer reads the whole release again: the engine hands over the
  per-slice report of its inline verification (kept in memory, so after a restart a full verify
  runs as before) and the repair worker reads back only the slices the download could not decide
  (a part that straddled a slice boundary, or one that never arrived), checking them against the
  set's MD5 and CRC32. One worker runs instead of two. (2) A damaged file under its own name is
  mended in place: only the rebuilt slices are written and each is read back and checked against
  the set's MD5 and CRC32, instead of writing the whole file again and hashing it a second time;
  renamed, missing and relocated files are still rebuilt in a temporary file and checked by their
  MD5, and nothing is published before the check. Fewer bytes written matters most on slow
  storage. The repair worker logs the time of its phases in the stage log, the PAR2 files of a
  set are parsed concurrently, and the multiply multiplies 16 source slices into a recovery buffer
  per pass instead of 4 (8 to 12% less time in the multiply, about 5 MiB more heap while it runs). (3) ZIP entries are copied up to four at a time (names and files
  are still decided one after the other under the sink's lock and the result lists the entries in
  archive order), large ZIP and 7z entries are read and written on separate goroutines, and
  deflated entries use the inflate of klauspost/compress. (4) Direct unpack also works on
  obfuscated downloads: the engine reports files under the names the PAR2 set gives them, the
  manager links each volume under its real name for the extract worker (the files on disk keep
  their names) and falls back to the normal extraction when the set does not account for every
  file. Benchmark, linux/arm64 in Docker Desktop on an Apple M5 Max, 4 CPUs and 2 GiB per client,
  the build before and after run alternately on the same corpus, medians of 3 of the seconds after
  the last received byte and the CPU seconds used after it: par2-repair 1.24 to 0.59 s and 3.95 to
  1.88 CPU s; par2-repair-heavy 4.31 to 2.92 s and 15.3 to 11.0 CPU s; zip-extract 1.38 to 0.63 s;
  obfuscated-rar 0.55 to 0.46 s (1.17 to 0.65 s while the host was busy) and 0.49 to 0.31 CPU s;
  7z-extract 0.54 to 0.49 s; rar-extract and par2-verify unchanged. Memory is unchanged to a few MiB.

### Fixed

- A restart while a job was publishing its output sent the job through the failed state
  (reason `system.interrupted`, "Post-processing was aborted") on its way back to the queue. The
  API already serves during startup, so a client that polled at that moment, such as the
  comparative benchmark on a slow disk, reported a job that then completed as failed. Startup
  reconciliation now leaves such a job to the post-processing pipeline, which runs the publish
  again; a job whose downloaded data is gone still fails with an explanation. The fault suite
  checks that no job that completes was ever failed, and its restart cycles use a slow worker so
  kills land inside repair and extraction.
- A data race on the in-memory log tail between two servers in one process (seen in the tests) is gone: the ring is held in an atomic pointer.
- A burst of new connections to a server with a connection limit could learn a limit far below the
  provider's, even a single connection, and then fail articles with the provider's "too many
  connections" reply. A refusal is now measured once the connections dialed alongside it have
  finished connecting, dialers pause briefly after a refusal that changes nothing instead of
  retrying at once, and a refusal that our own close of the only connection explains is waited
  out too.
- A process killed during the write probe of the health check left its `.gonzbd-health-*` file in the
  incomplete folder, and startup reconciliation only listed it as an orphan. Reconciliation now
  removes it: the file is gonzbd's own and is found by its name; any other stray file is still
  only reported.
- `GET /api/v1/status` reads its settings in one query, so it can no longer report a bandwidth limit
  together with the source of a different change (for example `limit_source` `rule` with the limit
  from before the rule applied).

## [0.10.0] - 2026-12-15

### Added

- A user role that owns its downloads (GONZBD-241, GONZBD-ADR-20). Between viewer and admin there
  is now **user**: it adds downloads (in the interface, with its own tokens and with the per-app
  keys an admin gives it), and sees, pauses, resumes, retries, reorders among its own jobs,
  cancels and deletes the history of its own jobs only. Another user's jobs are not in its queue,
  history, job pages (`404`), search, statistics, event stream, widget, MCP answers or SABnzbd API
  answers. It changes no setting, server, other user, plugin, backup or integration, reads no
  secret, and cannot choose where a download goes. Admins pick the categories each
  user may use (a submission to another is refused with 403 and the reason), see the owner of every
  job and can filter the queue and the history by owner. Jobs a global key adds, the watched
  folder and RSS belong to the _system_; existing jobs go to the admin who added them when there
  is exactly one admin, else to the system. A user's web push devices get the events of its own
  jobs only; the admin's channels and integrations still get everything. The ownership filter is
  one mechanism in the job store, not a check per handler, and `TestNoOwnershipLeak` probes every
  registered route. Additive API (ADR-18): the role `user` and `allowedCategories` on users,
  `owner_id` and `owner` on jobs, `ownerId` and `owner` on per-app keys, `?owner=` on the queue and
  the history; the existing fields and values are unchanged. Migrations 0375 to 0377.
- Share to gonzbd from the phone (GONZBD-240). The installed app is a Web Share Target: share an
  NZB file or a link from the share sheet of Android Chrome, or desktop Chrome and Edge, and Add
  download opens with it filled in: one link in the From URL tab, several in the Link list tab,
  an NZB file in the upload list. Nothing is added until you confirm in Add download, and a
  shared link is not even fetched or checked until you press the button. Magnet links and
  .torrent files are accepted and shown as not supported yet. The service worker keeps the share
  in a cache for ten minutes; the server gets no new route. iOS has no share target: a bookmarklet
  opens Add download with the current page's address (docs/mobile.md). On a phone the queue, job
  page and Add download have touch targets of 44 px or more.
- A browser extension for Chrome, Edge and Firefox (GONZBD-255). Right-click a link, or select
  text with several links, and choose Download with gonzbd, with a choice of category; the result
  is a browser notification. A single link goes through `POST /api/v1/jobs`, several links and
  magnet or .torrent links through `POST /api/v1/jobs/links` (magnet and .torrent are answered
  "not supported yet"). It signs in with the NZB key (no category choice, that key cannot read) or
  a per-app key with the add scope, kept in the extension's local storage and never synced. The
  browser asks for access to the one gonzbd address only; catching .nzb and .torrent downloads and
  magnet clicks is off by default and asks for its own permission when switched on. English and
  Dutch. It is built and packaged in CI (`chrome.zip`, `firefox.zip`, attached to each release),
  is not part of the gonzbd image, and needs no server change. See
  [the browser extension](https://github.com/piwi3910/gonzbd/blob/main/docs/browser-extension.md). Store listings wait for the project's store
  accounts.
- Server endpoints with failover and load balancing (GONZBD-247). A server can have alternative
  addresses of the same account (a host name and port each, TLS on or off, an optional label such
  as US or EU) instead of separate server entries: one login, one connection ceiling and one shared
  account allowance for all of them, which hold at every moment, also while connections move
  between addresses. Mode **failover** uses the most preferred healthy address and moves on when it
  fails (connection, TLS or login errors, timeouts), returning after probes on the preferred one
  keep succeeding, with more proof needed from an address that flaps; mode **load balance** spreads
  connections over the healthy addresses by measured transfer speed and errors. An article one
  address reports missing is not asked on the others unless they are marked as different spools.
  Test connection checks every address and shows latency, TLS and sign-in for each. Adaptive tuning
  may reorder the addresses when an alternative has been steadily more stable, with fewer errors or
  a clearly higher transfer speed over at least 15 minutes; each move is a recorded decision with its numbers, in
  the activity log, with Undo (which also locks the order) and a per-server switch "Let tuning
  reorder the addresses" (on by default). Statistics, replies, the job detail, the support bundle and
  Prometheus (`gonzbd_server_endpoint_*` with an `endpoint` label; the per-server series stay) say
  which address served what. Existing servers become one address and behave as before; a SABnzbd
  import maps each server to one address. Additive API: `endpoints`, `endpoint_mode`,
  `endpoint_tuning` and `endpoint_distinct_spools` on servers, `endpoints` on the connection test
  and the server stats, `endpoint` on replies, `GET /api/v1/servers/{id}/endpoints/tuning` and
  `POST /api/v1/servers/{id}/endpoints/tuning/undo`.
- Buttons on web push notifications (GONZBD-239). A failed job's notification offers Retry and
  Open, a finished job's Open and Remove from history (the history entry only; the output files
  are never touched), and a queue paused by hand or on a timer offers Resume and Open. A tap
  works with the app closed: the service worker posts a single-use token to the new
  `POST /api/v1/push/actions` (no session needed; the token is the credential) and shows the
  answer as a follow-up notification; a refusal opens the job instead. Tokens are HMAC-signed
  with a secret sealed in backups, made for the user who subscribed the device, the device, one
  target and one action, expire after 24 hours, work once, and the user's role is read again
  when one is used (only admins act; a demoted or deleted user's tokens stop). Every action and
  every refusal of a signed token is in the audit log and the activity log. Browsers without
  notification actions (Safari, iOS, Firefox before 152) get the plain notification. A device
  subscribed before this update gets no buttons until it is turned on again in Settings, Phone
  and desktop app. Additive API: `POST /api/v1/push/actions`.
- Add many links at once. Add NZBs has a "Link list" tab: paste links, one per line (up to 100),
  or choose a .txt file, and each link becomes its own job, with the category, priority,
  post-processing, password, output folder and "paused" choice applied to all of them. The result
  lists every line: added (with its job), duplicate (with the duplicate action taken) or invalid
  (with the reason); a bad line does not stop the others. Each link is fetched like a URL
  submission (address policy, size and time limits, NZB validation, category aliases, the
  duplicate action of the category), at most 4 at a time. Magnet links and .torrent links are
  answered as "not supported yet". A link to the host of a saved indexer or Prowlarr (a Prowlarr
  download link, say) may reach it on a private address like a search result, with the global
  switch off; other private hosts stay blocked. Additive API: `POST /api/v1/jobs/links` (`links` or
  `text`).
- Prowlarr as a 3rd-party integration (GONZBD-245). Settings, 3rd-party integrations offers Prowlarr
  with an address, an API key (sealed, masked) and a test that reads Prowlarr's system status and
  indexer list. Mode **Sync indexers** adds, updates and switches off gonzbd's indexers to match
  Prowlarr's enabled usenet indexers (Newznab address `{prowlarr}/{id}/api`), on save, hourly by
  default and on Sync now; they are marked From Prowlarr, their name, address and key follow
  Prowlarr, their categories and limits stay yours, one removed in Prowlarr is switched off with the
  reason and never deleted, and indexers added by hand are never touched. Mode **Search through
  Prowlarr** sends the Search page's searches to Prowlarr's `GET /api/v1/search` in one request and
  shows the indexer each result came from; gonzbd's own indexers are not asked. Results add through
  the normal URL submission. Prowlarr being down shows its own message and is logged once per
  outage; a failed sync keeps the last good indexers. Torrent indexers are skipped until Torznab
  (GONZBD-232). Additive API: `GET`/`POST /api/v1/integrations/{id}/sync`, the integration kind
  `prowlarr`, `search`, `managed`, `managed_by` and `disabled_reason` in `GET /api/v1/indexers`, and
  `offset` on `GET /api/v1/indexers/search`. A managed indexer's address, key and name are refused
  by `PUT /api/v1/indexers/{id}` and it cannot be deleted (409). The one-off import stays.
- Password list sources (GONZBD-235). Settings, Post-processing subscribes to lists of archive
  passwords: an https address (optionally with a header such as a token) fetched through the
  outbound proxy and its address rules, or a file in the config folder, each with a refresh
  interval (hourly, every 6 hours, daily, weekly), a switch, "Refresh now", its last fetch, entry
  count and last error. gonzbd ships no list address; `docs/passwords.example.txt` shows the
  format (one password per line, `#` comments). A list is at most 1 MiB and 10,000 passwords; a
  failed or refused refresh keeps the last good copy and adds one activity entry per source per
  day. Passwords are tried in the order job, hand-kept list, subscribed lists, without
  duplicates and with the ones that opened an archive before first in their list; the tries per
  archive limit counts them all. The Scheduler has the action "Refresh password lists"
  (`refresh_passwords`), and an optional switch retries, once, the jobs that failed with
  `unpack.encrypted` or `unpack.password_missing` in the last 7 days after a refresh added
  passwords. The addresses, headers and fetched passwords are secrets (redacted from logs,
  diagnostics, the MCP server and API answers, sealed in encrypted backups). Additive API:
  `/api/v1/settings/postprocess/password-sources` (list, add, change, remove, refresh, options),
  the `refresh_passwords` schedule action, migration 0345.

### Changed

- The benchmark report (`docs/benchmarks/README.md`) now carries four charts drawn
  from the same raw run files as its tables: wall time relative to the fastest client per scenario,
  CPU, peak memory and API p95 per scenario, the queue-restarts scenario over time and the
  slow-storage scenario over time. They are static SVG files written by
  `go run ./test/compare/cmd/report` (no new measurement, no new dependency), and a test checks
  that the committed files match the raw results.

- A fresh idle server holds less memory and burns less CPU. Start-up no longer parses the 535 KB
  OpenAPI document into a model (it reads the deprecation markers line by line; a test checks the
  result against a full YAML parse), so about 9 MiB less garbage is allocated; the disk probe
  reuses its 1 MiB block instead of allocating one per folder and run; the read connections of
  the database stay open instead of being closed and opened again every second; package-level
  regular expressions compile on first use; start-up garbage is returned to the operating system
  once, 20 s after the server is ready. In a linux/arm64 container the idle anonymous memory
  (median of five runs) went from 28.8 to 18.3 MiB and the start-up allocation from 18 to
  7.4 MiB. A test (`TestIdleHeapBudget`) now fails if an idle server's live heap or its start-up
  allocation grows past a budget, and `scripts/idle-footprint.sh` measures the cgroup figure in
  a container.

### Fixed

- A server whose provider refused a connection because gonzbd had just closed one could learn a
  connection limit below what the provider allows and keep it for five minutes. Refusals explained
  by our own recent closes no longer lower the learned limit, and a learned limit now tries one more
  connection after a quiet minute, so it heals instead of staying low.
- A settings pane no longer shows the old value after a save when the event stream reconnected
  just before: the answer of a reload that began before the save is dropped. Seen as a switch that
  jumped back to off in the About pane.

## [0.9.0] - 2026-12-15

### Added

- CPU and memory readouts next to the download speed in the top bar (`CPU 23%`, `RAM 412 MiB`),
  with a tooltip breakdown and a link to Diagnostics; memory turns to the warning colour above
  85% of the container limit. They use the metrics digest the event stream already pushes. New
  per-user preference "Show CPU and memory in the top bar" (Settings, Appearance, default on).
  Additive API: the `show_resources` boolean of `GET`/`PUT /api/v1/me/preferences`.

- Download status in the browser tab and on the app icon. While something downloads the tab
  title starts with the speed (in your unit), the number of queued jobs and the progress of the
  queue (`↓ 42.1 MiB/s · 3 queued · 61% — Queue · gonzbd`), a paused queue shows `⏸ Paused`, and
  post-processing shows its stage (`⚙ Extracting 40%`). The favicon gets a progress ring, and an
  installed app shows the number of jobs on its taskbar or dock icon (Badging API: Chrome, Edge
  and Brave; Firefox and Safari show the title and favicon only). It follows the event stream, so
  a background tab stays current, and updates at most once a second. Settings, Appearance has
  **Show download status in the browser tab and app icon** (on by default, per user and browser).

### Changed

- New installations show speeds in bits (Mbit/s) by default instead of bytes (MiB/s). Existing
  installations keep bytes: migration 0360 stores bytes for every user who never chose, so
  nothing changes on upgrade. The choice stays in Settings, General, Speed units.

### Fixed

- A 451 reply (a provider's takedown answer, `451 0 <id>`) and a 411 reply now count as an article
  that is not there, as in SABnzbd, instead of as a server failure: the article is recorded as
  missing on the first answer, the connection is kept, and the tuner and the server health no
  longer back a server off because of takedowns.
- Jobs whose articles are gone from every server fail early with the new reason
  `download.cannot_complete` (SABnzbd message `Aborted, cannot be completed [download.cannot_complete]`)
  instead of downloading the rest. New switch "Fail jobs that cannot complete" (Settings,
  Downloads; `fail_hopeless_jobs` in `GET`/`PUT /api/v1/settings/downloads`, on by default); the
  SABnzbd import maps `fail_hopeless_jobs`. Additive API: the reason code and the settings field.
- Obfuscated WtFnZb subjects (`[PRiVATE]-[WtFnZb]-[name.r00]-[4/28] - "" yEnc (1/140)`) now give
  the file its real name from the bracket, as SABnzbd's subject name extractor does, instead of
  `28] - "" yEnc`. Two files of one job can no longer end up with the same on-disk name (also
  not differing only in case): a repeated name gets a numbered prefix, chosen deterministically.
- One slow or stalled job no longer holds the queue. The next queued job starts when a server's
  connections sit idle for 3 seconds because the running jobs have nothing left to fetch from it
  (the way SABnzbd and NZBGet take articles from the next job), never beyond the per-server
  connection ceilings, and the job ahead in the queue still gets connections first. New setting
  "Jobs downloaded at once" (Settings, Downloads; `max_active_jobs`, 1 to 8, default 1) counts
  only jobs that use connections: a job that took no article for 3 seconds is stalled and stops
  counting until it does again (at most 16 jobs run at once, stalled ones included).
- Worker CPU stayed at 0% on the dashboard and in Diagnostics while a repair or extract was
  running, then jumped when it ended. `gonzbd_process_children_cpu_seconds_total` now counts the
  CPU time of running workers (Linux, from `/proc`) as well as finished ones, and never
  decreases; outside Linux a running worker still counts only when it ends. The dashboard shows
  the worker CPU as percent of one core with the cores in use, for example "250% (2.5 cores)".

## [0.8.0] - 2026-12-15

## [0.7.0] - 2026-12-15

### Added

- Read-only MCP server (GONZBD-209). `POST /mcp` lets an assistant read the queue, the history, a
  job and why a job waits or failed (`get_server_status`, `list_queue`, `list_history`,
  `get_job`, `explain_job`); every tool is annotated read-only, nothing changes state and every
  output is scrubbed of secrets. Off by default (Settings, API access, MCP server); Bearer only,
  with a new `mcp` key scope or a personal token; the `Origin` header is validated. Additive
  API: `GET`/`PUT /api/v1/settings/mcp` and the `mcp` value of the client key scope. See
  [MCP server](https://github.com/piwi3910/gonzbd/blob/main/docs/mcp.md).
- Stream while downloading (GONZBD-205). The job detail has a Play card: media files of a
  running download, files direct unpack finished and the output of a completed job play in an
  HTML5 player or in an external one. A range request fetches the articles it covers (and 16
  MiB after) first, waits at most 30 s for them and never sends an unwritten byte. Additive
  API: `GET /api/v1/jobs/{id}/stream`, `GET`/`HEAD /api/v1/jobs/{id}/stream/file`,
  `GET /api/v1/jobs/{id}/stream-link` (signed, expiring link), `GET
/api/v1/jobs/{id}/stream-playlist`; a new `stream` scope for personal tokens and per-app
  keys that reads those endpoints only. See [streaming](https://github.com/piwi3910/gonzbd/blob/main/docs/streaming.md).
- MQTT, Home Assistant and dashboard widgets (GONZBD-208). Settings, 3rd-party integrations has a
  new kind, MQTT: one connection to a broker (mqtt, mqtts, ws or wss, with a certificate check,
  an optional CA file, a sealed password, client ID, base topic, QoS and retain) that publishes
  an aggregate state every 5 seconds or more and at once when it switches between downloading,
  paused and idle, with an availability topic and last will, Home Assistant discovery (sensors
  for speed, jobs, bytes left, state, current job, time left, free space and jobs finished
  today; a downloads switch; pause and resume buttons; speed limit numbers), and validated
  commands for pause, resume and the speed limit. Connection changes and commands are in the
  integration history. A new key scope, `widget`, reads only `GET /api/v1/widget` and the
  SABnzbd API's `queue` and `history` lists (a read-only summary for Homepage, Homarr and
  similar dashboards); the SABnzbd API answers `mode=translate`, which Homarr checks its
  connection with. Additive API: `GET /api/v1/widget`, the client key scope `widget` and the
  integration field type `broker`. New dependencies: eclipse/paho.mqtt.golang (client; EPL-2.0 or
  EDL-1.0, used under the EDL-1.0, BSD-3-Clause) with gorilla/websocket (BSD-2-Clause) and
  golang.org/x/sync, and mochi-mqtt/server (MIT) for the tests only. See
  [MQTT, Home Assistant and widgets](https://github.com/piwi3910/gonzbd/blob/main/docs/mqtt-widgets.md).
- Precise failure reasons (GONZBD-206). A failed job records one reason from a closed set of
  stable codes (`download.articles_missing`, `repair.insufficient`, `unpack.password_missing`,
  `unpack.disk_full`, `publish.plugin_refused` and more) with its parameters, stored on the job.
  The native API adds `failure: {code, params, text}` to a job (and `failure.detail` to a
  history row's `failure`); `explanation` and the older `failure.code` keep their text. The
  `fail_message` of the SABnzbd history slot is now SABnzbd's own wording followed by the code
  in brackets, for example `Unpacking failed, archive requires a password
[unpack.password_missing]`; the three disk-full codes send SABnzbd's exact phrase
  `Unpacking failed, write error or disk is full?`, which Sonarr and Radarr show as a warning
  instead of blocklisting the release. The history details show the reason in English and
  Dutch. The Sonarr and Radarr suite (`test/arr`) now fails three releases with three codes
  and checks that the apps mark the download failed, blocklist it and search again. The codes
  are in the new [troubleshooting page](https://github.com/piwi3910/gonzbd/blob/main/docs/troubleshooting.md).
- Completion forecast and provider ranking (GONZBD-203, GONZBD-204). Add NZB and the detail
  of a queued job say whether a job is likely, doubtful or unlikely to complete, with
  reasons; Statistics shows each provider's success per article age, the articles only it
  supplied with a careful drop suggestion, and how the forecasts held against the outcomes.
  Servers has an off-by-default switch that orders servers of the same priority tier and
  role by measured success. Additive API: `GET /api/v1/jobs/{id}/forecast`,
  `GET /api/v1/stats/forecast-accuracy`, `GET /api/v1/stats/providers`,
  `GET`/`PUT /api/v1/servers/ranking`, `forecast` on the items of
  `POST /api/v1/jobs/check-health`, and `data_articles` and `posted` on health checks.
  Migrations 0320 and 0321. See `docs/forecast-and-ranking.md`.

### Fixed

- The key scope migrations (0331 stream, 0333 widget, 0336 mcp) each rebuild the `client_keys` table
  with the whole list of scopes, so a key of any scope can be created whichever of them ran last
  (a test applies them on a fresh database, on one at v0.6.0 and out of order).
- Deleting an MQTT integration, switching Home Assistant discovery off, or changing its base
  topic, client id (node id), discovery prefix or broker now publishes empty retained messages
  to the configuration topics it announced (and, for a delete or a changed base topic, to its
  availability and state topics), so Home Assistant no longer keeps entities that are unavailable
  for good. See `docs/mqtt-widgets.md`.
- The SABnzbd API's queue header carries the real free and total space of the incomplete and the
  complete folder in `diskspace1`, `diskspace2`, `diskspacetotal1` and `diskspacetotal2` (GiB with
  two decimals, as SABnzbd's `build_header` writes them) and their readable form in
  `diskspace1_norm` and `diskspace2_norm`, in JSON and XML. They were `"0"`.
- MCP `get_job` lists the media files that can be played (`stream_files`: name, size, downloaded
  bytes, state), never a signed stream link or any credential.
- Ranking servers by success (GONZBD-204) is a preference order only. An article goes to the
  best ranked server of its priority tier and role that has a free connection and to the next
  one at once when the best has none, so equal-priority servers keep sharing the load and the
  total speed does not drop.
- The forecast of a new job sends no STAT probes while the health check before download is
  off: it rests on the NZB's age, its PAR2 blocks and the measured rates, and its reasons
  say it was not sampled (reason code `not_sampled`). With the check on, the forecast
  uses the check's own sample instead of probing a second time.
- The queue list shows a small badge on queued jobs whose forecast is doubtful or unlikely, with
  the first reason as its tooltip, on the desktop and the phone layout. Additive API: `forecast`
  (`class` and the first `reason`) on the items of `GET /api/v1/queue`.

## [0.6.0] - 2026-12-15

### Fixed

- The interface keeps the layout it has while its window reports no real width (a
  collapsed frame, or a browser resizing for a full-page screenshot) instead of
  switching to the phone layout and losing the open dialog and form state.

### Added

- First-party plugins (GONZBD-200, GONZBD-ADR-16), in `plugins/<id>/`, packaged by
  `make plugins` into `plugins/dist/` and listed in the first-party catalogue
  `plugins/catalogue.json`: _Indexer link for failed jobs_ (JavaScript; a panel in the
  details of a finished or running job opens the page of the indexer the release came
  from, from the NZB's meta tags, the host it was fetched from, or an address template
  per indexer), _Clean up the output_ (WebAssembly, built from Go; removes files by glob,
  extension and size from a job's output before it is published) and _Job tags_ (a remote
  Go service; tags each new job from rules on name, category and size, shown in a panel).
  Each has a settings form in English and Dutch and a page under `docs/plugins/`.
  Additive plugin API: the `files` capability (`files.list` and `files.remove`, js and wasm,
  at `postprocess.before_publish` only, on the staged output, enforced by gonzbd against
  `..`, absolute paths and links); `job.get` with `detail` adds `source_host` and `meta`; a
  reply may carry `store` (writes to the plugin's storage, 200 most recent keys of a
  prefix); an event to a remote plugin carries its non-secret `settings`; the bridge method
  `open` opens an http or https address in a new tab; `postprocess.before_publish` now runs
  on the staged output, just before it is published. `scripts/sign-first-party.sh` signs
  the packages.
- The plugin manager (GONZBD-199, GONZBD-ADR-16). Settings > Plugins lists the
  plugins with their state, source and signature, shows each one's capabilities, log
  and resource use (calls, failures, time spent, memory high-water, storage), and
  installs plugins from a `.zip` or `.tar.gz` file, a catalogue (a JSON index with
  versions, checksums and signatures) or a remote plugin's manifest address. Nothing is
  installed before you approve what the plugin asks for; ed25519 signatures over the
  package's SHA-256 are verified against the built-in first-party key and the keys
  you add, an unsigned package needs an explicit confirmation and one whose signature
  does not match is refused. An update that asks for more needs approval again, keeps
  the plugin's data and is rolled back when the new version does not start; removing
  a plugin deletes its files and data after a confirmation. `gonzbd plugin keygen`,
  `pack`, `sign` and `verify` are for plugin authors. Backups carry the plugin files
  and data, and a remote plugin's signing secret is sealed like other secrets. New
  `/api/v1` calls are additive: `plugin-installs`, `plugin-catalogue`,
  `plugin-trust-keys`, `plugins/{id}/update`, `DELETE plugins/{id}`; `GET
plugins/{id}` and the list gain `install`, `ui_slots`, `approval_needed` and `stats`, and
  `enable` accepts an optional `approve` body.
- Plugin interface (GONZBD-198, GONZBD-ADR-16). A plugin that declares the new `ui`
  capability can add menu entries (with an icon from a fixed set and a label per
  language), pages at `#/plugins/<id>/<page>` and panels in the job page, the details of
  a finished job and the dashboard. They are served from `/plugin-ui/<id>/` under a strict
  Content-Security-Policy, with no cookie read, and shown in an iframe with
  `sandbox="allow-scripts"` only, so a page cannot read the session cookie, reach the API,
  touch the page around it or navigate it. A page talks to gonzbd through a postMessage
  bridge whose methods map to the plugin's capabilities (jobs, storage, HTTP through gonzbd
  to the declared hosts, theme, language, resize, navigate) and are checked again by
  the server, as the signed-in account: a read-only account's page reads, and what changes
  something (jobs, storage, HTTP) needs write. A plugin's `settings` is now a form (text, secret, number, boolean, select,
  list, with validation, help and labels per language) drawn by gonzbd in Settings >
  Plugin settings; secrets are stored apart, sealed in backups and never returned, and
  the plugin reads its values with `settings.get`. API, additive: `GET` and `PUT
/api/v1/plugins/{id}/settings`, `POST /api/v1/plugins/{id}/bridge`, `ui` in a plugin's
  description and `ui` among its capabilities. See [Plugins](https://github.com/piwi3910/gonzbd/blob/main/docs/plugins.md).

## [0.5.0] - 2026-12-15

### Fixed

- The Activity page's source filter lists Plugin, for the entries plugins write.
- A JavaScript plugin's regular expression match is limited to 250 ms, so a
  pathological expression ends the call as a time-limit failure instead of
  running on. The `job.added` plugin hook is recorded per job and runs at most
  once for a job, also across a restart of gonzbd.

### Added

- Newznab indexers and search inside gonzbd (GONZBD-201, GONZBD-202,
  GONZBD-ADR-17). Settings > Indexers stores indexers with an API key that is
  sealed in backups and masked everywhere, the categories to search, limits of
  requests per hour and per day, and a Test that reads `t=caps` and shows the
  categories, search functions with their parameters and limits; indexers can
  be imported from Prowlarr, pointing at its per-indexer Newznab address. The
  new Search page asks every enabled indexer at once through the outbound
  proxy, merges and de-duplicates the answers, reports each indexer that failed
  or hit a limit without failing the search, uses `tvsearch` and `movie` with
  season, episode and ids where the caps allow, and adds a result (or adds it
  paused, after an optional health check) through the normal URL submission,
  with the category aliases and the duplicate action. New native API routes
  (additive): `GET`/`POST /api/v1/indexers`, `GET`/`PUT`/`DELETE
/api/v1/indexers/{id}`, `POST /api/v1/indexers/{id}/test`,
  `POST /api/v1/indexers/test`, `POST /api/v1/indexers/prowlarr/list` and
  `/import`, `GET /api/v1/indexers/search` and `POST
/api/v1/indexers/results/{id}/health` and `/add`. The release search is not
  `/api/v1/search`, which is the command palette's.
- Plugins (GONZBD-197, GONZBD-ADR-16): JavaScript plugins that run inside gonzbd in a
  pure-Go engine (no Node.js, no build step), WebAssembly plugins (a Go program built
  with `GOOS=wasip1 GOARCH=wasm` runs in a pure-Go runtime) and remote HTTP plugins in
  any language, with one manifest (`gonzbd-plugin.json`), one set of capabilities
  (`events`, `job.read`, `job.write`, `http`, `kv`, `log`) and one host API. A plugin
  is told about jobs at fixed hooks and, at `job.added` (before the download starts)
  and `postprocess.before_publish`, can rename a job, change its category or priority,
  hold it back or fail it; those calls have a time limit and default to no change.
  HTTP goes only to declared hosts, never to a private address unless the host is named,
  and storage is bounded per plugin. A plugin that errors, crashes or times out is
  skipped and logged, and one that fails five times in a row is switched off with a
  reason. A remote plugin gets events signed like a custom webhook and a key (`gzp_`)
  for the native API that reaches only the jobs, queue and history, read-only unless it
  declared `job.write`. Native API, additive: `GET /api/v1/plugins`,
  `POST /api/v1/plugins/rescan`, `GET /api/v1/plugins/{id}`, `POST .../enable`,
  `POST .../disable`, `GET .../log`, `POST` and `DELETE .../key`. The SDK in `sdk/` has an
  example of each kind; see docs/plugins.md.

## [0.4.0] - 2026-12-14

### Added

- gonzbd installs as an app (GONZBD-193): a web app manifest (name, icons
  including a maskable one, theme colours, Queue, History and Add NZB
  shortcuts, addresses relative so it works below a base URL), a service
  worker that caches the app shell per build (never an API response) and opens
  the installed app offline, an "Update available" toast with Reload when a new
  release is ready, and an "Install app" button (or Add to Home Screen steps on
  iPhone and iPad) in Settings > Phone and desktop app.
- System health checks and speed tests (GONZBD-195) on Diagnostics, with a
  dashboard badge while a check is at warning or error. The checks cover no
  usable server, servers without TLS, folders that cannot be written or write
  slowly, incomplete and complete folders on different filesystems (and hard
  links across them), overlapping folders, too few connections for the measured
  line speed, a clock that differs from a news server or an HTTPS Date header,
  and backup destinations that skip certificate verification, each with a
  plain explanation and a link to the setting. Speed tests for one server, the
  disks and the network run on request, one at a time, bounded in time and
  bytes, cancellable, and pause nothing unless asked. New native API routes:
  `GET /api/v1/health`, `POST /api/v1/health/refresh`,
  `GET`/`POST /api/v1/speedtests`, `DELETE /api/v1/speedtests/current`,
  `PUT /api/v1/speedtests/settings`. Each finding of `GET /api/v1/health`
  carries a stable `code` and the `params` behind it, so the interface can
  word it in the language of the person; `title` and `detail` stay as the
  English text.
- Sorting (GONZBD-191), as SABnzbd 4.x sorters do: a sorter names the categories
  and kinds of release (TV episode, dated episode, movie, other) it is for, a
  minimum file size, a label for multi-part files and a format such as
  `%sn/Season %s/%sn - S%0sE%0e.%ext`. The first enabled sorter that fits a
  finished job places and renames its files below the category's folder; a
  sorted folder is shared by the jobs that sort into it, a name that is taken
  gets a number and nothing is overwritten. Season packs, multi-part files and
  disc folders are handled as SABnzbd does. Off by default, and a job another
  tool added through the SABnzbd API or the native API with a key or token is
  left alone unless the sorter has "Also sort jobs added through the API". The
  Sorting pane in Settings previews the path of a sample name and the sorter
  that took it. The SABnzbd import maps the `[sorters]` section. Not supported:
  the `%GI<property>` tokens, which read any property of SABnzbd's name
  parser, and absolute formats. The native API gets `/sorters` (list, add,
  change, delete, order) and `/sorters/preview`; deleting a job that was sorted
  removes only the files it placed.
- The interface is translated (GONZBD-192): every text comes from message
  catalogues, English is the source and Dutch ships complete. The language
  follows the browser, or the person's own choice in Settings > General (next
  to the speed units), kept in the preferences as the additive `language`
  field of `GET/PUT /api/v1/me/preferences` (`auto` or a language tag). Dates,
  numbers, sizes and speeds follow the language through `Intl`. Failure titles
  and health-check verdicts are translated from the codes the server already
  sends, and the system health findings from the additive `code` and `params`
  fields (see below); other text the server writes stays English. See the
  translations guide for adding a language. A test fails on interface text typed
  into a component instead of the catalogues.

## [0.3.0] - 2026-12-14

### Added

- Backups are copied to remote destinations after they are written: a folder
  or mounted NFS or SMB share, SFTP (host key pinned), FTP and FTPS, SMB 2/3,
  S3-compatible storage and WebDAV, each with a connection test, retry with
  backoff, retention that deletes only gonzbd's own backup files, the result of
  the last upload in Settings and the activity log, and a "Backup upload
  failed" notification event. A backup can be listed and downloaded from a
  destination into the normal restore. Destination credentials are secrets,
  sealed in backups. See the backup guide.
- Category aliases (GONZBD-187), as NZBGet's Category.Aliases: each category
  has aliases with `*` and `?` wildcards, matched case-insensitively against
  the category a client submits (the SABnzbd `cat` parameter, the Add NZB
  dialog, the native API) and against the NZB's category meta. The exact
  category name wins, then the first category in order with a matching alias;
  a name that matches nothing falls back as before. The native API gets the
  additive `aliases` field on `/categories`, the categories editor edits it,
  and the SABnzbd import reads a category's indexer categories (`newzbin`) as
  aliases.
- SABnzbd API modes `change_cat`, `server_stats`, `warnings` (with `name=clear`) and
  `addlocalfile`, and `output=xml` for every mode. `addlocalfile` reads only from
  the watched, incomplete and complete folders and the new extra folders
  setting `local_folders` of `/api/v1/settings/integrations`.
- Hard links into the complete folder while a job downloads (Settings,
  Post-processing, and per category), as NZBGet 26 does. A file that is
  complete and verified (every PAR2 slice matched, or, without PAR2 data, every
  article matched its size and CRC) and is not an archive volume, a PAR2 file
  or an obfuscated name is linked into the job's output folder as soon as it is
  done. The final publish keeps the links and adds the rest. A job that fails
  or is cancelled has only the links gonzbd made removed, and its own copy
  stays for a retry. The switch needs the incomplete and the complete folder on
  one filesystem and is refused, with the reason, otherwise. The settings and
  category objects gain `hardlink`, the settings also `hardlink_possible` and
  `hardlink_reason`.
- A zip, 7z or rar that holds several NZBs, dropped in the watched folder or
  uploaded (the Add NZBs dialog, the API and the SABnzbd addfile call), becomes
  one job per NZB with the archive's category, as in NZBGet 26. The dialog
  lists one row per NZB. The archive is read by an extract worker; encrypted
  and nested archives, links and entries outside the folder, more than 100
  files and more than 256 MiB are refused with the reason. A duplicate NZB in
  the archive is handled by the duplicate action of its category, on its own: a
  refused one is skipped and listed (upload result items with refused, a note
  beside the watched archive, the activity log) and the others are added. A
  watched archive that is seen again after a crash adds nothing twice.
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

## [0.2.0] - 2026-12-14

### Added

- A public native API (GONZBD-ADR-18). `/api/v1` now accepts personal API
  tokens (`Authorization: Bearer gzt_...`, scope read, write or admin, never
  above the user's role, shown once, revocable, with last use; made in Settings,
  API access) and the per-app API keys within their scope, with no CSRF token.
  Each token and key is rate limited (`GONZBD_API_RATE`, `GONZBD_API_BURST`),
  and state-changing calls are audited with the user and the token or key. A test
  keeps `api/openapi.yaml` in step with the registered routes; the document now
  has security schemes and a required scope per operation. The API reference is
  on the docs site, built from that file.
- Operations the OpenAPI document marks deprecated answer with
  `Deprecation: @<unix time>` (RFC 9745). Within `/api/v1` removals follow one
  minor release of notice.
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

[Unreleased]: https://github.com/piwi3910/gonzo/compare/v0.22.1...HEAD
[0.22.1]: https://github.com/piwi3910/gonzo/compare/v0.22.0...v0.22.1
[0.22.0]: https://github.com/piwi3910/gonzo/compare/v0.21.1...v0.22.0
[0.21.1]: https://github.com/piwi3910/gonzo/compare/v0.21.0...v0.21.1
[0.21.0]: https://github.com/piwi3910/gonzo/compare/v0.20.0...v0.21.0
[0.20.0]: https://github.com/piwi3910/gonzo/compare/v0.19.0...v0.20.0
[0.19.0]: https://github.com/piwi3910/gonzbd/compare/v0.18.1...v0.19.0
[0.18.1]: https://github.com/piwi3910/gonzbd/compare/v0.18.0...v0.18.1
[0.18.0]: https://github.com/piwi3910/gonzbd/compare/v0.17.1...v0.18.0
[0.17.1]: https://github.com/piwi3910/gonzbd/compare/v0.17.0...v0.17.1
[0.17.0]: https://github.com/piwi3910/gonzbd/compare/v0.16.0...v0.17.0
[0.16.0]: https://github.com/piwi3910/gonzbd/compare/v0.15.0...v0.16.0
[0.15.0]: https://github.com/piwi3910/gonzbd/compare/v0.14.0...v0.15.0
[0.14.0]: https://github.com/piwi3910/gonzbd/compare/v0.13.1...v0.14.0
[0.13.1]: https://github.com/piwi3910/gonzbd/compare/v0.13.0...v0.13.1
[0.13.0]: https://github.com/piwi3910/gonzbd/compare/v0.12.0...v0.13.0
[0.12.0]: https://github.com/piwi3910/gonzbd/compare/v0.11.0...v0.12.0
[0.11.0]: https://github.com/piwi3910/gonzbd/compare/v0.10.0...v0.11.0
[0.10.0]: https://github.com/piwi3910/gonzbd/compare/v0.9.0...v0.10.0
[0.9.0]: https://github.com/piwi3910/gonzbd/compare/v0.8.0...v0.9.0
[0.8.0]: https://github.com/piwi3910/gonzbd/compare/v0.7.0...v0.8.0
[0.7.0]: https://github.com/piwi3910/gonzbd/compare/v0.6.0...v0.7.0
[0.6.0]: https://github.com/piwi3910/gonzbd/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/piwi3910/gonzbd/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/piwi3910/gonzbd/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/piwi3910/gonzbd/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/piwi3910/gonzbd/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/piwi3910/gonzbd/releases/tag/v0.1.0
