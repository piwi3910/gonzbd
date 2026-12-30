# Metrics, logs and diagnostics

Gonzo measures what spec section 17 asks for and shows it in three places:

| Where                              | What                                                        | When                 |
| ---------------------------------- | ----------------------------------------------------------- | -------------------- |
| `GET /api/v1/metrics`              | JSON: a digest (`summary`) and every family (`families`)    | always, session auth |
| event topic `metrics`              | the same digest, about every 2 seconds, on `/api/v1/events` | always               |
| `GET /metrics`                     | Prometheus text format, the same families                   | only when enabled    |
| Diagnostics view (`#/diagnostics`) | live charts, per-server table, benchmark                    | always               |

Collection is pull-based: the engine and the NNTP pools only add to atomic
counters they own, and collectors read those counters when somebody asks (a
scrape, the 2-second sampler). Nothing is emitted per article or per buffer
(AGENTS.md). The cost of collection is measured in
[spikes/metrics-overhead.md](spikes/metrics-overhead.md).

## Enabling `/metrics`

**Settings, Metrics** turns the endpoint on and off while
Gonzo runs; nothing needs a restart. It is off by default, and then
`/metrics` answers `404` (it is deliberately not left to the UI's catch-all
route). The switch is stored; `metrics_enabled` / `GONZO_METRICS` only gives
the starting value until it is first changed in Settings. `GET /api/v1/metrics`
and the Diagnostics view work in both cases.

| Setting                | API field         | Default | Meaning                                                    |
| ---------------------- | ----------------- | ------- | ---------------------------------------------------------- |
| Expose /metrics        | `enabled`         | `false` | serve Prometheus text at `/metrics`                        |
| Trusted network        | `trusted_network` | `false` | the local network reads `/metrics` without a key           |
| Grafana dashboard link | `grafana_url`     | empty   | what **Open in Grafana** in Diagnostics opens (http/https) |

They are read and changed with `GET` and `PUT /api/v1/settings/metrics`
(changing needs an admin).

### Authentication

`/metrics` is outside the session-cookie API (a scraper has no browser
session), so it has its own rule. It accepts, with the endpoint on:

- the **metrics key**: a client key with the `metrics` scope, made in
  **Settings, API access, API keys per app** (GONZBD-ADR-13). It reads
  `/metrics` and nothing else; the SABnzbd-compatible API refuses it, so a
  scraper's key leaks nothing that can add or change jobs.
- the **main API key** (the one the SABnzbd-compatible API uses). The NZB-only
  key and client keys of any other scope are refused.
- no key at all, from the **trusted network**, when that switch is on. The
  trusted network is loopback, private (RFC 1918, unique local) and
  link-local addresses, taken from the address Gonzo resolves for the client:
  behind a reverse proxy, list the proxy in `trusted_proxies`
  ([reverse-proxy.md](reverse-proxy.md)) so the real client address counts. A
  request with forwarding headers from a proxy that is not listed is never
  treated as local, because every client would look local then.

Send a key as any of:

- `Authorization: Bearer <key>` (preferred; it stays out of access logs)
- `X-Api-Key: <key>`
- `?apikey=<key>` for scrapers that cannot set headers. The request log masks
  the `apikey` parameter, but proxies in front of Gonzo may not.

A missing or wrong key answers `401`. Prometheus example:

```yaml
scrape_configs:
  - job_name: gonzo
    metrics_path: /metrics
    authorization: { type: Bearer, credentials: "<metrics key>" }
    static_configs: [{ targets: ["gonzo:8080"] }]
```

### Grafana dashboard

`deploy/grafana/gonzo.json` is a Grafana dashboard for these metrics:
active downloads, decoded and network throughput (total and per server),
servers down, connections and pipeline depth per server, articles by outcome,
server request latency, write backlog, storage latency, post-processing stage
durations, decode CPU, memory, API response times, event updates and job
completion time. **Get dashboard JSON** in Settings (or
`GET /api/v1/metrics/dashboard`) downloads it; import it in Grafana and pick
the Prometheus data source that scrapes Gonzo. A test checks every metric
name in it against the names Gonzo defines, so a renamed metric fails the
build instead of leaving an empty panel.

