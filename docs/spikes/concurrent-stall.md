# Concurrent scenario: why a plain job waits while another is post-processed (GONZBD-106)

> **Historical record.** This page records an investigation as it stood when it
> was written. The code, defaults and numbers may have changed since; it is kept
> as the evidence behind a decision and is not updated. For current behaviour see
> [Architecture](../architecture.md) and [Configuration](../configuration.md); for
> current benchmark results see [Benchmark results](../performance.md).

## Symptom

Benchmark scenario `concurrent` (job A: RAR with PAR2, submitted before job B: 10 plain files)
on the 8-core ARM64 (RK3588) host: gonzbd took 7.0 s, 26.0 s and 32.9 s with nearly the same CPU
time (6.7-8.2 s). The 1 Hz series of the slow runs show the network at 0-100 MB/s with CPU
under 0.3 cores: the process was waiting, not working. Job A finished after 2.2-3.4 s in every
run; the extra time was spent on job B.

## Hypotheses, evidence, verdict

| #   | Hypothesis                                                                           | Evidence                                                                                                                                                                                         | Verdict                                                      |
| --- | ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------ |
| 1   | Jobs are scheduled one at a time (`MaxActiveJobs` = 1), so B waits for A             | By design; B should only wait for A's download, which is 1 s.                                                                                                                                    | Part of the cause: how long A holds the slot matters (see 7) |
| 2   | Post-processing retry backoff (`process()`, 2 s doubling, 8 tries) delays completion | Backoff runs only after a store error; none was logged in the local runs, and the 2-3.4 s A completion times rule it out for A. A tail wait of 4-8 s on B in the slow runs does not match 2+4+8. | Not shown; not the cause locally                             |
| 3   | Direct-unpack waits or polling                                                       | `need()` is event driven, `DirectUnpacked` waits for a worker that is already running. No timers.                                                                                                | Rejected                                                     |
| 4   | Worker `nice` starves the main process                                               | Workers are niced, the main process is not; B's fetching did not slow when A's worker ran (local run: B download time equal with and without A).                                                 | Rejected                                                     |
| 5   | Memory budget or write backlog held by A                                             | A's buffers are released as soon as A is written; the budget is 256 MiB against 56 MiB peak anonymous memory in the runs.                                                                        | Rejected                                                     |
| 6   | Low-disk pause (`spaceHeld`) or worker space admission                               | Needs less than 1 GiB free (default floor); not observable in the data. The slow runs show no 50 ms polling signature in CPU.                                                                    | Not shown                                                    |
| 7   | The download slot is held while the finished job fsyncs its files                    | Reproduced, see below.                                                                                                                                                                           | **Root cause**                                               |
| 8   | Harness polling or status reported late                                              | 100 ms polling; API p95 2-4 ms.                                                                                                                                                                  | Rejected                                                     |

## Reproduction

The compare harness on a laptop with a fast disk finishes the scenario in 1-2 s and shows
nothing. Throttling writes of the client's volume to 100 MB/s (`docker run --device-write-bps`,
a stand-in for a busy eMMC; harness patched locally, not committed) gives the cluster's picture:
bursts of 270-750 MB/s followed by 3 s with no network and no CPU. With timing logs in
`runJob` (temporary, not committed):

    14:37:55.98  job A download start
    14:37:56.12  job A: all articles fetched (run ended, 0.14 s)
    14:38:00.15  job A: final flush and file close done (took 4.03 s)
    14:38:00.26  job B download start        <- B waited 4.1 s for A's slot
    14:38:10.22  job B: download ended
    14:38:11.61  job B: final flush done (1.4 s)

## Root cause

`runJob` ends a download with a final checkpoint: it fsyncs every file of the job (the engine
fsyncs a file before it commits a bitmap that covers its writes, so that a checkpointed segment
is on disk) and then closes the files. The job occupied its `MaxActiveJobs` slot until that was
done. After a 256 MiB job, the fsync has to push all dirty data to the device; with a 2 GiB
cgroup (dirty limit about 400 MB) and a disk that is shared with other pods, that takes seconds
to tens of seconds. During that time no fetching happened at all: job B stayed queued although
every connection was idle. The same flush ends B's own run, which delays B's post-processing but
not other downloads. Wall time therefore depended on the disk's momentary speed, not on work the
process did, which is the pattern in the three runs (same CPU time, 7 s to 33 s).

SABnzbd does not fsync, which is why it is not exposed in the same way.

## Fix

The slot is released (`Engine.releaseSlot`) as soon as every article is fetched and written,
before the final checkpoint. The job keeps its run handle, so cancel and shutdown still reach it,
and it still hands off to post-processing only after the flush: durability ordering is
unchanged. The next queued job starts within one 250 ms scheduling tick.

`Options.SyncFile` is a test seam that replaces the fsync of a download file.

## Test

`TestDownloadDuringPostProcessing` (cmd/gonzbd, real serve and real worker processes): A is a
RAR5 set with PAR2, B is plain; A's first fsync takes 1.5 s. Asserts, over 5 repetitions, that B
starts downloading while A's fsync is still running, that B's download time stays within 20%
(plus 300 ms of poll and tick slack) of B alone, and that the total time varies by less than
50%. Before the fix B started at 2.95-2.98 s, after A's fsync ended at 2.78 s, and the wall time
was 5.1 s; after it B starts at 1.47 s and the wall time is 3.6 s.

## Limits of this diagnosis

The cluster host could not be inspected. The 100 MB/s throttle reproduces the shape (idle gaps,
low CPU, wall time set by the disk) and the slot hold, and the fix removes the part of the wait
that gonzbd added on top of the disk. Writing 1.5 GB to a slow disk still takes as long as the
disk needs; the re-run on the ARM64 node (GONZBD-106.2) shows how much of the 26-33 s that was.

