## Observations

These notes restate what the tables above show for this run on this host. They are not a ranking and not a claim about other hardware, real providers or other configurations. "Beyond the spread" means the three runs of one client do not overlap the three of the other. Figures are medians of three runs with the minimum and maximum in brackets, unless noted.

**Run.** Measured on main at 62a2580, before the post-processing speed changes that followed it. It is the earlier set on this server; the 0.11.0 set in [zfs-v0.11.md](zfs-v0.11.md) repeats it at 893bbea (release 0.11.0) and shows the change per scenario. The host is a TrueNAS SCALE 25.10 machine with an Intel Xeon W-1250 (6 cores, 12 threads), 126 GiB RAM and amd64. The data directories (download, incomplete, complete, temp) and `/var/lib/docker` are on one ZFS dataset on a RAIDZ2 pool of twelve 6 TB 7200 rpm hard disks with two NVMe L2ARC devices and no separate log device, `sync=standard` and the default compression. Docker ran in a Docker-in-Docker container on that host. There are 16 scenarios, three runs each, 144 runs, and the whole run took 7506 s. slow-storage is not in the set: its throttle works on a block device and does not apply to a ZFS pool. The "Disk" row and the storage line of each raw file are what the harness could read from inside the container; they do not describe the pool, this note does. The raw files record the machine name as `unknown`.

**Host load.** The host was not otherwise idle: another gonzbd instance (a production one, mostly idle) kept running on it, and the 1-minute load average was 8.5 when the first run started. The highest 1-minute load seen during any run was 14.6 (par2-repair-heavy, NZBGet) on 12 logical cores, and the median of the per-run maxima was 8.0; the load table below shows each scenario. The 1-minute load average at the start of a run was never below 4.4, so the machine was not idle at any point, which is part of the spread in some scenarios.

**Runs.** 140 of the 144 runs succeeded and published output identical to the corpus. The other four:

- NZBGet in zip-extract, all three runs, marked incorrect: NZBGet 26.3 unpacks RAR and 7z archives only, its log says "Nothing to unpack", and the .zip is published unextracted (three files missing from the output). Its zip-extract row has no median.
- gonzbd in queue-restarts, run 3, failed after a restart with `bench.q037: Post-processing was aborted [system.interrupted]`. This is a bug in gonzbd that is being fixed. The queue-restarts figures for gonzbd are the medians over the two successful runs (34.5 s and 36.1 s durable), not over three, and the minimum to maximum is just those two runs.

**Reported done is not on disk.** The wall time is when a client reports the last job done. On this storage SABnzbd reports done while its data is still in the page cache: healthy 2.4 s (2.4-2.4 s) against 14.3 s (8.6-16.5 s) until the data is on disk, a difference of 6.2-14.0 s between report and sync, and the same shape in most scenarios (constrained 2.2 s against 14.8 s, multi-provider 2.4 s against 19.2 s, zip-extract 2.6 s against 11.9 s). The difference for gonzbd is 0.07-0.96 s in every scenario and for NZBGet 0.07-1.20 s. The only scenarios where SABnzbd's difference is under a second are many-small (0.6-0.8 s) and queue-restarts (0.1 s). The comparison below therefore uses the durable time (`durable_seconds`), which counts until `sync -f` on the data volume returns. The wall times in the tables are what each client reported and favour SABnzbd on this storage.

**Durable time, by scenario.** Median over the successful runs, in seconds, with the minimum and maximum of the three runs.

