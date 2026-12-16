# Architecture overview

gonzbd is one Go process in one container. It serves the built React
frontend as static assets, owns the only SQLite database, and starts
short-lived worker subprocesses from the same binary for PAR2 repair and
archive extraction. There is no external database, message bus, scheduler or
distributed worker.

```mermaid
flowchart LR
    subgraph clients [Clients]
        UI[Web UI]
        ARR[Sonarr / Radarr]
    end
    subgraph proc [gonzbd main process]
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
  events are aggregated, never emitted per article.
- **One writer.** Only the main process writes SQLite. Workers report results
  back over their pipes and never open the database.
- **Process supervision.** The main process kills whole process groups on
  cancel or shutdown and leaves no orphans.
- **Durability ordering.** A submission is acknowledged only after it is
  recorded. Download progress is checkpointed at bounded intervals: the
  files a checkpoint names are made durable first, then its bitmaps are
  committed. Up to 15 files are fsynced together; a checkpoint of 16 or more
  files takes one `syncfs` of the download file system instead (falling back
  to the fsyncs if that fails), so a job of thousands of files does not pay
  one log commit per file on a disk where fsync is slow. Extraction and repair
  write through the page cache and never fsync themselves. Output is
  published only after processing and validation succeed, and only after it is
  durable: publish first syncs every file of the output together (one `syncfs`
  for 16 or more files, concurrent fsyncs otherwise) and each directory once,
  then renames, an atomic rename on one filesystem, staging then validation
  then publish across filesystems. A sorted job's files are synced or copied
  (eight at a time) together before the first of them gets its name. At
  startup gonzbd reconciles jobs, incomplete files and interrupted worker
  stages ([Operations](operations.md#7-recovery-behaviour)).
- **Adaptive tuning.** Connection counts you configure are ceilings. The tuner
  decides actual usage per server and shows its changes.
- **Compatibility layer.** The SABnzbd API is a thin layer over the same job
  model the native API uses.

## Picking the next job

`engine.startJobs` runs every 250 ms and starts queued jobs in three steps, in
`internal/engine/admit.go` (`pickNext`):

1. **Order.** The queue order and job priority (`startOrder`, `smallFirst`),
   then Force and the Force priority first. With the queue order "by user in
   turn" the other jobs are taken in turns over their owners (`fair.go`, stride
   scheduling weighted by the users' priority weights); with one owner, or the
   setting off, the order is the queue's.
2. **Admission.** Every candidate passes the admitters in order; the first to
   refuse holds the job (it stays queued, takes no slot, blocks nobody).
3. **Capacity.** A job starts while a slot is free; forced jobs need none.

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
must have no side effects: `Engine.HeldBy(job)` asks the same question for the
queue (`held_by`) without starting anything. The built-in admitters are the
free-space hold, a schedule rule on the job's category and the propagation
delay. The download quota of a user (`internal/quota`) is the first one added
through `Options.Admitters`.

## Packages

The code is one Go package per component under `internal/`: `nntp`, `nzb`,
`yenc`, `engine` (downloading), `dl`, `par2`, `archive`, `postproc` and
`stages` (post-processing), `worker` (subprocess supervision), `store` (SQLite
and migrations), `api` and `httpserver` (native API), `sabapi` and `sabimport`
(SABnzbd compatibility and import), `tuning`, `schedule`, `notify`, `metrics`,
`backup`, `auth` and `web` (the embedded frontend). `cmd/gonzbd` is the single
binary: `serve`, plus the modes `repair` and `extract` that the main process
starts itself, and the offline commands `backup`, `restore`,
`reset-password`, `healthcheck` and `bench`.

The decisions behind this are recorded as ADRs in the project backlog; the
original product specification is
[`gonzbd-spec.md`](https://github.com/piwi3910/gonzbd/blob/main/gonzbd-spec.md).
