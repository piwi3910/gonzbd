# Architecture overview

Gonzo is one Go process in one container. It serves the built React
frontend as static assets, owns the only SQLite database, and starts
short-lived worker subprocesses from the same binary for PAR2 repair and
archive extraction. There is no external database, message bus, scheduler or
distributed worker. This page explains how the parts fit together; it is
background reading, not a reference.

```mermaid
flowchart LR
    subgraph clients [Clients]
        UI[Web UI]
        ARR[Sonarr / Radarr]
    end
    subgraph proc [gonzo main process]
        HTTP[HTTP server<br/>native API, SABnzbd API, events]
        Q[Queue and job state]
        ENG[Download engine<br/>NNTP connections, tuning]
        DEC[yEnc decode and file writers]
        PP[Post-processing stages]
        DB[(SQLite)]
    end
    subgraph workers [Supervised subprocesses]
        REP[repair worker<br/>PAR2]
        EXT[extract worker<br/>RAR, ZIP, 7z, tar]
    end
    NNTP[(Usenet providers)]
    FS[(incomplete and complete folders)]

    UI --> HTTP
    ARR -->|SABnzbd API| HTTP
    HTTP --> Q
    Q --> DB
    Q --> ENG
    ENG <-->|NNTP| NNTP
    ENG --> DEC --> FS
    Q --> PP
    PP -->|stdin and stdout| REP
    PP -->|stdin and stdout| EXT
    REP --> FS
    EXT --> FS
```

## Principles

- **Bounded queues and backpressure.** The pipeline from connection to decoder
  to file writer uses bounded in-process queues and reusable buffers; the
  decoded data in flight is limited by a memory budget. Telemetry and UI
  events are aggregated, never emitted per article. The upload numbers of a
  torrent job ride on the same per-job `job` events (a seeding torrent adds one
  about every 10 seconds, which the bus coalesces), never one per piece. The torrent peers by
  country are one aggregate item (`torrents.peer_countries`), counted about every 2 seconds and only while an event
  stream is open; a peer's address is looked up in memory and dropped, never stored, logged or sent, and never
  one event per peer. The facts
  of a queue or history row (`servers`, `seeds`, `mirrors` and the others) are
  computed from the progress and the client numbers the row already holds, plus
  at most one query per protocol for the whole page, never one per row.
- **Speed limits pace in order.** Each limit is a token bucket on decoded
  bytes. An article fetch charges its estimated size first and then waits for
  the debt ahead of it, not for the fetches that charged after it, so a crowd
  of fetches is let through one after another at the limit's rate. The charge
  is corrected to the real size when the article is in, and given back whole
  when no bytes came.
- **One writer.** Only the main process writes SQLite. Workers report results
  back over their pipes and never open the database.
