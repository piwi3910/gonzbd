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
[`results/2026-12-19-amd64-zfs-hdd-v0.14/`](https://github.com/piwi3910/gonzbd/tree/main/docs/benchmarks/results/2026-12-19-amd64-zfs-hdd-v0.14)
(report: [benchmarks/README.md](benchmarks/README.md)), measured at gonzbd
0.14.0 (commit `f53e3e2`). The set before it, on the same server and storage at
0.11.0 (commit `893bbea`), is
[`results/2026-12-16-amd64-zfs-hdd-v0.11/`](https://github.com/piwi3910/gonzbd/tree/main/docs/benchmarks/results/2026-12-16-amd64-zfs-hdd-v0.11)
(report: [benchmarks/zfs-v0.11.md](benchmarks/zfs-v0.11.md)), and the one before
that, at commit `62a2580`, is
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
  1-minute load average at the start of a run was between 4.6 and 19.1 on 12
  logical cores, busier than during the 0.11.0 set). The
  slow-storage scenario is not in the set, because its throttle works on a
  block device.
- **Durable time.** The time to get the data onto the disk is part of what is
  measured, so read the durable time (the time the client reports done plus a
  `sync -f` of the data volume) and not the time the client reports.
- **Client versions.** gonzbd built from the `Dockerfile` at commit `f53e3e2`,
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
  healthy runs went from 7.4 to 14.8 s and SABnzbd's queue-restarts runs from
  7.5 to 33.1 s in this set. A difference between two
  medians is only a result when the ranges of the three runs do not overlap;
  the ranges are in the tables. Every run's output was verified byte for byte
  against the corpus, except NZBGet's zip runs, which it cannot unpack.
- **What the numbers do not say.** They describe how the three programs
  behaved on these corpora on this machine. They cannot be turned into a
  statement about real-world download speed, other hardware, real providers or
  differently tuned clients.

## Durable time, by scenario

Source: [benchmarks/README.md](benchmarks/README.md), gonzbd at commit
`f53e3e2`. Median durable seconds, with the minimum and maximum of the three
runs in brackets. NZBGet 26.3 cannot unpack zip, so its three zip runs failed
and have no time.

| Scenario                                           |           gonzbd |         SABnzbd |              NZBGet |
| -------------------------------------------------- | ---------------: | --------------: | ------------------: |
| Healthy download, no repair (10 files, 2 GiB)      |  12.5 (7.4-14.8) |   5.6 (4.4-7.2) |    13.9 (12.4-14.1) |
| One large file (4 GiB)                             | 17.0 (12.5-18.0) | 11.3 (8.9-14.2) |    16.6 (16.2-19.5) |
| Many small files (2000 files, 256 MiB)             |    2.0 (1.8-2.5) |   4.2 (3.9-4.7) | 105.0 (101.5-117.5) |
| Missing articles, fallback server (1 GiB)          |    6.7 (5.5-7.5) |   4.8 (4.3-5.6) |       7.3 (6.5-8.0) |
| PAR2 repair (512 MiB)                              |    4.2 (3.9-5.4) |   4.1 (4.0-5.2) |      8.3 (7.9-10.4) |
| RAR extraction (512 MiB)                           |    4.2 (4.2-4.8) |  7.7 (7.2-10.5) |       8.2 (7.1-8.4) |
| Obfuscated RAR extraction (512 MiB)                |    4.6 (3.2-5.0) |   6.6 (5.2-7.2) |     12.0 (9.0-12.4) |
| PAR2 verify, intact release                        |    6.9 (5.6-8.3) |   3.7 (2.9-8.4) |     11.8 (8.8-12.2) |
| PAR2 repair, heavy damage (6% of articles missing) | 13.8 (10.2-15.1) |   9.4 (9.4-9.4) |    17.3 (16.1-18.4) |
| ZIP extraction                                     |   9.6 (5.7-15.1) |   4.8 (4.2-5.5) |              failed |
| 7z extraction                                      |  10.6 (6.3-15.7) |   4.1 (3.7-7.2) |     16.6 (9.2-17.8) |
| Two providers (2 GiB)                              | 18.2 (14.5-19.7) | 11.3 (7.7-14.7) |    15.4 (12.6-16.4) |
| High latency (80 ms per response, 512 MiB)         |    3.0 (2.8-3.8) |   7.9 (7.5-8.2) |    12.9 (10.7-14.0) |
| Constrained container (1 CPU, 512 MiB, 1 GiB)      |   7.7 (6.3-11.4) |  7.3 (6.2-13.5) |    12.9 (10.7-15.4) |
| Download while post-processing (1.25 GiB)          | 11.6 (11.4-11.7) |  9.4 (7.5-10.7) |    14.7 (10.6-14.8) |
| Large queue with restarts (60 jobs, 4 restarts)    | 34.8 (33.8-37.5) | 18.1 (7.5-33.1) | 143.9 (135.9-147.0) |

By durable time gonzbd has the lowest median in four of the 16 scenarios
(high-latency, many-small, obfuscated RAR and RAR extraction), and in all four
its three runs are faster than the three of both other clients. SABnzbd has the
lowest median in the other twelve and NZBGet in none, as the
[report](benchmarks/README.md#results-by-scenario) shows scenario by scenario.

## Where gonzbd is behind

Against SABnzbd, gonzbd is slower beyond the spread in five scenarios
([report](benchmarks/README.md#results-by-scenario)):

| Scenario                       | gonzbd durable s | SABnzbd durable s |
| ------------------------------ | ---------------: | ----------------: |
| Healthy download               |             12.5 |               5.6 |
| Download while post-processing |             11.6 |               9.4 |
| PAR2 repair, heavy damage      |             13.8 |               9.4 |
| ZIP extraction                 |              9.6 |               4.8 |
| Large queue with restarts      |             34.8 |              18.1 |

In the other seven scenarios the ranges overlap, with gonzbd's median higher
than SABnzbd's in 7z extraction, one large file, two providers, PAR2 verify,
missing-fallback, the constrained container and PAR2 repair. Against NZBGet
gonzbd is slower beyond the spread in no scenario, and its median is higher
only in one large file (17.0 s against 16.6 s, overlapping ranges; see the
[per-scenario tables](benchmarks/README.md#results-by-scenario)).

**Receive phase and data on disk.** gonzbd's receive phase is longer than
SABnzbd's in the scenarios that move a lot of data: in the healthy download
gonzbd took 6.9 s to receive the data against 2.5 s for SABnzbd and 10.0 s for
NZBGet, and in the large queue with restarts 33.9 s against 0.7 s for SABnzbd
([report](benchmarks/README.md#results-by-scenario)). gonzbd writes the data
while it receives it, so the disks set the pace. SABnzbd holds what it
receives in its article cache and writes it afterwards, so it reports done
before the data is on disk: the median time between its report and the
data being on disk is 3.1 s in the healthy download and 4.9 s with two
providers (6.4 s with one large file), against 0.1 s for gonzbd in all three. This is why the durable time is
the one to compare, and why the SABnzbd wall times in the
[report](benchmarks/README.md#results-by-scenario) look so much shorter.

## Change since the earlier set

Same server and storage, gonzbd 0.11.0 against 0.14.0, median durable
seconds ([report](benchmarks/README.md#observations)).
SABnzbd and NZBGet medians moved by as much between the two sets with no
change in the clients (SABnzbd 7z extraction 13.4 s then, 4.1 s now; two
providers 19.0 s then, 11.3 s now), so only the rows marked as beyond the
spread count as a change in gonzbd.

| Scenario                                           | gonzbd, 0.11.0 | gonzbd, 0.14.0 | Change | Beyond the spread |
| -------------------------------------------------- | -------------: | -------------: | -----: | ----------------- |
| Healthy download, no repair (10 files, 2 GiB)      |           11.8 |           12.5 |   +0.7 | no                |
| One large file (4 GiB)                             |           19.8 |           17.0 |   -2.7 | yes               |
| Many small files (2000 files, 256 MiB)             |            3.6 |            2.0 |   -1.6 | no                |
| Missing articles, fallback server (1 GiB)          |            8.4 |            6.7 |   -1.8 | no                |
| PAR2 repair (512 MiB)                              |            5.5 |            4.2 |   -1.4 | no                |
| RAR extraction (512 MiB)                           |           11.6 |            4.2 |   -7.4 | yes               |
| Obfuscated RAR extraction (512 MiB)                |           12.8 |            4.6 |   -8.2 | yes               |
| PAR2 verify, intact release                        |           11.6 |            6.9 |   -4.7 | yes               |
| PAR2 repair, heavy damage (6% of articles missing) |           12.9 |           13.8 |   +0.9 | no                |
| ZIP extraction                                     |           15.0 |            9.6 |   -5.5 | no                |
| 7z extraction                                      |           16.1 |           10.6 |   -5.5 | no                |
| Two providers (2 GiB)                              |           24.0 |           18.2 |   -5.8 | yes               |
| High latency (80 ms per response, 512 MiB)         |            3.0 |            3.0 |   +0.0 | no                |
| Constrained container (1 CPU, 512 MiB, 1 GiB)      |           14.8 |            7.7 |   -7.1 | no                |
| Download while post-processing (1.25 GiB)          |           11.7 |           11.6 |   -0.1 | no                |
| Large queue with restarts (60 jobs, 4 restarts)    |           40.3 |           34.8 |   -5.5 | no                |

In the [report](benchmarks/README.md#observations), gonzbd was faster beyond the
spread in one large file, two providers, obfuscated RAR, PAR2 verify and RAR
extraction, and slower beyond the spread in no scenario. In the others the
ranges overlap, so no change is demonstrated: the median is lower in seven
(7z extraction, constrained container, many small files, missing-fallback, PAR2
repair, large queue with restarts and ZIP extraction), flat in two (download
while post-processing, high latency) and higher in two (healthy download, 11.8
to 12.5 s, and PAR2 repair with heavy damage, 12.9 to 13.8 s).

## Resources

CPU time, peak memory and API latency per scenario are in the
[report](benchmarks/README.md#results-by-scenario). In this set gonzbd's peak
anonymous memory was 32 to 73 MiB in every scenario, against 74 to 789 MiB for
SABnzbd and 5 to 22 MiB for NZBGet. Its CPU time was below NZBGet's in 14 of the
15 scenarios NZBGet completed and below SABnzbd's in 14 of 16 (higher in PAR2
verify and ZIP extraction, by 0.2 s and 0.1 s). Its API p95 was the lowest of
the three in 14 of 16 scenarios; SABnzbd's was lower in high latency and in
the large queue with restarts.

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
