# Benchmark results

This page quotes the comparative benchmark kept in the repository: gonzbd,
SABnzbd and NZBGet on the same machine, with the same corpus, provider
settings, connection allowance, storage and container limits. The full
report, with the minimum and maximum of every run, the settings given to each
client and the method, is [benchmarks/README.md](benchmarks/README.md). The raw
per-run files are in
[`docs/benchmarks/results/2026-12-12-kw-worker24-sprint13/`](https://github.com/piwi3910/gonzbd/tree/main/docs/benchmarks/results/2026-12-12-kw-worker24-sprint13).

## Conditions

Read these before the numbers. Every figure below holds only under them.

- **Provider and corpus: synthetic.** The provider is a synthetic NNTP server
  (`internal/nntptest`) in a container on the same machine, not real Usenet
  providers: no TLS, no real network latency (except the scenarios that add
  it), no provider throttling and no retention effects. The corpora are
  generated from a fixed seed; archives are stored (not compressed) RAR5 sets
  and plain files are random blocks.
- **Hardware: one machine for all three clients.** An 8-core ARM64 node
  (Rockchip RK3588, 4 performance and 4 efficiency cores) with 32 GiB RAM and
  eMMC storage, running Docker 27. The provider, the clients, the meter and the
  verifier all ran on it, so they share CPU, memory bandwidth and storage.
  The data directories were on a 12 GiB tmpfs inside each client container,
  except in the slow-storage scenario, which uses a block device whose writes
  are limited to 50 MB/s. Disk-bound numbers on this node are noisy (eMMC), and
  the machine was not idle: the highest one-minute load average during a run
  was 4.9 on 8 cores.
- **Client versions.** gonzbd built from the repository `Dockerfile` at commit
  `243d1f1`; SABnzbd 5.1.3 (linuxserver.io image `5.1.3-ls285`); NZBGet 26.3
  (linuxserver.io image `v26.3-ls275`).
- **Date.** 2026-12-12.
- **Settings.** The same provider entries, 20 connections, the same container
  limits (4 CPUs and 2048 MiB, except the constrained scenario with 1 CPU and
  512 MiB) and equivalent post-processing (PAR2 repair, unpack, direct unpack,
  deobfuscation and cleanup on) for every client. Everything else is the
  product default, with no per-client tuning.
- **Repetitions.** Three runs per client and scenario, alternating the order of
  the clients. The tables show the median; with three runs, differences
  smaller than the spread (see the full report) are noise. Every run's output
  was verified byte for byte against the corpus.
- **What the numbers do not say.** They describe how the three programs
  behaved on this corpus on this machine. They cannot be turned into a
  statement about real-world download speed, other hardware, real providers or
  differently tuned clients.

## Wall time

Median seconds from submitting the first NZB to the client reporting the last
job completed and published. In these benchmarks gonzbd took less time than
both other clients in 11 of the 13 scenarios; in the slow-storage and
large-queue-with-restarts scenarios it took longer than SABnzbd (21.1 s
against 18.8 s, and 16.7 s against 13.8 s).

| Scenario                                        | gonzbd | SABnzbd | NZBGet |
| ----------------------------------------------- | -----: | ------: | -----: |
| Healthy download, no repair (10 files, 2 GiB)   |    2.7 |     4.1 |    4.7 |
| One large file (4 GiB)                          |    5.2 |     7.7 |    8.4 |
| Many small files (2000 files, 256 MiB)          |    0.9 |     5.3 |   12.3 |
| Missing articles, fallback server (1 GiB)       |    1.6 |     2.7 |    3.1 |
| PAR2 repair (512 MiB)                           |    3.8 |     6.5 |    5.5 |
| RAR extraction (512 MiB)                        |    1.7 |     3.1 |    2.9 |
| Obfuscated RAR extraction (512 MiB)             |    2.1 |     3.1 |    3.1 |
| Two providers (2 GiB)                           |    2.8 |     4.3 |    4.9 |
| High latency (80 ms per response, 512 MiB)      |    4.2 |     6.5 |    7.7 |
| Slow storage (writes limited to 50 MB/s, 1 GiB) |   21.1 |    18.8 |   20.3 |
| Constrained container (1 CPU, 512 MiB, 1 GiB)   |    2.8 |     3.9 |    8.0 |
| Download while post-processing (1.25 GiB)       |    2.0 |     3.2 |    4.0 |
| Large queue with restarts (60 jobs, 4 restarts) |   16.7 |    13.8 |  105.3 |

## Throughput, CPU and memory per scenario

Medians over three runs. Output MB/s is the published bytes over the measured
window. CPU s is the container cgroup's user plus system time over the window,
including helper processes. Peak memory is the highest anonymous memory
(heap and stacks, without page cache) between 250 ms samples, so a shorter
peak can be missed; it does not include the tmpfs pages that hold the data.

| Scenario                          | Client  | Runs ok | Wall s | Output MB/s | CPU s | Peak memory MiB |
| --------------------------------- | ------- | ------- | -----: | ----------: | ----: | --------------: |
| Healthy download, no repair       | gonzbd  | 3/3     |    2.7 |         789 |   5.5 |              14 |
| Healthy download, no repair       | sabnzbd | 3/3     |    4.1 |         525 |   7.1 |             120 |
| Healthy download, no repair       | nzbget  | 3/3     |    4.7 |         453 |  12.1 |               5 |
| One large file                    | gonzbd  | 3/3     |    5.2 |         830 |  11.0 |              19 |
| One large file                    | sabnzbd | 3/3     |    7.7 |         558 |  13.5 |             129 |
| One large file                    | nzbget  | 3/3     |    8.4 |         514 |  24.5 |               6 |
| Many small files                  | gonzbd  | 3/3     |    0.9 |         294 |   1.1 |              15 |
| Many small files                  | sabnzbd | 3/3     |    5.3 |          50 |   5.8 |             274 |
| Many small files                  | nzbget  | 3/3     |   12.3 |          21 |   9.4 |               6 |
| Missing articles, fallback server | gonzbd  | 3/3     |    1.6 |         671 |   3.0 |              14 |
| Missing articles, fallback server | sabnzbd | 3/3     |    2.7 |         399 |   3.9 |             326 |
| Missing articles, fallback server | nzbget  | 3/3     |    3.1 |         345 |   6.2 |               5 |
| PAR2 repair                       | gonzbd  | 3/3     |    3.8 |         141 |  12.1 |              40 |
| PAR2 repair                       | sabnzbd | 3/3     |    6.5 |          83 |  17.4 |             120 |
| PAR2 repair                       | nzbget  | 3/3     |    5.5 |          97 |  12.3 |              23 |
| RAR extraction                    | gonzbd  | 3/3     |    1.7 |         320 |   3.0 |              20 |
| RAR extraction                    | sabnzbd | 3/3     |    3.1 |         174 |   3.7 |             740 |
| RAR extraction                    | nzbget  | 3/3     |    2.9 |         186 |   4.1 |               9 |
| Obfuscated RAR extraction         | gonzbd  | 3/3     |    2.1 |         259 |   2.8 |              20 |
| Obfuscated RAR extraction         | sabnzbd | 3/3     |    3.1 |         175 |   3.7 |             749 |
| Obfuscated RAR extraction         | nzbget  | 3/3     |    3.1 |         174 |   3.9 |               9 |
| Two providers                     | gonzbd  | 3/3     |    2.8 |         781 |   5.7 |              20 |
| Two providers                     | sabnzbd | 3/3     |    4.3 |         504 |   7.1 |             134 |
| Two providers                     | nzbget  | 3/3     |    4.9 |         442 |  11.8 |               5 |
| High latency                      | gonzbd  | 3/3     |    4.2 |         127 |   1.7 |              19 |
| High latency                      | sabnzbd | 3/3     |    6.5 |          83 |   3.0 |             119 |
| High latency                      | nzbget  | 3/3     |    7.7 |          70 |   3.0 |               5 |
| Slow storage                      | gonzbd  | 3/3     |   21.1 |          51 |   4.1 |              17 |
| Slow storage                      | sabnzbd | 3/3     |   18.8 |          57 |   4.9 |             583 |
| Slow storage                      | nzbget  | 3/3     |   20.3 |          53 |   9.5 |               5 |
| Constrained container             | gonzbd  | 3/3     |    2.8 |         389 |   2.6 |              13 |
| Constrained container             | sabnzbd | 3/3     |    3.9 |         277 |   3.8 |             122 |
| Constrained container             | nzbget  | 3/3     |    8.0 |         133 |   6.6 |               5 |
| Download while post-processing    | gonzbd  | 3/3     |    2.0 |         668 |   4.5 |              20 |
| Download while post-processing    | sabnzbd | 3/3     |    3.2 |         413 |   6.3 |             648 |
| Download while post-processing    | nzbget  | 3/3     |    4.0 |         334 |   8.2 |               9 |
| Large queue with restarts         | gonzbd  | 3/3     |   16.7 |          15 |   2.2 |              12 |
| Large queue with restarts         | sabnzbd | 3/3     |   13.8 |          18 |   6.7 |              78 |
| Large queue with restarts         | nzbget  | 3/3     |  105.3 |           2 |   7.8 |               5 |

## Reproducing

The harness is `test/compare` (Docker is required). Set `GONZBD_COMPARE=1`
and run `go test ./test/compare -run '^TestCompare$' -count=1 -v -timeout 230m`;
the variables `GONZBD_COMPARE_SCENARIOS`, `GONZBD_COMPARE_RUNS`,
`GONZBD_COMPARE_DATA_TMPFS` and `GONZBD_COMPARE_SLOW_DEVICE` select scenarios
and storage. `go run ./test/compare/cmd/report` regenerates the full report
from the raw files. The method, the corpus and the caveats are in the
[full report](benchmarks/README.md#method).