Under a base URL the path is `<base_url>/metrics`.

## Logs

Logs are one structured object per line on stderr.

| Setting                           | Default | Meaning                                      |
| --------------------------------- | ------- | -------------------------------------------- |
| `log_format` / `GONZO_LOG_FORMAT` | `json`  | `json`, or `text` (key=value for a terminal) |
| `log_level` / `GONZO_LOG_LEVEL`   | `info`  | `debug`, `info`, `warn`, `error`             |

Both formats pass through the redacting handler of `internal/redact`:
attributes whose key names a secret (`password`, `token`, `api_key`,
`authorization`, `cookie`, ...) are replaced with `REDACTED`, and URL user
info, secret query parameters (`apikey`, `r`, `token`, ...), `key=value`
secrets, bearer tokens and PEM private keys (such as the account key and the
certificate key of the HTTPS certificate) inside message text and error strings
are masked.
This is pattern matching, not a guarantee; do not log secrets on purpose.

The activity log (the bell and the Activity page) is written with the next batch of
database writes and announced to open pages once that write has committed, up to about
50 ms after the event. If the write fails, a `WARN` line says `activity: record failed, not announced`.

An activity entry can carry `params`, a JSON object of the values behind its `type` (for example `enabled`
for `audit.source.enabled`, `from` and `to` for `audit.source.renamed`, `granted` for `audit.plugin.network`, or `allowed` for `audit.plugin.allow_unsigned`), so a client words it in the
user's language. Entries without a code to word have none; the column is `activity.params` (migration 0585).

## Metric reference

All names start with `gonzo_`. Counters only grow (until restart, except the
per-server `*_decoded_bytes_total` and article counters, which are restored
from the database); histograms are in seconds. Labels are bounded: `server` /
`server_id` (one per configured server), `endpoint` / `endpoint_id` (one per
address of a server), `stage`, `kind`, `class`, `outcome`, `result`, `state`
and `mode`.

### Throughput

| Metric                              | Type    | Meaning                                                                                                                                                             |
| ----------------------------------- | ------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `gonzo_decoded_bytes_total`         | counter | Decoded bytes written to files (useful data).                                                                                                                       |
| `gonzo_written_bytes_total`         | counter | Bytes the writer put into files, counted per write (the Write stage of Diagnostics).                                                                                |
| `gonzo_network_bytes_total`         | counter | Article body bytes received from all servers (before decoding; protocol framing excluded).                                                                          |
| `gonzo_protocol_bytes_total`        | counter | Bytes received by the downloader of a protocol other than Usenet, label `protocol` (`http` for web files, `remote` for remote files, `torrent` for torrents).       |
| `gonzo_protocol_upload_bytes_total` | counter | Bytes uploaded to peers by the downloader of a protocol, label `protocol` (only `torrent`: the seeding of finished torrents and what a downloading one sends back). |
| `gonzo_server_network_bytes_total`  | counter | As above, per server.                                                                                                                                               |
| `gonzo_server_decoded_bytes_total`  | counter | Decoded bytes a server delivered (persisted across restarts).                                                                                                       |

The difference between decoded and network bytes is yEnc and line-ending
overhead, plus data fetched and discarded. A decoded rate far below the
network rate means articles are being thrown away (corrupt or duplicate).

### Per server (labels `server`, `server_id`)

