# Benchmark harness, hardware, corpus and targets

> **Historical record.** This page records an investigation as it stood when it
> was written. The code, defaults and numbers may have changed since; it is kept
> as the evidence behind a decision and is not updated. For current behaviour see
> [Architecture](../architecture.md) and [Configuration](../configuration.md); for
> current benchmark results see [Benchmark results](../performance.md).

Spike for GONZBD-39 (benchmark command and baseline) and GONZBD-38
(hardware, corpus and numerical targets). Spec reference: section 17
(diagnostics and performance validation) and section 18 criterion 12.

> **What these numbers are.** Every figure here comes from `gonzbd bench`
> against a synthetic NNTP server (`internal/nntptest`) on loopback, on one
> developer laptop that other work was running on. They measure gonzbd's own
> decode, write and scheduling cost. They say nothing about a real provider,
> a real network, SABnzbd or NZBGet, and must not be quoted as speed claims
> (AGENTS.md, "Performance claims"). Comparative benchmarks are GONZBD-97;
> their method, raw results and report are in
> [`docs/benchmarks/`](../benchmarks/README.md).

## 1. The benchmark command

```
gonzbd bench [-scenario healthy] [-size 1GiB] [-files 10] [-servers 1] [-conns 20]
             [-depth 1] [-latency 0] [-membudget 256MiB] [-dir <tmp>] [-json]
             [-missing 0.05] [-servercap N] [-connbps N] [-articlesize N] [-seed N]
             [-jobs N] [-ckpt-interval D] [-ckpt-batch N] [-verify=true] [-inproc]
             [-recovery P] [-slicesize N] [-kernel best] [-fixtures DIR] [-keep]
```

`-scenario` picks a preset that sets the defaults of the other flags
(section 4); any flag given explicitly wins. `-dir` is the parent of the
run's working directory (SQLite store, incomplete and complete directories),
which is how a slow volume is benchmarked. The run's directory is created
fresh and removed afterwards.

What it does: starts one `nntptest` server per `-servers` entry on loopback,
builds a seeded release, creates a job in a temporary store and lets the real
`engine.Engine` download it through real `nntp.Pool`s (the same pool
construction as `gonzbd serve`), then checks the published files against the
release (SHA-256, outside the measurement).

By default the servers run in a **child process** (the same binary,
`gonzbd bench -child-server`), so the server's CPU and its corpus never
appear in gonzbd's CPU or RSS. `-inproc` serves from the same process with
the release pre-generated in memory; then peak RSS includes that corpus and
CPU includes the server's send cost. Use it only for convenience (the
`go test -bench` wrapper does).

