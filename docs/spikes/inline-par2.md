# Inline PAR2 verification: design and CPU cost

> **Historical record.** This page records an investigation as it stood when it
> was written. The code, defaults and numbers may have changed since; it is kept
> as the evidence behind a decision and is not updated. For current behaviour see
> [Architecture](../architecture.md) and [Configuration](../configuration.md); for
> current benchmark results see [Benchmark results](../performance.md).

GONZBD-98 (inline verification), GONZBD-47 (early stop), engine side of
GONZBD-46 (selective recovery download). Implementation: `internal/engine/par2.go`.

> These numbers come from `BenchmarkInlineVerify` against the in-process test
> NNTP server on loopback, so the CPU figure includes the server and client
> sides. They measure gonzbd's own cost, not a provider, and are not speed
> claims (AGENTS.md, "Performance claims").

## Behaviour

Active when the NZB has PAR2 files and `Options.OnDownloaded` is set.

1. Index first. The `*.par2` index is fetched alone; recovery volumes
   (`*.volNN+MM.par2`) stay held back and data segments wait. The index is
   parsed from the written file. If there is no usable index, the smallest
   volume is fetched and parsed instead; if that fails too, the job runs as it
   did before (everything downloaded, `InlineComplete` false).
2. Inline verification. After each part is written, the writer feeds the
   decoded bytes to `par2.Inline` (CRC32 per slice piece, merged with CRC
   combine). Files are never read back; only the index is parsed. Parts may
   arrive in any order and slices may span several articles.
3. Early stop. Bad blocks are slices whose CRC mismatched plus slices of
   articles missing on every eligible server (a transient error or an article
   a fallback serves is never counted). If bad blocks exceed the recovery
   blocks named in the NZB, the job fails at once with "N blocks are damaged or
   missing but only M recovery blocks exist in this NZB; stopping early to save
   bandwidth". Checked at most every 100 ms.
4. Recovery. When the data files are done, the cheapest set of volumes (fewest
   bytes, exact knapsack) covering the bad blocks is released and downloaded in
   a second pass of the same scheduler; if one of them turns out to be
   incomplete, more are picked. A healthy job fetches none. The job is not
   failed for articles PAR2 can rebuild; without PAR2 the old behaviour holds.
5. `par2state` is saved before `OnDownloaded` (and when stopping early).
   `InlineComplete` is true only when every slice was proven by inline CRC.

Obfuscated names: a data file whose name is not in the set is tied to a set
file by decoded size plus the MD5 of its first 16 KiB, taken from its first
part (the scheduler fetches that part first for such files). Identical heads
and sizes stay unmatched.

Degraded (`InlineComplete` false, so the pipeline runs a full verify): a
resumed job (segments restored from a checkpoint were never fed; inline state
is not persisted), a data file that might be a set file under another name, or
an unusable PAR2 set.

CRC32 note: inline status is CRC-based (probability 2^-32 of missing random
corruption); the pipeline's MD5 verify remains the authority before repair.

## CPU cost on the healthy download

`go test -run xxx -bench BenchmarkInlineVerify -benchtime 20x -count 4 ./internal/engine/`

Release: 4 files of 8 MiB (32 MiB), 768000-byte articles, one 8-block recovery
volume, 8 connections, one loopback server. Apple M5 Max, macOS, Go 1.27.2,
arm64 (NEON CRC32). Process CPU time (user + system) per download:

| mode                        | CPU per run     | wall per run    |
| --------------------------- | --------------- | --------------- |
| without inline verification | 35.6 to 37.3 ms | 36.5 to 38.1 ms |
| with inline verification    | 37.0 to 38.7 ms | 30.4 to 35.2 ms |

Inline verification adds about 1.5 ms of CPU per 32 MiB (about 4%, or 0.05 ms
per MiB), within run-to-run noise of the wall time. It replaces a full
verification pass that would otherwise read and MD5 the whole download after
it finished.
