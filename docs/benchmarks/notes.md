## Observations

These notes restate what the tables above show for this run on this host. They are not a ranking and not a claim about other hardware, real providers or other configurations. "Beyond the spread" below means the three runs of one run set do not overlap the three of the other.

**Run.** Measured on main at 281f741 (Sprint 32 and the first performance round, PR #227), on worker-24 (RK3588, 8 cores, eMMC), in the same pod layout and with the same settings as the baseline `results/2026-12-15-arm64-emmc-v0.10/` (main at 38e5418): privileged Docker-in-Docker pod, data directories on a 12 GiB tmpfs (`GONZBD_COMPARE_DATA_TMPFS=12g`) except in slow-storage, which keeps its 50 MB/s throttled block device, three runs per scenario alternated between the clients. 117 of 117 runs succeeded and published output identical to the corpus. The harness now also records when the data is on disk (`durable_seconds`: `sync -f` on the data volume after the client reports the last job done); wall time is unchanged and the baseline has no such figure.

**Host load.** The first run started with a 1-minute load average of 5.6 on the node. The highest 1-minute load seen during any run was 10.2 (healthy, NZBGet); the load table below shows the rest. The client container, the provider and the meter run on the same 8 cores as other pods.

**Wall time and data on disk.** gonzbd has the lowest median wall time in 12 of 13 scenarios. The exception is slow-storage, where the clients report done at 21.1 s (gonzbd), 19.1 s (SABnzbd) and 22.3 s (NZBGet, runs 19.4-23.5 s). Counting until the data is on disk, the order there is gonzbd 21.2 s (21.2-21.3 s), SABnzbd 21.9 s (21.9-22.0 s), NZBGet 23.8 s (23.7-24.2 s). The extra time after the report was 0.09-0.14 s for gonzbd, 2.7-2.9 s for SABnzbd and 0.25-4.9 s for NZBGet. On that measure gonzbd is first in all 13 scenarios. In the other twelve scenarios the sync adds 0.08-0.17 s to every client, so the order by wall time does not change there.

**Change since the baseline, gonzbd.** Only differences beyond the spread of the runs are listed.

- CPU time: many-small 1.80 to 1.26 s (baseline 1.75-1.88 s, now 1.25-1.28 s); queue-restarts 4.36 to 3.34 s (4.12-4.48 s, now 3.31-3.80 s).
- Peak anonymous memory: queue-restarts 25.8 to 22.6 MiB (23.3-26.3, now 21.6-22.7); concurrent 31.0 to 29.3 MiB (30.4-31.7, now 27.4-29.6).
- Wall time: queue-restarts 17.5 to 16.9 s (17.50-17.62 s, now 16.79-16.99 s).
- API p95: concurrent 40.6 to 28.7 ms (34.4-47.7, now 25.8-31.5).
- Within the spread, so not counted as a change: wall time in the other twelve scenarios (many-small 1.18 to 1.06 s, healthy 2.96 to 2.78 s and high-latency 4.33 to 4.13 s have overlapping runs; slow-storage 21.0 to 21.1 s), CPU time and peak memory in the other scenarios, and API p95 in par2-repair, many-small and multi-provider.
- API p95 in rar-extract went from 3.7 to 29.3 ms, but it is not a shift of the whole distribution. The harness made only 18-19 requests in two of the three runs, so p95 is their single slowest request: 54.9 ms and 29.3 ms in runs 2 and 3, against 4.8 ms in run 1. The slowest request of each baseline run was 24-59 ms and of each run now 29-55 ms, and the median is 1.7 ms (baseline 1.9 ms). The slowest-request figure did not rise, so this is not evidence of a slower API; p95 over so few requests depends on one request.

**Where gonzbd is still behind.**

- Peak anonymous memory: NZBGet uses less in every scenario (for example healthy 5.0 against 25.3 MiB, par2-repair 22.5 against 49.8 MiB, concurrent 9.3 against 29.3 MiB). gonzbd uses less than SABnzbd in every scenario.
- API p95: many-small 135 ms against SABnzbd's 14.6 ms (NZBGet 121.8 ms); concurrent 28.7 ms against NZBGet's 14.0 ms (runs 25.8-31.5 against 12.8-19.5 ms); high-latency 2.7 ms against NZBGet's 1.9 ms and rar-extract 29.3 ms against NZBGet's 25.7 ms, in both of which the three runs of the two clients overlap.
- CPU time: par2-repair 12.4 s against NZBGet's 12.0 s (12.3-12.6 s against 11.9-12.1 s). In the other twelve scenarios gonzbd's CPU time is the lowest of the three.

**Resolution.** Completion is detected by 100 ms polling, so differences under about 0.2 s are not meaningful. No figure here should be quoted as a speed claim outside this context.
