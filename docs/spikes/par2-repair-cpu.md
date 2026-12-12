# PAR2 verify and repair CPU (GONZBD-123)

In the comparison's par2-repair scenario on the 8-core RK3588 host gonzbd used
20.1 CPU seconds (cgroup user+sys over download, verify and repair) against
17.9 (SABnzbd) and 14.2 (NZBGet), at a competitive wall time
(`docs/benchmarks/notes.md`). This records where the post-download CPU goes,
what was removed, and what is left.

> Measured in Docker on an Apple M5 Max (linux/arm64, `--cpus 8`,
> `GOMAXPROCS=8`) with synthetic data on local disk. The RK3588 (4x A76 + 4x
> A55) was **not** available: absolute numbers differ there, and its CPUs lack
> SHA3, so it runs `neon-clmul` instead of `neon-clmul-sha3` (same speed in
> `internal/gf16/README.md`). The download side of the 20.1 s is out of scope
> here. Not a speed claim (AGENTS.md, "Performance claims").

## The scenario's parameters

`test/compare/corpus/corpus.go`, `par2-repair`: one provider, 8 files, 512 MiB
in total (`-size`), articles of 384000 bytes, PAR2 slice size equal to the
article size (so one lost article is one bad slice), 10 % recovery in 4 volumes,
4 % of the data articles withheld from every provider. Mirrored by:

```
gonzbd bench -scenario par2-repair -size 512MiB -files 8 -missing 0.04 \
  -recovery 10 -slicesize 384000 -articlesize 384000
```

That is 1400 data slices, 140 recovery slices, 56 bad slices (4.0 %).

## Where the bytes go (before the change)

Every byte of the 512 MiB, from download to publish, for a job that lost
articles (so inline verification does not prove it healthy, `par2state.Healthy`
is false and the pipeline runs the workers):

| Step                                       | Work per byte                                                                                                                                                     |
| ------------------------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| download (engine)                          | yEnc decode, one CRC32 for the inline verifier, one write                                                                                                         |
| verify stage (`gonzbd repair`, VerifyOnly) | one read, **two MD5** (per-slice and whole-file) and one CRC32                                                                                                    |
| repair stage (`gonzbd repair`)             | parse the set again; read every input slice of a rebuilt file, write it to the temp file, multiply it into every recovery buffer (GF mul-add); read recovery data |
| final check                                | re-read every rebuilt file, **one MD5** over the whole file, then rename                                                                                          |

So an MD5 pass over the data ran three times, a read happened four to five
times (page cache), and GF(2^16) multiply-accumulate ran N x k times (1344
good inputs x 56 buffers x 384000 bytes = 29 GB of multiplied source bytes).

Minimum for the same guarantees: GF work is inherent (every good input into
every recovery buffer; N x k). MD5: once to classify the slices and once over
the rebuilt output, i.e. two passes, not three. The inline CRC32s are not
persisted per slice (only counts), so verify cannot reuse them.

## Profile (arm64, GOMAXPROCS=8, pprof of verify + repair, 512 MiB set)

| Share of CPU | Where                                                              |
| -----------: | ------------------------------------------------------------------ |
|         46 % | `crypto/md5.block`: verify (2 passes) and the final whole-file MD5 |
|         43 % | GF(2^16) mul-add in C (`gf16_c_muladd`, kernel `neon-clmul-sha3`)  |
|          9 % | read/pwrite syscalls (copying the good slices into the output)     |
|          2 % | CRC32 (hardware `ieeeUpdate`)                                      |

- **Kernel**: arm64 uses the NEON kernels (`neon-clmul-sha3` where the CPU has
  SHA3, else `neon-clmul`), not the pure-Go or reference path. 23 GB/s per
  core in the micro-benchmark.
- **Threads**: `Repair` and `Verify` use `GOMAXPROCS` workers (the cgroup quota
  in Go 1.25+). No spinning or busy-waiting showed in the profile: the CPU time
  is MD5, the C kernel and syscalls. Wall time is bounded by the slowest core
  because byte ranges are split evenly; on big.LITTLE that is an A55. Total
  CPU does not rise with the thread count.