| Metric                                      | Type      | Meaning                                                                                                                                                                                          |
| ------------------------------------------- | --------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `gonzo_server_connections{state}`           | gauge     | Open connections; `state` is `active` (requests outstanding) or `idle`.                                                                                                                          |
| `gonzo_server_connection_ceiling`           | gauge     | Ceiling in force: the configured maximum, or a lower limit the server enforced.                                                                                                                  |
| `gonzo_server_pipeline_depth`               | gauge     | Effective pipeline depth per connection (1 after a pipelining fallback).                                                                                                                         |
| `gonzo_server_pipeline_in_flight`           | gauge     | Requests outstanding across the connections.                                                                                                                                                     |
| `gonzo_server_request_latency_seconds`      | histogram | Time from sending `BODY` to having the whole reply; with pipelining it includes waiting behind earlier requests.                                                                                 |
| `gonzo_server_requests_total`               | counter   | `BODY` requests answered (including "no such article").                                                                                                                                          |
| `gonzo_server_articles_total{outcome}`      | counter   | `ok`, `missing` (430, 423, 451, 411) or `failed` as seen by this server entry.                                                                                                                   |
| `gonzo_server_request_errors_total`         | counter   | Requests ended by a connection, protocol or timeout error.                                                                                                                                       |
| `gonzo_server_request_reissues_total`       | counter   | Requests transparently re-issued because their idle connection had died.                                                                                                                         |
| `gonzo_server_dials_total`                  | counter   | Connection attempts.                                                                                                                                                                             |
| `gonzo_server_enabled`                      | gauge     | 1 when the entry is enabled.                                                                                                                                                                     |
| `gonzo_server_down`                         | gauge     | Label `server_id` only. 1 while the engine routes articles around the server after consecutive connection failures; 0 for one that failed recently but is not down; absent when it never failed. |
| `gonzo_server_endpoint_network_bytes_total` | counter   | Labels `server`, `server_id`, `endpoint`, `endpoint_id`. Article body bytes received from the endpoint of a server with several addresses (persisted across restarts).                           |
| `gonzo_server_endpoint_connections`         | gauge     | Open connections of the endpoint (same labels).                                                                                                                                                  |
| `gonzo_server_endpoint_articles_total`      | counter   | Article results served by the endpoint, with the label `outcome` (`ok`, `missing`, `failed`).                                                                                                    |
| `gonzo_server_endpoint_up`                  | gauge     | 1 while the endpoint is healthy, 0 while it is down.                                                                                                                                             |
| `gonzo_server_endpoint_using`               | gauge     | 1 while the endpoint takes new requests: the first healthy one in failover mode, every healthy one in load-balance mode.                                                                         |
| `gonzo_server_endpoint_pipeline_depth`      | gauge     | Effective pipeline depth per connection of the endpoint (1 after a pipelining fallback).                                                                                                         |
| `gonzo_server_endpoint_down_events_total`   | counter   | Times the endpoint was marked down.                                                                                                                                                              |

### Articles and retries (engine, all servers)

| Metric                          | Type    | Meaning                                                                                                                            |
| ------------------------------- | ------- | ---------------------------------------------------------------------------------------------------------------------------------- |
| `gonzo_articles_total{outcome}` | counter | `ok`; `missing` (every "no such article", including ones a fallback then served); `failed` (failed attempts and corrupt articles). |
| `gonzo_article_retries_total`   | counter | Fetches retried after a transient error.                                                                                           |

### Local pipeline

| Metric                             | Type      | Meaning                                                                                                                                                          |
| ---------------------------------- | --------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `gonzo_decode_seconds_total`       | counter   | Time spent decoding and checksumming (yEnc), summed over workers. Decoding never blocks, so this is CPU time; divide its rate by the core count for utilisation. |
| `gonzo_write_queue_depth`          | gauge     | Decoded articles waiting for a file write.                                                                                                                       |
| `gonzo_write_backlog_bytes`        | gauge     | Decoded bytes held between decode and write.                                                                                                                     |
| `gonzo_write_backlog_peak_bytes`   | gauge     | Highest backlog since start.                                                                                                                                     |
| `gonzo_memory_budget_bytes`        | gauge     | Download memory budget.                                                                                                                                          |
| `gonzo_memory_budget_automatic`    | gauge     | 1 when the memory budget is sized automatically, 0 when `memory_budget` fixes it.                                                                                |
| `gonzo_memory_budget_max_bytes`    | gauge     | Largest budget the automatic sizing may pick (its share of the memory limit); the fixed budget when fixed.                                                       |
| `gonzo_memory_budget_wanted_bytes` | gauge     | Memory the requests in flight call for (connections x pipeline depth x article size); 0 when fixed.                                                              |
| `gonzo_memory_limit_bytes`         | gauge     | Memory limit the automatic budget follows (cgroup `memory.max`, else physical memory); 0 when unknown.                                                           |
| `gonzo_memory_in_use_bytes`        | gauge     | Part of the budget held by articles in flight or buffered.                                                                                                       |
| `gonzo_active_downloads`           | gauge     | Jobs downloading.                                                                                                                                                |
| `gonzo_storage_write_seconds`      | histogram | Latency of one article write into its file.                                                                                                                      |
| `gonzo_checkpoint_commit_seconds`  | histogram | Latency of one progress checkpoint (file sync, one fsync per file or one `syncfs` for 16 or more files, and database commit).                                    |

