# 3rd-party integrations

Settings, 3rd-party integrations connects gonzbd to the apps around it. It is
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

gonzbd calls the app's HTTP API. It never runs scripts. The old webhooks are the
kind **Custom webhook** (see below); they were moved here unchanged.

## Triggers

| Trigger        | When                                                           |
| -------------- | -------------------------------------------------------------- |
| Job added      | A job joins the queue                                          |
| Job completed  | Post-processing finished and the output is published           |
| Job failed     | A job failed                                                   |
| Queue finished | No job is left in the queue                                    |
| Disk low       | Intake is paused for space, or a volume is forecast to run low |
| Server down    | A Usenet server is marked down                                 |
| Server quota   | A server reaches 75, 90 or 100 percent of its quota            |

Pausing and resuming the queue are not events gonzbd publishes yet, so they are
not triggers.

## What each app is called with

Every call goes through the outbound proxy (Settings, Network and proxy), has a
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

Paths: the folder sent is the job's output folder as gonzbd knows it. With a path
mapping (gonzbd's path to the app's path) the start of it is replaced, so an
app in another container finds the files.

### Media servers

| App      | Action                   | Call                                                                                  | Test (read only)        |
| -------- | ------------------------ | ------------------------------------------------------------------------------------- | ----------------------- |
| Plex     | Scan the library         | `GET /library/sections/{section or all}/refresh`, with `?path=` when a section is set | `GET /library/sections` |
| Jellyfin | Add the new files        | `POST /Library/Media/Updated` with `{"Updates":[{"Path":…,"UpdateType":"Created"}]}`  | `GET /System/Info`      |
| Jellyfin | Scan every library       | `POST /Library/Refresh`                                                               |                         |
| Emby     | Add the new files        | `POST /emby/Library/Media/Updated`, same body                                         | `GET /emby/System/Info` |
| Emby     | Scan every library       | `POST /emby/Library/Refresh`                                                          |                         |
| Kodi     | Update the video library | `POST /jsonrpc` `VideoLibrary.Scan` with `directory` and `showdialogs: false`         | `JSONRPC.Ping`          |

All run on **Job completed**. Plex takes the token in `X-Plex-Token`, Jellyfin in
`Authorization: MediaBrowser Token="…"`, Emby in `X-Emby-Token`, Kodi uses HTTP
basic authentication. Kodi can also show an on-screen message: that is the Kodi
notification channel.

Docs: [Plex](https://developer.plex.tv/pms/),
[Jellyfin](https://api.jellyfin.org/), [Emby](https://dev.emby.media/),
[Kodi](https://kodi.wiki/view/JSON-RPC_API).

### \*arr apps

Sonarr, Radarr, Lidarr and Readarr share one API shape: `POST …/command` with
the header `X-Api-Key`.

| App     | Scan the finished download (Job completed)                          | Refresh monitored downloads (Job completed, Job failed, Queue finished) | Test                        |
| ------- | ------------------------------------------------------------------- | ----------------------------------------------------------------------- | --------------------------- |
| Sonarr  | `POST /api/v3/command` `{"name":"DownloadedEpisodesScan","path":…}` | `{"name":"RefreshMonitoredDownloads"}`                                  | `GET /api/v3/system/status` |
| Radarr  | `POST /api/v3/command` `{"name":"DownloadedMoviesScan","path":…}`   | the same                                                                | `GET /api/v3/system/status` |
| Lidarr  | `POST /api/v1/command` `{"name":"DownloadedAlbumsScan","path":…}`   | the same                                                                | `GET /api/v1/system/status` |
| Readarr | `POST /api/v1/command` `{"name":"DownloadedBooksScan","path":…}`    | the same                                                                | `GET /api/v1/system/status` |

Sonarr and Radarr already import from gonzbd through the SABnzbd API (see
[Sonarr and Radarr](sonarr-radarr.md)); these actions are for cases the
completed download handling does not cover, such as a folder you want scanned
at once, or a nudge when a job fails. Readarr is a retired project; it is listed
because installs still run.

Docs: [Sonarr](https://sonarr.tv/docs/api/), [Radarr](https://radarr.video/docs/api/),
[Lidarr](https://lidarr.audio/docs/api/).

Prowlarr is not offered: it manages indexers and neither imports nor scans
downloads, so no action fits a finished job.

### Home automation

**Home Assistant** has two actions, both on any trigger:

| Action            | Call                                                                                                                         | Needs                            |
| ----------------- | ---------------------------------------------------------------------------------------------------------------------------- | -------------------------------- |
| Trigger a webhook | `POST /api/webhook/{webhook_id}` with the event and job details as JSON                                                      | the webhook ID of the automation |
| Fire an event     | `POST /api/events/gonzbd_{trigger}` (for example `gonzbd_job_completed`) with the same data, `Authorization: Bearer <token>` | a long-lived access token        |

The test reads `GET /api/` with the token. With a webhook ID only there is no
read-only call (Home Assistant answers 200 to a webhook whether or not it
exists), so the test sends a sample event. Docs:
[webhook trigger](https://www.home-assistant.io/docs/automation/trigger/#webhook-trigger),
[REST API](https://developers.home-assistant.io/docs/api/rest/).

### Custom webhook

One HTTP request to any URL: Node-RED, n8n, Zapier, your own service. Method POST,
PUT or GET (GET sends the payload fields as query parameters), headers that may
refer to stored secrets as `{{secret:name}}`, a payload template (or the default
JSON), and an HMAC-SHA256 signature in `X-Gonzbd-Signature` when a signing secret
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

gonzbd covers these with typed integrations instead of scripts, and keeps
messages (chat, push, email) in [notifications](notifications.md). Not built,
because their API needs a login session, an OAuth app or could not be verified
against a primary source: Synology, Unraid, Tautulli (it only observes Plex),
Notifiarr's pass-through. Autoscan (archived), Audiobookshelf, Komga, Kavita and
Navidrome have a one-request scan call and are good candidates for later; the
custom webhook reaches any of them now.

## Moved from notifications

The Plex, Emby and Jellyfin library refresh channels were notification
channels. They are integrations now (action Scan the library, trigger Job
completed) and a saved channel was converted when gonzbd upgraded, keeping its
address, secret, switch and delivery history. Webhooks were converted to Custom
webhook integrations with the same id, name, URL, method, headers, template,
signing secret, categories and events (as triggers).

## API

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
One difference: the event `update.available` is not a trigger, so a webhook
cannot subscribe to it any more.