- **Redundant work found**: (1) verify hashed every byte with MD5 twice, once
  per slice and once for the whole file, although whole-file MD5 is useless for
  a file that already has a bad slice, and per-slice MD5 is useless for a file
  whose whole-file MD5 matches; (2) the GF kernel was called once per
  (input, recovery buffer) pair, so each recovery buffer range was loaded and
  stored once per input.

## Changes

1. **Verify hashes each byte with MD5 at most once** (`internal/par2/verify.go`,
   `checkFile`). One CRC32 pass classifies the slices (a CRC mismatch is damage
   for certain). If every slice CRC and the length match, the whole-file MD5
   decides and, on a match, proves every slice good. Otherwise only the slices
   whose CRC matched are confirmed by their PAR2 MD5 (re-reading just those).
   A CRC is never accepted as proof of a good slice, and a file is intact only
   by its whole-file MD5. Cost: a damaged file is read twice (CRC pass, then MD5
   pass); on a cold cache that is extra I/O, on a warm one it is a memcpy.
2. **Repair multiplies in batches** (`internal/par2/repair.go`). Inputs are read
   into up to 16 per-worker buffers (at most 4 MiB per worker) and applied with
   `MulAddMulti`, one pass over each recovery buffer per batch (the NEON kernel
   does about 40 GB/s with 16 sources against 23 GB/s with one). A `GF16`
   without `MulAddMulti` (the table reference) still works one input at a time.
   Peak heap grows by about 10 to 16 MiB at 8 threads.

The final whole-file MD5 of every rebuilt file before the rename is unchanged:
it stays the authority for publication. Skipping it in favour of per-slice
checks (good slices from verify, rebuilt slices against their PAR2 MD5) would
be a real saving but gives a weaker guarantee (the copied bytes are read after
verify ran), so it was not done.

`TestVerifyMD5StaysAuthority` pins the guarantee: a slice whose CRC matches but
whose PAR2 MD5 does not is reported damaged, and a file whose CRCs all match is
intact only through its whole-file MD5.

## Benchmarks

Docker `golang:1.27-bookworm`, linux/arm64 on the M5 Max, `--cpus 8
GOMAXPROCS=8`. CPU is process user+system.

`go test -run xxx -bench 'BenchmarkRepair$/size=256MiB' -benchtime 8x -count 3
./internal/par2` (parse + verify + repair of 4 files, 256 KiB slices; three
runs each, all within 3 %):

| Case                 | before: CPU / wall          | after: CPU / wall           |
| -------------------- | --------------------------- | --------------------------- |
| 256 MiB, 5 % damage  | 1.98 to 2.05 s / 452-482 ms | 1.36 to 1.39 s / 354-358 ms |
| 256 MiB, 10 % damage | 2.90 to 2.93 s / 577-647 ms | 1.95 to 1.99 s / 422-459 ms |

`gonzbd bench -scenario par2-repair` with the scenario's parameters above (the
repair process alone; three runs each; "verify + repair" is what the pipeline
runs, "total" adds the diagnostic re-verify of the bench):

| Phase           | before CPU     | after CPU      |
| --------------- | -------------- | -------------- |
| verify          | 1.53 to 1.58 s | 0.90 to 1.00 s |
| repair          | 3.13 to 3.25 s | 2.31 to 2.46 s |
| verify + repair | 4.7 s          | 3.4 s (-29 %)  |
| total (bench)   | 6.06 to 6.19 s | 4.15 to 4.21 s |
| verify wall     | 187-199 ms     | 109-122 ms     |
| repair wall     | 641-715 ms     | 492-565 ms     |

Repair peak RSS rose from 42-48 MiB to 56-63 MiB.

## What is left

- MD5 is still about 45 % of the post-download CPU (two passes). A 4-lane NEON
  multi-buffer MD5 for the per-slice pass (slices are independent) is the next
  candidate, and a cgo MD5 only pays off if it beats Go's assembly per core.
  The whole-file MD5 is sequential and cannot be vectorised that way.
- GF mul-add is inherent at N x k; the kernel is already NEON-bound.
- The good slices of a rebuilt file are read and written once to the temp
  file. Patching only the bad slices in place would save that copy but give up
  the atomic rename (AGENTS.md durability ordering), so it is not proposed.
- `ParseDir` runs in both worker invocations (about 60 ms here); persisting the
  parsed set between the stages is a smaller saving.
- Re-run on the RK3588 host to confirm; this was not done here.
