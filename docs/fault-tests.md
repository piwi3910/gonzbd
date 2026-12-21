# Fault-injection tests

`test/fault` is the black-box fault suite (GONZBD-95). It builds the real
`gonzbd` binary once and runs `gonzbd serve` as a subprocess against
in-process NNTP servers (`internal/nntptest`), so every kill is a real
`kill -9` of a real process and every worker is a real child. Output is
always compared byte for byte with what was posted.

```sh
go test ./test/fault -count=1 -v                         # the suite, about 30 s
GONZBD_FAULT_CYCLES=100 go test ./test/fault -run TestRestartCycles -v -timeout 40m
GONZBD_FAULT_SEED=<seed> ...                             # replay a run
```

CI: `.github/workflows/fault.yml` runs the suite and 5 cycles on pull
requests that touch the recovery-critical packages (`internal/engine`,
`postproc`, `worker`, `stages`, `store`, `events`, `test/fault` and
`cmd/gonzbd`), and the suite plus 100 cycles every night and on demand. Both
run on an amd64 and an arm64 runner.

## Failure modes

The modes come from the spec: §14 (persistence and recovery), §16
(termination and child processes) and §18 (launch criteria 6, 7 and 8).

| Failure mode                                     | Spec                   | Subtest of `TestFaultSuite`                                                                                         | What is asserted                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              |
| ------------------------------------------------ | ---------------------- | ------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| (a) Process crash (SIGKILL) mid-download         | §14, §18.6             | `a_crash_mid_download`                                                                                              | After the kill nothing is in the complete dir. After the restart the job is not reported completed, resumes from the checkpoints (it fetches at most the articles no committed checkpoint recorded, plus the ones that were in flight: the kill waits for a checkpoint to have committed, and the allowance comes from what that checkpoint recorded, not from the clock), completes, and the output is byte-identical.                                                                                                                                       |
| (a) Slow disk, crash mid-download                | §14, §18.6             | `a_crash_mid_download_slow_fsync`                                                                                   | The same crash with every data fsync delayed by 1.5 s: the checkpoints lag far behind the download, so the restart fetches most articles again, which is allowed (ADR-10 records a segment only once its file is fsynced), and still no more than the checkpoint recorded; completes byte-identical.                                                                                                                                                                                                                                                          |
| (b) Crash while a post-processing worker runs    | §14, §16, §18.6, §18.7 | `b_crash_during_extract`                                                                                            | SIGKILL while the extract worker runs: on Linux the worker dies with its supervisor (Pdeathsig, no orphan); complete dir stays empty; the restart re-runs the stage (two recorded extract attempts), and the output is byte-identical.                                                                                                                                                                                                                                                                                                                        |
| (c) Crash during publication                     | §14, §18.6             | `c_crash_before_publish`                                                                                            | Killed just before the atomic rename: the complete dir is empty, the restart completes the job, output published exactly once, byte-identical, no leftover in incomplete.                                                                                                                                                                                                                                                                                                                                                                                     |
| (c) Crash during publication                     | §14, §18.6             | `c_crash_after_publish`                                                                                             | Killed after the rename but before the job is recorded completed: the output is whole at the kill; the restart completes the job without publishing it a second time (no `(2)` directory), byte-identical.                                                                                                                                                                                                                                                                                                                                                    |
| (c) Lazy tail commits lost                       | §14, §18.6             | `c_lost_tail_states_keep_bitmaps`, `c_lost_tail_states_and_bitmaps`                                                 | Killed with the finalize stage entered, then the database is put back as a power failure leaves it when the lazy commits of the tail never reached the disk: the job is downloading again, the finalize attempt and the finalizing history rows are gone (and, in the second case, the checkpoints). The restart requeues the job and completes it from its files: nothing is fetched again when the checkpoints survived, at most every article when they did not; the output is byte-identical, published once, and the job was never recorded as `failed`. |
| (c) Archives not fsynced at the final checkpoint | §14, §18.6             | `c_archive_killed_during_extract`, `c_archive_power_loss_before_destination`, `c_archive_kept_in_output_is_fsynced` | The final checkpoint skips the fsync and the checkpoint rows of archive volumes that extraction consumes and marks the job (`archives_unsynced`). Killed while the extract worker runs, or with the finalize stage entered and the archive zeroed as after a power failure, the restart downloads the archive again instead of extracting from it and publishes the payload once, byte-identical, and the marker is gone. With clean-up of archives off (archives are published) there is no marker.                                                          |
| (d) Disk full on the incomplete dir              | §18.8                  | `d_disk_full`                                                                                                       | Free space drops below the floor mid-download: the job goes to `waiting_for_space` with an explanation, no further articles are fetched, job data is not deleted, the wait survives a SIGKILL and restart, and when space returns the job resumes and completes byte-identical.                                                                                                                                                                                                                                                                               |
| (e) Provider outage, returns                     | §18.5                  | `e_provider_outage_recovers`                                                                                        | The only provider refuses connections for 1.5 s mid-download: the job never fails, the engine retries with backoff and the output is byte-identical.                                                                                                                                                                                                                                                                                                                                                                                                          |
| (e) Primary down, fallback configured            | §18.5                  | `e_primary_down_fallback_serves`                                                                                    | The primary never answers: the fallback serves every article, the primary sees none, output byte-identical. Three consecutive connection failures mark the primary down, so the articles go to the fallback without each spending its retries on the dead server: 10 articles finish in about 0.4 s (about 16 s before GONZBD-107). The test logs the time to fall back and fails above 5 s.                                                                                                                                                                  |
| (e) Permanent outage                             | §18.5                  | `e_permanent_outage_fails_clearly`                                                                                  | After the retry policy the job is `failed` with an explanation naming the articles that could not be fetched (it is not stuck); gonzbd stays up and serving; nothing is published.                                                                                                                                                                                                                                                                                                                                                                            |
| (f) Worker killed (SIGKILL)                      | §14, §18.7             | `f_worker_sigkill_is_retried`                                                                                       | The extract worker is killed from outside: the stage is retried (attempt 1 failed with an error and its log kept, attempt 2 ok), the job completes, the main process stays ready and serving.                                                                                                                                                                                                                                                                                                                                                                 |
| (f) Worker native crash (SIGSEGV)                | §14, §18.7             | `f_worker_segfault_is_retried`                                                                                      | Same for a segfaulting worker: one failed attempt with a recorded error, one ok, main process unaffected.                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| (f) Worker keeps crashing                        | §14                    | `f_worker_always_crashes`                                                                                           | After 3 attempts the job fails with `extract failed after 3 attempts`; three failed attempts are logged; the downloaded files are kept for a retry; nothing is published; main process unaffected.                                                                                                                                                                                                                                                                                                                                                            |
| (f) Graceful stop with a running worker          | §16, §18.7             | `f_sigterm_reaps_worker`                                                                                            | SIGTERM while a worker runs: gonzbd exits within the shutdown period, the worker is gone (no orphan), and the next start finishes the job.                                                                                                                                                                                                                                                                                                                                                                                                                    |
| (c) Never failed on the way back                 | §14, §16               | `c_crash_before_publish`                                                                                            | Every crash-and-restart case that completes also checks the job history: a job that resumed after a restart was never recorded as `failed` (a polling client would report it as failed). The restart cycles run a slow worker so kills land inside repair and extraction.                                                                                                                                                                                                                                                                                     |
| (g) SSE connection drops                         | §15 live updates       | `g_sse_client_drop`                                                                                                 | The stream is cut mid-job and the job finishes unseen: the reconnect (with `Last-Event-ID`) gets `hello` with `gap=true` and a later sequence, the state it then loads shows the terminal state, and a client that is current is not told there is a gap.                                                                                                                                                                                                                                                                                                     |
| (g) Server restart under an open stream          | §14, §16               | `g_sse_server_restart`                                                                                              | The stream ends when the server is killed; after the restart the reconnect gets `hello` first and then the job's `completed` state as an event; the API agrees.                                                                                                                                                                                                                                                                                                                                                                                               |
| (h) Database locked or busy                      | §14                    | `h_database_locked`                                                                                                 | Another process holds the SQLite write lock during a download: reads keep working, a submission that waits out a short lock succeeds, a submission that outlives the busy timeout fails loudly and leaves no job behind, and in-flight and queued jobs still complete byte-identical.                                                                                                                                                                                                                                                                         |
| (h) Database locked at completion                | §14                    | `h_database_locked_at_completion`                                                                                   | The lock hits exactly when the published output must be recorded: the failure is logged, the pipeline is retried, the job completes (not stranded in `finalizing`) and the output exists once.                                                                                                                                                                                                                                                                                                                                                                |

