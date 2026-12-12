## Observations

These notes restate what the tables above show for this run on this host. They are not a ranking and not a claim about other hardware, real providers or other configurations.

**Host.** Node `worker-24` of a k3s lab cluster: Rockchip RK3588 (4x Cortex-A76 + 4x Cortex-A55, 8 cores), 32 GiB RAM, eMMC storage (`/dev/mmcblk0`; the "Disk" and "Machine" rows above are what the harness could read from inside the pod). Docker 27 ran in a privileged Docker-in-Docker pod on that node; the provider, the three clients, the meter and the verifier all ran there, and nothing timed crossed another network. Other cluster pods kept running on the node: see the host load table for the load average during each scenario. An earlier run on a loaded laptop (Apple M5 Max, Docker Desktop) is kept in `results/2026-12-11/` for reference; this report uses the cluster run.

- **This run (`results/2026-12-12-kw-worker24-sprint12/`)** measures main at c2c02b1, after Sprint 12 (one pooled buffer per article from socket to disk with in-place yEnc decoding, socket reads straight into the article buffer, no password hash at start and a lighter argon2id profile, batched and cached SABnzbd history). The same pod also ran gonzbd at 706c319 (before the sprint) once before and once after main, three runs per scenario each time; those results are in `runs/2026-12-12-kw-worker24-sprint12/`.
- **Memory.** gonzbd's peak anonymous memory roughly halved in every scenario (median of the six before runs against the three runs on main, MiB):

  | Scenario         | gonzbd before | gonzbd now | SABnzbd | NZBGet |
  | ---------------- | ------------- | ---------- | ------- | ------ |
  | concurrent       | 76            | 33         | 653     | 10     |
  | constrained      | 66            | 31         | 73      | 5      |
  | healthy          | 64            | 36         | 587     | 5      |
  | high-latency     | 62            | 33         | 93      | 5      |
  | large-file       | 70            | 37         | 594     | 6      |
  | many-small       | 44            | 15         | 274     | 6      |
  | missing-fallback | 66            | 31         | 582     | 5      |
  | multi-provider   | 82            | 46         | 586     | 5      |
  | obfuscated-rar   | 63            | 32         | 595     | 9      |
  | par2-repair      | 92            | 51         | 213     | 23     |
  | queue-restarts   | 43            | 16         | 78      | 5      |
  | rar-extract      | 65            | 33         | 675     | 9      |
  | slow-storage     | 61            | 31         | 584     | 5      |

  NZBGet still uses the least memory in every scenario. An idle gonzbd container built from c493636 holds 5.2 MiB of anonymous memory on this node (cgroup `anon` 5394432 bytes, RSS 18 MiB of which 12.6 MiB is the mapped binary, 20 s after start; 8 MiB on Docker Desktop linux/arm64); the rest of gonzbd's peak is article buffers in flight and Go heap headroom.

- **API response time.** gonzbd's median fell from 1.9-2.8 ms to 1.5-1.8 ms (queue-restarts 5.5 to 3.3 ms) and is lower than SABnzbd's in every scenario and NZBGet's in concurrent, many-small and queue-restarts; NZBGet's median is lower in the others (1.1-1.3 ms), with a much longer tail in several (p95 up to 1.4 s). A change merged after this run logs successful routine polls at debug instead of info, which cut a poll's median by about 30% in a local Docker measurement (`docs/spikes/api-latency.md`); it is not in these figures.
- **CPU.** Unchanged within noise. gonzbd used less CPU than NZBGet in every scenario except par2-repair (20.1 s against 14.2 s) and less than SABnzbd in high-latency, many-small and queue-restarts; SABnzbd used less in the others (for example healthy 8.0 s against 10.9 s).
- **Wall time is not comparable in this run.** The node's eMMC slowed several-fold during the main pass for every client: healthy took 9.8, 35.1 and 37.2 s for gonzbd, 8.7, 8.8 and 27.3 s for SABnzbd and 11.1, 24.7 and 34.9 s for NZBGet; large-file took 18 s for the same gonzbd commit in the first before pass and 47-84 s in the second. Compare wall times within one scenario's first runs only, or not at all; the memory, CPU and API figures do not depend on the disk this way.
- **NZBGet** has a floor of roughly 1.5-2 s per job in this setup (its own scheduling of post-processing), which dominates the 60-job queue.
- **Correctness:** all 117 runs published output byte-identical to the corpus. SABnzbd's default deobfuscation renames a single-file job's file after the job; the verifier accepts a file with the right size and SHA-256 under another name, so this is not counted as a failure.
- **Resolution:** completion is detected by 100 ms polling, so differences under about 0.2 s are not meaningful. No figure here should be quoted as a speed claim outside this context.
