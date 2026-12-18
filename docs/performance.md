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
[`results/2026-12-16-amd64-zfs-hdd-v0.11/`](https://github.com/piwi3910/gonzbd/tree/main/docs/benchmarks/results/2026-12-16-amd64-zfs-hdd-v0.11)
(report: [benchmarks/README.md](benchmarks/README.md)), measured at gonzbd
0.11.0 (commit `893bbea`). The set before it, on the same server and storage at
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
  1-minute load average was between 4 and 14 on 12 logical cores). The
  slow-storage scenario is not in the set, because its throttle works on a
  block device.
- **Durable time.** The time to get the data onto the disk is part of what is
  measured, so read the durable time (the time the client reports done plus a
  `sync -f` of the data volume) and not the time the client reports.
- **Client versions.** gonzbd built from the `Dockerfile` at commit `893bbea`,
  SABnzbd 5.1.3 (linuxserver.io image `5.1.3-ls285`) and NZBGet 26.3
  (linuxserver.io image `v26.3-ls275`).
- **Settings.** The same provider entries, 20 connections per entry, the same
  container limits (4 CPUs and 2048 MiB, except the constrained scenario with
  1 CPU and 512 MiB) and equivalent post-processing (PAR2 repair, unpack,
  direct unpack, deobfuscation and cleanup on) for every client. gonzbd ran
  with adaptive tuning on and the product defaults. Everything else is the
  product default, with no per-client tuning.
- **Repetitions and spread.** Three runs per client and scenario, alternating
  the order of the clients. The spread on this server is large: SABnzbd's
  healthy runs went from 8.6 to 16.5 s in the earlier set, and gonzbd's
  concurrent runs from 10.6 to 28.8 s in this one. A difference between two
  medians is only a result when the ranges of the three runs do not overlap;
  the ranges are in the tables. Every run's output was verified byte for byte
  against the corpus, except NZBGet's zip runs, which it cannot unpack.
- **What the numbers do not say.** They describe how the three programs
  behaved on these corpora on this machine. They cannot be turned into a
  statement about real-world download speed, other hardware, real providers or
  differently tuned clients.

## Durable time, by scenario

Source: [benchmarks/README.md](benchmarks/README.md), gonzbd at commit
`893bbea`. Median durable seconds, with the minimum and maximum of the three
runs in brackets. NZBGet 26.3 cannot unpack zip, so its three zip runs failed
and have no time.

| Scenario                                           |           gonzbd |          SABnzbd |              NZBGet |
| -------------------------------------------------- | ---------------: | ---------------: | ------------------: |
| Healthy download, no repair (10 files, 2 GiB)      | 11.8 (11.0-13.8) |    6.9 (6.3-7.6) |    17.8 (16.6-19.1) |
| One large file (4 GiB)                             | 19.8 (18.9-25.2) | 14.9 (12.6-20.5) |    17.9 (15.3-21.2) |
| Many small files (2000 files, 256 MiB)             |    3.6 (2.4-3.9) |    3.8 (3.8-3.9) | 115.1 (113.4-121.7) |
| Missing articles, fallback server (1 GiB)          |   8.4 (5.5-18.5) |  10.0 (7.7-10.1) |    13.0 (11.9-13.7) |
| PAR2 repair (512 MiB)                              |    5.5 (4.1-6.3) |    4.8 (4.2-6.7) |    14.4 (10.4-17.7) |
| RAR extraction (512 MiB)                           |  11.6 (7.5-13.8) |    8.3 (7.0-9.5) |      8.5 (7.6-13.1) |
| Obfuscated RAR extraction (512 MiB)                |  12.8 (8.4-14.4) |  11.2 (7.1-12.0) |     10.7 (7.5-13.2) |
| PAR2 verify, intact release                        |  11.6 (9.0-15.1) |   8.4 (5.1-10.7) |    11.9 (10.9-12.3) |
| PAR2 repair, heavy damage (6% of articles missing) | 12.9 (12.2-16.2) | 12.9 (11.4-16.7) |    30.1 (24.2-33.6) |
| ZIP extraction                                     | 15.0 (14.8-23.9) |   7.7 (5.2-10.4) |              failed |
| 7z extraction                                      | 16.1 (12.5-17.0) |  13.4 (4.9-15.4) |    12.7 (10.3-19.0) |
| Two providers (2 GiB)                              | 24.0 (20.4-26.0) | 19.0 (15.1-26.9) |    19.3 (18.4-21.7) |
| High latency (80 ms per response, 512 MiB)         |    3.0 (2.9-5.4) |  10.2 (8.2-12.1) |    11.8 (10.6-14.1) |
| Constrained container (1 CPU, 512 MiB, 1 GiB)      | 14.8 (10.6-16.9) |    9.5 (7.1-9.7) |    14.3 (12.7-15.9) |
| Download while post-processing (1.25 GiB)          | 11.7 (10.6-28.8) | 19.5 (10.5-21.6) |     20.0 (9.9-20.7) |
| Large queue with restarts (60 jobs, 4 restarts)    | 40.3 (37.0-43.4) | 31.5 (31.1-32.0) | 147.3 (138.2-148.6) |