## Sprint 10: job A variance (GONZBD-112)

### Symptom

After the slot fix, job B is fast but job A (RAR5 set, 256 MiB, with PAR2, submitted first)
completes after 24.3 s, 8.3 s and 28.5 s on the ARM64 node (RK3588, 8 cores, eMMC; container limited to
4 CPUs and 2 GiB; 1 provider, 20 connections). Per-run files:
`docs/benchmarks/results/2026-12-11-arm64-emmc-s9/concurrent__gonzbd__run{1,2,3}.json`. SABnzbd's
A took 13.0, 7.7 and 9.2 s, NZBGet's 11.6, 14.0 and 16.7 s in the same series.

### What the series show

- Not CPU: 8.1-8.2 CPU seconds over 24-29 s (about 0.3 cores of 4), 0.08 s throttled. The workers'
  `nice 10` therefore costs nothing here.
- The slow runs are disk bound: the received bytes advance 0-100 MB/s with stalls of 3-5 s at
  constant CPU (run 1: 707 MB at 4.2 s, 789 MB at 8.4 s; run 3: 775 MB at 5-10 s). Total output is
  1.5 GiB; at the 50-55 MB/s the eMMC sustained this is 27-30 s, which is B's wall time in every run.
- A finishes 0.9 s and 2.2 s before B in the two slow runs, and 16 s before it in the fast run:
  A is served late or early depending on how the writeback of B's data and A's data interleave.
- The series have no disk counters, so the per-stage times of A (fsync, extract, publish) on the
  device could not be separated. That has to come from the next run on the ARM64 node.

### Causes found in the code

1. **The slot was not released while an fsync was in flight.** `run()` joined the checkpoint loop
   (`aux.Wait()`) before returning. A periodic checkpoint that started just before the last
   article (it is kicked by the segment count and every 5 s) was a blocking fsync, and the slot
   stayed held until it returned. Reproduced: with an fsync that takes 2.7 s, B started at 4.47 s,
   after A had completed, instead of 1.7 s.
2. **A's final fsync shares the disk with B's writes.** B starts one tick after A's last article
   and writes at network speed while A's 256 MiB are flushed. A device that serves two streams
   gives each half; A's flush takes twice as long as alone, and the variance follows B's backlog.
3. **Unsynced data per job was bounded by segments, not bytes.** `CheckpointBatch` is 2000
   segments, about 750 MB; at 300 MB/s a job reaches that in 2.5 s. The backlog of dirty pages
   ahead of another job's fsync, and the dirty-page throttle that all writers (the extract worker
   included) fall under, grew with it.

Hypotheses ruled out by the numbers: worker niceness, CPU limits, post-processing queueing
(the worker limits are 1 repair and 2 extract and nothing else ran in the pipeline), PAR2 verify re-reading
files (the inline verification marks the set healthy; no worker is started), direct unpack waiting
for volumes.

### Fix

- `run()` no longer joins the checkpoint loop; `runJob` joins it before the next run and before
  closing files (`jobRun.ckpt`). `flush` is serialised (`flushMu`) so the final checkpoint cannot
  pass a periodic one that is still syncing.
- A final checkpoint has priority on the disk (`internal/engine/flushprio.go`): while one runs,
  the writers of other jobs wait, at most one checkpoint interval per flush. Their fetching
  continues until the memory budget is full. B pays at most A's flush time, which the disk would
  have charged it anyway while the device is saturated.
- The unsynced data of a job is bounded in bytes (`Options.CheckpointBytes`, default 64 MiB): a
  checkpoint starts at that size and the job's writers wait at twice it
  (`jobRun.throttleDirty`).

### Test

`TestPostProcessingDuringDownload` (cmd/gonzbd, real serve and workers): the engine's write path
and fsync run on a modelled disk (`simDisk`: 8 MiB/s shared fairly between fsyncs and background
writeback, dirty throttle at 64 MiB). A is 32 MiB, B is 48 MiB. The time from A's last write to its
completion must stay within 50% (plus 300 ms) of A alone. Local result on a laptop: A alone 2.74 s;
with B 2.74 s and 2.75 s; with the writer priority disabled 4.73 s and 4.70 s (fails). The model
shows the mechanism; it is not a measurement of an eMMC. `TestDownloadDuringPostProcessing` still
requires B to start during A's fsync; its limit for B's download now adds the hold by A's fsync.

### Not verified

The effect on the ARM64 node is open until the scenario is re-run there. The cluster's disk series
(iostat or `/proc/pressure/io`) should be added to the harness samples to separate A's stages.

## Lab run with per-job times (2026-12-12)

Raw data: `docs/benchmarks/runs/2026-12-12-arm64-emmc-sprint11/main-31ded95/`
(the ARM64 node, harness with per-job completion times, GONZBD-114). Job A (the
RAR+PAR2 job) completed at, per run:

| Client  | Run 1 |  Run 2 |  Run 3 |
| ------- | ----: | -----: | -----: |
| gonzbd  | 2.2 s | 13.6 s | 11.4 s |
| SABnzbd | 4.3 s |  4.3 s | 11.9 s |
| NZBGet  | 6.7 s | 13.1 s |  7.3 s |

The eMMC slowed during the round (job B took 7-8 s for gonzbd and SABnzbd in
the first run and 16-31 s later, for every client), so the spread is not only
gonzbd's. On the fast disk of run 1 gonzbd finished job A first. Three runs on
a disk whose speed changes mid-round cannot show whether job A's spread is
smaller than before; a node with steady storage is needed for that.
