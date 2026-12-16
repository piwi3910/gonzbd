# Benchmark results

This is a reference page. It quotes the two comparative benchmark sets kept in
the repository: gonzbd, SABnzbd and NZBGet on the same machine, with the same
corpus, provider settings, connection allowance, storage and container limits.
Every figure on this page is a median copied from one of the two published
reports, and each table says which. Nothing here is measured anywhere else.

| Set                                          | Data directories                                    | Report                                                   | Raw per-run files                                                                                                                    |
| -------------------------------------------- | --------------------------------------------------- | -------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------ |
| Main set, `2026-12-16-arm64-emmc-r1`         | 12 GiB tmpfs (a RAM disk) on an arm64 node          | [benchmarks/README.md](benchmarks/README.md)             | [`results/2026-12-16-arm64-emmc-r1/`](https://github.com/piwi3910/gonzbd/tree/main/docs/benchmarks/results/2026-12-16-arm64-emmc-r1) |
| Real-storage set, `2026-12-16-amd64-zfs-hdd` | ZFS dataset on a pool of spinning disks, amd64 node | [benchmarks/real-storage.md](benchmarks/real-storage.md) | [`results/2026-12-16-amd64-zfs-hdd/`](https://github.com/piwi3910/gonzbd/tree/main/docs/benchmarks/results/2026-12-16-amd64-zfs-hdd) |

The full reports have the minimum and maximum of every run, the settings given
to each client, the post-processing split and the method.

## What these numbers predate

Both sets were measured before the second round of speed work that has been
merged since. A rerun of both sets on that code will follow; until then the
tables below say nothing about it. The merged changes are:

- PR #234: the scheduler wakes at once when a job is queued or a download
  releases its place (it used to look at the queue every 250 ms), and a
  checkpoint fsyncs its files in parallel.
- PR #235: a server starts at its connection ceiling (it used to start at 4
  connections and double every 3 s), and the pipeline depth of a server added
  without one is 8 (it was 1; the benchmarks ran with 2, see the settings
  below).
- PR #237: post-processing speed (PAR2 repair buffers bounded at 16 MiB, the
  download's memory returned to the operating system before post-processing
  starts).
- PR #239: a checkpoint of sixteen or more files is made durable with one
  `syncfs` instead of an fsync per file, and a cross-filesystem publish copies
  eight files at a time.