One more test in the package, `TestCompleteDirIgnoresTheDiskProbe`, checks the
helper that tells a real leftover in the complete folder from the file of the
write probe of the system health report (`internal/syshealth`).

The in-process test server can also answer a chosen `BODY` or `ARTICLE` request
with `500` and keep the connection (`Options.Error500`), as some providers do
for a random request; `internal/nntp` and `internal/engine` use it to check that
such a reply is retried on the same server, falls back to `ARTICLE`, and counts
as a failure only when the retries run out.

Slow storage (§17) is a benchmark dimension, not a recovery failure mode; it
is not part of this suite.

## Repeated restarts

`TestRestartCycles` submits a stream of jobs (plain files of random size and
zip releases that go through the extract worker) and sends `kill -9` at a
random moment (seeded, the seed is logged) in every cycle, sometimes in the
middle of a submission. After the last cycle it lets the queue drain and
asserts:

- every acknowledged submission still exists, and none is `failed`;
- every job is `completed`, and the complete dir holds exactly one directory
  per job with byte-identical files (no duplicates, no staging leftovers, no
  missing or corrupt file);
- a submission whose acknowledgement was lost to the kill either does not
  exist or is a complete, correct job;
- the incomplete dir is empty and the history lists exactly the completed jobs.

`GONZBD_FAULT_CYCLES` sets the number of cycles (default 5, nightly 100).
To keep a stage from failing merely because many kills hit it, the cycle test
raises the post-processing attempt limit (restarts count as attempts).

