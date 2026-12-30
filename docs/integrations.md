# 3rd-party integrations

Settings, 3rd-party integrations connects Gonzo to the apps around it. It is
not the place for messages to people: those are [notifications](notifications.md).
An integration makes an app do something: import a finished download, scan a
library, fire an automation.

An integration is

- a **connection**: the address of the app, its credentials (stored as secrets,
  sealed in backups, masked in the API and left out of logs), and where needed
  a **path mapping** for an app that sees the download folder under another path;
- **rules**: each rule pairs a **trigger** with one **action** of that app;
- an optional **category filter**: job triggers run only for jobs of the
  categories you list.

Gonzo calls the app's HTTP API. It never runs scripts. The old webhooks are the
kind **Custom webhook** (see below); they were moved here unchanged.

## Triggers

| Trigger          | When                                                           |
| ---------------- | -------------------------------------------------------------- |
| Job added        | A job joins the queue                                          |
| Job completed    | Post-processing finished and the output is published           |
| Job failed       | A job failed                                                   |
| Queue finished   | No job is left in the queue                                    |
| Queue paused     | Downloads stopped; the detail says why                         |
| Queue resumed    | Downloads started again; the detail says why                   |
| Disk low         | Intake is paused for space, or a volume is forecast to run low |
| Server down      | A Usenet server is marked down                                 |
| Server quota     | A server reaches 75, 90 or 100 percent of its quota            |
| Update available | A newer Gonzo release is found                                 |

**Queue paused** and **Queue resumed** are recorded on the activity stream when
the switch that holds downloads changes, whatever changed it, with the reason in
the detail: paused manually, a timed pause until a time, a schedule rule by name
(with when it ends), or vacation mode; and on the way back "Resumed manually",
"The timed pause ended", "Schedule rule "Night" ended" or "Vacation mode ended".
A change is one entry however many parts notice it, and the state found at
start is not announced. The stop for low disk space is not this event: that is
**Disk low**. Both events can also be chosen for notification channels, in
Settings, Notifications.

## What each app is called with

Every call goes through the outbound proxy (Settings, Network and proxy; web file downloads use the same proxy and the same address policy), has a
15 second timeout and is tried up to 6 times, with a growing wait, when the app
cannot be reached or answers 5xx, 408 or 429. Another answer (a refused key, a
missing path) fails at once. Each attempt is a row in the **Delivery history** at
the bottom of the pane: the app, trigger, action, method, host and path (tokens
removed), a scrubbed body, the answer and the time taken. A failed run has
**Run again**. The newest 200 runs of each integration are kept.

The **Test connection** button makes the app's read-only call where it has one,
so nothing is changed, and shows what the app said about itself (for example
"Sonarr 4.0.9"). Where there is none (a Home Assistant webhook, a custom
webhook) it sends a sample event and says so.

Paths: the folder sent is the job's output folder as Gonzo knows it. With a path
mapping (Gonzo's path to the app's path) the start of it is replaced, so an
app in another container finds the files.

### Media servers

| App      | Action                   | Call                                                                                                                                    | Test (read only)        |
| -------- | ------------------------ | --------------------------------------------------------------------------------------------------------------------------------------- | ----------------------- |
| Plex     | Scan the library         | `POST /library/sections/{section}/refresh`, with `?path=` for the job's folder; `POST /library/sections/refresh` when no section is set | `GET /library/sections` |
| Jellyfin | Add the new files        | `POST /Library/Media/Updated` with `{"Updates":[{"Path":…,"UpdateType":"Created"}]}`                                                    | `GET /System/Info`      |
| Jellyfin | Scan every library       | `POST /Library/Refresh`                                                                                                                 |                         |
| Emby     | Add the new files        | `POST /emby/Library/Media/Updated`, same body                                                                                           | `GET /emby/System/Info` |
| Emby     | Scan every library       | `POST /emby/Library/Refresh`                                                                                                            |                         |
| Kodi     | Update the video library | `POST /jsonrpc` `VideoLibrary.Scan` with `directory` and `showdialogs: false`                                                           | `JSONRPC.Ping`          |

All run on **Job completed**. Plex takes the token in `X-Plex-Token`, Jellyfin in
`Authorization: MediaBrowser Token="…"`, Emby in `X-Emby-Token`, Kodi uses HTTP
basic authentication. Kodi can also show an on-screen message: that is the Kodi
notification channel.

Plex's API documentation lists the section refresh as `POST`, so Gonzo sends
`POST`; an older Gonzo (and old scripts) used `GET`.