| Scenario          | gonzbd             | SABnzbd          | NZBGet              |
| ----------------- | ------------------ | ---------------- | ------------------- |
| healthy           | 15.5 (14.2-17.8)   | 14.3 (8.6-16.5)  | 16.0 (13.8-16.3)    |
| large-file        | 25.9 (20.1-26.7)   | 24.7 (12.0-28.3) | 20.8 (16.5-25.6)    |
| many-small        | 11.1 (7.4-12.6)    | 4.1 (3.8-4.2)    | 125.9 (116.6-127.8) |
| missing-fallback  | 8.3 (5.7-9.6)      | 9.4 (6.6-14.0)   | 10.5 (10.4-14.7)    |
| multi-provider    | 14.5 (12.5-20.7)   | 19.2 (16.9-25.8) | 15.6 (14.1-16.2)    |
| high-latency      | 5.7 (5.1-7.2)      | 10.6 (9.6-12.6)  | 13.2 (12.3-14.4)    |
| constrained       | 10.0 (8.6-13.3)    | 14.8 (13.7-17.3) | 14.8 (14.3-15.5)    |
| concurrent        | 14.0 (10.2-16.7)   | 19.7 (15.9-22.1) | 18.7 (15.7-19.3)    |
| queue-restarts    | 35.3 (34.5-36.1)\* | 32.7 (24.7-43.8) | 147.8 (140.1-172.1) |
| par2-repair       | 11.8 (6.8-26.5)    | 6.2 (4.7-7.4)    | 13.8 (10.7-16.0)    |
| par2-repair-heavy | 31.5 (20.7-32.0)   | 13.3 (12.7-17.5) | 34.6 (34.1-35.8)    |
| par2-verify       | 9.7 (8.7-12.2)     | 6.1 (5.3-7.2)    | 11.0 (8.4-12.8)     |
| rar-extract       | 7.8 (6.7-9.6)      | 10.1 (7.8-10.9)  | 13.4 (10.5-13.6)    |
| obfuscated-rar    | 8.9 (8.4-10.5)     | 7.7 (5.9-10.4)   | 12.5 (10.0-13.4)    |
| zip-extract       | 29.5 (27.5-30.6)   | 11.9 (7.7-13.5)  | no result           |
| 7z-extract        | 21.2 (16.1-21.6)   | 8.6 (7.5-9.5)    | 23.6 (15.2-29.5)    |

\* Two successful runs; see Runs.

- gonzbd has the lowest median durable time in six scenarios: concurrent, constrained, high-latency, multi-provider, missing-fallback and rar-extract. Only in constrained and high-latency are its three runs entirely below the three of both others. In the other four the ranges overlap (for example rar-extract, where gonzbd's slowest run, 9.6 s, is slower than SABnzbd's fastest, 7.8 s).
- gonzbd is behind SABnzbd, with ranges that do not overlap, in many-small (11.1 s against 4.1 s), zip-extract (29.5 s against 11.9 s), 7z-extract (21.2 s against 8.6 s), par2-repair-heavy (31.5 s against 13.3 s) and par2-verify (9.7 s against 6.1 s). In par2-repair (11.8 s against 6.2 s, gonzbd 6.8-26.5 s) and obfuscated-rar (8.9 s against 7.7 s) the median is behind and the ranges overlap.
- healthy and large-file: the three medians are within each other's ranges. SABnzbd is lowest in healthy (14.3 s, gonzbd 15.5 s, NZBGet 16.0 s) and NZBGet in large-file (20.8 s, SABnzbd 24.7 s, gonzbd 25.9 s).
- queue-restarts: SABnzbd 32.7 s, gonzbd 35.3 s (two runs), with overlapping ranges; NZBGet is at 147.8 s.

**Resources.** CPU time: gonzbd's median is below SABnzbd's in 10 of 16 scenarios and not below it in 6 (7z-extract, par2-repair, par2-repair-heavy, par2-verify, zip-extract, and rar-extract, where both are 2.2 s); it is below NZBGet's in 13 of 15 and above it in par2-repair (7.4 s against 6.3 s) and par2-repair-heavy (28.2 s against 20.5 s). Peak anonymous memory: gonzbd uses less than SABnzbd in all 16 scenarios (for example healthy 25.4 against 97.5 MiB, concurrent 32.2 against 744.7 MiB) and more than NZBGet in all 15 (for example healthy 25.4 against 5.1 MiB, par2-repair-heavy 94.6 against 22.2 MiB). API p95 is lowest for gonzbd in every scenario (healthy 2.2 ms, SABnzbd 12.7 ms, NZBGet 727.1 ms); gonzbd's own largest value is queue-restarts at 145.6 ms (SABnzbd 735.9 ms, NZBGet 201.3 ms). All three are polled by the same harness, so p95 compares the cost of the harness's requests, not a UI latency.

**Against the main report.** The main report in [README.md](README.md) is the later run on the same server and storage; compare the two only through the per-scenario table there, which carries the spread. The arm64 sets reported in [arm64-emmc-history.md](arm64-emmc-history.md) are a different machine, architecture, storage and commit and are not comparable. Neither is a prediction of what a user will see on real Usenet.

**Resolution.** Completion is detected by 100 ms polling, so differences under about 0.2 s are not meaningful. No figure here should be quoted as a speed claim outside this context.