A growing write backlog with a high `gonzo_storage_write_seconds` points at
storage; a high decode rate with an empty backlog points at the network.

### Process and container

| Metric                                                                | Type    | Meaning                                                                     |
| --------------------------------------------------------------------- | ------- | --------------------------------------------------------------------------- |
| `gonzo_process_cpu_seconds_total{mode}`                               | counter | CPU time of the Gonzo process (`user`, `system`), from `getrusage`.         |
| `gonzo_process_children_cpu_seconds_total{mode}`                      | counter | CPU time of repair and extract workers, running ones included (Linux).      |
| `gonzo_process_resident_memory_bytes`                                 | gauge   | Resident set size (`/proc/self/statm`; peak RSS where that does not exist). |
| `gonzo_process_start_time_seconds`                                    | gauge   | Start time.                                                                 |
| `gonzo_go_memory_bytes`, `gonzo_go_heap_bytes`, `gonzo_go_goroutines` | gauge   | Go runtime figures.                                                         |
| `gonzo_cpu_cores`                                                     | gauge   | `GOMAXPROCS`.                                                               |
| `gonzo_cgroup_present`                                                | gauge   | 1 when cgroup v2 container figures follow, else 0.                          |
| `gonzo_cgroup_memory_current_bytes`                                   | gauge   | `memory.current` of the container's cgroup.                                 |
| `gonzo_cgroup_memory_max_bytes`                                       | gauge   | `memory.max`; absent when unlimited.                                        |
| `gonzo_cgroup_cpu_usage_seconds_total`                                | counter | `cpu.stat` `usage_usec`: the whole container, workers included.             |
| `gonzo_cgroup_cpu_throttled_seconds_total`                            | counter | `cpu.stat` `throttled_usec`: time held back by the CPU quota.               |
| `gonzo_cgroup_cpu_limit_cores`                                        | gauge   | `cpu.max` quota in cores; absent when unlimited.                            |

The worker figure is the CPU time of the workers that have ended plus what the
running ones (and the processes in their group) have used so far, read from
`/proc/<pid>/stat` at each scrape, so a long extract shows its load while it
runs. The counter does not decrease when a worker ends. It counts only the
workers Gonzo started, not other child processes. Outside Linux (a macOS dev
build) there is no live source: a running worker counts 0 until it exits, then
its whole CPU time is added at once.

The cgroup figures are read from `/sys/fs/cgroup` when `cgroup.controllers`
exists there (cgroup v2, which is what a container normally sees). On hosts
without it the process figures remain and `gonzo_cgroup_present` is 0.

### Post-processing

| Metric                                 | Type      | Meaning                                                                                   |
| -------------------------------------- | --------- | ----------------------------------------------------------------------------------------- |
| `gonzo_stage_duration_seconds{stage}`  | histogram | Duration of one stage attempt: `verify`, `repair`, `extract`, `finalize`.                 |
| `gonzo_stage_runs_total{stage,result}` | counter   | Attempts by `ok` / `failed`.                                                              |
| `gonzo_job_total_seconds`              | histogram | Job creation to completion (queue wait, download and post-processing).                    |
| `gonzo_worker_active{kind}`            | gauge     | Worker subprocesses running (`repair`, `extract`).                                        |
| `gonzo_workers_live`                   | gauge     | Worker processes running now, counted as processes: one that outlived its job shows here. |
| `gonzo_worker_limit{kind}`             | gauge     | Configured concurrency (0 = unlimited).                                                   |
| `gonzo_worker_runs_total{kind,result}` | counter   | Finished worker tasks.                                                                    |
| `gonzo_worker_seconds_total{kind}`     | counter   | Wall time of finished worker tasks.                                                       |

