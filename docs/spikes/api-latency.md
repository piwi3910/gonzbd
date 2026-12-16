# SABnzbd API latency during a download (GONZBD-119)

> **Historical record.** This page records an investigation as it stood when it
> was written. The code, defaults and numbers may have changed since; it is kept
> as the evidence behind a decision and is not updated. For current behaviour see
> [Architecture](../architecture.md) and [Configuration](../configuration.md); for
> current benchmark results see [Benchmark results](../performance.md).

## Question

In the comparison harness (`test/compare`) gonzbd's median API latency is
1.9-2.6 ms (p95 3-6 ms) against 1.1-1.3 ms for NZBGet. The harness polls
`mode=history&limit=100000` every 100 ms and `mode=queue` every tenth time.
Idle, a queue call costs about 0.1 ms server-side. Where does the time go
while a job downloads, and what is the largest cost we can remove?

## Method

In-process, no network: the sabapi test harness (real SQLite store with the
production pragmas, real `job.Repo`, `apikeys.Repo`, `settings.Store`,
`StoreHistory`) with 3 downloading jobs that report live progress, N finished
jobs with a published output path and the usual 6-row transition history, and
a goroutine that commits a checkpoint-sized write transaction (a 4 KiB
`download_files` bitmap upsert) every ~2 ms, as the engine does. Requests go
straight to the handler (`httptest`), so the numbers are the server-side cost of
the handler without TCP or the access-log middleware. p50 and p95 are per call,
reported by the benchmarks as `p50-us` and `p95-us`.

Hardware: Apple M5 Max (arm64, macOS), Go 1.27, cgo SQLite. This is not the lab
ARM node. Absolute numbers on that node are several times higher; the
proportions and the scaling with history size are what carry over.

```
go test -run xxx -bench 'SAB' -benchtime 2s ./internal/sabapi
go test -run xxx -bench RequestLogging ./internal/httpserver
```

CPU profiles (`-cpuprofile`) were taken for both calls.

## Where the time goes

**Queue** (50 finished + 3 downloading jobs): 26 us p50. The profile is almost
all SQLite: the API key check (two `SELECT` calls, 28%), `job.Repo.List` (31%),
`Count` (13%), the global-pause setting. JSON encoding and the progress lookup
are noise. The checkpoint writer does not slow reads (WAL, separate read pool).
Nothing here is worth caching: it is 0.03 ms.

**History** is the cost. `historyList` made two extra queries per listed job:
`Jobs.History` (a `Get` plus a transitions query, to compute download and
post-processing times) and `History.OutputPath` for completed ones. The harness
asks for `limit=100000`, so every finished job in the database is listed on every
100 ms poll, and the cost grows with each job the run completes: about 19 us per
job, 3 queries each.

| finished jobs | p50     | p95      | allocs/op |
| ------------- | ------- | -------- | --------- |
| 50            | 925 us  | 1137 us  | 11023     |
| 500           | 9244 us | 10156 us | 108382    |

On the lab node the same per-job work is several times slower, which is
consistent with a 1-3 ms median and a long tail once history has grown.

**Request logging.** The access log line costs about 10.7 us per request with
the production redacting handler (text or JSON, discarded writer; 11.9 us with
logging against 1.2 us with INFO disabled, 120 allocations against 40). The
write to stderr is extra and not measured there.

Measured after the history change, in Docker (Docker Desktop, Apple M5 Max,
the image built from main at c2c02b1, an idle instance, 2800 keep-alive GETs
after 200 warm-up), the line written to the container's log pipe is a large
share of a poll:

| call           | log level `info` p50 / p95 | `warn` p50 / p95 |
| -------------- | -------------------------- | ---------------- |
| `mode=queue`   | 281 / 433 us               | 187 / 287 us     |
| `mode=history` | 241 / 306 us               | 178 / 312 us     |

So successful routine polls (health probes, read-only SABnzbd modes without a
`name` action, GETs of the JSON API) are now logged at debug; changes, errors
and requests slower than one second stay at info
(`httpserver.requestLevel`, `TestRoutinePollsLogAtDebug`). The same Docker
measurement with the change, at the default level, alternating two runs per
image: `mode=queue` p50 256-257 us before and 184-185 us after, `mode=history`
245-249 us before and 169 us after. The arr
integration suite runs gonzbd at debug, since its mode counts come from the
request log.

## Changes

1. `history`: transitions and output paths for the whole page are fetched with
   one `IN (...)` query per 500 jobs (`job.Repo.HistoryBatch`,
   `StoreHistory.OutputPaths`) instead of three queries per job. A `Jobs` or
   `History` without the batch methods keeps the per-job path.
2. `history`: the slots of a page are encoded once and cached per query
   parameters (start, limit, failed_only, category, search), keyed by a
   fingerprint of the job set (`StoreHistory.Version`: highest `job_history.seq`
   plus the job count). Every transition (and so every new job) appends a
   `job_history` row and deleting a job lowers the count, so the page is rebuilt on
   the next call after any change that could alter it. The fingerprint is read
   before the page is built, so a change racing the build only makes the entry
   stale-early, never stale. The paused flag and version are not cached.
   Without `Version` nothing is cached. At most 16 pages are kept; a
   fingerprint change drops them all.

Not changed: the API key lookup (the SAB importer and its rollback write
`api_keys` with raw SQL, so a cache could keep accepting a replaced key) and the
queue path (0.03 ms).

## Results

`BenchmarkSABQueueDuringDownload` (unchanged code path): 26 us p50, 33 us p95,
298 allocs/op, before and after.

`BenchmarkSABHistoryDuringDownload`:

| finished jobs | before p50 / p95 | batched queries only | batched + cached page |
| ------------- | ---------------- | -------------------- | --------------------- |
| 50            | 925 / 1137 us    | 293 / 466 us         | 24 / 32 us            |
| 500           | 9244 / 10156 us  | 3084 / 3509 us       | 153 / 260 us          |

Allocations per call at 500 jobs: 108382, 62355, 117. The remaining 153 us at
500 jobs is mostly writing the roughly 250 KB body, which the encoder validates
again because the cached slots are a `json.RawMessage`.

Correctness: `TestHistoryCacheFollowsChanges` checks that a new job, a failed
job, and a history delete show on the very next call, and the existing sabapi
tests (Sonarr/Radarr field checks, paging, filters, deletion) pass unchanged.
The JSON shape is the same; only the work behind it changed.

## Not verified

The lab node was not available, so the effect on the harness's recorded
median and p95 is unmeasured. Re-running the comparison is the check.