- **Chart history.** The ten-second telemetry slots behind the Overview,
  Servers and Diagnostics charts are kept in memory rings in three tiers
  (10 s for 24 hours, 1 min for 7 days, 10 min for 31 days) and written to
  SQLite in one batch a minute and at shutdown, so a restart keeps all of them
  (see [Series for charts](metrics.md#series-for-charts)).
- **Process supervision.** The main process kills whole process groups on
  cancel or shutdown and leaves no orphans (see
  [Worker processes](#worker-processes)).
- **Durability ordering.** A submission is acknowledged only after it is
  recorded. Download progress is checkpointed at bounded intervals: the
  files a checkpoint names are made durable first, then its bitmaps are
  committed. Up to 15 files are fsynced together; a checkpoint of 16 or more
  files takes one `syncfs` of the download file system instead (falling back
  to the fsyncs if that fails), so a job of thousands of files does not pay
  one log commit per file on a disk where fsync is slow. A checkpoint records
  only segments that finished at least `fsync_lag` (5 seconds by default) ago,
  so the file system has usually written their bytes by itself before the fsync
  that precedes the record; the segments of the last lag are downloaded again
  after a crash, and the final checkpoint records everything. Beyond 512 MiB
  of unrecorded data the oldest segments are recorded early, and the writers
  wait for the checkpoint once the unrecorded data reaches a bound derived from
  the memory the file system may hold dirty: two fifths of `zfs_dirty_data_max` on
  ZFS (below ZFS's own write delay), half of `vm.dirty_ratio` of the
  container's memory (at most a quarter of it) on a file system that uses the
  page cache, never less than 640 MiB and never more than 4 GiB. A crash can
  cost the segments up to that bound, which are downloaded again.
  Extraction and repair
  write through the page cache; the only fsync they issue is a best-effort one
  of each extracted entry of 8 MiB or more while the next entry is extracted,
  so publishing finds most of the output on disk already. The worker reports
  those files in its result with a stamp taken after the fsync (device and
  inode, size, modification time, mode and owner, only for a file that no
  writer holds open and whose modification time is at least 100 ms older than
  the end of the fsync); the main process remembers a reported file only if it
  still carries exactly that stamp, and publish does not fsync it a second time.
  A file the worker did not report, or that changed, is fsynced at publish. Output is
  published only after processing and validation succeed, and only after it is
  durable: publish first syncs every file of the output together (one `syncfs`
  for 16 or more files, concurrent fsyncs otherwise) and each directory once
  (the directory syncs run next to the destination record, and the rename waits
  for both; the files are on disk before the record starts),
  except that a download file the engine already fsynced at a checkpoint is
  not fsynced a second time when nothing has touched it since: the engine
  remembers, in memory only, the file's device and inode, size, modification
  time, mode and owner from just before that fsync, and only if no write began
  and none of them moved during it. For a file the engine wrote itself the
  proof is the engine's own write counters: no write was in flight when the file
  was stamped and none began before the fsync ended, so a file written a moment
  before the final fsync is remembered too. A file the engine did not write (an
  extract worker's, which reports its own stamp) is remembered only if its
  modification time is at least 100 ms older than the fsync, because a later
  write could carry the same timestamp; publish compares them again, and any
  difference (a repair that patched the file, a changed owner) sends the file
  back through the fsync. After a restart nothing is remembered. Then it renames, an atomic rename on one filesystem, staging then validation
  then publish across filesystems. A sorted job's files are synced or copied
  (eight at a time) together before the first of them gets its name. At
  startup Gonzo reconciles jobs, incomplete files and interrupted worker
  stages ([Operations](operations.md#7-recovery-behaviour)).
- **Adaptive tuning.** Connection counts you configure are ceilings. The tuner
  decides actual usage per server and shows its changes. It samples
  `engine.Pressure`, whose cumulative disk-stall, speed-limit-wait and job-event
  totals let it skip windows the server did not set the speed of.
- **Compatibility layer.** The SABnzbd API is a thin layer over the same job
  model the native API uses. It lists the Usenet jobs only.
- **Source kinds.** A job has a source kind (`nzb`, `http`, `torrent`, `remote`
  or `debrid`, GONZBD-ADR-19), stored in `jobs.kind`; jobs recorded before it
  are `nzb`. Only the download differs by kind: categories, priorities,
  duplicates, sorting, extraction, plugins, integrations, notifications,
  history, statistics and the publish step are shared. Every kind has a
  downloader, and a torrent submitted on a route that takes NZBs only (the
  SABnzbd API, a feed) is refused with "not supported yet"
  instead of becoming a job nobody asked for.
- **Torrent downloads.** A job of kind `torrent` (GONZBD-228) is downloaded in
  this process by `internal/torrentdl`, a thin layer over the pure-Go engine
  `github.com/anacrolix/torrent` (MPL-2.0) with DHT, peer exchange and the
  encrypted peer protocol. `internal/torrentmeta` reads and checks a `.torrent`
  file or magnet link without any I/O; intake uses it at submission and the
  downloader uses it again on metadata that arrives from the swarm. The client
  (listening socket, DHT node, trackers, peers) does not exist until a torrent
  job runs: the first run starts it, the last one to end stops it, and port
  mapping (UPnP, NAT-PMP), web seeds and WebTorrent stay off. Data is written
  below the job's folder with plain file I/O. The state the library keeps, which
  pieces are verified, is a completion store owned by Gonzo, not the library's
  database: it is held in memory, and at a bounded interval (5 s by default) the
  data files that gained verified pieces are fsynced and then the state is
  written atomically to `<state dir>/torrent/<job id>.pieces`. A restart reads
  it back and trusts it only if it names the same torrent and every file on disk
  is as long as its verified pieces need; otherwise the library hashes what is on
  disk (a full re-check). Progress and completion count verified pieces only. The
  state file is removed when the job is published or cancelled, and a start-up
  sweep removes those of jobs that are gone. Only the main process writes the
  database: the file list and, for a magnet link, the metainfo are recorded when
  the metadata is known. Rates are applied through the library's limiters
  (`bandwidth_limit.torrent` and `bandwidth_limit.torrent_up` for all torrents; the job's and the
  category's limit for the download of a job). The global limit is one budget shared with the other
  protocols: the engine gives the client what the others leave of it, at least half, and books what the
  torrents receive on the shared limiter (GONZBD-251). Bytes are counted
  per protocol `torrent`. The settings of one torrent (GONZBD-249) are columns of its
  `job_torrent` row, written by the main process only (migration `0550_torrent_settings.sql`): the tracker
  list (tiers, a secret), the priorities of the files that are not at normal priority (the files that are
  downloaded stay the one `selected` list), the upload limit and the maximum of peers. Each is applied to
  the running torrent through the downloader (`ModifyTrackers`, per-file piece priorities, the torrent's
  own rate limiters and connection cap) and read back at the next run. What the library says of each tracker
  announce is kept in memory for the listing and is never written to a log.
- **Debrid downloads.** A job of kind `debrid` (GONZBD-227) sends its item
  (a magnet link, a `.torrent` file or a hoster link) to the account's service
  through `internal/debrid`, whose four clients (Real-Debrid, AllDebrid,
  Premiumize, TorBox) share one HTTP client with the outbound proxy and address
  policy and a redirect rule that never leaves the service's host. The engine adds
  the item once, records its id before the first poll (a restart resumes polling),
  polls with a bounded, backing-off interval, publishes the service's state and
  percent as aggregated progress, then asks the service for an address per file
  and downloads each file with `internal/httpdl`, the same downloader as web
  files, one after the other. The number of files done is checkpointed after each
  file; the file in progress resumes from httpdl's chunk checkpoints. A cleaner
  deletes the item at the service after the job completed or was cancelled. Only
  the main process writes the database; no worker is involved.
- **Web file downloads.** A job of kind `http` (GONZBD-224) runs through the
  same engine scheduler as a Usenet job (queue order, slots, pause, speed
  limits, cancel, shutdown, start-up reconciliation). `engine.runJob` hands it
  to `internal/httpdl`, in the same process: every request goes through the
  outbound proxy and its address policy (`outbound.Guard`). With byte ranges the
  file is fetched in chunks by several connections, bounded by the per-host
  limit, and each connection streams into its place in the file (no queue of
  buffers: a read waits for the bandwidth limits, then writes, so memory stays at
  one small buffer per connection). The chunk bitmap lives in `job_http`. The
  file is fsynced, and only then is the bitmap committed (lazily, like the NZB
  engine's checkpoints; the hand-off to post-processing syncs the log behind
  it), so a chunk the database names is on disk. A restart requeues the job and
  the next run resumes from the bitmap when the remote file has the same size
  and the same ETag (else Last-Modified) and still serves ranges; otherwise it
  starts over. The checksum is verified on the finished file before it is
  handed on, and a mismatch removes it and fails the job. Only the main process
  writes to the database.
- **Metalink downloads.** A Metalink file (GONZBD-225) is read at intake
  (`httpdl.ParseMetalink`, encoding/xml with size, element and count limits, no
  document type) and becomes one `http` job per `<file>`; the mirrors, hashes and
  piece hashes are kept as JSON in `job_http.metalink`, and the job's address is the
  best mirror. `internal/httpdl` takes the mirrors of the file as parallel sources
  of the same chunk bitmap: a chunk is a whole number of pieces, is fetched from the
  live mirror of the best priority that this job uses least, and is marked finished
  only after its pieces matched their hashes, so the bitmap and its fsync-then-commit
  order are unchanged. A mirror that fails is dropped (`mirror_state` keeps the ones
  dropped for good) and the chunk is fetched from another; the whole-file hash is
  verified at the end like any web file checksum.

- **Remote file downloads.** A job of kind `remote` (GONZBD-226) names a saved
  remote source (`remote_sources`, its credentials in a secret column that a
  backup blanks and seals) and a path; `job_remote` holds them and nothing else
  of the address. `engine.runJob` hands it to `internal/remotedl`, which reads
  the files through `internal/backup/remote`'s `Tree`: the read side of the
  clients of the remote backups (FTP with `LIST` so links are seen, SFTP, WebDAV
  and S3), with list, stat, read from an offset and remove, and paths that
  cannot leave the source's root. The first run lists the path (one file, or a
  folder walked within depth, file and entry limits, never through a link) and
  records the files in `job_remote_files`; then up to the source's parallel
  limit of workers, each with its own connection and all bounded by one
  semaphore per source across every job, fetch whole files, writing at their
  place after the bandwidth limits. Progress is `done` bytes per file: the file
  is fsynced and only then is `done` committed (lazily, like the NZB engine's
  checkpoints), so a restart continues a file from `done` with FTP `REST`, an
  SFTP offset read or a ranged GET while size (and modification time, where the
  protocol reports it exactly) is the same; a file that changed starts over. The
  size of every file on disk is checked against the listing before the job is
  handed on to post-processing and the shared publish step. Only the main
  process writes to the database.
- **Watched remote folders.** `remotedl.Watcher` polls the watched folder of
  every source that has one. `remote_seen` keeps each item's size and time and
  the number of polls it was unchanged; an item is added at two equal polls, and
  the job it became is recorded in the transaction that creates the job
  (`job_remote`, `remote_seen`), so a restart, or removing the job from the
  history, never adds it again. `remotedl.Cleaner` deletes the remote copy of a
  job that asked for it, driven by the repository's change notification and a
  sweep at start-up and at intervals: only for a completed job, that is after
  the publish, only the files of that job, and only while each is unchanged.

## Picking the next job

`engine.startJobs` runs on a 250 ms tick, and also at once whenever a job
enters the queue or a job gives up its slot (`Engine.Wake`; wake-ups that
arrive while a pass is pending collapse into one, and the tick stays as the
safety net for changes nobody announces). It starts queued jobs in three steps,
in `internal/engine/admit.go` (`pickNext`):

1. **Order.** The queue order and job priority (`startOrder`, `smallFirst`),
   then Force and the Force priority first. With the queue order "by user in
   turn" the other jobs are taken in turns over their owners (`fair.go`, stride
   scheduling weighted by the users' priority weights); with one owner, or the
   setting off, the order is the queue's.
2. **Admission.** Every candidate passes the admitters in order; the first to
   refuse holds the job (it stays queued, takes no slot, blocks nobody).
3. **Capacity.** A job starts while a slot is free (Settings, Downloads, jobs
   downloaded at once, 1 to 8, default 1); forced jobs need none.

An admitter is the small interface a new hold plugs in with
(`engine.Options.Admitters`):

```go
type Admitter interface {
	Kind() string // the hold's name in the API ("quota", "user_limit")
	Admit(j job.Job, snap *AdmitSnapshot) (ok bool, holdReason string)
}
// Optional: also asked about running jobs; a refusal stops the run after its
// final checkpoint and the job returns to the queue.
type RunningAdmitter interface {
	Admitter
	AdmitRunning(ownerID int64) (ok bool, holdReason string)
}
```

`AdmitSnapshot.RunningByOwner` counts the jobs downloading now, including the
ones this tick started. An admitter must read memory only, must not block, and
must have no side effects: `Engine.HeldBy(job)` asks the admitters added
through `Options.Admitters` the same question for the queue (`held_by`) without
starting anything. The built-in admitters (`low_disk`, `schedule_rule` and
`propagation`) are not part of that question; the queue explains them in other
ways. The download allowance and the jobs-at-once limit of a user
(`internal/quota`) are the ones added through `Options.Admitters`.

## Durability as implemented

- **The database.** One writer connection (the pool is capped at one, which
  serialises every write inside the process) and a pool of read-only
  connections on the same file. The journal is WAL with `synchronous=FULL`, so
  every commit syncs the log: an acknowledged submission survives power loss
  as well as a process crash. `PRAGMA fullfsync` is only switched on where it
  matters (macOS). The spike behind this choice is
  [SQLite durability](spikes/sqlite-durability.md).
- **Download progress.** The engine writes decoded parts into the job's
  incomplete folder and records which segments are done in a bitmap per file.
  A checkpoint fsyncs the files first (up to 16 at once, so file systems whose
  fsync is a log commit share the commits) and commits the bitmaps after, so a
  recorded segment is on disk. A periodic checkpoint commits its bitmaps and
  the job's server totals in one transaction that does not wait for the WAL to
  reach the disk (`Store.TxLazy`, `synchronous=NORMAL` for that commit alone):
  the files are already fsynced, so a power loss can only drop the commit and
  the job resumes from an older bitmap. The final checkpoint is lazy as well,
  and so are (GONZBD-ADR-22, accepted 2026-12-21, which amends GONZBD-ADR-10 for
  the stage records) the move into every post-processing stage (verifying, repairing,
  extracting, finalizing), the attempt records of every stage when the attempt
  succeeded (its start and its end, also for a stage that ran ahead of the gate), the removal of the checkpoint rows after
  the publication, and the periodic saves of the usage counters
  (`internal/quota`) and the server counters (`internal/servers`), the per-server
  missing counts a job records between its last article and the final checkpoint,
  and the healthy PAR2 state saved at the same point (a lost one only means the
  failure report lacks the counts, or that the verify stage runs in full). The commits
  on a job's way to its publication that use `synchronous=FULL` are the
  record of a failed attempt (its log and error count against the attempt
  limit), a failure or hold of the job, the one that records the output's
  destination before the rename, which makes every lazy one before it durable
  because the log is written in order, and the completion. Every other job
  state change and every submission commit with `synchronous=FULL` too. A
  power loss (not a crash of Gonzo: the frames of a lazy commit are written,
  only their sync is skipped) that drops the lazy rows leaves the job in an
  earlier state with its files on disk, and a stage whose entry or attempt
  record is lost is simply run again from the start: the stages can be re-run
  because source files stay until the output is published, and a lost attempt
  record only means one attempt fewer counted. Nothing irreversible happens on
  top of a lost row, because the destination record precedes the rename. A
  power loss that drops the lazy tail also leaves the job in an earlier state
  and startup reconciliation requeues or resumes it from them.
- **Batching writer.** Writes made by different goroutines share commits
  (`Store.TxGroup`, `Store.TxAsync`, `internal/store/batch.go`). One writer
  goroutine runs the queued writes in one transaction, each in a savepoint so
  a failing write rolls back alone, and commits once with `synchronous=FULL`.
  A caller that must not go on before its write is durable (a submission, a
  job state move, the destination record, the plugin `job.added` claim when a
  plugin is to be called) uses `TxGroup` and returns when its batch has committed; the batch starts at once when someone
  waits, and the writes that arrive during a commit share the next one, so
  jobs that run side by side share an fsync instead of one each. A row nobody
  waits on (a forecast's outcome) uses `TxAsync` and rides the next batch,
  which starts at the latest 50 ms after its first row or at 256 rows. The
  activity log and the notification event log are such rows too, with their
  ids taken up front from a counter per table (`TxAsyncID`, seeded at start
  from the larger of the table's sequence and its highest id; only the main
  process writes these tables). What the row is about is announced only after
  its batch has committed: live updates, listeners (notifications, plugins)
  and the deliveries that refer to the event row run from an after-commit
  callback (`TxAsyncAfter`), in commit order, on a goroutine of their own, up
  to about 50 ms after the event; reading the activity log first commits what is
  queued, so a read shows what the process recorded before it. A row whose commit fails is logged and
  announces nothing (a notification is still sent, without a log row). The
  queue is bounded (1024) and a full queue makes the caller wait. `Store.Close`
  commits what is queued. Only a `TxAsync` row of the last 50 ms can be lost to
  a crash, and nobody was told it was saved. This is not a lazy commit: nothing
  is acknowledged before its batch is durable.
  A checkpoint starts every 5 seconds, after 2000
  completed segments or after 64 MiB of completed data, whichever comes first,
  and a final one ends the download. On resume a file's row is kept only when
  its name, segment count and size still match; anything else is downloaded
  again.
- **Post-processing overlaps the final data fsync.** When the last article is
  written the job is handed to post-processing at once, while the final
  checkpoint still fsyncs the files. This amends the durability ordering of
  GONZBD-ADR-10 and is recorded as GONZBD-ADR-22 (accepted 2026-12-21). The
  order is: (1) the last article is
  written; (2) the hand-off: verify, repair and extract start and run on the
  page-cache data, with no database write about the job (it still shows
  `downloading`; no state change, no attempt record, no checkpoint row); (3)
  the final checkpoint fsyncs every file; (4) its bitmaps commit; (5) the gate
  opens, and only now the pipeline writes what it did: the move into each
  stage's state and one finished attempt record per stage that already ran;
  (6) the remaining stages and the finalize step run as before, and the publish
  fsyncs and renames only after the gate. The commit log is ordered, so a state
  row that survives a power loss implies the checkpoint commit before it
  survived, and that commit follows the fsync. A power loss between 2 and 4
  therefore leaves the job `downloading` with its previous bitmap: startup
  requeues it, the engine downloads again what that bitmap does not claim, and
  post-processing starts over; output a stage produced ahead of the gate is
  never recorded or published. Repair writing into files while they are being
  fsynced is safe because it only patches blocks verify found bad (the
  bitmap claims only what the fsync covered), a rebuilt file is a new file that
  repair fsyncs itself before it reports done, and a repair that changed files
  drops them from the set of files publish may skip (see Publish below). A
  stage that fails ahead of the gate writes nothing until the gate opens; the
  failure is then recorded as its first attempt and the stage runs again.
- **Publication.** Output is staged and validated, then published with an
  atomic rename when the incomplete and complete folders share a filesystem;
  across filesystems it is copied to a staging folder first. Stale staging
  folders are removed at startup.
- **Startup.** `Engine.Reconcile` runs once before the scheduler: a job that
  was downloading goes back to the queue (its checkpoints decide what is
  fetched again), one waiting for space is queued again, and a job whose
  post-processing stage was interrupted re-runs that stage. The fault suite
  proves the ordering with real `kill -9`s ([Fault-injection
  tests](fault-tests.md)).

## Worker processes

PAR2 repair and archive extraction run as `gonzod repair` and `gonzod extract`,
started by the supervisor in `internal/worker` from the same binary. The
supervisor writes one task line to the worker's stdin and reads progress and
the result from its stdout; workers never open the database. Each worker runs
in its own process group, at the configured nice value, with a
limit on concurrent tasks per kind (`repair_workers`, `extract_workers`, see
[Operations](operations.md)). On cancel the group gets SIGTERM and, after a
grace period of 5 seconds, SIGKILL; on Linux the kernel also kills a worker
when its supervisor dies (`Pdeathsig`), so a crash of the main process leaves no
orphan; elsewhere (macOS, the BSDs) a worker notices that its parent process
changed, cancels its task and exits. Cancelling or deleting a job stops its post-processing and its direct
unpack and waits until their worker process groups are gone before the job's
files are removed, so the request returns with no worker left. As a safety net
the supervisor checks every 15 seconds that each running worker's job still
exists and is in the stage the worker belongs to; a worker that fails the check
twice in a row is killed (SIGTERM, then SIGKILL) with a warning in the log. The
number of worker processes is exported as `gonzo_workers_live` and shown on the
Overview as "Workers busy", so a worker that outlived its job is visible. A
worker that crashes is retried by the post-processing pipeline (three
attempts by default) with its log kept for each attempt. Direct unpack
(`internal/directunpack`) starts the extract worker while the download still
runs and feeds it the later volumes of a RAR, 7z or ZIP set as they complete (a 7z or ZIP set
is read through a reader that waits for a volume when a read reaches it, and the
engine downloads such a set's last volume first, `internal/engine/lastfirst.go`); when
anything goes wrong it falls back to the normal extract stage. The download
engine also checks PAR2 slices as parts are written (inline verification,
`internal/engine/par2.go`), so the repair worker only has to fix what is damaged.

## Packages

The code is one Go package per component under `internal/`: `nntp`, `nzb`,
`yenc`, `engine` (downloading), `dl`, `par2` and `gf16` (PAR2), `archive`,
`directunpack`, `postproc` and `stages` (post-processing), `worker`
(subprocess supervision), `store` (SQLite and migrations), `intake` (how NZBs
enter), `api`, `apispec` and `httpserver` (native API), `sabapi` and
`sabimport` (SABnzbd compatibility and import), `clientimport` (the one preview, apply, rollback flow every client's settings import shares; its rollback copies are rows of the `client_imports` table, SABnzbd keeps `sab_imports`), `auth`, `apikeys`, `owner` and
`quota` (users, keys and allowances), `servers`, `tuning`, `schedule`, `rss`,
`indexers` (the release search; it marks cached debrid torrents through a small interface that `cmd/gonzod` wires to the debrid manager and never waits for it), `sorting`, `forecast`, `retention`, `stats`, `events` (the
aggregated live stream), `notify`, `webpush`, `plugins`, `mcp`, `stream`,
`metrics`, `syshealth`, `backup` and `web` (the embedded frontend).
`cmd/gonzod` is the single binary: `serve`, plus the modes `repair` and
`extract` that the main process starts itself, and the commands `backup`,
`restore`, `reset-password`, `healthcheck`, `plugin`, `bench` and `version`.

The decisions behind this are recorded as ADRs in the project backlog; the
original product specification is
[`gonzo-spec.md`](https://github.com/piwi3910/gonzo/blob/main/gonzo-spec.md).