### API and live updates

| Metric                                       | Type      | Meaning                                                                                                             |
| -------------------------------------------- | --------- | ------------------------------------------------------------------------------------------------------------------- |
| `gonzo_http_request_duration_seconds{class}` | histogram | Response time by route class: `native_api`, `sabnzbd_api`, `health`, `metrics`, `ui` (event streams are not timed). |
| `gonzo_event_batches_total`                  | counter   | Event batches flushed to SSE clients.                                                                               |
| `gonzo_event_clients`                        | gauge     | Connected event-stream clients.                                                                                     |
| `gonzo_event_flush_delay_seconds`            | histogram | How long the oldest update of a batch waited for the flush: the freshness of live updates.                          |

## JSON snapshot

`GET /api/v1/metrics` returns `{"summary": {...}, "families": [...]}`.
`families` is the registry in a generic shape (`name`, `help`, `type`,
`samples[]` with `labels`, `value` and, for histograms, `histogram` with
per-bucket `counts`, `bounds`, `sum`, `count`), so `/metrics` and the JSON
agree by construction. `summary` is what the Diagnostics view draws: rates
over the last sampling interval (decoded and network bytes per second, per
server throughput, CPU percentages), current gauges and histogram means.
Percentile fields (`*_p95_*`) are bucket upper bounds, so they are
estimates that never understate. The keys are listed in
`web/src/diagnostics/types.ts`.

## Series for charts

`GET /api/v1/metrics/series?window=1h&step=60s` serves the last day of the
snapshot's numbers for the charts of the Dashboard, Servers and Diagnostics
views: network and decoded bytes per second, active connections, process CPU
percent, the CPU percent of the repair and extract workers, resident memory
and the write backlog. `?server=<id>` returns that
server's network and decoded bytes per second, connections and mean request
latency instead.

The sampler's two-second samples are averaged into 10-second slots (tier 0,
8640 slots, 24 hours). When a minute is complete, its six slots are averaged
into one tier-1 slot (10080 slots, 7 days); when ten minutes are complete,
their ten tier-1 slots are averaged into one tier-2 slot (4464 slots,
31 days). The rollups are computed in memory from the finer tier as soon as
their slot is complete (the first one after an upgrade backfills from what
the finer tier holds). Every channel is a mean in every tier (rates, gauges,
CPU, memory, backlog, latency): a peak is not kept, so a month shows the level
of each ten-minute stretch. A slot with no sample is a gap and is skipped by
the mean, never counted as zero. The rings are allocated once, so a sample
allocates nothing (`BenchmarkSeriesSample`).

`window` is at most 31 days (744h). The finest tier that covers the window
answers: 10-second slots up to 24h, 1-minute slots up to 7 days, 10-minute
slots up to 31 days. `step` is rounded up to a multiple of that tier's slot
(default about window/120), and `sample_interval_seconds` names the slot width
used. The columns are parallel arrays; a stretch without samples is `null`,
not zero.

Memory: a scope holds 8640 + 10080 + 4464 = 23184 slots of float32 per
channel. The global scope has 9 channels (208,656 slots x 4 bytes, about
835 KB) and each server 6 channels (about 557 KB). A server's rings are
dropped when the server is deleted.

#### Downloaded bytes