## Test hooks in the product

The suite needs a few failure injection points inside the process. They
live in `cmd/gonzbd/faulttest.go`, which carries `//go:build faulttest`:
release binaries do not contain them. The suite builds its binary with
`-tags faulttest`. All are inert unless their environment variable is set.

| Variable                                                   | Effect                                                                                                                            |
| ---------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------- |
| `GONZBD_TEST_ENGINE`                                       | `checkpoint`, `backoff`, `space` (durations) and `attempts` for the engine: fast checkpoints, retries and space polls.            |
| `GONZBD_TEST_FREE_SPACE_FILE`                              | The engine reads the free bytes from this file (a simulated full disk; no root, tmpfs or loop device needed).                     |
| `GONZBD_TEST_STAGE_BACKOFF`, `GONZBD_TEST_STAGE_ATTEMPTS`  | Post-processing retry backoff and attempt limit.                                                                                  |
| `GONZBD_TEST_HOLD`, `_HOLD_MARKER`, `_HOLD_FOR`            | `before-publish` / `after-publish`: pause around the atomic publication (touching the marker file) so a kill lands exactly there. |
| `GONZBD_TEST_WORKER_DIR`, `_WORKER_DELAY`, `_WORKER_CRASH` | Workers record their pid, idle for a delay (a window to kill them) and can die of SIGSEGV (`segv:N`: the first N).                |

Other tests in `cmd/gonzbd` use two more variables that are not part of this
suite: `GONZBD_TEST_AS_GONZBD=1` makes the test binary act as `gonzbd` for the
worker supervisor, and `GONZBD_TEST_SLOW_WORKER` names a file in which `serve`
starts one slow worker for the shutdown tests.

Product code carries two neutral seams for them: `engineOptionsHook` in
`cmd/gonzbd/app.go` and `workerStartHook` in `cmd/gonzbd/worker.go`.

The binary under test is deliberately not named `gonzbd` (`faultd`), so a
stray `pkill gonzbd` on a shared machine cannot hit the suite.

## Bugs the suite found

- A store error (database locked) after the output was published left the
  job in `finalizing` until the next restart, and the error was never
  logged: the log guard in `app.process` and `app.goRun` was inverted and
  only logged cancellations. Post-processing is now repeated with backoff on
  such errors, `Finalize` recognises an already published output, and real
  errors are logged. Covered by `h_database_locked_at_completion`.

## Known limits

- A real `ENOSPC` from the filesystem is covered by the engine unit tests
  (`TestENOSPCRequeuesSegments` in `internal/engine`); this suite simulates the disk filling
  through the free-space check, which also works without root on CI.
- While the primary provider is down, each article still spends its retry
  budget on the primary before moving to the fallback, so a dead primary
  slows a job considerably (about 1.5 s per article with the test timings).
  The fallback test uses a small release for that reason.
- The SSE sequence restarts from zero with the process. The shipped client
  reloads its state on every `hello`, so this is harmless; a client that
  trusted `gap=false` alone could be misled after a restart.
