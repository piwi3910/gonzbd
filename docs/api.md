# API

gonzbd has two HTTP APIs on the same port.

## SABnzbd-compatible API

Served at `/api` and `/sabnzbd/api` (below the base URL when one is set).
It is a compatibility layer, not full SABnzbd parity: it covers the modes that
Sonarr v4 and Radarr v5 use, validated by integration tests against real
Sonarr and Radarr in CI.

| Mode                                                             | Purpose                                      |
| ---------------------------------------------------------------- | -------------------------------------------- |
| `version`, `auth`, `get_config`, `get_cats`, `fullstatus`        | Discovery and connection test                |
| `addfile`, `addurl`, `addid`                                     | Add an NZB (upload, URL)                     |
| `queue`, `queue&name=delete / pause / resume / priority / purge` | List and manage queued jobs                  |
| `history`, `history&name=delete`                                 | List and delete finished jobs                |
| `pause`, `resume`, `switch`, `retry`                             | Pause the queue, reorder, retry a failed job |

Other SABnzbd modes (`rss_now`, `change_cat`, `config`, `warnings`,
`server_stats`, `addlocalfile`, scripts, sorting, `ma_username` login) answer
`not implemented`. Output is always JSON.

Authentication is an API key in the `apikey` parameter. Two keys exist: the
**main key** may use every mode; the **NZB key** may only add jobs. Client
keys with scopes can be made per app ([Users and API keys](users.md)).

The complete mode inventory with parameters and response fields, the status
mapping and the deliberate differences are in
[Input compatibility, section 6](compatibility.md#6-sabnzbd-api-internalsabapi).
Which modes Sonarr and Radarr actually used in the last validation run, with
their versions, is in the [compatibility matrix](compatibility-matrix.md).

## Native API

The web interface uses the native JSON API under `/api/v1/`. It is
documented as OpenAPI 3 in
[`api/openapi.yaml`](https://github.com/piwi3910/gonzbd/blob/main/api/openapi.yaml)
(a test fails when a route is missing from it). Load that file in any
OpenAPI viewer, or view the
[raw file](https://raw.githubusercontent.com/piwi3910/gonzbd/main/api/openapi.yaml).

Authentication is a session cookie with a CSRF header for browsers, or a
bearer token for scripts ([Users and API keys](users.md)). Endpoint groups:

| Group             | Paths                                                                                                                                                                                                                              |
| ----------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Jobs              | `/jobs`, `/jobs/{id}` (files, articles, servers, explain, logs, retry, pause, resume, cancel, postprocess), `/jobs/bulk`, `/jobs/check-duplicates`, `/jobs/check-health`                                                           |
| Queue and history | `/queue`, `/queue/summary`, `/queue/order`, `/history`, `/history/summary`, `/history/export.csv`, `/history/retention`                                                                                                            |
| Servers           | `/servers`, `/servers/{id}` (test, stats, tuning, quota forecast)                                                                                                                                                                  |
| Categories        | `/categories`, `/categories/reorder`                                                                                                                                                                                               |
| Scheduling        | `/schedules`, `/schedules/effective`, `/schedule/overrides`, `/line-speed`                                                                                                                                                         |
| Settings          | `/settings/downloads`, `/settings/general`, `/settings/network`, `/settings/postprocess`, `/settings/watch`, `/settings/integrations`, `/settings/updates`, `/settings/backup`, `/settings/metrics`, `/storage/settings`, `/about` |
| Storage           | `/storage`, `/storage/forecast`, `/storage/check`, `/storage/cleanup`, `/fs/dirs`                                                                                                                                                  |
| Auth and users    | `/auth/*` (session, setup, login, token, password, TOTP, passkeys), `/sessions`, `/users`, `/accounts`, `/apikeys`                                                                                                                 |
| Notifications     | `/notifications/channels`, `/webhooks`, `/push/*`                                                                                                                                                                                  |
| Statistics        | `/stats/summary`, `/stats/volume`, `/stats/heatmap`, `/stats/durations`, `/stats/failures`, `/stats/categories`, `/stats/cost`                                                                                                     |
| Diagnostics       | `/status`, `/metrics`, `/metrics/series`, `/diagnostics/*`, `/logs`, `/activity`                                                                                                                                                   |
| Backup and import | `/backup`, `/backups`, `/import/sabnzbd/*`                                                                                                                                                                                         |
| Live updates      | `/events` (server-sent events, aggregated, never per article)                                                                                                                                                                      |

Probes and metrics are outside `/api/v1`: `/healthz/live`, `/healthz/ready`
and `/metrics` ([Metrics and logs](metrics.md)).