Measured, over the download phase (job enters `downloading` until it is
`completed`; the engine's 250 ms job-pickup poll is excluded):

| Metric       | Source                                                                                                                              |
| ------------ | ----------------------------------------------------------------------------------------------------------------------------------- |
| Decoded MB/s | published payload bytes / wall time (10^6 bytes)                                                                                    |
| Network MB/s | bytes the server wrote to its sockets (`nntptest.Stats.BytesSent`), i.e. what the clients read, protocol and yEnc overhead included |
| CPU time     | `getrusage(RUSAGE_SELF)` user + sys delta of the gonzbd process                                                                     |
| Peak RSS     | `ru_maxrss` of the gonzbd process (process lifetime; macOS reports bytes, Linux KiB, the code converts)                             |
| Go heap      | `runtime.ReadMemStats` sampled every 50 ms: peak `HeapInuse`, peak `Sys`                                                            |
| Allocations  | `Mallocs` and `TotalAlloc` delta over the download phase                                                                            |
| Server side  | child process CPU and peak RSS (reported, not part of gonzbd's figures), peak simultaneous connections                              |

It prints a readable report and one Go benchmark line
(`BenchmarkHealthyDownload/size=1GiB/files=10/servers=1/conns=20/depth=1/lat=0ms/mem=256MiB-18  1  <ns/op> ns/op  <MB/s> MB/s  <net-MB/s> net-MB/s  <cpu-s/op> cpu-s/op  <peak-RSS-B> peak-RSS-B  <heap-peak-B> heap-peak-B  <mallocs/op> mallocs/op`)
that benchstat can read; `-json` prints the full result instead.

Sample, healthy scenario (hardware in section 3):

```
scenario        healthy  (1GiB, 10 file(s), 1 server(s), 20 conns x depth 1, latency 0s)
result          job completed, 2800 articles (0 missing responses, 0 failed attempts), verified=true
corpus          seed 1, NZB sha256 95a1af4c625cd996...
wall            411ms
decoded         2614.80 MB/s  (1073741824 bytes published)
network         2698.86 MB/s  (1108260519 bytes read from sockets)
cpu             0.445s user + 0.430s sys = 0.875s  (0.82 s/GB decoded)
memory          peak RSS 84.6 MiB, Go heap in use peak 64.3 MiB, Go sys peak 84.3 MiB
allocations     114194 mallocs, 54.1 MiB allocated
server process  0.61s cpu, peak RSS 81.2 MiB (not part of the figures above)
connections     20 simultaneous at the servers
host            darwin/arm64, 18 cpus, GOMAXPROCS 18
note            synthetic loopback server (internal/nntptest): measures gonzbd itself, not a provider or a network; no comparison with other downloaders
```

The corpus fingerprint is the SHA-256 of the generated NZB: equal seed and
spec give an equal fingerprint on every machine (checked by
`TestStreamedReleaseDeterministic`), so two reports are comparable only when
the fingerprints match.

## 2. Baseline and regression flagging

`procoder bench` runs `go test -bench . -benchmem -run '^$' ./...`, parses
the `ns/op` column and flags any benchmark whose `ns/op` is more than 10%
(`[bench] threshold`) above the committed `.procoder/bench/baseline.txt`;
with a regression it exits 1. `internal/bench.BenchmarkHealthyDownload`
(256 MiB, 20 connections, in-process server, no verification) puts the
healthy-download scenario into that run. Its `ns/op` is the download phase
of the **fastest iteration**: contention only ever slows a run, so the
minimum is the stable signal. It also reports `MB/s`, `net-MB/s`,
`cpu-s/op` and `peak-RSS-B`; the CPU and RSS figures include the in-process
server (use `gonzbd bench` for gonzbd-only figures).

Record and compare baselines with `GOFLAGS=-p=1`. Go runs packages in
parallel, and the first baseline saved without it recorded 404 ms/op for a
benchmark that takes about 105-125 ms when nothing else runs. This is a
property of how `procoder bench` invokes Go, not something the benchmark can
fix.

```
GOFLAGS=-p=1 procoder bench --save     # record .procoder/bench/baseline.txt
GOFLAGS=-p=1 procoder bench            # compare; exit 1 on a >10% ns/op regression
```

The baseline in the repository was saved this way on the machine of
section 3 (`# procoder bench baseline 2026-12-10 e873b11 darwin/arm64`):
`BenchmarkHealthyDownload-18  8  105278209 ns/op  2549.77 MB/s ...`. The
machine was shared with other agents (load average 4-5), and it took several
`--save` attempts to get a run that was not visibly disturbed (earlier saves
recorded 145-336 ms). A baseline taken on a loaded machine makes every later
run look better than it is, so re-save on a quiet machine.

Clean comparison against that baseline:

```
$ GOFLAGS=-p=1 procoder bench; echo exit=$?
BenchmarkHealthyDownload-18    9   96130542 ns/op  2792.41 MB/s  0.2406 cpu-s/op ...
single run on darwin/arm64 - machine-local numbers, not statistics
BenchmarkHealthyDownload-18  ns/op 105278209 -> 96130542 (-8.7%)
exit=0
```

Deliberate slowdown. A temporary local edit added
`time.Sleep(25 * time.Millisecond)` to the measured section (reverted, not
committed), which is about 24% of the baseline:

```
$ GOFLAGS=-p=1 procoder bench; echo exit=$?
BenchmarkHealthyDownload-18    7  141065625 ns/op  1902.91 MB/s  0.2678 cpu-s/op ...
single run on darwin/arm64 - machine-local numbers, not statistics
BenchmarkHealthyDownload-18  ns/op 105278209 -> 141065625 (+34.0%)  REGRESSION
exit=1
```

(The +34% is the 25 ms plus run-to-run noise, which on this shared machine
spans roughly -10% to +10%; see the variance note above.)

CI (`.github/workflows/ci.yml`): the existing `Benchmarks` step runs all Go
benchmarks, now including `BenchmarkHealthyDownload`; a second step builds
the binary and writes a `gonzbd bench -size 512MiB` summary per runner to the
job summary. Both are informational. Hosted runners are shared machines, so
CI numbers are for trend-watching only and must not gate merges until a
dedicated, repeated measurement exists (GONZBD-97).

## 3. Benchmark hardware and provider setup (GONZBD-38 criterion 1)

### Measured machine (all numbers in these documents)

|         |                                                                                                                                    |
| ------- | ---------------------------------------------------------------------------------------------------------------------------------- |
| Machine | MacBook Pro, model identifier Mac17,6                                                                                              |
| CPU     | Apple M5 Max, 18 cores (6 performance + 12 efficiency), `sysctl machdep.cpu.brand_string`, `hw.ncpu` = 18                          |
| RAM     | 48 GiB (`hw.memsize` = 51539607552)                                                                                                |
| Storage | internal Apple SSD (APPLE SSD AP2048Z, 2 TB, APFS, Apple Fabric protocol); the download directory is a temp dir on the data volume |
| Network | none involved: loopback TCP between gonzbd and the synthetic server (two processes)                                                |
| OS / Go | macOS 26.7.2 (build 25G332), darwin/arm64, Go 1.27.2, cgo (rapidyenc decoder)                                                      |
| Load    | shared: other sessions were running builds and tests on the machine (load average 4-5 during the baseline runs)                    |

Caveats that change how to read the results: writes land in the APFS page
cache, so "storage" speed here is memory-copy speed, not SSD speed; loopback
TCP has no loss, no congestion control worth the name and no bandwidth
limit; the server (a Go process generating or copying yEnc articles) shares
the CPU with the client. 2 GB/s is therefore a statement about this
machine's loopback, not about any download.

### CI runners (specification, not measured)

Per the GitHub-hosted runner specification (GitHub documentation; not
measured here, and the sizes depend on repository visibility, so confirm
against the runner docs before relying on them):

| Runner             | Architecture | vCPU / RAM / disk (public repo) | Note                                   |
| ------------------ | ------------ | ------------------------------- | -------------------------------------- |
| `ubuntu-24.04`     | amd64        | 4 / 16 GB / 14 GB SSD           | private repositories get 2 vCPU / 7 GB |
| `ubuntu-24.04-arm` | arm64        | 4 / 16 GB / 14 GB SSD           | private repositories get 2 vCPU / 7 GB |

Results from these runners are for catching order-of-magnitude regressions
and architecture-specific surprises (amd64 vs arm64 decode paths). They are
not the benchmark hardware of record.

### Provider setup

There are no real provider credentials in the project yet, so the M1
benchmarks use **synthetic provider profiles**, all implemented by
`nntptest` options and `gonzbd bench` flags:

| Profile                           | Flags                        | Models                                                                                           |
| --------------------------------- | ---------------------------- | ------------------------------------------------------------------------------------------------ |
| Ideal                             | `-latency 0`                 | Local decode, storage and scheduling cost only (this is the baseline)                            |
| Metro                             | `-latency 20ms`              | A nearby provider; where pipeline depth starts to matter                                         |
| Transatlantic                     | `-latency 80ms`              | A distant provider (the `high-latency` scenario)                                                 |
| Per-connection cap                | `-connbps 4000000`           | A provider that limits each connection (about 3 MB/s measured per connection with 20 ms latency) |
| Connection cap                    | `-servercap 40`              | A provider account with a connection allowance; connections beyond it get `502`                  |
| Lossy primary + complete fallback | `-servers 2 -missing 0.05`   | 5% of articles missing on the primary, found on the second server                                |
| Slow storage                      | `-dir <path on slow volume>` | Not synthetic: the user supplies the volume                                                      |

What a real-provider run needs later (GONZBD-97): one or more provider
accounts with a known connection allowance and the account's actual limits
documented (connections, speed, quota); a fixed, retained corpus of releases
on that provider (articles age out, so corpus must be re-posted or refreshed
and its retention noted); the same account, connection allowance, storage and
network path for gonzbd, SABnzbd and NZBGet; repeated runs at different times
of day, because provider and network variance exceeds the 10% regression
threshold; and credentials supplied through the environment, never committed
or logged.

## 4. Corpus for every section 17 scenario (GONZBD-38 criterion 2)

A corpus is a seeded `nntptest` release spec. The same seed and spec
reproduce byte-identical payloads, NZB and article ids on any machine, and
`gonzbd bench` prints the NZB fingerprint so a run can prove which corpus it
used. Payloads are random data built from 16 seeded blocks (a
`StreamedRelease`), which keeps the serving side cheap and lets multi-GB
releases be served without holding them; this is deliberate and is not
suitable for correctness tests (those use `GenerateRelease`).

| Section 17 scenario                                                     | M1 harness          | Command                                                                   | Corpus (seed 1)                                                                                                                                                                                 |
| ----------------------------------------------------------------------- | ------------------- | ------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Healthy download, no repair                                             | runs now            | `gonzbd bench`                                                            | 10 files, 1 GiB, 2800 articles of 384000 B, fingerprint `95a1af4c625cd996`                                                                                                                      |
| Many small files                                                        | runs now            | `gonzbd bench -scenario many-small`                                       | 2000 files, 256 MiB (128 KiB each, one article each), fingerprint `5df4fc80dc40d831`                                                                                                            |
| Few huge files                                                          | runs now            | `gonzbd bench -scenario few-huge`                                         | 2 files, 2 GiB, 5594 articles, fingerprint `e49f340a81ef3df9`                                                                                                                                   |
| Missing articles, alternate-server fallback                             | runs now            | `gonzbd bench -scenario missing-fallback`                                 | the healthy corpus; primary answers 430 for 5% of articles (chosen by a hash of the message-id, so the same articles every run), second server is complete and marked fallback                  |
| High latency                                                            | runs now            | `gonzbd bench -scenario high-latency`                                     | the healthy corpus, 80 ms server latency, pipeline depth 4                                                                                                                                      |
| Multiple providers                                                      | runs now (partly)   | `gonzbd bench -servers 2`                                                 | N servers each with the full corpus; no per-provider differences yet (needs real providers)                                                                                                     |
| Slow storage / fast storage                                             | runs now            | `gonzbd bench -dir /mnt/slow`                                             | healthy corpus, store and download on the given volume; constrained containers: run under `docker run --cpus --memory`                                                                          |
| Large queues and repeated restarts                                      | partly              | `-jobs N` exists, but the harness submits one job and has no restart loop | needs a multi-job driver (GONZBD-97)                                                                                                                                                            |
| Missing articles needing PAR2 repair                                    | runs now (direct)   | `gonzbd bench -scenario par2-repair`                                      | 8 files, 256 MiB, 256 KiB slices, 4 recovery volumes of `3 x missing + 2` percent recovery; `-missing` (default 5%) of the data articles answer 430, no fallback (`docs/spikes/par2-repair.md`) |
| RAR sets                                                                | runs now (direct)   | `gonzbd bench -scenario rar`                                              | `-files` (20) copies of the rar5 multi-volume fixture (3 volumes each, `testdata/archives`), tiny: extraction timing only, no throughput claim                                                  |
| Obfuscated names, large RAR sets, passworded archives                   | M2                  | rejected: needs the extraction worker                                     | a RAR set (store-only and compressed, split volumes) whose files are posted with obfuscated subjects and randomised names                                                                       |
| Repair-heavy, extraction-heavy, concurrent download and post-processing | M2                  | rejected                                                                  | combinations of the two M2 corpora, run while a second healthy job downloads                                                                                                                    |
| API response times and event freshness under load                       | not in this harness |                                                                           | measured with the API integration tests in M3/M4                                                                                                                                                |

Running `gonzbd bench -scenario obfuscated-rar` fails with a message saying
the M2 pipeline does not exist yet, rather than running a healthy download
under the wrong name.

**`par2-repair` and `rar` are "direct" scenarios.** The engine does not hand
off to PAR2 yet and fails a job whose articles are missing on every server, so
these two do not use it: the harness fetches the release over the real
`nntp.Pool` and yEnc decoder with a plain fetch-decode-write loop, then runs
the post-processing step itself. The report says so. Their download figures
are those of that loop, not of the engine, and are not comparable with the
other scenarios. The PAR2 step (parse, verify, repair with `gf16.Best`,
re-verify) runs in a fresh process (`gonzbd bench -child-repair`) so its CPU
and peak RSS are its own and are reported apart from the download; the RAR
step runs `archive.Extract` in the harness process. Extra flags:
`-recovery`, `-slicesize`, `-kernel best|reference|par2ref`, `-fixtures`,
`-keep` (keeps the run directory and a copy of the damaged set in
`damaged/`, so another tool can repair the identical set). Measurements are in
`docs/spikes/par2-repair.md`.

## 5. Measurements on the benchmark machine

All figures: this machine (section 3), synthetic loopback server in a child
process, `-membudget 256MiB` unless stated, single runs unless a count is
given. Run-to-run spread on this shared machine is roughly 10-30% for
throughput and much less for CPU time and RSS.

### Scenarios

| Scenario                                      | Runs | Decoded MB/s           | Network MB/s | CPU s (user+sys) per GB decoded | Peak RSS MiB | Notes                                           |
| --------------------------------------------- | ---- | ---------------------- | ------------ | ------------------------------- | ------------ | ----------------------------------------------- |
| healthy 1 GiB, 20 conns, depth 1              | 4    | 1851, 2677, 2554, 2615 | 1911-2763    | 0.82-0.85                       | 85-86        | first run slower (cold)                         |
| few-huge 2 GiB                                | 2    | 1907, 2537             | 1968, 2619   | 0.82, 0.87                      | 84, 80       |                                                 |
| missing-fallback 1 GiB, 2 servers, 5% missing | 2    | 2612, 2407             | 2696, 2485   | 0.82, 0.83                      | 101, 99      | 147 missing responses, all recovered, verified  |
| high-latency 1 GiB, 80 ms, depth 4            | 2    | 362, 362               | 374, 374     | 0.96, 0.98                      | 132, 127     | bound by 20 conns x depth 4 / 80 ms             |
| many-small 256 MiB, 2000 files                | 4    | 78, 30, 32, 31         | 31-81        | 4.4-5.6                         | 55           | 3.4-12 s wall; fsync-bound, see findings        |
| idle (1 MiB release)                          | 1    | n/a                    | n/a          | n/a                             | 32           | process baseline: runtime, SQLite, engine, pool |

### CPU scaling (healthy 1 GiB, `GOMAXPROCS` limits the gonzbd process only)

| GOMAXPROCS | Decoded MB/s (2 runs) | CPU s per GiB |
| ---------- | --------------------- | ------------- |
| 1          | 942, 841              | 0.59-0.63     |
| 2          | 1951, 1832            | 0.62-0.63     |
| 4          | 1690, 1831            | 0.69-0.71     |
| 8          | 2126, 1786            | 0.79-0.80     |
| 18         | 1933, 2552            | 0.89-0.90     |

One core sustains roughly 0.85-0.95 GB/s decoded here, about 1.7-1.8 GB per CPU
second (user and sys; about half the time is kernel time for socket reads and
file writes). More cores help up to about 2 and then the figure stops
improving, because the synthetic server and loopback become the limit; total
CPU per GB rises with parallelism (scheduling and GC overhead).

### Findings

1. **The memory budget does not bound memory.** Across five budgets (32 to
   512 MiB) peak RSS does not move; it follows connections x pipeline depth.
   See `docs/spikes/memory-tuning.md` section 2. Budget only matters for
   throughput, when it is smaller than slots x article size.
2. **A connection ceiling above the provider's cap fails jobs.** With the
   server capped at 40 connections and `-conns 50`, the job ended `failed`:
   "10 of 700 articles could not be fetched (errors after retries)". The
   extra connections receive `502` and the resulting errors are charged to
   articles. The pool and engine need to treat a connection-limit reply as a
   capacity signal and lower the connection count, not fail articles. This is
   a prerequisite for the tuner (GONZBD-77) and a candidate fix on its own.
3. **Many small files are fsync-bound on macOS.** 2000 files take 3.4-12 s
   against 0.4 s for the same bytes in 10 files. A standalone probe (create,
   truncate and write 2000 128 KiB files, then `f.Sync()` each) took 0.20 s
   to write and 8.4 s to sync on this machine (Go's `Sync` is `F_FULLFSYNC` on
   macOS). `engine.fileState.sync` does that for every file at every
   checkpoint, including the final one. Whether Linux behaves the same needs
   a CI measurement. Not fixed here (engine is outside this task).
4. **Checkpoint interval has no visible cost for large files.** 2 GiB, 20 ms
   latency, 20 connections x depth 2, 10 files, interval 100 ms to 30 s: wall
   3.3-3.8 s, CPU 2.0-2.9 s, no trend beyond the noise.

## 6. Proposed numerical targets (GONZBD-38 criterion 3)

The targets below are the ADR draft's content (section 7). They are
regression and acceptance thresholds for this harness on the benchmark
machine class, with margin over the measurements; they are not speed claims.

| Metric (healthy scenario, synthetic loopback) | Measured                                                                   | Proposed target                                                                                                     |
| --------------------------------------------- | -------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------- |
| Decoded throughput, 20 conns, GOMAXPROCS 18   | 1.85-2.68 GB/s                                                             | at least 1.0 GB/s                                                                                                   |
| Decoded throughput, GOMAXPROCS 1              | 0.84-0.94 GB/s                                                             | at least 0.5 GB/s                                                                                                   |
| CPU time per GB decoded                       | 0.82-0.90 s (0.59-0.63 at one core)                                        | at most 1.2 s                                                                                                       |
| Peak RSS, idle                                | 32 MiB                                                                     | at most 48 MiB                                                                                                      |
| Peak RSS, working                             | about 62 MiB + 0.8 MiB x slots (least-squares fit over the 120 sweep runs) | at most 64 MiB + 1.2 MiB x slots (so 20 x 2: 112 MiB; 50 x 4: 304 MiB); every one of the 120 sweep runs is under it |
| Allocation rate                               | 54-63 MiB allocated and about 114k mallocs per GiB                         | at most 128 MiB and 250k mallocs per GiB                                                                            |
| Regression gate                               | n/a                                                                        | any benchmark more than 10% slower than the baseline (`procoder bench`)                                             |
| High latency (80 ms, 20 x 4)                  | 362 MB/s                                                                   | at least 0.8 x (slots x article size / latency) = 0.8 x 380 MB/s                                                    |
| Missing articles, 5% on primary, fallback     | same speed as healthy                                                      | at least 0.8 x healthy decoded MB/s, zero failed articles                                                           |
| Many small files (2000 x 128 KiB)             | 30-78 MB/s                                                                 | not set: re-measure after the checkpoint fsync policy is reviewed (finding 3)                                       |

CI-runner targets are not set: they need measurement on the runners first.

Image size and UI latency targets (also left open by section 17) are out of
scope for this harness and stay open.

## ADR draft: Benchmark hardware, corpus and numerical targets

### Context

Spec section 17 leaves numerical throughput and memory targets open until a
representative hardware baseline exists, and section 18 criterion 12 requires
benchmarks that document observed performance without unsupported speed
claims. Milestone 1 has no real provider credentials and no PAR2 or
extraction pipeline. `gonzbd bench` and `BenchmarkHealthyDownload` now run
the real engine and NNTP pool against a seeded synthetic loopback server and
report decoded and network throughput, CPU time, peak RSS and allocations;
`procoder bench` stores a baseline and flags a regression above 10%. On the
benchmark machine (Apple M5 Max, 18 cores, 48 GiB, internal SSD, macOS 26.7.2,
Go 1.27.2) the healthy 1 GiB scenario decodes at 1.85-2.68 GB/s using 0.82-0.90
CPU seconds and about 85 MiB peak RSS per GiB, one core sustains about 0.9
GB/s, and memory grows with connections x pipeline depth, not with the memory
budget.

### Decision

The benchmark hardware of record for M1 is the machine above, with the
synthetic profiles of `docs/spikes/benchmarks.md` section 3 as the provider
setup; hosted `ubuntu-24.04` and `ubuntu-24.04-arm` runners are informational
only. The corpus is the seeded release specs of section 4 (seed 1), identified
by the NZB fingerprint that `gonzbd bench` prints; PAR2-repair, obfuscated and
RAR scenarios are defined now and become runnable in M2; real-provider and
comparative runs are GONZBD-97. Baselines are recorded and compared with
`GOFLAGS=-p=1 procoder bench` on a quiet machine, with a 10% `ns/op` regression
threshold. The numerical targets for the healthy scenario on the benchmark
hardware are: decoded throughput at least 1.0 GB/s (at least 0.5 GB/s with one
core), CPU at most 1.2 s per GB decoded, idle RSS at most 48 MiB, working RSS at
most 64 MiB + 1.2 MiB x (connections x pipeline depth), at most 128 MiB and 250k
allocations per GiB, the high-latency scenario at least 80% of
slots x article size / latency, and the missing-article fallback scenario at
least 80% of healthy throughput with no failed article. The many-small-files
target is deferred until the checkpoint fsync policy has been reviewed. These
are regression and acceptance thresholds for this harness, not speed claims;
any public throughput or resource statement still requires the comparative
benchmark against SABnzbd and NZBGet on shared hardware, providers and corpus.

### Consequences

- Regressions in the healthy path are visible per commit through the saved
  baseline; the baseline is machine-specific and must be re-saved when the
  benchmark machine changes or when it was recorded under load.
- The synthetic server removes provider and network variance and also every
  provider-specific behaviour (rate limits, connection caps, pipelining
  quirks); results will not transfer to real downloads and must be labelled so
  (the command prints that note).
- Random-block payloads make the corpus cheap to serve but weak as an
  integrity test; correctness stays with the generator in `GenerateRelease`
  and the engine tests.
- The M2 scenarios have definitions but no numbers; the targets table must be
  extended when they become runnable, and the CI-runner targets need a
  measurement before they can be set.
- Findings 2 and 3 of section 5 (connection-cap errors fail jobs; per-file
  fsync dominates many-file releases) are open engineering follow-ups that
  these targets do not hide.
