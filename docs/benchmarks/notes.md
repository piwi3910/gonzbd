## Observations

These notes restate what the tables above show for this run on this host. They are not a ranking and not a claim about other hardware, real providers or other configurations.

**Host.** An 8-core ARM64 node with eMMC storage in a Kubernetes cluster: Rockchip RK3588 (4x Cortex-A76 + 4x Cortex-A55, 8 cores), 32 GiB RAM, eMMC storage (`/dev/mmcblk0`; the "Disk" and "Machine" rows above are what the harness could read from inside the pod). Docker 27 ran in a privileged Docker-in-Docker pod on that node; the provider, the three clients, the meter and the verifier all ran there, and nothing timed crossed another network. Other cluster pods kept running on the node: see the host load table for the load average during each scenario. An earlier run on a loaded laptop (Apple M5 Max, Docker Desktop) is kept in `results/2026-12-11/` for reference; this report uses the cluster run. From Sprint 13 the data directories (download, incomplete, complete, temp) are on a 12 GiB tmpfs inside each client container (`GONZBD_COMPARE_DATA_TMPFS=12g`), except in slow-storage, which keeps its throttled block device; the eMMC no longer sets the wall times.

- **This run (`results/2026-12-12-arm64-emmc-sprint13/`)** measures main with Sprint 13's streaming change (articles go from the socket through a 192 KiB per-connection buffer to the file writers, decoded as they arrive, instead of being held whole) on top of 740218e (single-pass PAR2 verify and batched repair). The same pod also ran gonzbd at 740218e once before and once after, three runs per scenario each time; those results are in `runs/2026-12-12-arm64-emmc-sprint13/`. Figures below are the median of the six 740218e runs against the three runs in this report.
- **Memory.** Peak anonymous memory, MiB:

  | Scenario         | gonzbd 740218e | gonzbd now | SABnzbd | NZBGet |
  | ---------------- | -------------- | ---------- | ------- | ------ |
  | concurrent       | 30             | 20         | 648     | 9      |
  | constrained      | 27             | 13         | 122     | 5      |
  | healthy          | 29             | 14         | 120     | 5      |
  | high-latency     | 33             | 19         | 119     | 5      |
  | large-file       | 36             | 19         | 129     | 6      |
  | many-small       | 14             | 15         | 274     | 6      |
  | missing-fallback | 24             | 15         | 326     | 5      |
  | multi-provider   | 32             | 20         | 134     | 5      |
  | obfuscated-rar   | 28             | 20         | 749     | 9      |
  | par2-repair      | 48             | 40         | 120     | 23     |
  | queue-restarts   | 17             | 12         | 78      | 5      |
  | rar-extract      | 27             | 20         | 740     | 9      |
  | slow-storage     | 31             | 17         | 583     | 5      |

  NZBGet still uses the least memory in every scenario. An idle gonzbd container built from c493636 holds 5.2 MiB of anonymous memory on this node (cgroup `anon` 5394432 bytes, RSS 18 MiB of which 12.6 MiB is the mapped binary, 20 s after start; 8 MiB on Docker Desktop linux/arm64). The tmpfs pages are reported separately (peak tmpfs and working set tables below) and are not in these figures.

- **CPU.** gonzbd's CPU time fell in every scenario, by 4-28% (healthy 7.7 to 5.5 s, large-file 15.3 to 11.0 s, slow-storage 5.6 to 4.1 s), and is now the lowest of the three clients in every scenario; in par2-repair it is level with NZBGet (12.1 s against 12.3 s).
- **Wall time.** Unchanged within noise: the thirteen scenario medians add up to 68.3 s at 740218e and 67.5 s now. constrained went from 3.3 to 2.8 s; missing-fallback from 1.51 to 1.60 s, inside the spread of the runs (1.47-1.59 s before, 1.53-1.68 s now). gonzbd has the lowest wall time in eleven scenarios; SABnzbd has it in queue-restarts (13.8 s against 16.7 s) and slow-storage (18.8 s against 21.1 s).
- **API response time.** gonzbd's median is 1.3-1.9 ms (queue-restarts 3.1 ms), down from 1.4-3.2 ms; this includes the change that logs routine polls at debug. It is lower than SABnzbd's in every scenario and lower than NZBGet's in constrained, healthy, large-file, many-small and queue-restarts; NZBGet's is lower in seven others by 0.1-0.5 ms, and they are level in multi-provider.
- **NZBGet** has a floor of roughly 1.5-2 s per job in this setup (its own scheduling of post-processing), which dominates the 60-job queue.
- **Correctness:** all 117 runs published output byte-identical to the corpus. SABnzbd's default deobfuscation renames a single-file job's file after the job; the verifier accepts a file with the right size and SHA-256 under another name, so this is not counted as a failure.
- **Resolution:** completion is detected by 100 ms polling, so differences under about 0.2 s are not meaningful. No figure here should be quoted as a speed claim outside this context.