These are in the [changelog](https://github.com/piwi3910/gonzbd/blob/main/CHANGELOG.md). The ZFS set is the one most
affected, because it is where gonzbd is behind (see
[Where gonzbd is behind](#where-gonzbd-is-behind)).

## Conditions

Read these before the numbers. Every figure below holds only under them.

- **Provider and corpus: synthetic, in both sets.** The provider is a
  synthetic NNTP server (`internal/nntptest`) in a container on the same
  machine, not real Usenet providers: no TLS, no real network latency (except
  the scenarios that add it), no provider throttling and no retention effects.
  The corpora are generated from a fixed seed; archives are stored (not
  compressed) RAR5, zip and 7z sets, and plain files are random blocks.
- **Main set hardware.** An 8-core ARM64 node (Rockchip RK3588) with 31 GiB
  RAM, running Docker 27.5.1. The provider, the clients, the meter and the
  verifier all ran on it. The data directories were on a 12 GiB tmpfs inside
  each client container, except in the slow-storage scenario, which uses a
  block device whose writes are limited to 50 MBps. Storage therefore does not
  set the wall times, which is why this set shows what the programs cost in
  CPU, memory and request handling.
- **Real-storage set hardware.** An amd64 node (Intel Xeon W-1250, 12 logical
  cores, 126 GiB RAM) running Docker 27.5.1, with the data directories on a ZFS
  dataset on a pool of spinning disks. Here the time to get the data onto the
  disk is part of what is measured, so read the durable time (the wall time
  plus a `sync -f` of the data volume) and not the wall time. The slow-storage
  scenario is not in this set, because its throttle works on a block device.
- **Client versions and commits.** The main set ran gonzbd built from the
  `Dockerfile` at commit `281f741`; the real-storage set ran gonzbd at commit
  `62a2580`. Both ran SABnzbd 5.1.3 (linuxserver.io image `5.1.3-ls285`) and
  NZBGet 26.3 (linuxserver.io image `v26.3-ls275`).
- **Date.** 2026-12-16, both sets.
- **Settings.** The same provider entries, 20 connections per entry, the same
  container limits (4 CPUs and 2048 MiB, except the constrained scenario with
  1 CPU and 512 MiB) and equivalent post-processing (PAR2 repair, unpack,
  direct unpack, deobfuscation and cleanup on) for every client. gonzbd ran
  with adaptive tuning on and the pipeline depth of 2 that was then the
  default proposed for new servers (it is 8 now, see
  [Defaults the benchmarks did not use](#defaults-the-benchmarks-did-not-use)).
  Everything else is the product default, with no per-client tuning.
- **Repetitions.** Three runs per client and scenario, alternating the order of
  the clients. The tables show the median; with three runs, differences
  smaller than the spread (see the full reports) are noise. Every run's output
  was verified byte for byte against the corpus.
- **What the numbers do not say.** They describe how the three programs
  behaved on these corpora on these machines. They cannot be turned into a
  statement about real-world download speed, other hardware, real providers or
  differently tuned clients.

## Main set: RAM disk, arm64

Source: [benchmarks/README.md](benchmarks/README.md), set
`2026-12-16-arm64-emmc-r1`, gonzbd at commit `281f741`. Median seconds from
submitting the first NZB to the client reporting the last job completed and
published. In this set gonzbd took less time than both other clients in 12 of
the 13 scenarios. In the slow-storage scenario it took longer than SABnzbd
(21.1 s against 19.1 s, +11%); by durable time there (21.2 s against 21.9 s) the
report calls it no difference.

| Scenario                                        | gonzbd | SABnzbd | NZBGet |
| ----------------------------------------------- | -----: | ------: | -----: |
| Healthy download, no repair (10 files, 2 GiB)   |    2.8 |     4.1 |    4.8 |
| One large file (4 GiB)                          |    5.4 |     7.8 |    8.4 |
| Many small files (2000 files, 256 MiB)          |    1.1 |     5.3 |   12.4 |
| Missing articles, fallback server (1 GiB)       |    1.7 |     2.7 |    3.1 |
| PAR2 repair (512 MiB)                           |    4.0 |     6.5 |    5.5 |
| RAR extraction (512 MiB)                        |    1.6 |     3.0 |    2.9 |
| Obfuscated RAR extraction (512 MiB)             |    2.0 |     3.1 |    3.1 |
| Two providers (2 GiB)                           |    2.8 |     4.3 |    4.9 |
| High latency (80 ms per response, 512 MiB)      |    4.1 |     6.5 |    7.6 |
| Slow storage (writes limited to 50 MBps, 1 GiB) |   21.1 |    19.1 |   22.3 |
| Constrained container (1 CPU, 512 MiB, 1 GiB)   |    2.9 |     4.0 |    7.9 |
| Download while post-processing (1.25 GiB)       |    1.9 |     3.2 |    4.0 |
| Large queue with restarts (60 jobs, 4 restarts) |   16.9 |    20.0 |  105.3 |

The wall time of the large queue with restarts for SABnzbd ranged from 13.8 s
to 20.2 s over its three runs, so its median there is not stable.

### Throughput, CPU and memory per scenario

Same set, medians over three runs. Output MB/s is the published bytes over the
measured window. CPU s is the container cgroup's user plus system time over the
window, including helper processes. Peak memory is the highest anonymous memory
(heap and stacks, without page cache) between samples, so a shorter peak can be
missed; it does not include the tmpfs pages that hold the data.

| Scenario                          | Client  | Wall s | Output MB/s | CPU s | Peak memory MiB |
| --------------------------------- | ------- | -----: | ----------: | ----: | --------------: |
| Healthy download, no repair       | gonzbd  |    2.8 |         773 |   5.9 |              25 |
| Healthy download, no repair       | sabnzbd |    4.1 |         525 |   7.0 |             118 |
| Healthy download, no repair       | nzbget  |    4.8 |         451 |  12.1 |               5 |
| One large file                    | gonzbd  |    5.4 |         789 |  11.4 |              28 |
| One large file                    | sabnzbd |    7.8 |         552 |  13.6 |             130 |
| One large file                    | nzbget  |    8.4 |         511 |  24.6 |               6 |
| Many small files                  | gonzbd  |    1.1 |         248 |   1.3 |              26 |
| Many small files                  | sabnzbd |    5.3 |          49 |   5.8 |             275 |
| Many small files                  | nzbget  |   12.4 |          21 |   9.4 |               6 |
| Missing articles, fallback server | gonzbd  |    1.7 |         628 |   3.1 |              24 |
| Missing articles, fallback server | sabnzbd |    2.7 |         395 |   3.8 |             341 |
| Missing articles, fallback server | nzbget  |    3.1 |         344 |   6.1 |               5 |
| PAR2 repair                       | gonzbd  |    4.0 |         135 |  12.4 |              50 |
| PAR2 repair                       | sabnzbd |    6.5 |          83 |  17.4 |             122 |
| PAR2 repair                       | nzbget  |    5.5 |          97 |  11.9 |              23 |
| RAR extraction                    | gonzbd  |    1.6 |         336 |   3.2 |              29 |
| RAR extraction                    | sabnzbd |    3.0 |         177 |   3.7 |             602 |
| RAR extraction                    | nzbget  |    2.9 |         185 |   4.1 |               9 |
| Obfuscated RAR extraction         | gonzbd  |    2.0 |         266 |   2.8 |              29 |
| Obfuscated RAR extraction         | sabnzbd |    3.1 |         176 |   3.7 |             738 |
| Obfuscated RAR extraction         | nzbget  |    3.1 |         174 |   3.9 |               9 |
| Two providers                     | gonzbd  |    2.8 |         763 |   5.9 |              29 |
| Two providers                     | sabnzbd |    4.3 |         505 |   7.0 |             150 |
| Two providers                     | nzbget  |    4.9 |         435 |  11.6 |               5 |
| High latency                      | gonzbd  |    4.1 |         130 |   1.9 |              26 |
| High latency                      | sabnzbd |    6.5 |          83 |   3.0 |             118 |
| High latency                      | nzbget  |    7.6 |          71 |   2.8 |               5 |
| Slow storage                      | gonzbd  |   21.1 |          51 |   4.5 |              26 |
| Slow storage                      | sabnzbd |   19.1 |          56 |   5.0 |             585 |
| Slow storage                      | nzbget  |   22.3 |          48 |   9.4 |               5 |
| Constrained container             | gonzbd  |    2.9 |         368 |   2.9 |              22 |
| Constrained container             | sabnzbd |    4.0 |         270 |   3.9 |             121 |
| Constrained container             | nzbget  |    7.9 |         136 |   6.4 |               5 |
| Download while post-processing    | gonzbd  |    1.9 |         697 |   4.6 |              29 |
| Download while post-processing    | sabnzbd |    3.2 |         416 |   6.2 |             607 |
| Download while post-processing    | nzbget  |    4.0 |         332 |   8.1 |               9 |
| Large queue with restarts         | gonzbd  |   16.9 |          15 |   3.3 |              23 |
| Large queue with restarts         | sabnzbd |   20.0 |          13 |   8.5 |              78 |
| Large queue with restarts         | nzbget  |  105.3 |           2 |   7.8 |               5 |

## Real-storage set: ZFS pool of hard disks, amd64

Source: [benchmarks/real-storage.md](benchmarks/real-storage.md), set
`2026-12-16-amd64-zfs-hdd`, gonzbd at commit `62a2580`. This set adds four
scenarios the main set does not have: PAR2 verify of an intact release, PAR2
repair with heavy damage (6% of the articles missing), zip extraction and 7z
extraction. NZBGet 26.3 cannot unpack zip, so its three zip runs failed and
have no time.

Two times are given. The wall time is when the client reported the job done.
The durable time is when the output was also on disk, after a `sync -f` of the
data volume. On this storage SABnzbd reports done well before its data is on
disk (healthy download: 2.4 s reported, 14.3 s durable), so the durable time is
the one to compare. Median seconds:

| Scenario                          | gonzbd wall | gonzbd durable | SABnzbd wall | SABnzbd durable | NZBGet wall | NZBGet durable |
| --------------------------------- | ----------: | -------------: | -----------: | --------------: | ----------: | -------------: |
| Healthy download, no repair       |        15.3 |           15.5 |          2.4 |            14.3 |        15.1 |           16.0 |
| One large file                    |        25.8 |           25.9 |          4.8 |            24.7 |        20.3 |           20.8 |
| Many small files                  |        11.0 |           11.1 |          3.3 |             4.1 |       125.7 |          125.9 |
| Missing articles, fallback server |         8.1 |            8.3 |          1.7 |             9.4 |        10.4 |           10.5 |
| PAR2 repair                       |        11.7 |           11.8 |          2.6 |             6.2 |        13.6 |           13.8 |
| RAR extraction                    |         7.6 |            7.8 |          4.8 |            10.1 |        12.9 |           13.4 |
| Obfuscated RAR extraction         |         8.8 |            8.9 |          4.8 |             7.7 |        12.1 |           12.5 |
| PAR2 verify, intact release       |         9.3 |            9.7 |          1.2 |             6.1 |        10.8 |           11.0 |
| PAR2 repair, heavy damage         |        30.7 |           31.5 |          7.8 |            13.3 |        34.1 |           34.6 |
| ZIP extraction                    |        29.4 |           29.5 |          2.6 |            11.9 |      failed |         failed |
| 7z extraction                     |        19.8 |           21.2 |          2.1 |             8.6 |        23.5 |           23.6 |
| Two providers                     |        14.3 |           14.5 |          2.4 |            19.2 |        15.5 |           15.6 |
| High latency                      |         5.5 |            5.7 |          6.2 |            10.6 |        13.1 |           13.2 |
| Constrained container             |         9.8 |           10.0 |          2.2 |            14.8 |        14.7 |           14.8 |
| Download while post-processing    |        13.9 |           14.0 |         18.3 |            19.7 |        18.6 |           18.7 |
| Large queue with restarts         |        35.2 |           35.3 |         32.6 |            32.7 |       147.7 |          147.8 |

In the large queue with restarts, gonzbd completed 2 of 3 runs correctly in
this set; the median is over those two.

CPU and peak memory per scenario in this set are in the
[report](benchmarks/real-storage.md#results-by-scenario). gonzbd's peak memory
was 23 to 95 MiB in every scenario (the 95 MiB is PAR2 repair with heavy
damage), against 74 to 745 MiB for SABnzbd and 5 to 22 MiB for NZBGet.

## Where gonzbd is behind

By durable time on the [ZFS set](benchmarks/real-storage.md#results-by-scenario), gonzbd took longer than the fastest other
client in these scenarios, and by a wide margin in most:

| Scenario                    | gonzbd durable s | Fastest other durable s | [Difference](benchmarks/real-storage.md#results-by-scenario) |
| --------------------------- | ---------------: | ----------------------: | -----------------------------------------------------------: |
| Many small files            |             11.1 |           4.1 (SABnzbd) |                                                        +173% |
| ZIP extraction              |             29.5 |          11.9 (SABnzbd) |                                                        +147% |
| 7z extraction               |             21.2 |           8.6 (SABnzbd) |                                                        +148% |
| PAR2 repair, heavy damage   |             31.5 |          13.3 (SABnzbd) |                                                        +137% |
| PAR2 repair                 |             11.8 |           6.2 (SABnzbd) |                                                         +91% |
| PAR2 verify, intact release |              9.7 |           6.1 (SABnzbd) |                                                         +60% |
| Obfuscated RAR extraction   |              8.9 |           7.7 (SABnzbd) |                                                         +17% |

Smaller gaps in the same set: one large file (25.9 s against 20.8 s for
NZBGet, +25%), the healthy download (+8% against SABnzbd) and the large queue
with restarts (+8% against SABnzbd, with one of three gonzbd runs not
correct). By durable time gonzbd was ahead in the missing-articles, RAR
extraction, two-provider, high-latency, constrained-container and
download-while-post-processing scenarios; the report gives the percentages.

In the main set (RAM disk) gonzbd is behind only in slow storage by wall time,
as above. The ZFS set shows the cost that the RAM disk hides: time spent making
files durable and in the PAR2 and archive stages on slow disks. The merged
changes listed under "What these numbers predate" target that, but no figure on
this page measures them.

## Defaults the benchmarks did not use

The benchmark settings table lists the gonzbd settings the runs used. These
defaults in the code on `main` differ from, or were not part of, the runs:

- **Pipeline depth.** A server added without one gets depth 8
  (`DefaultPipelineDepth` in `internal/servers/model.go`), the most BODY
  requests outstanding on a connection. Both sets ran with 2. Servers that were
  already configured keep their depth, and a server that does not take
  pipelining falls back to depth 1 by itself.
- **Connections.** A server starts at its configured connection ceiling, not at
  4 connections that double. The tuner trims a count the goodput does not need.
  Fallback servers still start at 2 and are raised when the primary servers
  lack articles. The configured count is a ceiling, not a target.
- **Jobs downloaded at once.** The setting `max_active_jobs` defaults to 1 and
  accepts 1 to 8 (`internal/settings/activejobs.go`). Jobs behind the running
  one still use connections it leaves idle.
- **Checkpoints.** Download progress is saved at the first of 5 seconds, 64 MiB
  of data completed since the last flush, or 2000 completed segments (`internal/engine/engine.go`). A checkpoint
  of sixteen or more files uses one `syncfs` of the download file system. Every
  file is durable before the checkpoint that names it commits.

## Reproducing

The harness is `test/compare` (Docker is required). Set `GONZBD_COMPARE=1`
and run `go test ./test/compare -run '^TestCompare$' -count=1 -v -timeout 230m`;
the variables `GONZBD_COMPARE_SCENARIOS`, `GONZBD_COMPARE_RUNS`,
`GONZBD_COMPARE_DATA_TMPFS` and `GONZBD_COMPARE_SLOW_DEVICE` select scenarios
and storage. `go run ./test/compare/cmd/report` regenerates the full report
from the raw files. The method, the corpus and the caveats are in the
[full report](benchmarks/README.md#method).
