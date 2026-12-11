# Concurrent scenario: why a plain job waits while another is post-processed (GONZBD-106)

## Symptom

Benchmark scenario `concurrent` (job A: RAR with PAR2, submitted before job B: 10 plain files)
on the worker-24 RK3588 host: gonzbd took 7.0 s, 26.0 s and 32.9 s with nearly the same CPU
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
disk needs; the worker-24 re-run (GONZBD-106.2) shows how much of the 26-33 s that was.
