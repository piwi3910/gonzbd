# Benchmark results

This is a reference page. It quotes the main comparative benchmark set kept in
the repository: gonzbd, SABnzbd and NZBGet on one TrueNAS SCALE server, with
the same corpus, provider settings, connection allowance, storage and
container limits. Every figure on this page is a median copied from the
published [report](benchmarks/README.md), which holds the minimum and maximum
of every run, the settings given to each client, the post-processing split and
the method. Nothing here is measured anywhere else.

## The set

Benchmarks run only on this server, so the figures are comparable from one
release to the next. The main set is
[`results/2026-12-22-amd64-zfs-hdd-main-2b7092e/`](https://github.com/piwi3910/gonzbd/tree/main/docs/benchmarks/results/2026-12-22-amd64-zfs-hdd-main-2b7092e)
(report: [benchmarks/README.md](benchmarks/README.md)). It was measured at
unreleased main commit `2b7092e`, which is gonzbd 0.16.0 plus the
post-processing tail fixes of PR #307 and the batching writer of PR #308, so
these figures are not those of a released version. The set before it, on the
same server and storage at 0.16.0 (commit `11bbe69`), is
[`results/2026-12-21-amd64-zfs-hdd-v0.16/`](https://github.com/piwi3910/gonzbd/tree/main/docs/benchmarks/results/2026-12-21-amd64-zfs-hdd-v0.16)
(report: [benchmarks/zfs-v0.16.md](benchmarks/zfs-v0.16.md)), the one before it,
at 0.15.0 (commit `1c560b6`), is
[`results/2026-12-20-amd64-zfs-hdd-v0.15/`](https://github.com/piwi3910/gonzbd/tree/main/docs/benchmarks/results/2026-12-20-amd64-zfs-hdd-v0.15)
(report: [benchmarks/zfs-v0.15.md](benchmarks/zfs-v0.15.md)), the one before that,
at 0.14.0 (commit `f53e3e2`), is
[`results/2026-12-19-amd64-zfs-hdd-v0.14/`](https://github.com/piwi3910/gonzbd/tree/main/docs/benchmarks/results/2026-12-19-amd64-zfs-hdd-v0.14)
(report: [benchmarks/zfs-v0.14.md](benchmarks/zfs-v0.14.md)), the one before that,
at 0.11.0 (commit `893bbea`), is
[`results/2026-12-16-amd64-zfs-hdd-v0.11/`](https://github.com/piwi3910/gonzbd/tree/main/docs/benchmarks/results/2026-12-16-amd64-zfs-hdd-v0.11)
(report: [benchmarks/zfs-v0.11.md](benchmarks/zfs-v0.11.md)), and the first, at
commit `62a2580`, is
[`results/2026-12-16-amd64-zfs-hdd/`](https://github.com/piwi3910/gonzbd/tree/main/docs/benchmarks/results/2026-12-16-amd64-zfs-hdd)
(report: [benchmarks/real-storage.md](benchmarks/real-storage.md)).

Earlier sets were measured on a different host (an 8-core arm64 board with
eMMC) with the data directories on a tmpfs. They are kept as history in
[benchmarks/arm64-emmc-history.md](benchmarks/arm64-emmc-history.md), are not
comparable with the figures below and are no longer quoted as current.

## Conditions

Read these before the numbers. Every figure below holds only under them.

- **Provider and corpus: synthetic.** The provider is a synthetic NNTP server
  (`internal/nntptest`) in a container on the same machine, not real Usenet
  providers: no TLS, no real network latency (except the scenarios that add
  it), no provider throttling and no retention effects. The corpora are
  generated from a fixed seed; archives are stored (not compressed) RAR5, zip
  and 7z sets, and plain files are random blocks.
- **Hardware.** An amd64 server (Intel Xeon W-1250, 12 logical cores, 126 GiB
  RAM) running Docker 27.5.1, with the data directories on a ZFS dataset on a
  RAIDZ2 pool of twelve 7200 rpm hard disks. The provider, the clients, the
  meter and the verifier all ran on it, and the server was not idle (the
  1-minute load average at the start of a run was between 4.4 and 23.1 on 12
  logical cores, with a median of the per-run maximum of 8.7, about as busy as
  during the 0.16.0 set but with higher peaks). The
  slow-storage scenario is not in the set, because its throttle works on a
  block device.
- **Durable time.** The time to get the data onto the disk is part of what is
  measured, so read the durable time (the time the client reports done plus a
  `sync -f` of the data volume) and not the time the client reports.
- **Client versions.** gonzbd built from the `Dockerfile` at commit `2b7092e`,
  SABnzbd 5.1.3 (linuxserver.io image `5.1.3-ls285`) and NZBGet 26.3
  (linuxserver.io image `v26.3-ls275`).
- **Settings.** The same provider entries, 20 connections per entry, the same
  container limits (4 CPUs and 2048 MiB, except the constrained scenario with
  1 CPU and 512 MiB) and equivalent post-processing (PAR2 repair, unpack,
  direct unpack, deobfuscation and cleanup on) for every client. gonzbd ran
  with adaptive tuning on and the product defaults. Everything else is the
  product default, with no per-client tuning.
- **Repetitions and spread.** Three runs per client and scenario, alternating
  the order of the clients. The spread on this server is large: gonzbd's
  SABnzbd's healthy runs went from 5.8 to 13.9 s and its one-large-file runs
  from 7.6 to 18.0 s in this set. A difference between two
  medians is only a result when the ranges of the three runs do not overlap;
  the ranges are in the tables. Every run's output was verified byte for byte
  against the corpus, except NZBGet's zip runs, which it cannot unpack
  (its log says "Nothing to unpack" and the .zip is published unextracted).
- **What the numbers do not say.** They describe how the three programs
  behaved on these corpora on this machine. They cannot be turned into a
  statement about real-world download speed, other hardware, real providers or
  differently tuned clients.

## Durable time, by scenario

Source: [benchmarks/README.md](benchmarks/README.md), gonzbd at commit
`2b7092e`. Median durable seconds, with the minimum and maximum of the three
runs in brackets. NZBGet 26.3 cannot unpack zip, so its three zip runs failed
and have no time.

| Scenario                                           | gonzbd           | SABnzbd          | NZBGet              |
| -------------------------------------------------- | ---------------- | ---------------- | ------------------- |
| Healthy download, no repair (10 files, 2 GiB)      | 7.7 (6.9-8.2)    | 6.2 (5.8-13.9)   | 14.8 (13.9-19.9)    |
| One large file (4 GiB)                             | 8.0 (7.8-12.8)   | 8.4 (7.6-18.0)   | 12.7 (10.5-13.8)    |
| Many small files (2000 files, 256 MiB)             | 1.5 (1.2-1.7)    | 3.6 (3.6-4.0)    | 108.2 (99.7-117.8)  |
| Missing articles, fallback server (1 GiB)          | 5.8 (5.0-6.1)    | 4.0 (3.1-5.9)    | 9.7 (7.6-10.9)      |
| PAR2 repair (512 MiB)                              | 3.6 (3.0-4.3)    | 4.2 (3.8-5.1)    | 9.7 (7.3-10.6)      |
| RAR extraction (512 MiB)                           | 5.1 (4.5-5.2)    | 5.8 (5.7-8.3)    | 9.6 (6.8-17.1)      |
| Obfuscated RAR extraction (512 MiB)                | 4.7 (4.0-8.0)    | 7.2 (6.1-7.9)    | 11.3 (8.8-11.9)     |
| PAR2 verify, intact release                        | 4.9 (4.8-6.7)    | 3.3 (3.3-3.6)    | 10.0 (9.9-11.8)     |
| PAR2 repair, heavy damage (6% of articles missing) | 8.7 (8.3-8.7)    | 8.6 (8.6-8.9)    | 17.8 (14.0-23.4)    |
| ZIP extraction                                     | 6.9 (5.8-7.7)    | 5.3 (4.6-6.8)    | failed              |
| 7z extraction                                      | 6.4 (6.3-7.8)    | 4.9 (4.5-6.8)    | 13.7 (12.8-15.9)    |
| Two providers (2 GiB)                              | 7.2 (6.9-11.9)   | 6.8 (6.4-7.3)    | 13.8 (11.5-17.7)    |
| High latency (80 ms per response, 512 MiB)         | 2.8 (2.4-3.7)    | 7.1 (6.4-8.0)    | 10.3 (10.3-10.8)    |
| Constrained container (1 CPU, 512 MiB, 1 GiB)      | 6.3 (5.2-6.8)    | 5.1 (3.2-5.7)    | 11.0 (10.6-11.0)    |
| Download while post-processing (1.25 GiB)          | 9.4 (7.1-11.5)   | 6.7 (4.5-8.7)    | 12.4 (11.5-12.8)    |
| Large queue with restarts (60 jobs, 4 restarts)    | 24.3 (23.2-24.5) | 31.4 (23.3-32.5) | 142.0 (136.3-151.6) |

By durable time gonzbd has the lowest median in seven of the 16 scenarios
(high latency, one large file, many small files, obfuscated RAR, PAR2 repair,
large queue with restarts and RAR extraction), and in three of them (high
latency, many small files and RAR extraction) its three runs are faster than
the three of both other clients. In the other four its range overlaps
SABnzbd's, so those are ties. SABnzbd has the lowest median in the other nine
(7z extraction, download while post-processing, constrained, healthy,
missing-fallback, two providers, PAR2 repair with heavy damage, PAR2 verify and
ZIP extraction), in eight of them with overlapping ranges, and NZBGet in none,
as the [report](benchmarks/README.md#results-by-scenario) shows scenario by
scenario. SABnzbd's own medians were lower than in the 0.16.0 set in nine of 16
scenarios and higher in seven (healthy 10.7 s then, 6.2 s now), so a ranking
drawn from either day would say more about the day than about the programs.

## Where gonzbd is behind

Against SABnzbd, gonzbd is slower beyond the spread in one scenario, PAR2
verify, 4.9 s against 3.3 s ([report](benchmarks/README.md#results-by-scenario)).
In the other twelve scenarios the ranges overlap, which makes them ties, with
gonzbd's median higher than SABnzbd's in eight: download while post-processing
(9.4 s against 6.7 s), ZIP extraction (6.9 s against 5.3 s), missing articles
with a fallback server (5.8 s against 4.0 s), the constrained container (6.3 s
against 5.1 s), the healthy download (7.7 s against 6.2 s), 7z extraction (6.4 s
against 4.9 s), two providers (7.2 s against 6.8 s) and PAR2 repair with heavy
damage (8.7 s against 8.6 s). Against NZBGet gonzbd is slower beyond the spread
in no scenario, and its median is higher in none (see the
[per-scenario tables](benchmarks/README.md#results-by-scenario)).

**Receive phase and data on disk.** gonzbd's receive phase is longer than
SABnzbd's in six scenarios, among them the ones that move a lot of data: one
large file 5.9 s against 5.0 s for SABnzbd and 8.4 s for NZBGet (8.4 s for
gonzbd in the 0.16.0 set), PAR2 repair with heavy damage 1.8 s against 1.4 s
and the large queue with restarts 24.0 s against 0.8 s for SABnzbd (33.3 s for
gonzbd in the 0.16.0 set); in the healthy download it is shorter, 2.4 s against
2.6 s ([report](benchmarks/README.md#results-by-scenario)). gonzbd writes the
data while it receives it, so the disks set the pace. SABnzbd holds what it
receives in its article cache and writes it afterwards, so it reports done
before the data is on disk: the median time between its report and the data
being on disk is 3.6 s in the healthy download, 4.3 s with two providers and
2.6 s with one large file, against 0.7 s, 0.5 s and 0.1 s for gonzbd. This is
why the durable time is the one to compare, and why the SABnzbd wall times in
the [report](benchmarks/README.md#results-by-scenario) look so much shorter.

## Change since the earlier set

Same server and storage, gonzbd 0.16.0 against main at `2b7092e`, median
durable seconds ([report](benchmarks/README.md#observations)). The changes
since 0.16.0 that touch this path make the attempt record of a stage that ran
ahead of the final checkpoint a lazy commit, sync the output directories while
the destination record commits, let the extract worker report the files it
fsynced so that publishing does not fsync them again, and share database
commits between jobs in one batching writer (see
[Defaults in the benchmark](#defaults-in-the-benchmark)); the benchmark does
not isolate them, so the table shows what changed, not why. SABnzbd and NZBGet
medians moved between the two sets with no change in the clients (SABnzbd
healthy 10.7 s then, 6.2 s now; NZBGet obfuscated RAR 7.6 s then, 11.3 s now),
so only the rows marked as beyond the spread count as a change in gonzbd.

| Scenario                                           | gonzbd, 0.16.0 | gonzbd, main 2b7092e | Change | Beyond the spread |
| -------------------------------------------------- | -------------- | -------------------- | ------ | ----------------- |
| Healthy download, no repair (10 files, 2 GiB)      | 9.8            | 7.7                  | -2.1   | yes               |
| One large file (4 GiB)                             | 12.5           | 8.0                  | -4.5   | no                |
| Many small files (2000 files, 256 MiB)             | 2.2            | 1.5                  | -0.7   | no                |
| Missing articles, fallback server (1 GiB)          | 5.3            | 5.8                  | +0.5   | no                |
| PAR2 repair (512 MiB)                              | 4.4            | 3.6                  | -0.8   | no                |
| RAR extraction (512 MiB)                           | 4.3            | 5.1                  | +0.8   | no                |
| Obfuscated RAR extraction (512 MiB)                | 4.4            | 4.7                  | +0.3   | no                |
| PAR2 verify, intact release                        | 9.6            | 4.9                  | -4.7   | yes               |
| PAR2 repair, heavy damage (6% of articles missing) | 8.0            | 8.7                  | +0.7   | no                |
| ZIP extraction                                     | 6.4            | 6.9                  | +0.5   | no                |
| 7z extraction                                      | 7.3            | 6.4                  | -0.9   | no                |
| Two providers (2 GiB)                              | 7.9            | 7.2                  | -0.8   | no                |
| High latency (80 ms per response, 512 MiB)         | 2.7            | 2.8                  | +0.1   | no                |
| Constrained container (1 CPU, 512 MiB, 1 GiB)      | 5.7            | 6.3                  | +0.6   | no                |
| Download while post-processing (1.25 GiB)          | 6.8            | 9.4                  | +2.6   | no                |
| Large queue with restarts (60 jobs, 4 restarts)    | 33.8           | 24.3                 | -9.5   | yes               |

gonzbd was faster beyond the spread in three scenarios and slower in none
([report](benchmarks/README.md#observations)).
The large queue with restarts (33.8 to 24.3 s, all three runs faster than the
fastest earlier run) is the clear improvement, and it fits the batching writer,
which was written because the 60-job queue was serialised on the database's
log fsync. The healthy download and PAR2 verify are not gains from the code
changes: in the 0.16.0 set they were slower beyond the spread than in the
0.15.0 set (6.7 to 9.8 s and 4.6 to 9.6 s), and the PAR2 verify figure was
reported as a regression. Profiling did not reproduce it: five interleaved
pairs of PAR2 verify with 0.15.0 and 0.16.0 on this server had durable medians
of 7.8 s and 6.7 s, and the host was busier during the 0.16.0 benchmark than
during the 0.15.0 one, so the 9.6 s was an artefact of a loaded day and not a
regression. In this set both are back at the 0.15.0 level (PAR2 verify 4.9 s
against 4.6 s, healthy 7.7 s against 6.7 s, overlapping ranges). In the other
13 scenarios the ranges overlap, so no change is demonstrated: the median is
lower in five (one large file, many small files, PAR2 repair, 7z extraction and
two providers) and higher in eight (download while post-processing, ZIP
extraction, missing-fallback, the constrained container, obfuscated RAR, RAR
extraction, PAR2 repair with heavy damage and high latency, the last by 0.1 s).
The one large file median fell from 12.5 to 8.0 s, but its earlier and later
ranges overlap between 9.4 and 12.8 s, so that is not demonstrated either.
SABnzbd's median was lower than in the 0.16.0 set in nine of 16 scenarios, in
four of them beyond the spread.

## Resources

CPU time, peak memory and API latency per scenario are in the
[report](benchmarks/README.md#results-by-scenario). In this set gonzbd's peak
anonymous memory was 29 to 58 MiB in every scenario, against 74 to 746 MiB for
SABnzbd and 5 to 22 MiB for NZBGet. Its CPU time was below NZBGet's in all 15
scenarios NZBGet completed and below SABnzbd's in 11 of 16 (higher in three, by
at most 0.3 s, and level in two). Its API p95 was the lowest of the three in 14
of 16 scenarios; SABnzbd's was lower in many small files and obfuscated RAR.

## Defaults in the benchmark

The settings table of the [report](benchmarks/README.md#settings-parity) lists
what each client was given. gonzbd ran with the product defaults: a server
added without a pipeline depth gets depth 8 (`DefaultPipelineDepth` in
`internal/servers/model.go`), a server starts at its configured connection
ceiling and the tuner trims a count the goodput does not need, and the setting
`max_active_jobs` defaults to 1 (`internal/settings/activejobs.go`). Download
progress is saved at the first of 5 seconds, 64 MiB of data completed since the
last flush, or 2000 completed segments (`internal/engine/engine.go`), and a
checkpoint of sixteen or more files uses one `syncfs` of the download file
system. A periodic checkpoint is one database commit that does not wait for the
write-ahead log (the data fsync before it is the durability point), so on a
disk where every fsync is a log commit the checkpoint loop makes one fewer
sync per flush than before, and the writers it holds back wait for less. The
final checkpoint, the move into finalizing, the finalize stage's records, the
removal of the checkpoint rows and the periodic saves of the usage and server
counters commit the same way, so a job's tail waits for the log twice (the
destination record before the publication, and the completion) instead of
once for each of those commits.

PAR2 repair multiplies every source slice into all recovery buffers. The
kernels work on a transformed layout, so the repair keeps the recovery buffers
in that layout for the whole chunk and transforms each source slice once
(`internal/par2/repair.go`, `runRangePrepared`), instead of once for every
recovery buffer it is multiplied into. The repaired bytes are
identical (`TestPreparedRepairMatchesPlain`) and `BenchmarkRepair` has a
`best-plain` case for the old way. Publishing no longer fsyncs a download file
that a checkpoint fsynced and nothing touched since, and the post-processing
pipeline reads before it closes interrupted attempts (it writes only when there
is one), which saves a database commit per stage.

Post-processing no longer waits for the final data fsync of the download:
verify, repair and extract start when the last article is written and run while
the files are fsynced, and the job's state and attempt rows are written once the
checkpoint committed. On the NAS profile of v0.15.0 that wait was 4.5 to 8.7 s
for a PAR2 job. The price is the window described in Durability as implemented
in the [architecture](architecture.md): a power loss in it makes the job start
over from its previous checkpoint (nothing ahead of the gate is recorded or
published), where before it resumed after the fsync.

The stage entries (verifying, repairing, extracting) and the attempt records
of the post-processing stages commit the same way, so a post-processed job's
way to its publication waits for the log for the destination record and the
completion only, not once for each of the 6 to 11 stage commits (one for each
entry, two for each attempt) that sat on that path before; a failed attempt
is still recorded with a synchronous commit.

Writers wait for a checkpoint only once the job's unrecorded data reaches a
bound derived from the memory the file system may hold dirty (two fifths of
`zfs_dirty_data_max` on ZFS, half of `vm.dirty_ratio` of the container's
memory on a page-cache file system, 640 MiB to 4 GiB; `internal/engine/dirty.go`),
so a slow disk does not hold them back while it catches up with the fsyncs. The
price is a larger crash window: a crash can re-download the segments up to that
bound (up to 1.6 GiB on a ZFS pool with the default `zfs_dirty_data_max` of
4 GiB, against 640 MiB before). `gonzbd bench -dirty-bytes N` sets the bound
for a benchmark run (0 derives it, a negative value keeps the old fixed
640 MiB), which is how the two behaviours are compared on one binary.

## Reproducing

The harness is `test/compare` (Docker is required). Set `GONZBD_COMPARE=1`
and run `go test ./test/compare -run '^TestCompare$' -count=1 -v -timeout 230m`;
the variables `GONZBD_COMPARE_SCENARIOS` and `GONZBD_COMPARE_RUNS` select
scenarios and runs. `go run ./test/compare/cmd/report` regenerates the full
report from the raw files. The method, the corpus and the caveats are in the
[full report](benchmarks/README.md#method).

## The buffer budget

The budget for decoded article data is sized automatically unless
`memory_budget` fixes it ([Configuration](configuration.md#memory-budget)).
It matters for throughput in one way: the connection tuner counts connections
times pipeline depth against the budget at 1 MiB a slot, so a budget smaller
than the requests in flight caps how many connections open. On a TrueNAS
container with a 4 GiB limit, 55 connections at pipeline depth 8 (440 requests)
filled the former fixed 256 MiB budget while the network sat at half its
capacity and disk and decode were idle. At 256 slots and depth 8 the tuner may
open 32 connections, not 55. The in-use figure also counted articles that workers had claimed but that still waited for a request slot; it now counts requests in flight only, so the figure Diagnostics shows is what the automatic budget and its finding read.

The automatic budget removes that cap as far as the memory limit allows:

- it is the requests in flight times the typical article size with headroom, at
  least 256 MiB and at most a quarter of the memory limit (cgroup `memory.max`
  or `memory.limit_in_bytes`, else the physical memory);
- it grows and shrinks in bounded steps and never below what the buffers hold;
- when it sits at its ceiling while the buffers are full and the connections
  are not, Diagnostics reports the buffers as the limit and suggests a higher
  container memory limit or a fixed `memory_budget`.

Set a fixed value when the container can spare more than a quarter of its
limit, or when you want a budget that does not follow the servers. This
page makes no claim about the speed a larger budget gives; that needs the
benchmark set above on the same hardware.
