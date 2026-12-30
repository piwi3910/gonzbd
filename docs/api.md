# API

Gonzo has two HTTP APIs of its own and two compatibility layers on the same port.

## SABnzbd-compatible API

Served at `/api` and `/sabnzbd/api` (below the base URL when one is set).
It is a compatibility layer, not full SABnzbd parity: it covers the modes that
Sonarr v4 and Radarr v5 use, validated by integration tests against real
Sonarr and Radarr in CI.

| Mode                                                               | Purpose                                                                                     |
| ------------------------------------------------------------------ | ------------------------------------------------------------------------------------------- |
| `version`, `auth`, `translate`                                     | Connection test (`version` and `auth` also answer without a key)                            |
| `get_config`, `get_cats`, `fullstatus`, `server_stats`, `warnings` | Folders, categories, status, per-server statistics, warnings and errors                     |
| `addfile`, `addlocalfile`, `addurl`, `addid`                       | Add an NZB (upload, path on the server, URL)                                                |
| `queue`, `queue&name=delete / pause / resume / priority / purge`   | List and manage queued jobs                                                                 |
| `history`, `history&name=delete / mark_as_completed`               | List, delete (into the history archive unless `archive=0`) and mark failed jobs completed   |
| `change_cat`, `switch`, `retry`                                    | Change a job's category, move it in the queue, retry a failed job                           |
| `pause`, `resume`, `rss_now`                                       | Pause or resume all downloads, fetch every RSS feed now                                     |
| `speedlimit`                                                       | Set the speed limit of the Usenet group, which the queue reports; nothing else (GONZBD-251) |

Other SABnzbd modes (`config`, scripts, sorting, the `ma_username` login) answer
`not implemented`. Output is JSON; `output=xml` answers the XML layout of
SABnzbd 5.1, and any other `output` value answers JSON.

Authentication is an API key in the `apikey` parameter (or `nzbkey`). The
**main key** may use every mode; the **NZB key** may only use the four add
modes. Per-app keys with a scope can be made as well ([Users and API
keys](users.md)): `full` (every mode), `add_only` (read and add), `read_only`
(read), `own_jobs_only` (add, read and change only the jobs the key added) and
`widget` (the read modes a dashboard widget uses: `version`, `auth`,
`translate`, and `queue` and `history` without a sub-command). A `metrics`,
`mcp` or `stream` key is refused here. A key that belongs to a user reaches
only the modes that act on that user's own jobs, not the configuration, the
server statistics or the global pause.

