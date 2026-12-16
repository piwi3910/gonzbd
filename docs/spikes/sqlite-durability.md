# Spike GONZBD-5: SQLite durability mode under crash

> **Historical record.** This page records an investigation as it stood when it
> was written. The code, defaults and numbers may have changed since; it is kept
> as the evidence behind a decision and is not updated. For current behaviour see
> [Architecture](../architecture.md) and [Configuration](../configuration.md); for
> current benchmark results see [Benchmark results](../performance.md).

Status: complete, 2026-12-10. Recommendation at the end (ADR draft).

Question: which `PRAGMA synchronous` setting should the single writer
connection use, given AGENTS.md's durability ordering ("an API submission is
acknowledged only after it is durably recorded", checkpoints are bounded-interval
and re-fetchable)?

Candidates, both with `journal_mode=WAL`:

- `synchronous=NORMAL` (current behaviour of `store.Open`)
- `synchronous=FULL`

## What was built

- `store.OpenWith(ctx, path, store.Options{Synchronous, FullFsync})`.
  `Open` now defaults to FULL (applied with this spike's PR). `Synchronous` accepts NORMAL or
  FULL (anything else, notably OFF, is rejected). `FullFsync` sets
  `PRAGMA fullfsync=ON` on the writer connection (macOS only matters, see below).
- `test/crash`: the kill -9 harness (`main.go`), a smoke test
  (`TestCrashHarnessSmoke`, skipped under `-short`, about 3 s) and benchmarks
  (`bench_test.go`, `fsync_darwin_test.go`).

### Harness

```
go run ./test/crash -iterations 1000 -mode NORMAL   # or FULL
```

Flags: `-iterations`, `-mode`, `-min-ms` (5), `-max-ms` (300), `-dir`. Exit code
1 if anything is lost, torn, or fails to open. The binary re-execs itself as the
child (env `GONZBD_CRASH_CHILD`); the test binary does the same through
`TestMain`.

Child loop, against a real `store` and `job.Repo`:

1. `repo.Create` (or every 4th loop `repo.SubmitBatch` of 3 jobs) with a 2 KiB
   incompressible NZB payload. Only after it returns does the child print
   `ACK <id>` on unbuffered stdout. This models "acknowledged to the client".
2. A checkpoint-shaped transaction: 4 `download_files` upserts with a 1 KiB blob
   each (same SQL as `engine.writeCheckpoints`), the blob starting with a
   sequence number. After commit it prints `CKPT <seq>`.

Parent: waits for the first ACK, sleeps a uniform random 5..300 ms, sends
SIGKILL, drains the pipe, reopens the DB with `store.Open` and checks:

- every printed ACK id exists in `jobs` (lost ACK otherwise);
- the four checkpoint rows exist, agree with each other (else torn) and carry a
  sequence >= the last printed `CKPT` (else lost checkpoint; the shortfall in
  sequence numbers is also summed);
- the database opens and `PRAGMA integrity_check` returns `ok`.

The database is reused across iterations (so every reopen replays the WAL left
by the previous kill) and recreated every 100 iterations to bound its size.
The kill can land anywhere: mid-statement, mid-commit, mid-WAL-checkpoint.

## Results: crash harness (SIGKILL)

Run on the machine below, 2,000 iterations per mode.

| Mode         | Iterations | Acked submissions checked | Lost ACKs | Lost checkpoints | Torn checkpoints | Open errors | Integrity errors |
| ------------ | ---------: | ------------------------: | --------: | ---------------: | ---------------: | ----------: | ---------------: |
| WAL + NORMAL |       2000 |                   769,726 |         0 |                0 |                0 |           0 |                0 |
| WAL + FULL   |       2000 |                   620,987 |         0 |                0 |                0 |           0 |                0 |

(FULL: 1,998 iterations reached a first checkpoint before the kill; 2 were
killed between the first ACK and the first `CKPT`, so had nothing to check.)

### What this does and does not show

SIGKILL kills the process, not the machine. Everything the process handed to
`write(2)` is already in the OS page cache and survives, whatever the sync
mode. So **this harness cannot distinguish NORMAL from FULL**, and a zero in
both rows is the expected result. It does establish:

- both modes are safe against process crash, including kills in the middle of a
  commit or WAL checkpoint (no corruption, no torn batch, WAL recovery works
  repeatedly on the same file);
- the app-level ordering (commit, then print/ack) holds.

It says nothing about **power loss or kernel panic**, which is where the modes
differ. I could not test that here: no dm-flakey / loop-device fault injection
on macOS, and a VM would only simulate the guest cache. The power-loss argument
below therefore rests on the SQLite documentation, not on measurement.

### Power loss, from the SQLite docs

- WAL + `synchronous=FULL`: the WAL is fsynced on every commit. A committed
  transaction survives power loss.
- WAL + `synchronous=NORMAL`: the WAL is fsynced only when it is checkpointed
  into the database file (default every 1000 pages). The database stays
  consistent (never corrupt), but the last transactions committed since the
  previous WAL sync can roll back after power loss. "Durable" in the
  application-crash sense, not in the power-loss sense
  ([pragma synchronous](https://www.sqlite.org/pragma.html#pragma_synchronous),
  [WAL](https://www.sqlite.org/wal.html), section on durability).
- Therefore NORMAL can lose an acknowledged submission on power loss. That
  contradicts AGENTS.md ("acknowledged only after it is durably recorded") if
  "durably" is read as surviving power loss, which is the only meaningful
  reading of the word for a queue the user relies on after a reboot.
- A lost checkpoint is benign by design: the engine fsyncs the data file before
  committing the bitmap, so a rolled-back bitmap just means some segments are
  fetched again. (The reverse, bitmap ahead of data, cannot happen because of
  the fsync-then-commit order. NORMAL rolling back whole WAL tail commits keeps
  that property.)

### macOS: fsync is not a flush

The driver (mattn/go-sqlite3 v1.14.53) compiles SQLite with
`SQLITE_DEFAULT_WAL_SYNCHRONOUS=1` (NORMAL) and does not enable
`PRAGMA fullfsync`. In SQLite's unix VFS (`full_fsync`) F_FULLFSYNC is only
issued when the pager's fullfsync flag is on; otherwise it calls plain
`fsync(2)`, which on macOS does not flush the drive's write cache. So on macOS
the default `synchronous=FULL` is **not** power-loss durable either; it needs
`fullfsync=ON` (`Options.FullFsync`). Measured on this machine:

| Primitive (4 KiB append + sync)          | Latency |
| ---------------------------------------- | ------: |
| `fsync(2)`                               |   52 us |
| `F_FULLFSYNC` (Go `File.Sync` on darwin) |  4.2 ms |

Note Go's `os.File.Sync` already uses F_FULLFSYNC on darwin, so the engine's
data-file fsyncs are full flushes in dev while SQLite's WAL syncs are not,
unless `FullFsync` is set. Production is Linux, where fullfsync does not exist
and `fsync` is the barrier; the option is a no-op there.

## Results: write throughput

Hardware: Apple M5 Max (18 cores), 48 GiB RAM, internal Apple SSD (APFS, solid
state), macOS 26.7.2, Go 1.27.2 darwin/arm64, mattn/go-sqlite3 v1.14.53 (cgo).
Database in the system temp dir (same APFS volume). Command:

```
go test ./test/crash -run xxx -bench 'Submit|Checkpoint' -benchtime 2s
go test ./test/crash -run xxx -bench Fsync
```

Single run each (`-count 1`), run alone on an otherwise idle machine; treat
differences under about 10 % as noise. One writer connection, one transaction
per op, so ops/s = 1 / latency.

### Job submission (`repo.Create`, one commit, 2 KiB NZB)

| Mode               | us/op | submissions/s |
| ------------------ | ----: | ------------: |
| NORMAL             |   215 |         4,650 |
| FULL               |   221 |         4,520 |
| NORMAL + fullfsync |   307 |         3,260 |
| FULL + fullfsync   | 4,104 |           244 |

### Checkpoint batch (N `download_files` upserts, 1 KiB blob each, one tx)

| Mode               |               1 row |             10 rows |            100 rows |
| ------------------ | ------------------: | ------------------: | ------------------: |
| NORMAL             | 13 us (76,700 tx/s) | 62 us (16,000 tx/s) | 476 us (2,100 tx/s) |
| FULL               | 82 us (12,200 tx/s) | 116 us (8,600 tx/s) | 870 us (1,150 tx/s) |
| NORMAL + fullfsync | 25 us (40,600 tx/s) | 113 us (8,900 tx/s) | 850 us (1,180 tx/s) |
| FULL + fullfsync   | 3,516 us (284 tx/s) | 3,910 us (256 tx/s) | 4,313 us (232 tx/s) |

(Does not include the data-file fsync that precedes the commit in the engine's
flush; that cost is the same in all modes.)

Reading: on this machine plain-fsync FULL costs about 70 us per commit
(50 us fsync plus overhead), invisible for submissions (dominated by the
insert, gzip and history rows) and small for checkpoints. The engine flushes a
job at most every `CheckpointInterval` (and per `CheckpointBatch` segments), so
even at 4 ms per commit (FULL + F_FULLFSYNC) the budget is a few commits per
second per job, well under the cost of the data-file fsyncs the flush already
performs. **Not measured: Linux ext4/xfs on NVMe or the target NAS disks.** The
macOS numbers show the structure of the cost (one extra sync per commit) but
not Linux magnitudes. Re-run the two commands above on the benchmark hardware
(the `internal/bench` target) before treating the Linux cost as known;
`GONZBD_BENCH_DIR=/path` selects the volume.

## Limits of this spike

- Process-crash only; power loss argued from docs, not measured.
- Throughput measured on macOS/APFS only.
- One-writer, small transactions; no contention with the read pool during the
  crash runs (readers do not affect writer durability).
- fsync counts per commit were not instrumented (no dtruss/strace here); the
  per-commit sync behaviour is as documented by SQLite and consistent with the
  latency table (FULL adds roughly one fsync latency per commit).

---

## ADR draft: Use WAL with synchronous=FULL for the SQLite writer

Status: proposed. Refines GONZBD-ADR-9 (cgo SQLite); supersedes nothing.

### Context

AGENTS.md requires that an API submission is acknowledged only after it is
durably recorded, and that download progress is checkpointed at bounded
intervals. The store opens one writer connection in WAL mode with
`synchronous=NORMAL`.

Spike GONZBD-5 ran 2,000 kill -9 iterations per mode (NORMAL and FULL) against
the real `job.Repo` and a checkpoint-shaped write pattern: 0 lost acknowledged
submissions, 0 lost or torn checkpoints, 0 open or integrity errors in either
mode. That result is expected and does not separate the modes: SIGKILL leaves
the page cache intact. The modes differ only on power loss or kernel panic.
Per the SQLite documentation, WAL + NORMAL never corrupts the database but can
roll back the most recent commits (those since the last WAL sync) after power
loss, including an acknowledged submission. WAL + FULL syncs the WAL on every
commit and keeps them.

Cost on the dev machine (Apple M5 Max, APFS): FULL adds about 6 us to a
submission (215 vs 221 us) and about 70 us to a small checkpoint transaction
(13 vs 82 us for one row). On macOS this is plain `fsync`, which does not flush
the drive cache; with `fullfsync=ON` a FULL commit costs about 4 ms. Linux
numbers were not measured.

### Decision

Open the writer connection with `journal_mode=WAL` and `synchronous=FULL` by
default. Keep `store.Options{Synchronous}` so NORMAL stays selectable (for
benchmarks and for operators who knowingly trade power-loss durability for
write throughput), and reject OFF.

A single mode serves submissions and checkpoints. A per-transaction mix
(FULL for submissions, NORMAL for checkpoints) was considered: `PRAGMA
synchronous` is per connection and cannot change inside a transaction, so it
would mean toggling the pragma on the one writer connection between
transactions, and it buys little because a checkpoint commit under FULL is
cheap next to the data-file fsyncs the flush already does. Revisit only if a
Linux run on the benchmark hardware shows checkpoint commits materially
limiting throughput; the lost-checkpoint case is safe to relax because lost
bitmap rows only cause re-download.

On macOS development builds, set `Options.FullFsync` (off by default) when
power-loss durability matters; without it neither mode survives power loss
there. Production images are Linux, where the option does nothing.

### Consequences

- An acknowledged submission survives power loss and kernel panic on Linux
  (assuming the storage honours fsync), which satisfies AGENTS.md's durability
  ordering as written.
- Every commit costs one WAL fsync. Expected to be small for submissions and
  occasional checkpoint flushes; to be confirmed on the Linux benchmark
  hardware with `go test ./test/crash -bench`. If it is not small, the
  per-connection pragma toggle above is the escape hatch.
- `store.Open` (and therefore `cmd/gonzbd`) defaults to FULL; this was
  applied in the same PR as the spike.
- The crash harness stays in the repo as a regression check for ordering and
  recovery (`TestCrashHarnessSmoke` in CI). It does not test power loss; that
  remains argued from SQLite's documented behaviour and the storage stack.
- macOS developers get a durability weaker than production unless they enable
  `FullFsync`; documented, not enforced.