Docs: [Plex](https://developer.plex.tv/pms/),
[Jellyfin](https://api.jellyfin.org/), [Emby](https://dev.emby.media/),
[Kodi](https://kodi.wiki/view/JSON-RPC_API).

### Books, comics, music and scan relays

| App            | Action                     | Call                                                                            | Test (read only)                  |
| -------------- | -------------------------- | ------------------------------------------------------------------------------- | --------------------------------- |
| Audiobookshelf | Scan the library           | `POST /api/libraries/{library ID}/scan`, `Authorization: Bearer <API token>`    | `GET /api/libraries`              |
| Komga          | Scan the library           | `POST /api/v1/libraries/{library ID}/scan`, `X-API-Key`                         | `GET /api/v2/users/me`            |
| Kavita         | Scan the finished download | `POST /api/Library/scan-folder` with `{"apiKey":…,"folderPath":…}`              | `GET /api/Plugin/version?apiKey=` |
| Navidrome      | Scan the library           | `GET /rest/startScan` (Subsonic: `u`, `t`, `s`, `v`, `c`, `f=json`)             | `GET /rest/ping`                  |
| Autoscan       | Scan the finished download | `POST /triggers/manual?dir=<folder>`, basic authentication when Autoscan has it | `HEAD /triggers/manual`           |

All run on **Job completed**. Audiobookshelf, Komga and Navidrome have no scan of
one folder, so they scan the library you name (Audiobookshelf and Komga need its
ID, from the library's address). Kavita and Autoscan take the job's folder (with
the path mapping): Kavita scans the series that owns it, or the library, and
ignores a folder outside every library; Autoscan hands it to its own targets.
Kavita's call needs the API key of an admin and carries it in the body, as
Kavita's `scan-folder` call defines; it is masked and left out of logs like any
secret. Navidrome is called with the Subsonic salted token (`t` is the MD5 of
the password and a random salt `s`), so the password is never sent. Subsonic
answers 200 with `status: failed` for a wrong password; Gonzo reads that as a
failure. Autoscan has no status call; the test sends `HEAD` to its manual
trigger, which answers 200 without scanning and still checks the login.

Docs: [Audiobookshelf](https://api.audiobookshelf.org/#scan-a-library),
[Komga](https://komga.org/docs/guides/scan-analysis-refresh/),
[Kavita](https://wiki.kavitareader.com/guides/api),
[OpenSubsonic startScan](https://opensubsonic.netlify.app/docs/endpoints/startscan/),
[Autoscan](https://github.com/Cloudbox/autoscan#manual).

Tautulli is not offered. Its API (`/api/v2?cmd=…`) has no command that acts on a
new file: `refresh_libraries_list` only refreshes Tautulli's own list of Plex
libraries (Tautulli learns about new media from Plex itself), and `notify` sends
a message through one of Tautulli's notifiers, which is a notification and
belongs to the Plex or Tautulli side, not to an integration.

### \*arr apps

Sonarr, Radarr, Lidarr and Readarr share one API shape: `POST …/command` with
the header `X-Api-Key`.

| App     | Scan the finished download (Job completed)                          | Refresh monitored downloads (Job completed, Job failed, Queue finished) | Test                        |
| ------- | ------------------------------------------------------------------- | ----------------------------------------------------------------------- | --------------------------- |
| Sonarr  | `POST /api/v3/command` `{"name":"DownloadedEpisodesScan","path":…}` | `{"name":"RefreshMonitoredDownloads"}`                                  | `GET /api/v3/system/status` |
| Radarr  | `POST /api/v3/command` `{"name":"DownloadedMoviesScan","path":…}`   | the same                                                                | `GET /api/v3/system/status` |
| Lidarr  | `POST /api/v1/command` `{"name":"DownloadedAlbumsScan","path":…}`   | the same                                                                | `GET /api/v1/system/status` |
| Readarr | `POST /api/v1/command` `{"name":"DownloadedBooksScan","path":…}`    | the same                                                                | `GET /api/v1/system/status` |

Sonarr and Radarr already import from Gonzo through the SABnzbd API (see
[Sonarr and Radarr](sonarr-radarr.md)); these actions are for cases the
completed download handling does not cover, such as a folder you want scanned
at once, or a nudge when a job fails. Readarr is a retired project; it is listed
because installs still run.

Docs: [Sonarr](https://sonarr.tv/docs/api/), [Radarr](https://radarr.video/docs/api/),
[Lidarr](https://lidarr.audio/docs/api/).

### Sonarr, Radarr and Prowlarr as torrent clients

Gonzo answers the qBittorrent Web API (`/api/v2`), so Sonarr v4, Radarr v5 and
Prowlarr take it for a **qBittorrent** download client and send it torrents;
Gonzo downloads them itself ([torrents](usage.md#torrents)) and keeps them
seeding until the limits of the BitTorrent tab of Sources, "Keep finished torrents
seeding". The endpoints and fields are in
[Input compatibility, section 7](compatibility.md#7-qbittorrent-api-internalqbitapi).
For Usenet the same applications use the [SABnzbd client](sonarr-radarr.md); the two
clients can be added side by side.

The qBittorrent API is part of Settings, **API access**: its switch, the address to enter (host, port,
URL base) and the sign-in instruction, with a copy button for the main key, sit next to the SABnzbd
API values and the keys.

![The qBittorrent rows in Settings, API access](assets/settings-api-qbittorrent.png)

In Sonarr or Radarr, Settings, Download Clients, add **qBittorrent**:

| Field                                  | Value                                                                                                                                                                      |
| -------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Host, Port                             | Gonzo's address and port (`gonzo` and `8080` on the same Docker network)                                                                                                   |
| Use SSL                                | Off for the direct connection; on only behind an HTTPS reverse proxy                                                                                                       |
| URL Base                               | Empty, or Gonzo's `GONZO_BASE_URL`; not `sabnzbd`                                                                                                                          |
| API Key (Sonarr, Prowlarr)             | A per-app key of the scope `full` (Settings, API access, API keys per app), or leave empty and use the next two fields                                                     |
| Username, Password                     | Any user name, and an API key as the password: the main key or a per-app key (its scope limits what the application may do). There is no separate qBittorrent password     |
| Category                               | A name such as `tv-sonarr` or `radarr`. The client's Test creates it in Gonzo (a category that publishes into a folder of that name below the completed folder)            |
| Post-Import Category                   | Optional; set it to a category of Gonzo that exists, or the Test creates it                                                                                                |
| Initial State                          | Start, Force Start (resumes a paused torrent) or Stop (adds it paused)                                                                                                     |
| Priority                               | Recent and Older priority "First" moves the torrent to the front of Gonzo's queue                                                                                          |
| Sequential Order, First and Last First | Sequential Order downloads in order; First and Last First and Content Layout are accepted and ignored                                                                      |
| Remove Completed                       | On: the application removes the torrent from Gonzo once it is imported and its seeding limit is reached (it then deletes the published output; its own library copy stays) |

Press **Test**. Prowlarr's **Send to client** (Settings, Download Clients, qBittorrent) takes
the same fields; its category follows the application it sends for.

What to know:

- **Paths.** `content_path` is the folder Gonzo published the torrent into, below
  its completed folder, and is where the application imports from, as for the
  SABnzbd client. The same rules apply: mount the same directory at the same path in
  both containers, or add a path mapping in Gonzo (Settings, Integrations, Path
  mappings; it is applied to the paths of this API as well) or a **Remote Path
  Mapping** in the application with Gonzo's host. See
  [Sonarr and Radarr, paths](sonarr-radarr.md#3-paths-sonarr-and-radarr-must-see-the-output).
- **Importing while seeding.** The application imports as soon as the download is
  over and the output is published (Gonzo reports `uploading` or `stalledUP`);
  the torrent keeps seeding from its own copy. With "Copy using hardlinks" the
  application's import is a hard link or a copy of the published output, which is
  itself a hard link to the seeding files on one filesystem.
- **Removal.** The application removes a torrent when it is `stoppedUP` and its
  limit is reached. Set the limits in Gonzo (global in Settings, Downloads, or per
  category); a torrent whose seeding is off is stopped at once and removed after the
  import. Removing deletes the torrent's published output and its own folder, never
  the files the application imported into its library.
- **Limits per torrent** that an indexer's seed criteria send are not stored: Gonzo
  uses the category's or the global limits.
- **Who may do what.** A key of the scope `read_only` only reads and cannot be a download
  client; `add_only` adds and reads (it cannot create the category: create it in Gonzo first,
  or use a `full` key).

### Prowlarr

Prowlarr manages indexers, so it is a connection and not a set of actions: it has
no triggers and no rules (like [MQTT](#mqtt)). You give Gonzo the address and API
key of your Prowlarr once, under **Indexers** in the Add dialog, and choose a mode.

- **Sync indexers** keeps Gonzo's own indexers in step with the usenet indexers
  Prowlarr has enabled. Each becomes an indexer at Prowlarr's Newznab address
  `{prowlarr}/{id}/api` with Prowlarr's API key, marked **From Prowlarr** in
  Settings, Indexers. The sync runs when you save the integration, on a schedule
  (every hour unless you pick 15 or 30 minutes, 6 or 24 hours) and when you press
  **Sync now**; its API is `POST /api/v1/integrations/{id}/sync`.
- **Search through Prowlarr** sends the searches of the Discover page to Prowlarr
  as one request, `GET /api/v1/search`, and shows each result with the Prowlarr
  indexer it came from. Gonzo's own indexers are not asked in this mode, and the
  per-indexer request limits are Prowlarr's (set them in Prowlarr). A TV search
  puts the season, episode and ids in the query the way Prowlarr reads them
  (`show{season:1}{episode:2}{tvdbid:123}`), a movie search the IMDb id
  (`{imdbid:tt0113277}`).

What a sync does to an indexer:

| Prowlarr says                                                    | Gonzo does                                                                |
| ---------------------------------------------------------------- | ------------------------------------------------------------------------- |
| a usenet or torrent indexer Gonzo has not seen                   | adds it (Newznab, or Torznab for a torrent), on or off as Prowlarr has it |
| a name, address or key that changed                              | follows it                                                                |
| the indexer was switched off                                     | switches it off and shows why ("switched off in Prowlarr")                |
| the indexer is on again and the sync had switched it off         | switches it on                                                            |
| the indexer is gone, or is no longer a usenet or torrent indexer | switches it off and shows why; it is never deleted                        |

The name, address and key of a synced indexer follow Prowlarr, so they cannot be
edited in Gonzo, and the indexer cannot be deleted there (it would come back at
the next sync): switch it off, or remove it in Prowlarr. Its categories, its
limits and its switch stay yours, and a sync never changes them. An indexer you
added by hand is never touched, even when its address is one of Prowlarr's (that
Prowlarr indexer is then left out, and counted as such). An indexer you imported
once with **Import from Prowlarr** at the same address is adopted by the sync.
Deleting the Prowlarr integration releases the indexers it owned: they stay, with
their settings, and are yours from then on.

A Prowlarr that is down, or answers an error, is shown with Prowlarr's own
message on the integration (last result, and in the history of runs), in the
editor and, for the search mode, on the Discover page; it is logged once when it
stops answering and once when it answers again, not on every request. A failed
sync changes nothing: the indexers stay as the last good sync left them, and the
editor says when that was.

The test reads `GET /api/v1/system/status` and `GET /api/v1/indexer` with the key
in the `X-Api-Key` header and changes nothing. All requests go through the
outbound proxy. The address of Prowlarr may be a private one, as in the import,
for that host and port only; so may the download links of its results. The key
is a secret like any other: masked, sealed in backups, left out of logs.

**Torrent indexers** of Prowlarr come in as Torznab indexers: Prowlarr serves each
indexer, usenet or torrent, at `{prowlarr}/{id}/api` (Newznab or Torznab) with its
own key, and the sync, the import and the connection test count both. A search
through Prowlarr lists its torrent releases too, with the protocol, the seeders and
the peers (Prowlarr's seeders and leechers added together). Grabbing one adds a
torrent through the normal intake (a magnet link when Prowlarr gave one, else the
download address, which may redirect to a magnet link); see
[Indexers and search](indexers.md). An indexer of any other protocol is left alone.

Docs: [Prowlarr's API](https://prowlarr.com/docs/api/); Gonzo reads the
indexer list (`IndexerResource`), `system/status` and `search` (`SearchResource`,
`ReleaseResource`) from
[its source](https://github.com/Prowlarr/Prowlarr/tree/develop/src/Prowlarr.Api.V1).

### Home automation

**Home Assistant** has two actions, both on any trigger:

| Action            | Call                                                                                                                       | Needs                            |
| ----------------- | -------------------------------------------------------------------------------------------------------------------------- | -------------------------------- |
| Trigger a webhook | `POST /api/webhook/{webhook_id}` with the event and job details as JSON                                                    | the webhook ID of the automation |
| Fire an event     | `POST /api/events/gonzo_{trigger}` (for example `gonzo_job_completed`) with the same data, `Authorization: Bearer <token>` | a long-lived access token        |

The test reads `GET /api/` with the token. With a webhook ID only there is no
read-only call (Home Assistant answers 200 to a webhook whether or not it
exists), so the test sends a sample event. Docs:
[webhook trigger](https://www.home-assistant.io/docs/automation/trigger/#webhook-trigger),
[REST API](https://developers.home-assistant.io/docs/api/rest/).

### Custom webhook

One HTTP request to any URL: Node-RED, n8n, Zapier, your own service. Method POST,
PUT or GET (GET sends the payload fields as query parameters), headers that may
refer to stored secrets as `{{secret:name}}`, a payload template (or the default
JSON), and an HMAC-SHA256 signature in `X-Gonzo-Signature` when a signing secret
is set. Its triggers are the events it subscribed to before; its one action is
**Send the request**. The default body is:

```json
{
  "event": "job.completed",
  "at": "2026-12-12T14:58:02Z",
  "level": "success",
  "source": "job",
  "title": "…",
  "detail": "…",
  "job": {
    "id": "…",
    "name": "…",
    "category": "…",
    "state": "completed",
    "bytes": 1,
    "output_path": "…",
    "took_seconds": 662,
    "repaired": false
  }
}
```

## MQTT

The kind **MQTT** is a connection, not a set of rules: Gonzo keeps one connection
to a broker, publishes its state there and takes pause, resume and speed limit
commands. It has no triggers or category filter; its history lists the changes of
the connection and the commands received. Topics, the Home Assistant discovery
entities and the dashboard widgets are in [MQTT, Home Assistant and widgets](mqtt-widgets.md).

## What other tools do

These are where the list comes from (primary sources are linked from each
app's section above).

| Tool                              | Integrates with                                                                                           | How                                                            |
| --------------------------------- | --------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------- |
| SABnzbd 5                         | Apprise, Prowl, Pushover, Pushbullet, desktop toasts, email; post-processing scripts                      | Notification services per event; scripts get `SAB_*` variables |
| NZBGet                            | Plex (NotifyPlex), Emby and Jellyfin (NotifyEmbyJellyfin), SickChill, email, Apprise                      | Extension scripts with `NZBPO_*` options                       |
| nzbToMedia                        | Sonarr, Radarr, Lidarr, Readarr, SickChill and forks, CouchPotato, Headphones, Mylar, LazyLibrarian, Plex | A post-processing script calls each app's API                  |
| Unpackerr                         | Sonarr, Radarr, Lidarr, Readarr, folders; webhooks to chat and push services                              | Polls the apps, runs webhooks and command hooks                |
| qBittorrent, Deluge, Transmission | whatever the script calls                                                                                 | Run a program on completion                                    |

Gonzo covers these with typed integrations instead of scripts, and keeps
messages (chat, push, email) in [notifications](notifications.md). Not built,
because their API needs a login session, an OAuth app or could not be verified
against a primary source: Synology, Unraid, Tautulli (it only observes Plex),
Notifiarr's pass-through. For any other app with an HTTP call, use the custom
webhook.

## Moved from notifications

The Plex, Emby and Jellyfin library refresh channels were notification
channels. They are integrations now (action Scan the library, trigger Job
completed) and a saved channel was converted when Gonzo upgraded, keeping its
address, secret, switch and delivery history. Webhooks were converted to Custom
webhook integrations with the same id, name, URL, method, headers, template,
signing secret, categories and events (as triggers).

## Outbound address policy

Everything Gonzo fetches on a user's behalf, webhooks and the web address speed test included, goes through one
outbound guard (`internal/outbound`): a connection to a private, loopback or link-local address is refused unless
`url_fetch_allow_private` allows it, and the refusal is a typed error, so a caller can report it as a code instead
of as text. See [Speed tests](usage.md#speed-tests) for the test that reuses it.

## API

Calls to indexers and integrations look their host up at the DNS servers set in Settings, Network (`dns_servers`) when there are any, else the system resolver.

The integrations are served at `/api/v1/integrations` (the list also carries
the schema of every app and the triggers), `/api/v1/integrations/{id}`,
`/api/v1/integrations/{id}/test`, `/api/v1/integrations/test` (the unsaved
form), `/api/v1/integrations/runs` and
`/api/v1/integrations/runs/{id}/rerun`. See `api/openapi.yaml`.

### Deprecated webhook endpoints

The endpoints under `/api/v1/webhooks` of version 0.1.0 still work, as aliases
over the Custom webhook integrations: the list, create, read, update, delete,
test, delivery list, history, preview and secrets, with the shapes they had.
Only integrations of kind Custom webhook appear in them. They answer with a
`Deprecation: true` header, are marked `deprecated` in `api/openapi.yaml` and
will be removed in a later release; move callers to `/api/v1/integrations`.