The complete mode inventory with parameters and response fields, the status
mapping and the deliberate differences are in
[Input compatibility, section 6](compatibility.md#6-sabnzbd-api-internalsabapi).
Which modes Sonarr and Radarr actually used in the last validation run, with
their versions, is in the [compatibility matrix](compatibility-matrix.md).

## qBittorrent-compatible API

Served at `/api/v2` (below the base URL when one is set). It is a compatibility
layer, not qBittorrent parity (GONZBD-231): it answers the Web API v2 endpoints and
fields that Sonarr v4, Radarr v5 and Prowlarr read from a qBittorrent download
client, validated by integration tests against real Sonarr and Radarr in CI.
Torrents are the jobs of source kind torrent; a torrent's hash is its info hash.

| Endpoint                                                                                                 | Purpose                                                           |
| -------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------- |
| `auth/login`                                                                                             | Sign in: `Ok.` and the `SID` cookie                               |
| `app/version`, `app/webapiVersion`, `app/preferences`                                                    | Connection test, the global seeding limits, DHT, the save path    |
| `torrents/info`, `torrents/properties`, `torrents/files`                                                 | List torrents (by `category` or `hashes`), one torrent, its files |
| `torrents/add`                                                                                           | Add magnet links, addresses of `.torrent` files or uploaded files |
| `torrents/delete`, `torrents/pause`, `torrents/stop`, `torrents/resume`, `torrents/start`                | Remove (with `deleteFiles`), pause and resume                     |
| `torrents/categories`, `torrents/createCategory`, `torrents/setCategory`                                 | Gonzo's categories                                                |
| `torrents/addTags`, `torrents/removeTags`, `torrents/tags`                                               | Tags                                                              |
| `torrents/setShareLimits`, `torrents/topPrio`, `torrents/setForceStart`                                  | Accepted for the applications that send them                      |
| `torrents/trackers`, `torrents/editTracker`, `torrents/filePrio`                                         | Per torrent, for tools other than the applications (below)        |
| `torrents/setDownloadLimit`, `torrents/setUploadLimit`, `torrents/downloadLimit`, `torrents/uploadLimit` | A torrent's own limits, for the same tools                        |

Sonarr, Radarr and Prowlarr call none of the last two rows: they follow the qBittorrent Web API 2
documentation for the tools that manage a client by hand (GONZBD-249). `torrents/trackers` lists the
trackers with the address redacted (a client sends that form back as `origUrl`), `torrents/editTracker`
replaces one, `torrents/filePrio` sets the priority of files (0 skips them, 1 is normal, 6 and 7 are
high) and the limit calls set the torrent's own limits (0 or less is none). The same settings are in
the native API, below.

Sign in with any user name and an API key as the password (the main key or a
per-app key of the scope `full`, `add_only`, `read_only` or `own_jobs_only`, which
limits what the client may do); there is no separate qBittorrent password
(GONZBD-290). A `Bearer` key works without a login. Failed logins are limited per
address, each credential is rate limited and every login and change is audited.
The API is on by default and is switched off with `PUT /api/v1/settings/qbittorrent`
(`{"enabled": false}`); `enabled` is its only field, and a body with a `username` or
`password` is refused with 400.

The complete endpoint inventory with the source file of each application, the
fields of every answer, the state mapping and the deliberate differences are in
[Input compatibility, section 7](compatibility.md#7-qbittorrent-api-internalqbitapi). How to
add Gonzo to Sonarr, Radarr and Prowlarr is in
[3rd-party integrations](integrations.md#sonarr-radarr-and-prowlarr-as-torrent-clients).

## Native API

HTTPS from a Let's Encrypt certificate has its own endpoint, `GET` and
`PUT /api/v1/settings/network/acme` (off by default), described in the
[reference](api-reference.md) and in [reverse-proxy.md](reverse-proxy.md#gonzos-own-https-lets-encrypt).
The answer and the body carry `challenge` (`http-01`, the default, or `dns-01`). With `dns-01` no inbound
port is needed and wildcard names (`*.example.com`) are accepted: `dns_provider` is `cloudflare` or `rfc2136`,
with `dns_zone`, `dns_server`, `dns_key_name` and `dns_key_algorithm` for RFC 2136. `dns_secret` (the Cloudflare
API token or the base64 TSIG secret) is never returned: the answer shows `********` while one is stored, sending
the mask or leaving it out keeps it, and an empty string removes it. A refused DNS change shows as the
`dns_provider_failed` error code with the provider and operation, never the credential.
The answer's `status.issuer` names the authority that issued the certificate in use (empty without one).

Traffic marking (DSCP) has its own endpoint, `GET` and `PUT /api/v1/settings/network/dscp`,
described in the [reference](api-reference.md) and in [network-qos.md](network-qos.md).

`PUT /api/v1/settings/network` takes `dns_servers` (GONZBD-343): up to four IP addresses with an optional port
(`1.1.1.1`, `9.9.9.9:5353`, `[2606:4700:4700::1111]:53`), or an empty list for the system resolver. News servers,
indexers, debrid, web downloads, webhooks, push services, e-mail and the update check look names up there, the
first server first; a server that does not answer falls through to the next, and `dns_status` in the answer gives
each server's last outcome as a code (`dns_timeout`, `dns_unreachable`, `dns_servfail`; empty when it answered).
A change applies to the next lookup, with no restart. The BitTorrent client never uses these servers, see
[torrents-network.md](torrents-network.md).

`PUT /api/v1/settings/network` also takes `ipv6` (GONZBD-344): `enabled` (default), `prefer_ipv4` or `disabled`, for
networks where IPv6 is broken. With `prefer_ipv4` a name's IPv4 addresses are tried first and the IPv6 ones after; with
`disabled` no outbound connection uses `tcp6`, `udp6` or an IPv6 address, and a news server set to IPv6 only fails with
a clear error. It applies to the next connection, with no restart, to every connection Gonzo opens itself (news
servers, indexers, debrid, web downloads, remote sources, webhooks, push services, e-mail, plugins, backup targets,
the update check). The BitTorrent client follows `/settings/torrent-network` instead, and the listener of Gonzo's own
web server and API is not changed.

Certificate verification per class of outbound calls (`indexers`, `webhooks`, `remote`) is `verify_tls`
in `GET` and `PUT /api/v1/settings/network` (admin scope to change); turning a class off needs
`confirm_unverified_tls: true`. See [security.md](security.md#certificate-checks-for-selected-outbound-calls).

The native API under `/api/v1/` is public and supported, next to the
SABnzbd-compatible one (GONZBD-ADR-18). The web interface uses the same
endpoints, so everything Gonzo can do is available to scripts and other tools,
including features SABnzbd has no equivalent for (RSS rules, integrations,
smart duplicates, quota alerts and more). It is described in
[`api/openapi.yaml`](https://github.com/piwi3910/gonzo/blob/main/api/openapi.yaml),
the source of truth; a test fails when a route the server registers is missing
from it or the document names a route the server lacks. The rendered
[API reference](api-reference.md) is built from that file. Changes are
additive: the post-processing settings gained `direct_unpack_archives`, which
turns direct unpack off for 7z and ZIP sets alone, and finished output that no app
imported is reported (`not_imported` on history rows and as a filter of
`GET /api/v1/history`, `unimported` on `GET /api/v1/storage`,
`unimported_after_minutes` in `/api/v1/storage/settings`, the `job.not_imported`
event; see [Output nobody imported](usage.md#output-nobody-imported)). Every job
also reports its **source kind** in `source_kind`: `nzb`, `http`, `torrent`,
`remote` or `debrid` (GONZBD-ADR-19). Jobs from before kinds existed are `nzb`.

### Source kinds

A job comes from one kind of source. `nzb` (Usenet), `http` (a web file,
GONZBD-224), `remote` (a file or folder of a saved remote source,
GONZBD-226) and `torrent` (GONZBD-228, below) have a downloader, and a
torrent, a magnet link or a hoster link can go to a debrid account (`debrid`,
GONZBD-227, see [Debrid accounts](#debrid-accounts)). A torrent submitted to a
route that takes NZBs only (the SABnzbd API and feeds) is
refused with **422** and the error reason `kind_not_supported`. Nothing in that
request is stored, and a magnet link or a `.torrent` file is never taken for an
NZB. A torrent is told by the name or the content alone: a `magnet:` link, a URL
whose path ends in `.torrent`, and an upload named `.torrent` or holding a
bencoded torrent.

The web interface shows the kind as a protocol badge. For that the job and
history results of the command palette (`GET /api/v1/search`) and the events
about a job in the notification log (`GET /api/v1/notifications/log`) carry
`source_kind` too; an event whose job is gone has none.

`GET /api/v1/queue` and `GET /api/v1/history` (and the history summary and CSV
export) take `kind`, repeated or as a comma list, and return only the jobs of
those source kinds (`?kind=torrent&kind=http`); a name that is not a kind is a
**400** that lists the kinds. `DELETE /api/v1/history` takes the same as `kind`
in its `filter`. Both lists still answer `kinds`, the protocols with a
job the caller may see, `nzb` and those that are set up; the web interface no
longer reads it: its protocol filter always lists every protocol (Usenet,
BitTorrent, Debrid, HTTP, Remote files), whether or not a job of it exists.

### Job source detail

The `detail` block of `GET /api/v1/jobs/{id}` has the part of the job's kind (GONZBD-277),
read only: `detail.http` for `source_kind` `http`, `detail.remote` for `remote` and
`detail.debrid` for `debrid` (`detail.torrent` is the torrent's, below), and `detail.torbox`
on an NZB job that went to TorBox's Usenet downloader. None of them has a credential.

- `detail.http`: `url` and `host` (the address with user info and the values of secret
  query parameters such as `token`, `signature`, `key` or `password` replaced by
  `REDACTED`), `filename` and `size` (what the server said, once the first request was
  answered), `resume` (`true` when the server serves byte ranges, `null` before the first
  answer), `served_by` (the hosts that delivered a part of the file) and `retries` (the
  requests that had to be tried again, over every run of the job), both kept once the job is
  over, `mirrors` (a Metalink file only: `host`, `url` masked like the address,
  `priority`, `state` `active`, `standby` or `dropped` and the `reason` of a dropped one),
  `checksum` (`algorithm`, `value`, `state` `pending`, `verifying`, `verified` or
  `mismatch`; absent when none was given) and `live` (`connections` and `retries`, the
  requests of this run that were tried again; absent while the job does not run).
- `detail.remote`: `source` (the saved source's name, empty when it was deleted), `kind`,
  `host`, `path`, `delete_remote`, and `files`, `files_done`, `bytes`, `bytes_done`.
- `detail.torbox` (GONZBD-296; an NZB job that went to TorBox's Usenet downloader, else
  absent): `route` (`fallback` or `always`), `account` (its name), `own_failure` and
  `own_reason` (why the own servers could not complete the job and the reason code, for
  example `download.articles_missing`; absent for `always`), `status` (`queued`,
  `downloading` or `ready`), `percent`, `remote_deleted` and `files` with `files_done`. The
  job is one job of `source_kind` `nzb` whose state never passes through `failed` between the
  attempts.
- `detail.debrid`: `service` and `service_label`, `account` (its name, never its token),
  `input` (`magnet`, `torrent` or `link`), `status` (`queued`, `downloading` or `ready`),
  `percent` (the service's progress), `remote_deleted` and `files`, the links the service
  produced as `name`, `size` and `done`. What was sent to the service and the addresses it
  answered with are not in the response.

### Torrents

`POST /api/v1/jobs` makes a job of `source_kind` `torrent` of a magnet link (`url`),
the address of a `.torrent` file (`url`) or an uploaded `.torrent` file (`nzb`),
unless the request sends it to a debrid account (`debrid`, or the category's
route). `kind` may be left out; `torrent` forces it. A `.torrent` file is read
when it is submitted: the job gets the torrent's name, its size and its file list
at once, and a torrent with an unsafe file path (an empty or `..` component, a
separator or control character in a name, a link, two files at one place), more
than 20000 files or more than 8 TiB is refused with **400** and the reason. A
magnet link has only its info hash (and `dn` as the name) until the metadata
arrives from the swarm; a magnet link that does not deliver it within 3 minutes
fails the job with "no metadata arrived". The same torrent twice (the same info
hash) is a duplicate (409), like any other duplicate: the answer is `{"error":
"duplicate torrent", "reason": "duplicate", "by": "info_hash", "existing_id": ...}`.
`by` says how a duplicate was recognised on every route that takes a download:
`hash` (the same NZB, error "duplicate NZB"), `info_hash` (a torrent), `url` (the
same web or remote address once normalised, error "duplicate address") or `name`
(the same name and size, error "duplicate download"), and
`POST /api/v1/jobs/check-duplicates` gives it as `matches[].by`. See
[Duplicates by kind](usage.md#duplicates-by-kind).

`POST /api/v1/jobs/inspect` tells what pasted or dropped items are before any of them is added: per item the
`kind`, the name, the size when known, the file list of a torrent and the duplicate answer of
`check-duplicates`. It takes files (`nzb`), links (`url`) and pasted text (`text`) as a form, or JSON
`{"links": [...], "text": "...", "fetch_metadata": false, "category": ""}`, up to 200 items (more is a 400 with
`reason: "too_many_items"` and `params.max`), and needs the scope that adds a job. It stores nothing.
It fetches an http(s) link once, under the same guards as a URL submission (the body only of an NZB, a
Metalink or a `.torrent` file, so a web file is not downloaded), asks a magnet link's swarm for
metadata only when `fetch_metadata` is true (then an item whose metadata does not arrive in 20 seconds
is `metadata_pending`, with its name and info hash), and asks a debrid service only the cache question below. An item
that `POST /api/v1/jobs` would refuse is `refused` with the same `reason` code and `params` (for
example `kind_not_supported` with `kind`; the 422 of `POST /jobs` carries `params` too), and items the
30-second deadline did not reach are `pending` (`complete` is false).

Each inspected item also carries `routes`, the routes it could take in the order they are tried: a list
of `{route, available, selected, reason, cached}`, where `reason` is a code with `params` (never text),
`selected` marks the route a submission would take now and `cached` is `cached`, `not_cached` or
`unknown` on the two routes that depend on the cache check of a debrid service. An NZB lists `usenet`
and, when its category uses TorBox Usenet and a TorBox account exists, `torbox_usenet`. A torrent lists
the steps of the route list that applies to it (the first matching routing rule, else its category, else
the default), exactly as listed: a torrent goes to a debrid service only through a debrid step, `refuse`
refuses, and a list that is used up ends in `refuse` with the reason `list_used_up`. The `torrent` route is
unavailable with `torrent_path_down` while the kill switch holds torrents back. The routes follow
`category` of the request, else the item's `category_guess`. The cache question is one request per debrid
account for all the torrents of the call and is given up after 5 seconds: a slow service leaves `cached`
`unknown` with the reason `check_failed`, and never delays the response.

Two options go with the submission, as form fields for the whole request or in
an entry of `items`: `files`, a JSON array of file indexes (`[0,2]`, the place of
a file in the torrent's own file list, which is what `detail.torrent.files[].index`
shows), and `sequential` (`true` downloads the pieces in order, for streaming).
The files not named are not downloaded and the job's size is that of the
selection; an index the torrent does not have is refused with 400 for a
`.torrent` file and fails the job for a magnet link once the metadata is known.

**Torrents without `files`.** A submission that names no files (a torrent added
through the API, by Sonarr or Radarr, from a feed or a Torznab grab) never waits for a
choice: the job takes every file except those the unwanted extension rules
(`unwanted_mode`, `unwanted_extensions`, `/api/v1/settings/postprocess`) refuse, and
the job's size and `detail.torrent.files[].selected` say which. This applies when the
file list is known (a `.torrent` file, or a magnet link whose list was fetched with the
preview below), and otherwise when the metadata arrives. A torrent whose files are all
unwanted is refused with 400. A `files` array is the caller's choice and is kept as it
is.

`detail.torrent.live` of `GET /api/v1/jobs/{id}` (GONZBD-276) is what the torrent does
now, read from the client on every request and absent while the torrent is not in the
client (queued, paused, finished): `peers`, `seeds`, `download_rate` and `upload_rate`
(bytes per second), `downloaded_bytes`, `uploaded_bytes` and `ratio` since the torrent
entered the client, `availability` (the full copies the connected peers hold together),
`pieces`, `pieces_done` and `piece_map` (at most 480 cells, each the percentage of its
selected pieces that is verified, -1 for a cell without any). While it seeds,
`detail.torrent.seeding` has the ratio that survives a restart.

`POST /api/v1/torrents/preview` (GONZBD-250) lists the files of a torrent before it is
added, which is what the Add download dialog shows. The dialog, the duplicate check and the preview in `api/openapi.yaml` are all called Add download, since one dialog takes NZBs, torrents, Metalinks, web links and remote paths. Send one `.torrent` file in `nzb`,
or one magnet link or the address of a `.torrent` file in `url` (multipart form data,
the scope of adding jobs). The answer has `source` (`file` or `magnet`), `info_hash`,
`name`, `total`, `files` (`index`, `path`, `size` and `unwanted`, whether the unwanted
extension rules would leave the file out) and `rules` (`mode` and `extensions`, absent
when no rule is on). A `.torrent` file is read with the limits and path rules of a
submission (400 for a refusal). A magnet link waits for its metadata from the swarm,
through the torrent client and the configured network path, for up to 3 minutes:
**504** when none arrives, **503** while the kill switch holds the path down (nothing is
sent; the reason is in `detail`), **429** when too many lookups run, **422** when the
metadata is not acceptable. The lookup requests no piece of any file, writes nothing and
makes no job; it ends, and the swarm is let go, when the metadata is there, the time is
up or the client disconnects. The metadata is kept in memory for 15 minutes: submitting
the magnet link within that time starts the job from it without a second fetch. The
file `index` is the one `files` of `POST /api/v1/jobs` takes.

`GET /api/v1/jobs/{id}` has `detail.torrent` for a torrent job: `info_hash`,
`sequential`, `upload_limit`, `max_peers` and `files` (`index`, `path`, `size`, `selected`,
`priority` and `done`, the bytes of the file in verified pieces: a piece counts only after its
hash was checked). `PATCH /api/v1/jobs/{id}/torrent` changes, in one request and also while the
job runs, any of `sequential` (the order), `file_priorities` (an object from the file index to
`skip`, `low`, `normal` or `high`), `upload_limit` (bytes per second) and `max_peers` (0 to 2000);
`null` or 0 removes a limit. Nothing changes unless every part is valid: 400 for a bad value or a
file that is not there, a choice that leaves no file to download, 409 when the files are not known
yet (a magnet link before its metadata) or the job is finished (its order and files, not its
limits). A skipped file is a file that is not in the job's selection, so `files` of the submission,
`selected` and `priority` say the same thing. The download limit of a torrent is the job's
`speed_limit` (`PATCH /api/v1/jobs/{id}`); the limits of one torrent never exceed the global
limit, the limit of the torrent protocol or the category's: the lowest holds.

The trackers of a torrent job (GONZBD-249) have their own routes below
`/api/v1/jobs/{id}/torrent`: `GET .../trackers` lists them (`id`, `url`, `tier`, `status` of
`working`, `updating`, `not_contacted` or `error`, `message` for an error, and `peers`, `seeds`
and `leeches` as the tracker answered the last announce that worked, null before one did, 0 for
what a tracker does not say; `running` says whether the torrent is in the torrent client),
`POST .../trackers` (`{"url", "tier"}`) adds one, `PATCH .../trackers/{id}` (`{"url"}`) changes
its address, `DELETE .../trackers/{id}` removes it and `POST .../reannounce` asks every tracker
for peers now (409 when the torrent does not run). A tracker address of a private tracker holds a
passkey, so it is only ever written to this API: the list shows the address with the passkey,
login and secret parameters replaced by `REDACTED`, and so do the error messages. An address must
be an `http`, `https` or `udp` URL (400 otherwise); a duplicate is 409. The list is kept with the
job and applied to the running torrent at once. The same routes serve the job's owner and admins,
like every route of a job. The speed limits of the torrents are part of the speed limits (`GET` and `PUT /api/v1/settings/speed-limits`, below);
`torrent_listen_port` (1024 to 65535, default 51413) is part of `GET` and `PUT /api/v1/settings/downloads`.
`max_active_jobs_by_protocol` (a map of `nzb`, `http`, `remote`, `debrid` or `torrent` to 1 to 8; 0 or absent is no cap) of the same
routes caps the jobs of one protocol that download at once, on top of `max_active_jobs`; a queued job at its cap has `held_by.kind`
`protocol_full` with `code` and `params` `{protocol, limit}`.

`GET /api/v1/settings/torrent-network` and `PUT` (GONZBD-230) read and change where
torrent traffic goes: `mode` (`direct`, `interface` or `socks5`), `interface`, `proxy`
(`socks5://[user:password@]host:port`, the password shown as `********`; send the mask
back to keep it), `port_mapping` (UPnP and NAT-PMP, direct mode only), `port` (the same
setting as `torrent_listen_port`), `port_provisioned` (true when `GONZO_TORRENT_PORT` sets the port:
`port` is then that value and a `PUT` of another port, here or in the download settings, is refused with
`400` naming the variable; the same port is accepted), `interfaces` (the interfaces of the machine with their
`name`, `up` and `addresses`) and `status`: `state` is `direct`, `up` or `down` (the
kill switch is active), with `reason`, `route` and `running`. A change applies at once.
The peer settings (GONZBD-346) are `max_peers_per_torrent` (1 to 500, default 50; a job's own limit
overrides it), `encryption` (`prefer`, the default, asks for encryption and still accepts plain peers;
`require` refuses a peer without it; `disable` uses plain connections only) and the switches `dht`
and `pex` (both on by default). A private torrent never uses the DHT or peer exchange, whatever the
switches say. The peer limit reaches running torrents at once; encryption, `dht` and `pex` apply when
the torrent client starts next (after the last torrent job has left it), and `restart_required` is
`true` while the running client was made with other values. A value out of range or an unknown mode
answers 400 for that field and changes nothing.
`POST /api/v1/settings/torrent-network/check` answers what Gonzo can tell about the port
without calling any outside service: `result` is `listening`, `free`, `in_use`,
`no_listener`, `path_down` or `cannot_bind`, `inbound_seen` counts the peers that connected
since start, and `external` is always `not_checked`. `PUT` also takes `port_check_url`
(the service of the test from the internet, with `{port}`; empty restores the default
`https://ifconfig.co/port/{port}`), and `GET` shows `port_check_url`, `port_check_host` and
`port_check_confirmed`. `POST /api/v1/settings/torrent-network/check-external` (GONZBD-287)
asks that service whether the port is open from the internet, through the torrent route, and
only when called: it answers 409 (`detail` is the service's host) until the host was confirmed,
which a body `{"confirm": true}` does and stores; then `result` is `open`, `closed` or
`not_tested`, with the tested `address`, the `host`, and for `not_tested` a `reason` (`socks5`,
`path_down`, `not_running`, `bad_url`, `unreached` or `bad_answer`) and a `detail`. While the path is down a torrent job
in the queue has `held_by.kind` `network` with the reason as `message`. See [Torrent
network](torrents-network.md).

`GET /api/v1/diagnostics/trackers` (read scope, GONZBD-347) returns the kept result of the check of all
trackers of the torrents in the client and sends nothing; `POST /api/v1/diagnostics/trackers/check`
(admin scope) runs it. `state` is `never`, `checked` or `skipped` (the kill switch holds: `reason`
`path_down`, `params.mode` the mode of the path, nothing was sent). `hosts` lists `scheme`, `host`,
`port`, `torrents` (how many active torrents name a tracker there), `result` (`reachable`, `timed_out`,
`refused`, `unresolved`, `failed` or `not_checkable`) and `checked_at`, never an announce path or
passkey; `summary` counts each result, `unchecked` the hosts beyond the cap of 64. A check goes over
the torrent network path, tries at most 8 hosts at a time, and a check within 30 seconds of the last
one answers the kept result with `cached` true and `next_check_at`. All texts are codes for the client
to word. See [Torrent network](torrents-network.md#checking-the-trackers-of-your-torrents).

`GET /api/v1/diagnostics/dns-leak` (read scope, GONZBD-348) checks the name lookups of the torrent client for a
leak, locally: it reads the resolver list of the machine and asks the kernel for the route to each, and
contacts no outside service. `state` is `ok`, `leak`, `unknown` or `not_applicable` (direct mode); `reason`
`path_down` with `params.mode` while the kill switch holds. `resolvers` lists `address` (not for the proxy),
`use` (`bound`, `system`, `proxy` or `proxy_name`), `state`, `reason` (`on_interface`, `other_interface` with
`params.via`, `loopback_stub`, `no_route`, `family_mismatch`, `lookup_failed`, `unsupported`,
`proxy_resolves`, `system_resolver`). All texts are codes for the client to word. See [Torrent
network](torrents-network.md#checking-the-torrent-path-for-a-dns-leak).

#### Torrents from indexers and feeds

`GET /api/v1/indexers/search` (GONZBD-232) lists usenet and torrent results in one
answer: every result has a `protocol` (`usenet` or `torrent`), a torrent has `seeders`
and `peers` when the indexer says so, and `sort=seeders` orders by the swarm.
For one list of both kinds (GONZBD-316) every result also has a `kind` (`nzb` or
`torrent`), `size`, `age_seconds` (absent without a date) and `popularity`
(`{kind: "grabs"|"seeds", value}`, absent when the indexer does not report it), and
`sort=popularity`, `size` or `age` order NZBs and torrents together, a result without
the figure last. `health` is there for a release whose health check
(`POST /api/v1/indexers/results/{id}/health`) was made in the last 45 minutes; a search
never starts or waits for a check. A torrent result also has `cached` (GONZBD-317):
`cached`, `not_cached` or `unknown` for the debrid account named by `account` (default the
account of `category`, else of the default category; `debrid_account` in the answer says
which, with its `cache_check` flag and never the token). The search never waits for the
service: `cached` is `unknown` unless an answer of the last 10 minutes is known, and
`GET /api/v1/indexers/results/cached?ids=a,b,c` asks the service for all the ids in one
call and returns `{"results": {id: state}}`. The hashes go out in requests of at most
100, answers are kept for 10 minutes (a failed check for 30 seconds), and an account is
asked at most 12 times a minute, so one search does not use up the service's quota.
Real-Debrid and AllDebrid have no cache check, and an expired id, a usenet result, a
failed or slow check (given up after 15 seconds) and a hash left out by the limit are
`unknown`, never an error. A user with a scope of its own cannot name an `account`
(**403**); an account that does not exist is **400**. An indexer that does not answer is listed in `indexers`
with a `code` (`timeout`, `rate_limit`, `http_status`, `indexer_error`,
`search_unsupported`, `categories_unsupported` or `failed`) and `params` (`seconds`,
`retry_at`, `status`, `code`) for the client to word, next to `error` with the English
text; the results of the other indexers are unaffected.
`POST /api/v1/indexers/results/{id}/add` adds a torrent result through the same intake
as `POST /api/v1/jobs` (a magnet link, or the `.torrent` file fetched from the indexer
through the outbound proxy; **502** when it cannot be fetched), so a category's debrid
route, the file checks and the duplicate check apply. An indexer has a `type`
(`newznab`, the default, or `torznab`). An RSS feed has `torrent` (default `false`): only
a feed with it set turns a magnet link or `.torrent` item into a torrent job; the
SABnzbd-compatible API still takes no torrent (the watched folder does, see
[Watched folder](usage.md#watched-folder)). `POST
/api/v1/rss/preview` takes `torrent` for a feed that is not saved.

#### Seeding

A finished torrent job is completed once its output is published, and its own files
keep uploading (GONZBD-229, [Usage](usage.md#seeding-finished-torrents)).
`detail.torrent.seeding` carries the state: `state` (`seeding` or `done`), `reason`
once done (`ratio`, `time`, `user`, `removed` or `missing`), `uploaded_bytes`,
`size_bytes`, `ratio`, `seconds` (since the publish, or until it ended), `peers`
and the limits that apply now, `ratio_limit` and `minutes_limit` (0 is none).
`GET /api/v1/seeding` lists the jobs that seed right now with the same object.
Its `totals` object sums every torrent in the client, those that seed and those that still download:
`torrents`, `seeding`, `peers`, `uploaded_bytes`, `size_bytes` (the size of the torrents that seed plus what the
others have downloaded so far) and `ratio` (uploaded over `size_bytes`, null while there is no data). The
BitTorrent section of the Dashboard reads it.
A torrent job's row in `GET /api/v1/queue` carries `upload_speed` (bytes per second), `uploaded_bytes`, `ratio`
(over the size of the torrent while it seeds, over the bytes downloaded so far while it still downloads) and the
seed goal that applies, `ratio_limit` and `minutes_limit` (the category's rule, else the global one; 0 is none). The
rows of other jobs omit these fields. A seeding torrent is a completed job and not a queue row, so the SABnzbd- and
qBittorrent-compatible APIs and existing clients see no change; `GET /api/v1/queue?include=seeding` adds the torrents
that seed as rows with state `seeding` after the queued ones (they count in `total`, take the filters `q`, `category`,
`owner`, `kind` and `state=seeding`, and take part in paging and `sort`). The event stream carries the same fields on
the `job` topic (a seeding torrent about every 10 seconds) and in the `jobs` topic's job, in the existing batches.
`POST /api/v1/jobs/{id}/seeding/stop` stops one and, unless `remove_files=false`,
removes the job's seeding files; the published output is never touched (409 for a
job that does not seed). `seeding_enabled`, `seed_ratio_limit` and
`seed_minutes_limit` are part of `GET` and `PUT /api/v1/settings/downloads`, and
`seed_ratio` and `seed_minutes` (null, or a number) of a category. `GET
/api/v1/storage` has `seeding` (the number of jobs and their bytes) and
`seeding_bytes` per volume.

#### Peers by country

`GET /api/v1/torrents/peers/countries` (read scope; not open to a user account, because it spans every
torrent) counts the peers connected to the torrents in the client by country (GONZBD-333, GONZBD-334). The answer is
`countries`, a list of `{country, peers, up_bps, down_bps}` with the most peers first (bytes per second, as everywhere
in the API), and `attribution`, the credit of the data (the `geo` object of `GET /api/v1/about`: DB-IP, CC BY 4.0).
`country` is the upper-case ISO 3166-1 alpha-2 code; peers that cannot be placed (a private address, an address the
data does not know, a build without the data) are counted under the empty code. The server never names a country: the
web app renders the name in the user's language (`Intl.DisplayNames`). The list is empty while no torrent runs and
while the torrent network path is down, and has at most 300 entries. Only counts are kept or returned: the address of a
peer is looked up in memory and dropped in the same step, and is never stored, logged or sent. The event stream carries the
same body as one item of the `torrents.peer_countries` topic (key `global`) about every 2 seconds, only when it changed, and
only while a client is connected.

An `ftp`, `ftps`, `sftp`, `webdav`, `webdavs` or `s3` URL is a remote

file only with `kind` `auto` or `remote` (below); without a kind it is still
refused as `kind_not_supported`.

A **remote file** (GONZBD-226) is a file or a folder of a saved remote source.
Add it with a `remote` form field, a JSON object `{"source_id": "rs_...", "path":
"Show/ep1.mkv"}` per item (the path is relative to the source's start folder;
`""` is all of it), or paste its address in `url` with `kind` `auto` or
`remote`: the address is matched to the saved source of that server and the job
keeps only the source's id and the path (`source_kind` `remote`). The items of
`items` apply to them after the URLs. A folder is one job. The submission is
refused with **422** and a `reason` when the address cannot become a job, and
nothing is stored: `remote_credentials_in_url` (the address carries a password:
credentials belong to a source, never to a pasted link), `remote_source_unknown`
(no saved source for that server, or no such `source_id`),
`remote_outside_source` (the path is outside the source's folder) and
`remote_source_ambiguous` (more than one source fits). The error text never
repeats the address. A path with `..`, a backslash or a control character is
refused with **400**. Only an admin may add remote downloads (**403** for the user
role).

The saved servers are managed under `/api/v1/remote-sources`, an admin's:
`GET` lists them with their credentials shown as `********`, `POST` adds one,
`PUT /api/v1/remote-sources/{id}` replaces it (`********` keeps a stored
credential, an empty value clears it), `DELETE` removes it, and
`POST /api/v1/remote-sources/test` connects with the settings in the body (add
`id` to take stored credentials) and answers `ok` with the `steps` `connect`,
`list` and, for a watched folder, `watch`, each with the reason where it failed
(credentials scrubbed). The test writes and deletes nothing; for SFTP it returns
the `host_key` to pin and for TLS the `certificate` to pin. `kind` is `ftp`
(`config.tls` `explicit` or `implicit` makes it FTPS), `sftp`, `webdav` or `s3`;
`max_parallel` is the transfers open at once (1 to 8); `watch` holds `enabled`,
`path`, `category`, `interval_seconds` and `delete_remote`. See
[Adding a remote file or folder](usage.md#adding-a-remote-file-or-folder).

### Debrid accounts

`GET /api/v1/settings/debrid-accounts` lists the accounts (`id`, `name`,
`service`, `slots`, `created_at`, `token`, which is always `"********"`, and `health`)
and the services (`realdebrid`, `alldebrid`, `premiumize`, `torbox`). `POST` creates one
(`{"name", "service", "token", "slots"}`, 201), `PUT /api/v1/settings/debrid-accounts/{id}`
replaces it (a `token` of `"********"` keeps the stored one; a body without `slots` keeps
the stored value) and `DELETE` removes it and takes it out of every category's group.
`slots` (0 to 1000) is how many jobs may run at the account at once; 0 sets no limit of
Gonzo's (GONZBD-295).

`health` is what Gonzo knows of the account now, from its calls and a check about every
30 minutes, kept in memory (absent data reads as `unknown` after a restart): `state`
(`ok`, `unknown`, `refused`, `expired`, `down`, `rate_limited` or `full`), `token`
(`valid`, `refused`, `unknown`), `username`, `premium`, `premium_expires_at`,
`premium_days_left` (negative once it ended), `premium_expiring` (the end is within the
warning period, 7 days by default; `GET`/`PUT /api/v1/notifications/debrid-expiry`, `{"warning_days"}` 1 to 90).
A service that does not say when the premium ends leaves `premium_expires_at` out (shown as unknown, and no event is raised), `slots_in_use`, `slots`, `backoff_until` (when a failing or rate-limited service is
tried again), `checked_at` and `recent_errors` (the last five: `at` and `message`; a
message never holds the token). A job is sent only to an account whose state is `ok` or
`unknown`. `POST /api/v1/settings/debrid-accounts/test`
takes `{"id"}` (a stored account) or `{"service", "token"}` (a form not saved yet)
and answers `{"ok": true, "username", "premium", "expires_at"}`, or `{"ok": false,
"error"}` when the service refused the token or could not be reached; it makes one
call to the service's own account endpoint.

To send something to an account, `POST /api/v1/jobs` takes `debrid` (an account id)
as a form field for the whole request or in an entry of `items`: for a magnet link
(`url`), a `.torrent` file (`nzb`) or link, or an `http` or `https` link to a hoster.
The job has `source_kind` `debrid`; the answer never repeats the link. An NZB file
cannot be sent to debrid (400), nor an unknown account. Without `debrid`, a torrent
or magnet link goes to the account its category names. A category names a group in
priority order: `debrid_accounts` of `PUT /api/v1/categories/{name}` is a list of
account ids, and the job goes to the first account that is healthy and has a free
slot (GONZBD-295); `debrid_account` is the single account of before (an account id,
`""` to follow the default category, `"none"`), kept as the first member of the group
and still accepted: a request that sends only it names a group of one. The category's
answer has both. When the group is empty the torrent is downloaded by Gonzo as a
[torrent](#torrents); `POST /api/v1/jobs/links` follows the same routing.

The routing of torrents that go to an account is an ordered list of routes
(GONZBD-293), tried in turn: `debrid_cached` (the service has it cached),
`torrent` (Gonzo's BitTorrent client, as a [torrent](#torrents) job),
`debrid_uncached` (the service does not have it and fetches it itself) and
`refuse`; a list that is used up refuses. `GET /api/v1/settings/routing` returns
the global default (`routes`, `unknown_routes`, the lists of the default category)
and each category's own (`categories`); `PUT` sets the default, and
`debrid_routes` and `debrid_unknown_routes` of `PUT /api/v1/categories/{name}` set a
category's. An empty list follows the default, whose empty list is
`["debrid_cached", "debrid_uncached"]` (every torrent goes to the service, and the
service is not asked). `unknown_routes` is the list for a torrent the check cannot
place (no cache check, the check failed or timed out, no readable info hash);
empty treats it as not cached. A `torrent` step that cannot be taken (the torrent network path is down, or the route may not use the BitTorrent client) is skipped and the next listed step is tried; when that is `refuse` or the list ends, the torrent is refused. A torrent goes to the service only if a debrid step is in its list. A refused torrent is **422** with the error reason
`debrid_cache_refused` and the cause in `detail`; nothing is stored. The `services`
of the accounts list say which can be asked (`cache_check`: Premiumize and TorBox;
Real-Debrid and AllDebrid cannot).
A job that went through the decision has `route` in its detail
(`GET /api/v1/jobs/{id}`, `detail.route`) and in each entry of `GET /api/v1/history`:
`route` (`debrid` or `torrent`), `cache` (`cached`, `not_cached`, `unknown`), `reason_code`
(`cache_off`, `chosen`, `cached`, `not_cached`, `no_check`, `check_failed`, `no_hash`,
`torrent_unavailable`, `torrent_path_down`, `rule_direct`, `rule`, `uncached_wait_expired`),
`reason` in English, `service` and, when a [routing rule](#routing-rules) picked the route,
`rule_id` and `rule_name`.

On the queue, a
debrid job reports `remote` (`queued`, `downloading`, `ready`) and
`remote_percent` while the service works, in the queue list and in the `job`
events.

#### Routing rules

`GET /api/v1/settings/debrid-rules` (read scope) returns the ordered rules (GONZBD-294) that
route a download on top of its category: `rules`, `uncached_max_wait` (the default wait,
in seconds, at a `debrid_uncached` step; 0 is no limit) and the values a rule may use
(`kinds`, `steps`). `PUT` (admin) replaces the whole list; the order of the array is the
order of the rules, a rule without an `id` gets one, and an unknown account, kind or step,
an upside-down size range or a negative wait is **400** with the cause. A rule has:

- `name`, `enabled`;
- `match`: `categories`, `min_size` and `max_size` (bytes, 0 for no bound; a download of
  unknown size does not match a bound), `indexers`, `trackers` (host names, a subdomain
  matches) and `kinds` (`torrent_file`, `magnet`, `hoster_link`); every condition that is set
  must hold;
- `direct` (no debrid account), or `accounts` (ids in priority order, empty follows the
  category) with `routes` (steps as in the routing above, empty follows the category) and
  `only_when_cached` (the list becomes `debrid_cached` followed by the fallback);
- `uncached_max_wait`: seconds a job sent to the service at a `debrid_uncached` step waits
  before it takes the next step of its list (`torrent`, which makes it a torrent job) or
  fails; 0 follows the default.

`POST /api/v1/settings/debrid-rules/test` (admin) takes `sample` (`category`, `size`,
`indexer`, `trackers`, `kind`) and optionally `rules` (a draft, in the shape of the
`PUT`, which is not saved) and answers where the sample goes: `source` (`rule`,
`category` or `none`), the matching `rule` and its `position` (-1 for none), `accounts`,
`routes`, `unknown_routes`, and one `outcomes` entry per answer of the cache check with the
`route`, the `reason_code` and, for an uncached item sent to the service, the `wait` in
seconds. Nothing is sent to a service. The rules live in the settings, so a backup holds
them. `POST /api/v1/jobs` and `POST /api/v1/jobs/links` and the qBittorrent-compatible
API all route through them.

**TorBox Usenet.** `PUT /api/v1/categories/{name}` takes `torbox_usenet` (`""` to follow the
default category, `off`, `fallback` or `always`) and `torbox_account` (the id of a TorBox
account, `""` for the category's TorBox debrid account, else the first TorBox account); both
are returned by `GET /api/v1/categories` and kept when a `PUT` leaves them out. An unknown
value, an unknown account and an account of another service answer 400. With `fallback` an
NZB job whose own servers lack articles, or that starts with no Usenet server available, is
sent to TorBox and downloaded from there; with `always` it goes straight to TorBox. The NZB
and the job's name are sent to TorBox. Usage: [TorBox Usenet](usage.md#torbox-usenet).

What an `http` or `https` URL is depends on the `kind` field of the request
(or of its entry in `items`):

- without it, or `nzb`: the URL is fetched as an NZB, as it always was. This is
  what indexer links, RSS feeds and the watched folder do, and the
  SABnzbd-compatible `addurl` always means this;
- `http`: the URL is downloaded as a web file. The job is recorded at once, in
  the `queued` state, with `source_kind` `http`, and Gonzo downloads it itself;
- `auto`: the server's answer decides. A response that is an NZB (an NZB content
  type, a `.nzb` name in the `Content-Disposition` header or the path, or a body
  that opens like an NZB, also inside gzip or bzip2) stays the NZB-URL path;
  anything else becomes a web file. An error page (HTML or JSON) stays an NZB
  that fails as it always did.

A **Metalink** (GONZBD-225) is an upload of a `.meta4` or `.metalink` file in the
`nzb` field, or a `url` whose path ends in `.meta4` or `.metalink` with `kind` `auto`
or `http` (an upload needs no kind). Every `<file>` of it becomes a job with
`source_kind` `http` named after the file, so the response lists several `ids`
for a Metalink of several files; the first `http` or `https` mirror by priority is
the job's address, and the other mirrors, the priorities and the hashes are kept with
the job (they are secrets, as the address is). A Metalink that cannot be downloaded
faithfully (no `http` or `https` mirror, hashes Gonzo cannot verify, a file name
that leaves its folder, a document over the limits) is refused with **400** and the
reason, and nothing is stored. A request without that kind (the SABnzbd-compatible
API, indexer links, feeds) refuses a Metalink with **400**. `checksum` does not
apply to a Metalink. See [Adding a Metalink](usage.md#adding-a-metalink).

`checksum` (`sha256:<hex>`, also `md5`, `sha1` and `sha512`, or bare hex whose
length names the algorithm) belongs to a web file. The download is verified
against it before anything is published; a mismatch fails the job with the
reason `download.checksum_mismatch`, removes the file and publishes nothing.
Without one the checksum the server states (a `Digest` or `Repr-Digest`
header, `Content-MD5`) or a `.sha256` or `.sha512` file next to the address is
used when there is one. The file is named from `Content-Disposition` or the
address, reduced to a plain file name.

The credentials a site wants are kept apart from the job:
`GET /api/v1/settings/http-sites` lists them (values shown as `********`),
`PUT /api/v1/settings/http-sites` sets the request headers and the cookie sent to
one host (`{"host": "files.example.org", "headers": {"Authorization": "..."},
"cookie": "..."}`; `********` keeps the stored value) and `DELETE
/api/v1/settings/http-sites/{host}` removes them. They are sent to that host
only, also after a redirect. `GET`/`PUT /api/v1/settings/downloads` gained
`http_connections_per_host`. The statistics and the chart history are split by
protocol, which is the kind of the jobs: `GET /api/v1/stats/protocols`,
`by=protocol` on `GET /api/v1/stats/volume` and `GET
/api/v1/metrics/series/protocols`. The SABnzbd-compatible API lists the `nzb`
jobs only. `GET /api/v1/stats/protocols` also answers the debrid cache hit rate
(GONZBD-325): `cache_hits`, `cache_checks` (the checks that got an answer),
`cache_unknown` and `cache_rate` (hits over checks, `null` when the range has no
answered check, never 0). Every torrent or magnet checked against a debrid
account records `cached`, `not_cached` or `unknown` with the account and the
time, also when it is then refused or sent to the BitTorrent client; unknown
checks stay out of the rate. A statistics reset clears the counts.

What was uploaded is counted too (GONZBD-323): each row of `GET /api/v1/stats/protocols`
has `uploaded_bytes` (0 for all protocols but `torrent`) and `avg_ratio`, the mean
ratio of the seeds that ended in the range (`null` when none did; a seed whose size
was not recorded is left out of the mean, not counted as 0), and `GET
/api/v1/stats/summary` has `uploaded_bytes` over the range. A torrent that stops
seeding keeps `uploaded_bytes` and `ratio` on its row in `GET /api/v1/history`; the
fields are absent for other kinds, for a torrent that still seeds and for a seed
that ended before Gonzo recorded them with no size. A statistics reset clears the
counts like the others.

The jobs a PAR2 repair saved are counted too (GONZBD-326): `GET /api/v1/stats/summary` has
`repairs_saved`, the jobs that finished after a repair in the range, and `repaired_bytes`, what
those jobs downloaded. A job counts once, on the day it finished, even when it was retried or run
again; a job whose repair failed does not count. They survive a restart, a statistics reset clears
them, and a user-role token counts its own jobs. `repaired` is unchanged.

Seed time and goals are counted the same way (GONZBD-324): a finished seed keeps
`seed_seconds`, the time it really seeded, and why it ended (`reason`: `ratio`,
`time`, `user`, `removed` or `missing`), both in `GET /api/v1/jobs/{id}` under
`seeding`. Time the torrent was held (the network path was down), the time seeding
was paused (`seeding_paused`) or Gonzo was stopped is not part of it. The `torrent` row of `GET /api/v1/stats/protocols` has
`goal_met_count`, the seeds that ended in the range because the ratio or the time
limit was reached, and `avg_seed_seconds`, the mean `seed_seconds` of all seeds that
ended in the range (`null` when none did). Seeds that ended before this version have
the whole time between their start and end as seed time.

### Speed limits

`GET /api/v1/settings/speed-limits` answers `{limits, alt, alt_active, effective, effective_source}`
(GONZBD-251, GONZBD-306). `limits` and `alt` hold `global`, `usenet`, `direct` (web files, remote files
and debrid together, a ceiling over the next three), `http`, `remote`, `debrid`, `torrent` (the BitTorrent
download) and `torrent_up` (its upload) in bytes per second, 0 for none; a limit of `http`, `remote` or
`debrid` above `direct` is brought down to it, a protocol without a limit shares the `direct` one; `alt` are the alternative values
and `alt_active` says the alternative speeds are on; `effective` is what applies now: the alternative values
while they are on, and no download limit above the global one (a protocol without a limit gets the global
one; the upload is not capped by it); `effective_source` says where each effective limit comes from:
`manual`, `rule` (a schedule rule), `alt` (the alternative value) or `none`, and for a limit brought down
to the one over it, the source of that one. `PUT` takes `limits`, `alt` and `alt_active`, any of them and any
field of the first two, and keeps what it does not name; a negative value, an unknown field or an empty
body is a 400. The change reaches running downloads within a second. `GET /api/v1/status` carries the same
document as `speed`, and a change arrives on the `status` event topic. A schedule rule names the limit it
sets with `target`, switches the alternative speeds with the action `alt_speed` and pauses uploading for a window with `pause_seeding`
([Scheduler](configuration.md#scheduler)). The fields `http_bandwidth_limit`, `remote_bandwidth_limit` and
`torrent_bandwidth_limit` of `/api/v1/settings/downloads` were replaced by this endpoint. See
[Configuration](configuration.md#speed-limits) for how the limits combine.

### Queue by protocol

`GET /api/v1/queue/protocols` (GONZBD-281, read scope) counts the jobs of the queue per source kind: for each of `nzb`,
`http`, `remote`, `debrid` and `torrent` that has a job in the queue, the number of jobs in every queue state
(`counts`), `total`, `bytes_total`, `active_downloads` and `active_postprocessing`. The Dashboard uses it for the
active downloads by protocol. An account of the user role sees the counts of its own jobs. `GET /api/v1/queue` takes
a `kind` filter for the jobs themselves. The dashboard cards the preferences name (`dashboard.cards[].id`) now also
include `downloads`, `protocol-volume`, `server-volume`, `torrent-peers`, `torrent-upload`, `torrent-ratio`,
`torrent-seeding`, `debrid-conversions`, `debrid-usage`, `web-transfers` and `web-sources`; the default layout
lists all of them. The stored layout has a `dashboard.version` (read only): a layout saved at version 0 gets the new cards
once, where the default layout has them, when it is read, and a card removed afterwards stays removed.

### Peers by country card

The dashboard card id `peers-map` (GONZBD-335) is accepted in `dashboard.cards` and `dashboard.layouts`; it is not in the
default layout, the user adds it under Customize. The card reads `GET /api/v1/torrents/peers/countries` and the event topic
`torrents.peer_countries` (see [Peers by country](#peers-by-country)); an account that cannot read them sees the card's error
line, not a list.

### Discover feed card

The dashboard card id `discover-feed` (GONZBD-331) is accepted in `dashboard.cards` and `dashboard.layouts`; it is not in the
default layout, the user adds it under Customize. `GET /api/v1/dashboard/discover?limit=10` (read scope, `limit` 1..25)
lists the newest items the RSS feeds that are on offered that matched one of their rules and were not added: what the first
fetch of a feed took as the past, and what could not be taken (a torrent from a feed that takes none, a refusal). Each item
has `kind` (`nzb` or `torrent`), `title` (at most 200 characters), `size` in bytes, `indexer` (the name of the feed),
`feed_id`, `at` and `age_seconds`. It reads what the feeds stored and calls no indexer. `available` is false while no indexer
and no RSS feed is on, and the dashboard then does not show the card. Saved searches do not exist yet, so only feeds are listed.

### Dashboard layout per screen size

The dashboard layout in `/api/v1/me/preferences` (GONZBD-330) is kept per size class: `dashboard.layouts` holds a card
list for `compact` (windows up to 1100 px wide), `regular` (up to 1599 px) and `wide` (1600 px and more). A read always
holds all three. `dashboard.cards` is the shared layout: a size the user never edited carries it, so a layout saved
before sizes existed serves all three until one is edited, and a client that knows no sizes keeps reading and writing
`cards`. A write names the sizes it changes in `dashboard.layouts` (`{"layouts": {"wide": [...]}}`); the other sizes
keep theirs. `dashboard.reset` takes `compact`, `regular` or `wide` to put the default layout back for that size, or
`all` for every size and the shared layout; it is applied before `cards` and `layouts`. Cards the server does not know
are dropped from every list on a read, and a layout of an older version gets the cards added since. The stored
document stays within 8 KiB (all three layouts with every card take about 3 KiB); a larger one is refused with a 400
whose field is `body`.

### Row facts

Every row of `GET /api/v1/queue` and `GET /api/v1/history` (and the job's `progress` in its detail) carries `facts`
(GONZBD-310): the secondary line of the row as data, an array of `{code, params}`. The server writes no sentence
for it. The web app renders each code from its translation catalogue in the language in force and ignores a code it
does not know, so a client may too. The params are numbers and identifiers, never text. A row has the facts of
its protocol that are known: a fact is left out until it is (a Usenet job that has not fetched yet has no `servers`),
and the array is empty when there is none. The facts come from what the row already reads, a fixed number of queries
for the page and none per row. The event stream's `job` and `jobs` topics do not carry them: a client that wants
them fresh reloads the page, as the web app does.

| Code                  | Protocol    | Params                                         | Meaning                                                                                                                             |
| --------------------- | ----------- | ---------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------- |
| `servers`             | Usenet      | `count` (integer)                              | Servers that delivered bytes of the job: those of the current run in the queue, over the job's life in the history.                 |
| `articles_ok_percent` | Usenet      | `percent` (number, 0 to 100, one decimal)      | The share of the articles the servers resolved that were written. Queue rows only: a finished job does not keep its article health. |
| `seeds`               | BitTorrent  | `count` (integer)                              | Connected peers that have every piece. Queue rows, while the torrent is in the client.                                              |
| `peers`               | BitTorrent  | `count` (integer)                              | Connected peers. Queue rows, while the torrent is in the client.                                                                    |
| `service`             | Debrid      | `service` (identifier)                         | `realdebrid`, `alldebrid`, `premiumize` or `torbox`.                                                                                |
| `cached`              | Debrid      | `cached` (`cached`, `not_cached` or `unknown`) | What the cache check said when the item was added, the same words as the job's `cache`; absent when no check was made.              |
| `mirrors`             | Web file    | `count` (integer)                              | Mirrors of a Metalink file; absent for a plain address.                                                                             |
| `host`                | Remote file | `host` (host name)                             | The host of the saved remote source (for S3 the host of its endpoint).                                                              |

### Protocol health

`GET /api/v1/protocols/health` (GONZBD-280, read scope) is the state of every protocol in use in one answer, the
one the sidebar and the phone's dashboard show. Each key is present only for a protocol that is configured or
has jobs: `usenet` (`total`, `enabled`, `up`: servers the engine is not routing around), `bittorrent` (`mode`,
`state` of `direct`, `up` or `down` for the kill switch, `reason`, `indexers`), `debrid` (`total`, `valid`,
`invalid`, `untested`, `unavailable`: accounts skipped for now, `expiring`: premiums ending
within 7 days), `remote_sources` (`total`, `reachable`, `unreachable`, `untested`) and `web_sites`
(`sites`). The call connects to nothing: debrid accounts are counted by what their calls and the check Gonzo makes
about every 30 minutes found, and remote sources by the last result of their connection test (the test you
ran, or the last check of a watched folder), kept in memory, so after a restart they are `untested` until
checked again. The test of an edit that is not saved says nothing about the
stored account or source and is not kept.

### Speed tests

`GET /api/v1/speedtests` (read scope) answers the run in progress (`null` when none), the last result of each
server, of the disk test, of the network test, of the `http` test and of each remote source (`remotes`), and the
settings. `POST /api/v1/speedtests` (admin scope) starts one run: either the older `kind` (`server`, `disk`,
`network`) or, since GONZBD-349, a `protocol` with a `target`: `usenet` (a server id), `http` (an address you type; it
goes through the client of web downloads, so the address policy, the outbound proxy and the saved credentials of the
host apply) or `remote` (a remote source id). `debrid` and `torrent` answer 400 with the code
`speedtest_not_supported`; a missing or invalid target answers `speedtest_target_required` or
`speedtest_target_invalid`; a run already going answers 409 with `speedtest_busy`. A result carries `bytes`,
`seconds` and `bytes_per_sec` (numbers), and a failure or remark as `error_code` and `error_params` or `note_code`
and `note_params`, never as text, so the web app words it in the user's language. The address of the `http` test is
never echoed. See [Speed tests](usage.md#speed-tests).

### Sources

`GET /api/v1/sources` (GONZBD-304, read scope) lists every source in one answer with one state model: each
Usenet server, debrid account, remote source, site that has credentials of its own, and the torrent network. It is
what the sources table, the overview card and the sidebar's "9 of 10 sources healthy" read, so a client no longer
joins `/servers`, `/settings/debrid-accounts`, `/remote-sources`, `/settings/http-sites`,
`/settings/torrent-network` and `/protocols/health`; those answer what they did. The call connects to nothing.

Each item has `id`, `kind` (`nzb` for Usenet, `debrid`, `remote`, `http` or `torrent`, as jobs name it), `name`,
`enabled`, `state`, `state_reason`, `speed_bps` (bytes per second), `connections` (open connections of a server,
peers of the torrent network, `null` where Gonzo does not count them), `quota`, `last_error`, and for a Usenet server
`role` (`primary` or `fallback`; other kinds have no `role`). A debrid account also has `expires_at` when the service
gave the end of its premium.

- **Ids** are the type and the key the source already has, joined by a colon: `server:<id>`, `debrid:<id>`,
  `remote:<id>`, `site:<host>` (the host may carry a port, so split at the first colon) and `torrent:network`. They are
  unique across kinds and do not change while the source exists, over restarts too. They are the id space for changing a
  source.
- **`state`** is `healthy` (works and moves data now), `slow` (works with a problem: a server with many error replies
  or a slow answer, a debrid account that is rate limited or has all its slots in use), `down` (a server the engine
  routes around, a refused token, an ended premium, a failing service, an unreachable remote source, the kill switch
  holding the torrents back), `idle` (works as far as known and is not used now, including a remote source or account
  not tested yet) or `disabled`. A server that is switched off is `disabled`, and so is the torrent network in a build
  without a torrent client: a source is listed, never left out.
- **`state_reason`** is set for every state but `healthy` and `idle`, and `last_error` for a source that failed. Both are
  `{code, params}` (`last_error` also `at`), never text: a client words them in the user's language, and the text a server
  or service sent is not passed on. The codes are in the OpenAPI reference.
- **`quota`** is `{unit, used, limit}`: bytes for a Usenet quota (with `resets_at`), slots for the jobs that may run at a
  debrid account at once.

`summary` counts the sources by state. The list is ordered Usenet servers by priority, debrid accounts, remote sources,
sites, then the torrent network. Debrid accounts and remote sources have no switch of their own, so they are always
`enabled`. A key that can only add NZBs, stream or show the widget gets 403.

#### Turning a protocol off

`GET /api/v1/settings/protocols` (read scope) and `PUT` (admin scope; GONZBD-308) hold one switch for each protocol:
`nzb` (Usenet), `http`, `remote`, `debrid` and `torrent`, all on until one is switched off. The answer is
`{"protocols": {"torrent": {"enabled": false}, ...}}`; a `PUT` names the protocols to change and the others keep their
switch. A name that is not a protocol, an entry without `enabled` and an empty `protocols` answer 400 with the field and
change nothing.

- A new job of a protocol that is off is refused. The native API answers 422 with `reason` `protocol_disabled` and
  `params.protocol` (for `POST /api/v1/jobs`, adding a search result and every other way to add a job). A line of
  `POST /api/v1/jobs/links` is `invalid` with `reason_code` `protocol_disabled` and `params.protocol`, and the other lines
  of the list are judged on their own. The SABnzbd and qBittorrent compatible APIs answer their usual failure (`status`
  false, `Fails.`) and log the reason code and the protocol.
- The queued and downloading jobs of the protocol are paused with `paused_reason` `protocol_disabled` and
  `paused_params.protocol` (in the queue and job answers). Nothing is deleted and the files stay. A job the user paused
  stays as it is, a job in post-processing runs on to its publish, and a torrent that is seeding keeps seeding (stop it in
  the seeding list). A job that comes back to the queue anyway (resumed by hand, retried) waits with `held_by.kind`
  `protocol_disabled`, `code` and `params.protocol`.
- Switching the protocol on queues again exactly the jobs the switch paused, and no job the user paused.
- The sources of the protocol (`GET /api/v1/sources`) are `enabled: false` in the state `disabled` with `state_reason`
  `protocol_disabled` and `params.protocol`. A Usenet server that is off by its own switch keeps `switched_off`.
- Each change is one audit entry and one Activity entry: `type` `audit.protocol.enabled`, `target_type` `protocol`,
  `target_id` the protocol, `params` `protocol`, `enabled` and `jobs` (how many jobs it paused or resumed). A `PUT` that
  names the value a protocol has records nothing.

The switches are one stored setting, kept in backups, and survive a restart.

#### Pausing one protocol

Pausing a protocol (GONZBD-311) is a runtime pause, not the switch above: a paused protocol still takes new jobs, they
are recorded and wait. `PUT /api/v1/status` (write scope) takes `paused_protocols`, a list of `nzb`, `http`, `remote`,
`debrid` and `torrent`, and `GET /api/v1/status` answers the list (empty when none; the same field is in the `status`
event of the live stream and in `queue.summary`, which the browser tab status is derived from).

```json
{ "paused_protocols": ["torrent"] }
```

- The list replaces the one in force: a protocol that is not in it is resumed. An unknown name is 400 with the field
  `paused_protocols`, and a refused request changes nothing.
- The jobs of the protocol that are downloading are paused with `paused_reason` `protocol_paused` and
  `paused_params.protocol`. Its queued jobs wait with `held_by.kind` `protocol_paused` (`code` and `params.protocol`), a
  new job of it is accepted and waits the same way, and the jobs of the other protocols run on. Jobs in post-processing
  run on, and a torrent that is seeding keeps seeding.
- Resuming the protocol queues again exactly the jobs its pause paused, and no job the user paused by hand.
- A timed pause: `protocol_pause_until` maps a protocol to a time, with the limits of `pause_until` (in the future, at
  most a year ahead; the protocol must be in `paused_protocols` when both are sent, and a protocol named only there is
  paused). It ends by itself, resumes the jobs and survives a restart; a pause that ran out while Gonzo was down ends at
  start. `null` makes the pause one without an end. `GET /api/v1/status` has `protocol_pause_until` for the protocols
  that have an end.
- `downloads_paused` stays the global pause and wins: with it set nothing starts, whatever the list says, and neither
  setting changes the other. The SABnzbd and qBittorrent compatible APIs report the global flag only, as before.
- The state is one stored setting, kept in backups, and survives a restart.
- A schedule rule can pause or resume one protocol (GONZBD-321): a `pause` or `resume` rule with `target` set to `nzb`,
  `http`, `remote`, `debrid` or `torrent` ([Scheduler](configuration.md#scheduler)). While its window is open the
  protocol is in `paused_protocols` like a pause by hand, and the others run on. A rule only lifts the pause it set
  itself: a protocol you paused by hand stays paused when the window ends, and a rule that finds the protocol paused
  already does not take it over. A change of the protocol through `PUT /api/v1/status` (paused, resumed or given another
  end) takes it out of the schedule's hands: a resume by hand holds until the next boundary of its rules, and a pause by
  hand is yours from then on. `GET /api/v1/schedules/effective` names the protocol of each rule (`target` in `in_force`
  and `next`, `protocols` in the cells of the grid) and lists in `shadowed` the rules of the same switch that lose to the
  rule in force.

#### Pausing seeding

`PUT /api/v1/status` (write scope) takes `seeding_paused` (GONZBD-312), and `GET /api/v1/status` and the `status` event
of the live stream carry it (`false` when not paused). While it is `true` no torrent uploads: the torrents that seed stop
sending, a torrent that starts seeding does not send either, and a torrent that is still downloading keeps receiving but
sends nothing back. A peer that connects during the pause may be turned away and has to try again. Downloads are not
touched, and neither is `downloads_paused`, the global pause of downloading: neither setting changes the other.

```json
{ "seeding_paused": true }
```

- The time of the pause does not count toward the seed time goal of a job (the time since it was published, less the
  time seeding was paused, in whole seconds, kept across restarts). The ratio goal needs no such rule: nothing is
  uploaded. A goal that was reached before the pause still ends the seed.
- The flag is one stored setting, kept in backups, and survives a restart. The torrent client reads it a few times a
  second, so a change takes effect within about a quarter of a second.

#### Changing a source

`PATCH /api/v1/sources/{id}` (GONZBD-305, admin scope) switches a source on or off and renames it with one call, so a
table can toggle any row without knowing the endpoint of its kind. `id` is the id of the list; the body has `enabled`
and/or `name` and the answer is the source as the list now shows it.

| Kind                                | `enabled` | `name`                  |
| ----------------------------------- | --------- | ----------------------- |
| Usenet server (`server:`)           | yes       | yes                     |
| Debrid account (`debrid:`)          | no        | yes                     |
| Remote source (`remote:`)           | no        | yes                     |
| Site (`site:`)                      | no        | no (a site is its host) |
| Torrent network (`torrent:network`) | no        | no                      |

Switching a Usenet server off is the same change as `enabled: false` in `PUT /api/v1/servers/{id}`: it leaves the servers
the engine fetches from at once and its connections are let go. A field the kind does not have, or a field that is not
`enabled` or `name`, answers 400 with `reason` `source_field_unsupported` and `params` `field` and `kind`; an empty body
answers `source_no_change`, a blank or too long name `source_name_invalid`. A refused call changes nothing, and an
unknown id answers 404. Debrid accounts and remote sources stay always `enabled` in the list.

Each change is one audit entry and one entry of the Activity log (also in the Audit tab): `type` `audit.source.enabled`
(`params.enabled`) or `audit.source.renamed` (`params.from`, `params.to`), `target_type` the kind (`nzb`, `debrid`,
`remote`) and `target_id` the source id. A call that sets what the source already has records nothing. Activity events
have an optional `params` object for the entries a client words itself. Two types carry no title or detail at all and are
worded from `type` and `params` (GONZBD-327): `seeding.goal_reached` (`params.name`, `reason` `ratio` or `time`, `ratio`,
`minutes`, `uploaded_bytes`; target the job) and `torrent.killswitch` (`params.state` `down` or `up`, and when down
`reason` and `interface`); they replace the former `torrent.path_down` and `torrent.path_up` entries. A third,
`debrid.premium_expiring` (GONZBD-328), carries `params.account_id`, `name`, `service`, `expires_at`, `days_left` and
`state` (`expiring` or `ended`); target the debrid account. Entries of it written before that keep their sentence. `source.down` and `source.up` (GONZBD-329) carry
`params.kind`, `id` (the id of `GET /api/v1/sources`), `name` and, for `source.down`, `reason` (the code of the source's
`state_reason`); target type `source`. They are raised when a debrid account, a remote source or a site changes to or
from `down` in that list, checked every 30 seconds, never for a source that stays down or is switched off, and not for
Usenet servers (`server.down`) or the torrent network (`torrent.killswitch`). The notification event key of both is
`source.down`. The same code and
params are in `GET /api/v1/notifications/log` (`code`, `params`) and in the body of a webhook call.

### Plugin permissions

`PUT /api/v1/plugins/{id}/network` (admin) takes `{"granted": true|false}` and grants or revokes the `http`
capability of a plugin that asked for it; `network` in the plugin answer shows `granted` and the `hosts`
allow-list. `allow_unsigned_plugins` of `GET`/`PUT /api/v1/settings/general` (off until set) decides whether a
package not signed by a trusted key may be installed or updated; with it off, staging and confirming answer 403
`unsigned_plugins_not_allowed`. Both changes are one audit entry and one Activity entry (`audit.plugin.network` with
`params.granted`, `params.plugin`, `params.name`; `audit.plugin.allow_unsigned` with `params.allowed`). See
[Plugins](plugins.md).

### Cross-protocol retry setting

`cross_protocol_retry` of `GET`/`PUT /api/v1/settings/general` (GONZBD-318) is the switch for trying
another protocol when a download fails for good, for example a failed NZB looking for a torrent of the same
release. It is `{enabled, from, to, max_attempts, compat_jobs}`: off until turned on, `from` the
protocols whose failures are retried (`nzb`, `torrent`, `debrid`; default `nzb`), `to` the protocols to look in (`nzb`,
`torrent`; default `torrent`), `max_attempts` 1 to 5 (default 1) and `compat_jobs` (default off). A `PUT` changes the
fields it names and keeps the others; an invalid value is refused with `field` `cross_protocol_retry.<name>`. `to` must
hold a protocol other than one in `from`.

A job is eligible only when it failed for good: `download.health_check` or `download.cannot_complete` (hopeless),
`download.articles_missing`, `repair.insufficient`, `download.nzb_gaps` or `download.past_retention` (missing beyond
repair), or `intake.nzb_invalid`, `intake.nzb_empty` or `intake.nzb_too_large` (a refused source). It is not when it is
paused, cancelled or running, when it failed for another reason (a full disk, a wrong password, servers that were
down), or when anyone took it out of the failed state before (a retry or a post-processing retry): the person is
in charge then. A job added through the SABnzbd or qBittorrent compatible API is eligible only with `compat_jobs`
on, because Sonarr and Radarr run their own retry after a failure. A category switches the retry off for its jobs
with `cross_retry_off` (`PUT /api/v1/categories/{name}`). With the setting off, nothing in the failure path changes.

### Finding another release

When a job is eligible, Gonzo searches the configured indexers (GONZBD-319) for the same release in each
protocol to look in, and adds the best one as a new job. The search uses the job's title, its season and episode or its
year, and its category. A result is accepted only when its title is the failed job's (case and separators
ignored), its size is within 15 percent of the failed job's (an NZB holds repair files, a torrent does not, so equal
sizes are not expected) and its kind is the protocol looked in; of those the most wanted (seeders or grabs) wins, then
the nearest in size. It is added through the same path as a result added from the search page: the category, the
duplicate check, the destination and, for a torrent, the category's route list (a debrid account only through a listed
debrid step, a refusing list refuses) and the torrent network path. The new job starts paused when new downloads do.

The search runs at most once for a failed job and a protocol, also after a restart, and searches are spaced five seconds
apart so each indexer's own limits are not hit in a burst. A search that was running when Gonzo stopped is not repeated.
The failed job, its files and its history are not changed or removed.

`GET /api/v1/jobs/{id}/cross-retry` answers `{attempts, retry_of}`. Each attempt has `target` (`nzb` or `torrent`),
`state` (`searching`, `added`, `no_match` or `error`), the `new_job_id` and `title` of the job that was added, or a `code`
with `params` that say why nothing was: `no_indexers`, `indexers_failed` (`params.failed`, `params.code`), `no_results`,
`no_match` (`params.candidates`, `params.rejected` counted by `title_mismatch`, `size_mismatch`, `size_unknown`,
`kind_mismatch`), `search_failed`, `result_expired`, `torrents_off`, `fetch_failed`, `duplicate` (`params.existing_id`),
`route_refused`, `add_refused`, `add_failed`, `interrupted`, `shutting_down` and `protocol_tried` (the release was
tried in that protocol earlier in the chain; see the retry chain below). `retry_of` is the attempt that added this
job, with the failed job's id in `job_id`, and `null` for any other job.

### The retry chain

A job the retry added is linked to the failed job it replaces, and the failed job to it (GONZBD-320). The job's
detail (`GET /api/v1/jobs/{id}`, under `detail`) and every row of `GET /api/v1/history` carry `retry_of` (the failed job
this one replaces, `null` for any other job) and `retried_as` (the jobs added in place of this one, `[]` for any other
job). A link is `{job_id, name, source_kind, deleted, code, params}`: `code` is `cross_protocol` and `params` has
`from_kind`, `to_kind` and `release`, which the web app words in the user's language. The activity log has one entry
for every finished attempt: `job.retry_added` (`params`: `name`, `from_kind`, `to_kind`, `release`, `new_job_id`) and
`job.retry_none` (`params`: `name`, `from_kind`, `to_kind` and the `code` of why, with its own params), tied to the
failed job. The job that was added belongs to the owner of the failed one.

A chain never loops. The links of a chain count against `max_attempts`: with 1, the job a retry added is not retried
again when it fails too, with 2 it is, once more, in a protocol not tried yet. A protocol that was already tried for the release, the failed job's own
or one earlier in the chain, is never looked in again: the attempt is recorded as `protocol_tried` and nothing is
searched. The link outlives both jobs: deleting the failed job leaves the added job, its link and its place in the
chain, and deleting the added job leaves the failed job with a link that names it as `deleted`; the rows go when both
are deleted.

`GET /api/v1/stats/summary` and `GET /api/v1/stats/categories` count a chain once, as one job that failed and was
recovered: `recovered` is that count, it is not in `succeeded` or `failed`, `jobs` is `succeeded + failed + recovered`
and `success_rate` counts recovered jobs as successes. A recovery is counted on the day the added job completed and
is taken from the failures of the range, so a range that holds the recovery but not the earlier failure counts the
completed job as a plain success. The failure reasons list every failed job, recovered or not.

### Start paused by default

`start_paused_default` of `GET`/`PUT /api/v1/settings/general` (off until set) records a new
download paused when its request leaves `start_paused` out: `POST /api/v1/jobs`,
`POST /api/v1/jobs/links` and the search result add (`paused`). A request that sends `false`
starts the download as before. The SABnzbd and qBittorrent compatible APIs, RSS feeds and the
watched folder never read it, because Sonarr and Radarr expect a download to start. A job recorded
paused at intake has `paused_reason` `start_paused` in the job and queue answers until it is
resumed; a job paused by hand has none.

### Labelled backups

`POST /api/v1/backups` (admin scope) takes an optional `label`: at most 40
characters, letters, digits, dash and underscore (anything else answers 400
for the field `label`). It is stored in the backup and returned as `label` by
`GET /api/v1/backups`; the `kind` stays `manual`. The web app uses it for the
Back up now action of About, which offers itself when the update check found a
newer release (`GET /api/v1/about`, `updates.newer`). Gonzo never downloads or
installs a release itself.

### Settings import

One flow imports the settings of another download client: preview, apply with a rollback copy, rollback. SABnzbd is the first client on it (`/api/v1/import/sabnzbd/*`, see [Moving from SABnzbd](sabnzbd-migration.md)); the other clients plug in with one parser each and answer the same calls under `/api/v1/import/{client}/...`. `GET /api/v1/import/clients` lists the clients that can be imported from. All of it needs the admin scope.

| Call                                    | What it does                                                                                                                                                                                                       |
| --------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `POST /api/v1/import/{client}/preview`  | Upload the client's settings file in the multipart field `file`. It is size-bounded, parsed in memory and never stored; nothing changes. The answer carries a token valid for 15 minutes.                          |
| `POST /api/v1/import/{client}/apply`    | Apply the previewed token (`items` lists the item keys to import, `replace` also takes the changed ones). The rollback copy is made first, the changes are one transaction, a failure leaves everything as it was. |
| `POST /api/v1/import/{client}/cancel`   | Discard the preview.                                                                                                                                                                                               |
| `POST /api/v1/import/{client}/rollback` | Restore the configuration saved before the latest import (once, and only the latest).                                                                                                                              |
| `GET /api/v1/import/{client}`           | The latest import and whether it can be rolled back.                                                                                                                                                               |

The clients are `sabnzbd`, `qbittorrent`, `nzbget`, `jdownloader` and `transmission`. NZBGet takes `nzbget.conf` as one file; see [Moving from NZBGet](nzbget-migration.md). JDownloader's settings are the JSON files of its `cfg` folder: send `org.jdownloader.settings.GeneralSettings.json` (the other files are optional), several files as several parts named `file`, or a zip of the folder. Its default download folder, speed limit and simultaneous downloads are mapped; its encrypted accounts and Usenet servers, its package-name rules and its download and link grabber lists are listed as unsupported and never read. See [Moving from JDownloader](jdownloader-migration.md). qBittorrent's settings are in two files, `qBittorrent.conf` and `categories.json`: send both as two parts named `file` in the same request, or one file that holds both, or a zip of the configuration folder. A zip's `BT_backup` folder, `.fastresume` and `.torrent` entries are never opened. See [Moving from qBittorrent](qbittorrent-migration.md). Transmission takes its `settings.json` (or a zip of its configuration folder, whose `torrents/` and `resume/` folders are never opened); its alternative speed schedule is an item of kind `schedule` that adds one `alt_speed` rule to the scheduler and can be left out like any item, and a rollback restores the scheduler's rules as they were. See [Moving from Transmission](transmission-migration.md).

Every item of a preview is marked `supported`, `unsupported` or `changed` (it differs from the setting in use here; it carries a `conflict` and is imported only when you name it or ask to replace). Only settings are taken: servers, credentials, API keys (the main and the NZB scope stay apart), categories and folders. The queue, partial downloads, history and torrents (with or without resume data) are never imported, whatever a client's file holds, and scripts are never read or run; they are listed as `unsupported`. Passwords are never returned, API keys are masked to their last four characters, and no secret reaches a log or the activity feed. Warnings, conflicts and unsupported reasons are a `code` with `params`, which the web app words in the user's language; an error answers `error` (English) next to its `code` and `params`.

### First-run setup

`GET /api/v1/setup/state` (read scope) is what the setup wizard resumes from. `protocols` lists the
protocols chosen on its first step (`nzb`, `torrent`, `debrid`, `remote`, `http`; empty until chosen),
and `steps` holds only the steps of those protocols, after `account` and `protocols` and before
`storage`, `categories` and `apps`: `server` (Usenet), `torrent`, `debrid`, `remote` and `web`. A
setup that chose no Usenet has no `server` step and completes without one. A step is done when its
data exists (a tested server, a Torznab indexer or a torrent network that is not direct, a debrid
account, a remote source, a web site with its own headers or cookie) or, for `torrent`, `debrid`,
`remote` and `web`, when it was confirmed. `PUT /api/v1/setup/state` (admin scope) takes `dismissed`,
`skipped` (replaces the list), `protocols` (replaces the choice; at least one, else 400) and
`confirmed` (adds to the confirmed steps).

### Failure reasons

A failed job carries one reason from a closed set of codes such as
`download.articles_missing`, `repair.insufficient`, `unpack.password_missing`,
`unpack.disk_full` or `publish.plugin_refused`. `GET /api/v1/jobs/{id}` and the job
events have `failure: {code, params, text}`; a history row has the same object as
`failure.detail`. The older `explanation` text and the coarser `failure.code` stay as
they are. The SABnzbd `fail_message` ends with the code in brackets. A code is only ever
added, never renamed or removed. Every code, what it means and what to do about it is
on the [troubleshooting page](troubleshooting.md).

### About and the country database

`GET /api/v1/about` (read scope) answers the build (`version`, `commit`, `build_date`, `go_version`, `os`, `arch`), the `licences` of bundled components, the `updates` state and `geo`: whether the IP-to-country database of the image is loaded (`available`), its `source` (`DB-IP`), `source_url` (`https://db-ip.com`), `licence` (`CC BY 4.0`) and `built`, the month of the DB-IP release (`YYYY-MM`, absent when unavailable). The data is the free DB-IP IP to Country Lite database; CC BY 4.0 requires the credit, which the web app shows on Settings, About. A build without the file reports `available: false` and otherwise works as usual. See [the image](container.md#ip-to-country-database).

### Authentication

Three kinds of credential work on `/api/v1`, and a plugin's own key (`gzp_...`,
see [Plugins](plugins.md)) reaches the jobs, queue and history only. None goes
in the query string.

| Credential         | Sent as                                              | For                           |
| ------------------ | ---------------------------------------------------- | ----------------------------- |
| Browser session    | `gonzo_session` cookie, and `X-CSRF-Token` on writes | The web interface             |
| Personal API token | `Authorization: Bearer gzt_...`                      | Your scripts, acting as you   |
| Per-app API key    | `Authorization: Bearer <key>` or `X-Api-Key: <key>`  | An app that already has a key |

Tokens and keys skip the CSRF check, which only protects cookies.

Revealing a key (`GET /api/v1/apikeys/{scope}/reveal`) is the one read that also needs
the session's `X-CSRF-Token`, so another site cannot read the key through your
browser. It works for as long as the session is signed in.

**Personal tokens.** Make one under **Settings, API access, Personal API
tokens**, or with `POST /api/v1/me/tokens` from a signed-in session. A token has
a name, a scope (`stream`, `read`, `write` or `admin`) and an optional expiry
of at most ten years. The secret is shown once; only its SHA-256 is kept. The list shows the prefix, when and
from where the token was last used, and lets you revoke it. Admins can list and
revoke everyone's tokens. A token cannot make tokens, and neither can a token-only (kiosk) account.

| Scope    | What the token may do                                                                                                   |
| -------- | ----------------------------------------------------------------------------------------------------------------------- |
| `stream` | Read the stream endpoints of a job and nothing else (see [streaming](streaming.md)).                                    |
| `read`   | Every read except secrets (users, API keys, other people's tokens, backups, job passwords, config import).              |
| `write`  | Read, and operate the downloader: add and control jobs, queue order, pause and resume, clear history.                   |
| `admin`  | Everything an admin can do, except what needs a browser: password, two-factor codes, passkeys, sessions, making tokens. |

A token never does more than its user's role allows: the effective permission
is the lower of the scope and the role, checked on every request. A viewer can
make stream and read tokens only, and a user (the role that owns its downloads, see
[Users and API keys](users.md)) stream, read and write tokens, which see and
manage that user's own jobs only. Deleting a user ends their tokens.

**Ownership.** Every job has an owner (`owner_id` in the job objects, `owner`
the username; 0 is the system). Credentials of an admin or viewer see every job;
those of a user, and a per-app key a user owns, see only that user's, on every
route, the event stream, the SABnzbd-compatible API and MCP. A job of another
owner answers `404` on every route of the job. `?owner=<user id>` or
`?owner=system` filters the queue and the history for an admin or viewer.

**Per-app keys** (Settings, API access) work within their scope: `full` and the
main key everything except the account endpoints (users, API keys, tokens),
`read_only` reads, `add_only` reads and adds jobs, and the NZB-only key and
`own_jobs_only` add jobs only. A `metrics` key has no native API access; a `widget` key reads `GET /api/v1/widget` only (see [MQTT and widgets](mqtt-widgets.md)); a `stream` key reads the stream endpoints of a job only (see [streaming](streaming.md)); an `mcp` key reads through `/mcp` only (see [MCP server](mcp.md)).

```sh
# Read the queue with a token
curl -H "Authorization: Bearer $GONZO_TOKEN" https://gonzo.example.com/api/v1/queue

# Add an NZB with a per-app key
curl -H "X-Api-Key: $GONZO_KEY" -F "nzb=@Release.nzb" -F "category=tv" \
  https://gonzo.example.com/api/v1/jobs

# Pause the queue (needs a write or admin token)
curl -X PUT -H "Authorization: Bearer $GONZO_TOKEN" -H "Content-Type: application/json" \
  -d '{"paused": true}' https://gonzo.example.com/api/v1/status
```

Every state-changing call made with a token or key is recorded in the activity
log (Audit) with the user and the token or key (name and prefix), never the
secret. Refused calls are recorded too.

### Rate limits

Each token and key is limited on its own with a token bucket: 20 requests a
second with a burst of 60 by default (`GONZO_API_RATE` and `GONZO_API_BURST`,
see [Configuration](configuration.md)). Over the limit the answer is `429` with
a `Retry-After` header in seconds. Browser sessions are not limited. Requests
with a credential nobody holds are slowed per address.

### Event stream

`GET /api/v1/events` is a server-sent event stream of aggregated updates (jobs,
queue summary, servers, storage, schedule, activity; never one event per
article). It works with a token or key like any read, and counts as one request
against the rate limit however long it stays open. Revoking the credential
closes the stream. The `storage` topic's `forecast_crossing` and `forecast_cleared`
events are damped: a forecast must hold for 2 minutes (and a clear must keep
5 % of the floor of margin) before it is announced; `intake_paused` and
`intake_resumed` are immediate ([Operations](operations.md)). The `torrents.peer_countries`
topic is one item with the counts of all countries, sent only while a stream is open
([Peers by country](#peers-by-country)).

```sh
curl -N -H "Authorization: Bearer $GONZO_TOKEN" https://gonzo.example.com/api/v1/events
```

### Versioning and deprecation

Within `/api/v1` changes are additive: new endpoints, new optional fields, new
values where clients are told to expect them. A field, path or value is removed
or changed incompatibly only after it has been marked `deprecated` in
`api/openapi.yaml` (with `x-deprecated-since` and, where there is one,
`x-successor`) and listed in the [changelog](changelog.md) for at least one
minor release. Responses of a deprecated operation carry
`Deprecation: @<unix time>` ([RFC 9745](https://www.rfc-editor.org/rfc/rfc9745))
and a `Link` header with `rel="successor-version"`. An incompatible redesign
goes to a new prefix that is not `/api/v2` (that path is the
qBittorrent-compatible API). The SABnzbd-compatible and the qBittorrent-compatible
APIs stay as those applications define them and get no Gonzo-only modes or
endpoints.

The server reply summaries (`replies` of a server and of a job) carry an optional `sample` field, the request (`BODY <message-id>`) of the last error reply; it is absent for 430 and 451 replies.

Server stats carry a `pipeline` object (`configured`, `effective`, `supported`, `reason`), also per endpoint in `endpoints`: the pipeline depth set, the depth in use, and the evidence when Gonzo lowered it to 1 because the server resets pipelined connections. The result of a connection test carries `pipelining` (`supported`, `depth_used`, `detail`) when the depth is above 1.

Chart history: `GET /api/v1/metrics/series` takes a `window` of up to 744h and
answers from the finest of three tiers (10 s for 24 hours, 1 min for 7 days,
10 min for 31 days); `GET /api/v1/metrics/series/servers` returns the bytes
each server downloaded per step ([how it is kept](metrics.md#series-for-charts)).

Probes and metrics are outside `/api/v1`: `/healthz/live`, `/healthz/ready`
and `/metrics` ([Metrics and logs](metrics.md)).