Next to the rates, every slot carries two byte counters per scope, `decoded`
and `network`. They are summed from each sample (rate x the sample's interval),
not rebuilt from an averaged rate, and rolled up as sums, so the volume of a
range is exact up to the float32 of a slot: a one-hour, 7-day and 30-day total
agree for the same bytes. `/api/v1/metrics/series` returns `decoded_bytes`,
`network_bytes` (the bytes of each step) and `decoded_bytes_total`,
`network_bytes_total` (over the window). Decoded bytes are what was actually
downloaded (the article data after decoding); network bytes are what crossed
the wire. `GET /api/v1/metrics/series/servers?window=&step=` returns the same
per server (and the global figures to compare), which feeds the "Downloaded per
server" view of the Dashboard and the Usenet tab of Sources. A gap (Gonzo was not
running) counts as zero bytes. The Statistics view's daily totals come from
their own tables and are unchanged. The debrid cache hit rate (GONZBD-325) is
one more of them: each cache check made for a torrent meant for a debrid account
is a row in `stats_debrid_cache` (time, account, `cached`, `not_cached` or
`unknown`), shown as `cache_hits`, `cache_checks` and `cache_rate` of
`GET /api/v1/stats/protocols`; unknown answers are left out of the rate, and a
statistics reset and the 13-month retention delete the rows. The Dashboard picks the step of the bars by
range: 1 minute for 1h, 5 minutes for 6h, 15 minutes for 24h, 1 hour for 7d,
1 day for 30d.

`GET /api/v1/metrics/series/protocols?window=&step=` splits the speed and the
bytes by protocol, the source kind of the jobs (GONZBD-223): per protocol the
network and decoded bytes per second and the exact byte counters of each step,
with the totals. `nzb` is the sum of the Usenet servers; the web file downloader
(`http`, GONZBD-224), the remote file downloader (`remote`, GONZBD-226) and the
torrent downloader (`torrent`, GONZBD-228) add
their own entry to the sampler's digest (`protocols`), from
`gonzo_protocol_bytes_total`, and their own history, kept in the same tiers
under the scopes `p:http`, `p:remote` and `p:torrent`. The downloader of any other
kind will do the same. The
global figures (the headline speed, the throughput series, its peak, average and
downloaded totals, and the persisted history) are the sum over every protocol: a
run of torrents alone moves them. "Network" is what was received, from the
Usenet servers and from every other downloader. "Decoded" is the payload written
to files: for Usenet the article data after yEnc decoding, for every other
protocol the bytes received (their framing is not counted), so network and
decoded are equal there. The split above shows each protocol's share.

The long-term statistics count what torrents uploaded (GONZBD-323): the growth of
`gonzo_protocol_upload_bytes_total`, per day, as `uploaded_bytes` of
`GET /api/v1/stats/protocols` (row `torrent`) and `GET /api/v1/stats/summary`. The
same row has `avg_ratio`, the mean ratio of the torrents that stopped seeding in the
range, taken from the ratio each keeps in the history (uploaded over the size of
its selected files). A seed without a recorded ratio is left out of the mean. The same row has
`goal_met_count` (seeds that ended on the ratio or time limit) and `avg_seed_seconds`
(the mean time the seeds that ended in the range really seeded, without the time they
were held or Gonzo was stopped; GONZBD-324). A
statistics reset clears these counts with the others.

`GET /api/v1/stats/summary` also counts the jobs a PAR2 repair saved (GONZBD-326):
`repairs_saved` and `repaired_bytes`, once per job and on the day it finished; see
[the API](api.md).

The history survives a restart or an upgrade. Once a minute, and once more
when Gonzo stops, the main process writes the finished slots of every tier
(the 10-second slots to `series_slots`, the rollups to `series_rollups`, one
row per tier, scope and slot, the channels as float32) in one transaction that
does not wait for the write-ahead log, and deletes the rows that left their
tier's window (24 hours, 7 days, 31 days) in the same transaction. At startup,
before the sampler runs, every tier is loaded back. The time the process was
down is a gap (`null`, drawn as a break in the chart), never interpolated. A
power failure can lose the last minute. A scope holds at most 23184 rows: 36
bytes of values for the global scope and 24 per server, so five servers are
about 139,000 rows and, with the keys, roughly 8 MB. A deleted server's rows
are removed with it (a database trigger on both tables). The write is 6 slot
rows and 1 rollup row per scope a minute, so the history adds no per-article
or per-sample database work. The Statistics view reads its own tables and was
never memory-only; the per-job server speed chart is saved with the job's
checkpoint totals; the three-minute live strip on the Diagnostics page is the
pushed samples kept by the browser and starts again with the page.

