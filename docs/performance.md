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
[`results/2026-12-21-amd64-zfs-hdd-v0.16/`](https://github.com/piwi3910/gonzbd/tree/main/docs/benchmarks/results/2026-12-21-amd64-zfs-hdd-v0.16)
(report: [benchmarks/README.md](benchmarks/README.md)), measured at gonzbd
0.16.0 (commit `11bbe69`). The set before it, on the same server and storage at
0.15.0 (commit `1c560b6`), is
[`results/2026-12-20-amd64-zfs-hdd-v0.15/`](https://github.com/piwi3910/gonzbd/tree/main/docs/benchmarks/results/2026-12-20-amd64-zfs-hdd-v0.15)
(report: [benchmarks/zfs-v0.15.md](benchmarks/zfs-v0.15.md)), the one before it,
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
  1-minute load average at the start of a run was between 4.0 and 14.5 on 12
  logical cores, busier than during the 0.15.0 set). The
  slow-storage scenario is not in the set, because its throttle works on a
  block device.
- **Durable time.** The time to get the data onto the disk is part of what is
  measured, so read the durable time (the time the client reports done plus a
  `sync -f` of the data volume) and not the time the client reports.
- **Client versions.** gonzbd built from the `Dockerfile` at commit `11bbe69`,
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
  healthy runs went from 9.3 to 17.8 s and SABnzbd's queue-restarts runs from
  14.8 to 29.9 s in this set. A difference between two
  medians is only a result when the ranges of the three runs do not overlap;
  the ranges are in the tables. Every run's output was verified byte for byte
  against the corpus, except NZBGet's zip runs, which it cannot unpack. One
  NZBGet run of many small files stalled and failed, so its median there is
  over two runs.
- **What the numbers do not say.** They describe how the three programs
  behaved on these corpora on this machine. They cannot be turned into a
  statement about real-world download speed, other hardware, real providers or
  differently tuned clients.

## Durable time, by scenario

Source: [benchmarks/README.md](benchmarks/README.md), gonzbd at commit
`11bbe69`. Median durable seconds, with the minimum and maximum of the three
runs in brackets. NZBGet 26.3 cannot unpack zip, so its three zip runs failed
and have no time; its many small files median is over two runs, because the
third stalled and failed.

| Scenario                                           |           gonzbd |          SABnzbd |                        NZBGet |
| -------------------------------------------------- | ---------------: | ---------------: | ----------------------------: |
| Healthy download, no repair (10 files, 2 GiB)      |   9.8 (9.3-17.8) |  10.7 (6.4-11.0) |              13.2 (12.4-16.5) |
| One large file (4 GiB)                             |  12.5 (9.4-13.9) |  10.3 (9.7-14.1) |              13.0 (11.1-15.2) |
| Many small files (2000 files, 256 MiB)             |    2.2 (1.5-2.5) |    4.1 (4.0-4.3) | 146.2 (119.5-172.9, two runs) |
| Missing articles, fallback server (1 GiB)          |    5.3 (4.7-5.4) |    4.7 (3.7-4.9) |                 6.8 (6.7-7.8) |
| PAR2 repair (512 MiB)                              |    4.4 (4.3-8.1) |    4.6 (3.6-5.3) |               11.2 (6.8-12.6) |
| RAR extraction (512 MiB)                           |    4.3 (3.4-5.5) |    5.2 (4.8-5.5) |                 7.1 (6.8-7.4) |
| Obfuscated RAR extraction (512 MiB)                |    4.4 (4.4-4.6) |    5.5 (4.4-5.8) |                 7.6 (7.0-7.7) |
| PAR2 verify, intact release                        |   9.6 (7.3-10.1) |    4.0 (3.9-4.2) |               12.5 (6.6-13.8) |
| PAR2 repair, heavy damage (6% of articles missing) |    8.0 (7.9-8.8) |    9.6 (9.1-9.7) |              14.7 (14.0-17.6) |
| ZIP extraction                                     |    6.4 (6.1-6.8) |    4.9 (4.8-5.8) |                        failed |
| 7z extraction                                      |    7.3 (7.0-8.1) |    3.6 (3.4-4.5) |              12.1 (12.0-15.5) |
| Two providers (2 GiB)                              |   7.9 (7.2-10.0) |    8.0 (7.8-8.6) |              13.1 (12.8-14.3) |
| High latency (80 ms per response, 512 MiB)         |    2.7 (2.2-3.3) |    6.8 (6.7-7.1) |              10.7 (10.4-10.8) |
| Constrained container (1 CPU, 512 MiB, 1 GiB)      |    5.7 (5.5-6.0) |    4.6 (4.6-5.2) |              12.1 (10.8-13.0) |
| Download while post-processing (1.25 GiB)          |   6.8 (6.5-10.1) |    7.6 (6.7-8.2) |              10.8 (10.6-13.4) |
| Large queue with restarts (60 jobs, 4 restarts)    | 33.8 (33.1-37.2) | 28.8 (14.8-29.9) |           148.7 (146.4-149.3) |

By durable time gonzbd has the lowest median in nine of the 16 scenarios
(concurrent, healthy, high-latency, many-small, multi-provider, obfuscated RAR,
PAR2 repair, PAR2 repair with heavy damage and RAR extraction), and in three of
them (high latency, many small files and PAR2 repair with heavy damage) its
three runs are faster than the three of both other clients. In the other six
its range overlaps SABnzbd's, so those are ties. SABnzbd has the lowest median
in the other seven (7z extraction, constrained, one large file,
missing-fallback, PAR2 verify, large queue with restarts and ZIP extraction)
and NZBGet in none, as the
[report](benchmarks/README.md#results-by-scenario) shows scenario by scenario.
SABnzbd's own medians were higher than in the 0.15.0 set in 12 of 16 scenarios
(healthy 5.0 s then, 10.7 s now), so this run was measured on a slower day for
it, and a ranking drawn from it would say more about the day than about the
programs.

## Where gonzbd is behind

Against SABnzbd, gonzbd is slower beyond the spread in five scenarios
([report](benchmarks/README.md#results-by-scenario)):

| Scenario                  | gonzbd durable s | SABnzbd durable s |
| ------------------------- | ---------------: | ----------------: |
| 7z extraction             |              7.3 |               3.6 |
| Constrained container     |              5.7 |               4.6 |
| PAR2 verify               |              9.6 |               4.0 |
| ZIP extraction            |              6.4 |               4.9 |
| Large queue with restarts |             33.8 |              28.8 |

PAR2 verify is also a regression from 0.15.0 (4.6 s then, 9.6 s now, all three
runs slower than the slowest earlier run); it is being investigated. In the
other eight scenarios the ranges overlap, with gonzbd's median higher than
SABnzbd's in one large file (12.5 s against 10.3 s) and missing articles with a
fallback server (5.3 s against 4.7 s) and lower in the other six. Against NZBGet
gonzbd is slower beyond the spread in no scenario, and its median is higher in
none (see the [per-scenario tables](benchmarks/README.md#results-by-scenario)).

**Receive phase and data on disk.** gonzbd's receive phase is longer than
SABnzbd's in the scenarios that move a lot of data: one large file 8.4 s
against 4.7 s for SABnzbd and 7.8 s for NZBGet (6.3 s for gonzbd in the 0.15.0
set), the healthy download 3.1 s against 2.6 s (1.9 s in the 0.15.0 set) and the
large queue with restarts 33.3 s against 0.7 s for SABnzbd
([report](benchmarks/README.md#results-by-scenario)). gonzbd writes the data
while it receives it, so the disks set the pace. SABnzbd holds what it
receives in its article cache and writes it afterwards, so it reports done
before the data is on disk: the median time between its report and the data
being on disk is 3.7 s in the healthy download, 4.4 s with two providers and
5.1 s with one large file, against 0.5 s, 0.4 s and 0.4 s for gonzbd. This is
why the durable time is the one to compare, and why the SABnzbd wall times in
the [report](benchmarks/README.md#results-by-scenario) look so much shorter.

## Change since the earlier set

Same server and storage, gonzbd 0.15.0 against 0.16.0, median durable
seconds ([report](benchmarks/README.md#observations)). The 0.16.0 changes that
touch this path start verify, repair and extract when the last article is
written instead of after the final fsync, commit the stage records without
waiting for the log, transform the PAR2 repair sources once and skip a second
fsync of an unchanged file at publication (see
[Defaults in the benchmark](#defaults-in-the-benchmark)); the benchmark does
not isolate them, so the table shows what changed, not why. SABnzbd and NZBGet
medians moved by as much between the two sets with no change in the clients
(SABnzbd healthy 5.0 s then, 10.7 s now; NZBGet 7z extraction 8.1 s then, 12.1 s
now), so only the rows marked as beyond the spread count as a change in
gonzbd.

| Scenario                                           | gonzbd, 0.15.0 | gonzbd, 0.16.0 | Change | Beyond the spread |
| -------------------------------------------------- | -------------: | -------------: | -----: | ----------------- |
| Healthy download, no repair (10 files, 2 GiB)      |            6.7 |            9.8 |   +3.0 | yes               |
| One large file (4 GiB)                             |            8.3 |           12.5 |   +4.2 | no                |
| Many small files (2000 files, 256 MiB)             |            1.6 |            2.2 |   +0.6 | no                |
| Missing articles, fallback server (1 GiB)          |            5.3 |            5.3 |    0.0 | no                |
| PAR2 repair (512 MiB)                              |            3.6 |            4.4 |   +0.8 | no                |
| RAR extraction (512 MiB)                           |            3.7 |            4.3 |   +0.6 | no                |
| Obfuscated RAR extraction (512 MiB)                |            4.8 |            4.4 |   -0.4 | no                |
| PAR2 verify, intact release                        |            4.6 |            9.6 |   +4.9 | yes               |
| PAR2 repair, heavy damage (6% of articles missing) |           11.3 |            8.0 |   -3.3 | yes               |
| ZIP extraction                                     |            5.9 |            6.4 |   +0.5 | no                |
| 7z extraction                                      |            6.6 |            7.3 |   +0.7 | no                |
| Two providers (2 GiB)                              |            8.1 |            7.9 |   -0.2 | no                |
| High latency (80 ms per response, 512 MiB)         |            3.8 |            2.7 |   -1.1 | no                |
| Constrained container (1 CPU, 512 MiB, 1 GiB)      |            6.6 |            5.7 |   -0.9 | no                |
| Download while post-processing (1.25 GiB)          |            8.6 |            6.8 |   -1.8 | no                |
| Large queue with restarts (60 jobs, 4 restarts)    |           31.3 |           33.8 |   +2.4 | no                |

In the [report](benchmarks/README.md#observations), gonzbd was faster beyond the
spread in PAR2 repair with heavy damage and slower beyond the spread in two
scenarios, the healthy download (6.7 to 9.8 s) and PAR2 verify (4.6 to 9.6 s);
the PAR2 verify regression is being investigated and no cause is claimed. In
the others the ranges overlap, so no change is demonstrated: the median is lower
in five (download while post-processing, constrained container, high latency,
two providers and obfuscated RAR), level in one (missing-fallback, 5.3 s) and
higher in seven (7z extraction, one large file, many small files, PAR2 repair,
large queue with restarts, RAR extraction and ZIP extraction). The one large
file median rose from 8.3 to 12.5 s with the ranges overlapping by 0.2 s.
SABnzbd's median was higher than in the 0.15.0 set in 12 of 16 scenarios, in
six of them beyond the spread.

## Resources

CPU time, peak memory and API latency per scenario are in the
[report](benchmarks/README.md#results-by-scenario). In this set gonzbd's peak
anonymous memory was 30 to 57 MiB in every scenario, against 74 to 746 MiB for
SABnzbd and 5 to 22 MiB for NZBGet. Its CPU time was below NZBGet's in all 15
scenarios NZBGet completed and below SABnzbd's in 12 of 16 (higher in four, by
at most 0.2 s). Its API p95 was the lowest of the three in 14 of 16 scenarios;
SABnzbd's was lower in high latency and in the large queue with restarts.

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