By durable time gonzbd has the lowest median in five of the 16 scenarios
(concurrent, high-latency, many-small, missing-fallback and PAR2 repair with
heavy damage), and only in the high-latency scenario are its three runs all
faster than the three of both other clients. SABnzbd has the lowest median in
nine and NZBGet in two (7z extraction and obfuscated RAR, with overlapping
ranges), as the [report](benchmarks/README.md#results-by-scenario) shows
scenario by scenario.

## Where gonzbd is behind

Against SABnzbd, gonzbd is slower beyond the spread in four scenarios
([report](benchmarks/README.md#results-by-scenario)):

| Scenario                  | gonzbd durable s | SABnzbd durable s |
| ------------------------- | ---------------: | ----------------: |
| Healthy download          |             11.8 |               6.9 |
| Constrained container     |             14.8 |               9.5 |
| ZIP extraction            |             15.0 |               7.7 |
| Large queue with restarts |             40.3 |              31.5 |

In the other scenarios ([report](benchmarks/README.md#results-by-scenario)) the ranges overlap, with gonzbd's median higher than
SABnzbd's in one large file, RAR extraction, PAR2 verify, two providers,
obfuscated RAR, 7z extraction and PAR2 repair, and last of the three in two
providers (24.0 s against 19.0 s for SABnzbd and 19.3 s for NZBGet). Against
NZBGet gonzbd is slower beyond the spread in no scenario.

**Receive phase and data on disk.** gonzbd's receive phase is much longer than
SABnzbd's on these disks: in the healthy download gonzbd took 9.8 s to receive
the data against 2.3 s for SABnzbd and 12.3 s for NZBGet
([report](benchmarks/README.md#results-by-scenario)). gonzbd writes the data
while it receives it, so the disks set the pace. SABnzbd holds what it
receives in its article cache and writes it afterwards, so it reports done
long before the data is on disk: the median time between its report and the
data being on disk is 4.6 s in the healthy download and 16.7 s with two
providers, against 0.1 s for gonzbd in both. This is why the durable time is
the one to compare, and why the SABnzbd wall times in the
[report](benchmarks/README.md#results-by-scenario) look so much shorter.

## Change since the earlier set

Same server and storage, gonzbd at 62a2580 against 0.11.0, median durable
seconds ([report](benchmarks/README.md#observations)).
SABnzbd and NZBGet medians moved by as much between the two sets with no
change in the clients (SABnzbd healthy 14.3 s then, 6.9 s now), so only the
rows marked as beyond the spread count as a change in gonzbd.

| Scenario                                           | gonzbd, 62a2580 | gonzbd, 0.11.0 | Change | Beyond the spread |
| -------------------------------------------------- | --------------: | -------------: | -----: | ----------------- |
| Healthy download, no repair (10 files, 2 GiB)      |            15.5 |           11.8 |   -3.7 | yes               |
| One large file (4 GiB)                             |            25.9 |           19.8 |   -6.1 | no                |
| Many small files (2000 files, 256 MiB)             |            11.1 |            3.6 |   -7.5 | yes               |
| Missing articles, fallback server (1 GiB)          |             8.3 |            8.4 |   +0.2 | no                |
| PAR2 repair (512 MiB)                              |            11.8 |            5.5 |   -6.2 | yes               |
| RAR extraction (512 MiB)                           |             7.8 |           11.6 |   +3.8 | no                |
| Obfuscated RAR extraction (512 MiB)                |             8.9 |           12.8 |   +3.8 | no                |
| PAR2 verify, intact release                        |             9.7 |           11.6 |   +1.9 | no                |
| PAR2 repair, heavy damage (6% of articles missing) |            31.5 |           12.9 |  -18.6 | yes               |
| ZIP extraction                                     |            29.5 |           15.0 |  -14.5 | yes               |
| 7z extraction                                      |            21.2 |           16.1 |   -5.1 | no                |
| Two providers (2 GiB)                              |            14.5 |           24.0 |   +9.6 | no                |
| High latency (80 ms per response, 512 MiB)         |             5.7 |            3.0 |   -2.7 | no                |
| Constrained container (1 CPU, 512 MiB, 1 GiB)      |            10.0 |           14.8 |   +4.8 | no                |
| Download while post-processing (1.25 GiB)          |            14.0 |           11.7 |   -2.3 | no                |
| Large queue with restarts (60 jobs, 4 restarts)    |         35.3 \* |           40.3 |   +5.0 | yes               |

\* Two successful runs in the earlier set.

In the [report](benchmarks/README.md#observations), gonzbd was faster beyond the spread in healthy, many-small, PAR2 repair, PAR2
repair with heavy damage and ZIP extraction, and slower beyond the spread in
the large queue with restarts. Five more scenarios have a higher median now with
overlapping ranges, so gonzbd did not get faster in them and may have
regressed: two providers (14.5 to 24.0 s), constrained container (10.0 to
14.8 s), obfuscated RAR (8.9 to 12.8 s), RAR extraction (7.8 to 11.6 s) and
PAR2 verify (9.7 to 11.6 s). They are not explained yet.

## Resources

CPU time, peak memory and API latency per scenario are in the
[report](benchmarks/README.md#results-by-scenario). In this set gonzbd's peak
anonymous memory was 31 to 72 MiB in every scenario, against 74 to 789 MiB for
SABnzbd and 5 to 22 MiB for NZBGet. Its CPU time was below NZBGet's in every
scenario and below SABnzbd's in 7 of 16, within 0.2 s of it in the other nine.
Its API p95 was the lowest of the three in every scenario.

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
sync per flush than before, and the writers it holds back wait for less.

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