The charts refetch at a pace that fits the range (every 10 seconds up to 1h,
30 seconds up to 6h, a minute beyond), at once when the tab becomes visible or
the window gets focus (a hidden tab's timers are throttled), and for ranges up
to 6h the newest point follows the two-second digest of the event stream
between fetches; the next fetch replaces it.

The server stats (`GET /api/v1/servers/{id}/stats`) also carry
`latency_p95_ms` (bucket upper bound of the pool's request latency),
`bytes_today` (since local midnight, persisted), `missing_rate`
(missing / (ok + missing)) and `recovered_articles` (articles another server
reported missing that this one delivered).

## Likely limit and support bundle

`GET /api/v1/diagnostics/verdict?window=5m` names the stage that most likely
limits the download rate now: `provider`, `decode`, `disk`, `memory` or
`unknown`. It reads the series of the window, the latest digest and the
engine's buffer counters, and applies the rules documented at the top of
`internal/diagnose/verdict.go` (a score from 0 to 1 per stage from linear
ramps; the top score names the cause when it is at least 0.4; the confidence
drops when the runner-up is close or the window is short). The response lists
the evidence numbers the rules read. It generates no load; the benchmark does.

The response can also carry `findings`: specific observations with what to do
about them. `budget_limited` appears when the budget is automatic and at its ceiling, the
buffers are at least 90 % full and the connections are below 85 % of their
ceilings: the buffers, not the network, hold the downloads back. The ceiling is
a quarter of the memory limit. The finding gives the figures and suggests
raising the container's limit or setting `memory_budget`. The Diagnostics pipeline
card shows whether the budget is automatic or fixed and why it has its size.

`GET /api/v1/diagnostics/bundle` streams a zip for a bug report: the
configuration without secrets, the recent log lines (the last 500, each cut at
2 KiB), the metrics digest and the series (the last hour and the last day), the
verdict, the last benchmark report, build information, the database schema
version and the server list without credentials. Credentials, API keys and
secret URL parameters are removed from every file: by `internal/redact`, by
field name in the JSON files and by searching for the configured secret values
themselves.

## Speed tests per protocol

The Diagnostics screen can measure one protocol on request: a Usenet server, a web address you type, or a remote
source (`POST /api/v1/speedtests`, GONZBD-349; see [Speed tests](usage.md#speed-tests)). A test is a
measurement, not traffic: its bytes are not counted in `/metrics`, the statistics, the quotas or the speed graph,
and nothing is written to disk. The last result of each is kept in memory (it is gone after a restart) and shown
on the Diagnostics screen with the speed in the user's unit.

## Diagnostic benchmark

The Diagnostics view starts the diagnostic benchmark
(`POST /api/v1/diagnostics/benchmark`) and shows its report from
`GET /api/v1/diagnostics/benchmark`: the verdict, its confidence and
uncertainty, and the evidence rows it rests on. If the routes are not part of
the build the panel says so. The benchmark itself and its report format are
described with `internal/diagnose`.

The command-line harness (`gonzod bench`) is separate from it. Its report splits the wall time
into the download (until the last article is written and the final checkpoint taken) and the
finalize-and-publish stage, adds on Linux the time of a `syncfs` of the data volume (the durable
time is the wall time plus that), and prints the engine's file-write and checkpoint counts and
summed seconds, which tell a run limited by the disk from one limited by the network.

`gonzod bench -dirty-bytes N` sets the unrecorded-data bound at which the writers of the run wait
(0, the default, derives it from the memory the file system may hold dirty; a negative value keeps
the fixed 640 MiB of earlier versions) and the JSON report (`-json`) has the worker-seconds the writers were held (`ThrottleSeconds`),
so the two can be compared on one binary.

## Not measured

- Comparative figures against SABnzbd or NZBGet are out of scope here; see
  GONZBD-97. Nothing in this document is a speed claim.
- `gonzo_network_bytes_total` counts article bodies after dot-unstuffing, not
  raw socket bytes (command lines and status lines are excluded). The bench
  harness's `Network MB/s` is socket bytes from the server's side and is a
  little higher.
