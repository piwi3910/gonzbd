# Gonzo — Product and Technical Specification

Status: Initial specification  
Date: 2026-12-10

## 1. Purpose

Gonzo is a fast, lightweight, self-hosted Usenet downloader built with Go and React + TypeScript. It replaces SABnzbd's role as a download client and integrates with existing Sonarr and Radarr installations.

The product prioritizes efficient downloading, a modern interface, reliable recovery, and straightforward deployment in a single Docker container.

## 2. Scope and decisions

### Agreed decisions

- Name: **Gonzo**.
- Backend: **Go**.
- Frontend: **React + TypeScript**.
- Deployment: **one Docker container**.
- Architecture: one modular Go application with repair and extraction worker subprocesses.
- Persistence: **SQLite**, with no external database service.
- No NATS or other external message bus.
- No Kubernetes orchestration or distributed worker infrastructure.
- Support any number of configured Usenet servers; do not impose an arbitrary server-count limit. Actual capacity remains bounded by available resources.
- Provide a SABnzbd-compatible API for Sonarr and Radarr.
- Import SABnzbd configuration, including supported server credentials and API keys.
- Do not migrate active queues, partial downloads, or SABnzbd history.
- Do not replace Sonarr, Radarr, or indexer management applications.

### Proposed implementation defaults

These choices may change during implementation without changing the product scope:

- Vite for the frontend build.
- Tailwind CSS and shadcn/ui for interface components.
- Server-Sent Events (SSE) for live updates.
- Mature external PAR2 and archive tools bundled in the image, subject to distribution licensing review.

## 2a. Scope since GONZBD-ADR-19 (2026-12-15)

This section widens the scope above; the rest of the specification, including its
history, is kept as written. The decision is GONZBD-ADR-19 in the Kuvryn Orbit project whose ids are GONZBD-*.

Gonzo is a multi-protocol downloader. Usenet stays first and is the product this
specification describes: the NNTP engine, PAR2 repair, extraction, the
SABnzbd-compatible API and the connection tuner are unchanged. Four more source
kinds are downloaded by the same process, queue, post-processing, publishing and
history, each job having one source kind:

- HTTP(S) and Metalink downloads (`http`);
- remote files over FTP, FTPS, SFTP, WebDAV and S3 (`remote`);
- debrid services: Real-Debrid, AllDebrid, Premiumize and TorBox (`debrid`);
- BitTorrent in the same process, with seeding and network safety (`torrent`).

The fixed constraints still hold: one container, one Go process, SQLite as the
only persistence, durable submission and atomic publishing. A qBittorrent-compatible
API serves Sonarr, Radarr and Prowlarr as a second compatibility layer. Statements
of performance for the new protocols need their own benchmarks; there are none yet.
What a user downloads or shares over BitTorrent or a debrid service is the user's
responsibility. User documentation: `docs/protocols/index.md`.

## 3. Product goals

1. Sustain high useful download throughput with efficient CPU and memory usage.
2. Automatically find an effective connection configuration for each provider.
3. Keep the interface and API responsive during downloading and post-processing.
4. Recover predictably after application crashes and container restarts.
5. Make provider, CPU, memory, and storage bottlenecks understandable.
6. Allow migration from SABnzbd through configuration import and minimal integration changes.
7. Run without a Node.js runtime or external application services in production.

Performance improvements must be demonstrated through benchmarks. A rewrite in Go does not, by itself, establish higher throughput than SABnzbd or NZBGet.

## 4. Runtime architecture

```text
Browser: React + TypeScript
             |
         HTTP / SSE
             |
Go application
  ├── Web server and native API
  ├── SABnzbd compatibility API
  ├── Coordinator and durable queue
  ├── Server connection manager
  ├── Download / decode / write pipeline
  ├── Local worker scheduler
  └── SQLite state store
             |
     Worker subprocesses
       ├── PAR2 verification / repair
       └── Archive extraction

Persistent storage
  ├── Application state
  ├── Incomplete downloads
  └── Completed downloads
```

The Go application owns authoritative state and supervises workers. Workers report results to the application and do not independently update SQLite.

The frontend is built into static assets and served by the Go application. Internal components use bounded in-process queues and explicit interfaces.

## 5. Download lifecycle

Typical flow:

```text
Submitted → Fetching NZB, if needed → Queued → Downloading
  → Verifying → Repairing, if required → Extracting, if required
  → Finalizing → Completed
```

Jobs may enter paused, waiting-for-space, failed, or cancelled states as applicable. Each stage records timestamps and an actionable explanation when blocked or failed.

- Completed means the configured downloader processing has finished and output is available at the reported path.
- Completion does not imply that Sonarr or Radarr has imported the output.
- API acceptance occurs only after the submission is durably recorded.
- Download progress is checkpointed at bounded intervals; recovery may re-fetch uncheckpointed articles.
- Final output is published only after successful processing and validation.
- Cancellation terminates associated workers and follows an explicit retain/delete-data policy.

## 6. Server management

Each server supports:

- Display name, hostname, and port.
- Username and password.
- TLS with certificate validation.
- Enabled/disabled state.
- Maximum connections and manual or automatic connection tuning.
- Priority and primary/fallback role.
- Optional retention information.
- Optional quota, usage accounting, and reset settings.
- Connection test and actionable authentication/network errors.
- Throughput, article success/missing/error counts, and connection statistics.

Connection allowances must optionally be shared across server entries using the same provider account. Different hostnames must not implicitly receive independent account allowances.

### Adaptive connection management

- Treat configured connection counts as ceilings, not utilization targets.
- Increase active connections in measured steps while useful throughput improves.
- Reduce concurrency when additional connections provide no sustained benefit or increase resource pressure.
- Use sampling windows and hysteresis to avoid frequent changes.
- Exclude periods with insufficient queued work from tuning decisions.
- Coordinate tuning across providers so one provider's changes do not produce misleading conclusions about another.
- Respect server roles, account limits, quotas, user bandwidth limits, and memory budgets.
- Allow per-server manual overrides and display tuning decisions.

### Article scheduling

- Maintain persistent NNTP sessions and support bounded request pipelining where compatible.
- Assign distinct article work across active connections.
- Retry missing articles on eligible alternative servers according to configured priorities.
- Bound retries, timeouts, and backoff; distinguish transient failures from definitive missing responses.
- Avoid routinely downloading the same article from multiple servers simultaneously.
- Track recoverability and stop jobs that cannot be completed with available repair data once sufficient evidence is available.

## 7. Download pipeline

- Parse and validate NZB input, including compressed NZB formats selected for launch support.
- Stream article retrieval, yEnc decoding, checksum validation, and file assembly.
- Use reusable buffers and bounded queues between stages.
- Write decoded data efficiently without unnecessary intermediate copies.
- Bound concurrent writes and adapt buffering to storage characteristics.
- Apply backpressure when decoding or storage cannot keep up.
- Preserve completed article work across restarts through checkpoints and validation.
- Support bandwidth limits and independently configurable download/post-processing concurrency.
- Keep application telemetry and UI updates aggregated rather than emitting an event for every buffer or article.

The initial implementation must select and document the exact NNTP, NZB, and encoding compatibility profile. Unsupported inputs must fail clearly rather than silently corrupt output.

## 8. Verification, repair, and extraction

Required capabilities:

- PAR2 verification and repair.
- Retrieve additional repair data when required and available.
- Multipart RAR and ZIP extraction, with an explicit supported-format/version matrix.
- Password-protected archives, with explicit password input and supported NZB metadata handling.
- Obfuscated filename recovery where supported by PAR2/archive metadata.
- Successful handling of jobs containing plain files that require no extraction.
- Re-run failed post-processing using retained files without re-downloading the entire job.
- Configurable archive retention and cleanup after successful processing.

### Local worker scheduler

- Run heavy processing as supervised subprocesses outside the main application process.
- Set independent repair and extraction concurrency limits.
- Apply process priorities and tool-specific thread limits where supported.
- Enforce bounded retries and terminate worker process groups on cancellation or shutdown.
- Capture bounded logs and structured stage results.
- Recover interrupted work after a restart using isolated task output directories.
- Schedule competing tasks with awareness of storage pressure and target volumes.

Worker subprocesses share the container's resources. Process separation alone does not guarantee CPU, memory, or disk isolation. Container-wide limits and scheduler admission policies remain necessary.

## 9. Queue and history

- Upload NZB files, submit NZB URLs, drag and drop files, and monitor a configured watched folder.
- Assign categories, priorities, passwords, and processing options on submission.
- Reorder, pause, resume, and cancel jobs.
- Pause downloading separately from post-processing.
- Configure scheduled pauses and bandwidth limits.
- Search and filter queue and history.
- Show stage progress, speed, downloaded bytes, estimates, destination, and failure details.
- Detect duplicate submissions using NZB identity/content where possible; allow an explicit override.
- Preserve stable job identifiers across restarts.
- Support configurable history retention without implicitly deleting completed output.

## 10. Storage and output safety

- Configurable incomplete and completed directories, with category-specific destinations.
- Validate paths, permissions, and available space during setup and when configuration changes.
- Pause intake or processing before configured free-space thresholds are crossed.
- Account for extraction overhead where estimable; state uncertainty when archive sizes are unknown.
- Support incomplete and completed directories on different filesystems.
- Use atomic renames for publication on the same filesystem. For cross-filesystem transfers, copy into a staging destination, validate, then publish.
- Prevent archive path traversal and unsafe writes through symlinks or absolute paths.
- Scope automatic cleanup to files owned by the relevant job.
- Never remove source files required for retry before successful output publication unless the user explicitly requests deletion.

## 11. SABnzbd API compatibility

Target the operations and response behavior required by supported Sonarr and Radarr versions, rather than claiming complete SABnzbd API parity.

The compatibility layer must cover:

- Authentication and connection/version checks.
- NZB upload and URL submission.
- Category discovery and assignment.
- Queue and history queries with stable job IDs.
- Compatible completion/failure statuses and final output paths.
- Pause, resume, priority, and removal operations used by integrations.
- Removal semantics that distinguish history removal from file deletion.
- Failed-download reporting so Sonarr/Radarr can perform their own recovery workflow.

Define an explicit compatibility matrix from integration testing. Validate actual Sonarr and Radarr behavior, including failed downloads and completed-file imports.

Preserving an API key does not automatically redirect clients. Users must update the host/port unless Gonzo takes over the previous endpoint. Container paths must remain accessible to the importing application.

## 12. SABnzbd configuration import

Accept an uploaded `sabnzbd.ini` during setup or from settings.

### Import supported settings

- Server definitions, credentials, TLS settings, connection limits, priorities, and compatible quota settings.
- Main API key and NZB submission key, preserving their different access scopes where applicable.
- Categories and compatible processing options.
- Compatible download paths, bandwidth settings, and other explicitly mapped preferences.

### Import behavior

1. Parse and validate the file with sensitive values masked.
2. Show a preview of supported, unsupported, and changed settings.
3. Require explicit application of the preview; do not overwrite existing configuration silently.
4. Detect duplicate server definitions and key/path conflicts.
5. Warn that paths from the old installation may require container-specific mapping.
6. Offer connection and storage checks, and report failures clearly.
7. Preserve a rollback copy when replacing existing settings.

Do not execute imported scripts, copy unsupported settings blindly, or retain uploaded source configuration unnecessarily. Unsupported or unreadable credential formats must be identified explicitly.

### Excluded migration features

- Active download queue migration.
- Partial-download migration.
- SABnzbd history migration.

## 13. Interface

Primary views:

- **Queue:** live job progress, stage, speed, estimates, and quick actions.
- **History:** outcomes, timing, output paths, stage logs, and retry actions.
- **Servers:** configuration, connection tuning, usage, and health.
- **Diagnostics:** resource use, throughput breakdown, and bottleneck evidence.
- **Settings:** storage, categories, scheduling, credentials, import, and backup.

Requirements:

- Responsive layouts for desktop and mobile.
- Keyboard-accessible controls, clear focus states, and readable contrast.
- Light and dark themes.
- Live updates without full-page refreshes; reconnect and refresh state after event-stream interruptions.
- Mask secrets by default and require an explicit reveal action.
- Use plain-language errors with optional technical detail.
- Keep the UI responsive with large queues through pagination or list virtualization.

## 14. Persistence and recovery

SQLite stores settings, jobs, stage transitions, history, and bounded download checkpoints on a persistent application-state volume.

- The main application owns database writes; workers communicate results to it.
- Use transactional state transitions and versioned schema migrations.
- Validate the selected SQLite durability mode against crash-recovery requirements.
- Store application state on a filesystem with appropriate SQLite locking semantics; do not assume every network filesystem is suitable.
- Reconcile recorded jobs, incomplete files, and interrupted worker stages at startup.
- Provide a consistent backup/restore mechanism; do not rely on copying a live database file alone.
- Document expected recovery behavior, including limited rework since the last checkpoint.

## 15. Security and access

- UI authentication and separately scoped integration API credentials.
- Authenticated live-update endpoints and protected state-changing browser operations.
- TLS validation for provider and NZB URL connections.
- Reverse-proxy support with explicit trusted-proxy configuration.
- Redact credentials, API keys, and sensitive URL parameters from logs and diagnostics.
- Store secrets in the protected application-state volume; do not describe masking as encryption.
- Run as a non-root user and support configurable file ownership/permissions.
- Validate NZBs, archive paths, filenames, and user-provided destinations.
- Restrict URL submission to supported schemes and document access to private-network sources.

## 16. Container and operations

- Publish Linux AMD64 and ARM64 images.
- One container runs the Go application and its supervised processing tools.
- Support a read-only root filesystem with explicit writable state, temporary, and download mounts.
- No runtime dependency on Node.js, PostgreSQL, NATS, or Kubernetes.
- Provide startup, liveness, and readiness checks with documented meanings.
- Handle termination signals, stop accepting work, checkpoint progress, and stop/reap child processes within the configured shutdown period.
- Expose structured logs and optional Prometheus metrics without requiring an external monitoring service.
- Document volume layout, container port, resource limits, ownership, backup, upgrades, and rollback limitations.

## 17. Diagnostics and performance validation

Measure:

- Useful decoded download throughput and network bytes separately.
- Per-server throughput, connections, pipeline depth, latency, missing articles, and retries.
- Decode/checksum CPU time, write backlog, and storage latency.
- Process/container CPU and memory use where available.
- Verification, repair, extraction, and total completion time.
- API response times and event-update freshness under processing load.

Provide a diagnostic benchmark that can distinguish network/provider limits from local decoding and storage limits. Display evidence and uncertainty rather than claiming an exact bottleneck without sufficient measurements.

Benchmark against SABnzbd and NZBGet using the same hardware, provider settings, connection allowances, storage, and release corpus. Include:

- Healthy downloads with no repair.
- Downloads with missing articles and alternate-server fallback.
- Repair-heavy and extraction-heavy jobs.
- Multiple providers and high-latency connections.
- Slow storage, fast local storage, and constrained container resources.
- Concurrent downloading and post-processing.
- Large queues and repeated restarts.

Numerical throughput, memory, image-size, and UI latency targets remain to be set after a representative hardware baseline is selected.

## 18. Launch acceptance criteria

1. A single container completes a healthy NZB download through verification and extraction.
2. Sonarr and Radarr can submit jobs, observe progress, detect failures, and import completed output through the compatibility API.
3. Configuration import preserves supported server credentials and API keys while clearly identifying unsupported settings.
4. More than three servers can be configured and used without a fixed server-count restriction.
5. Provider priorities, quotas, and shared connection allowances are respected.
6. A forced restart preserves accepted jobs and recovers incomplete work without reporting partial output as complete.
7. Repair and extraction workers can be cancelled and do not leave orphan processes.
8. Low disk space produces a recoverable pause or clear failure without destructive cleanup.
9. Duplicate submissions are detected, with an explicit re-download option.
10. The interface and API remain usable during repair/extraction under documented resource settings.
11. AMD64 and ARM64 deployments pass the core download and recovery checks.
12. Benchmarks document observed performance and resource use without unsupported speed claims.

## 19. Delivery sequence

### Phase 1 — Download foundation

- Go application structure, SQLite, configuration, and single-container packaging.
- Multi-server NNTP retrieval, decoding, validation, file writing, and durable queue.
- Basic React queue and server setup.
- Initial throughput and resource benchmarks.

### Phase 2 — Complete processing pipeline

- PAR2 verification/repair and archive extraction.
- Supervised workers, cancellation, recovery, and safe finalization.
- Storage protection and resource-aware scheduling.

### Phase 3 — Integration and migration

- SABnzbd API compatibility validated with Sonarr and Radarr.
- SABnzbd configuration import.
- Categories, watched folders, URL submission, and duplicate handling.

### Phase 4 — Optimization and release hardening

- Adaptive connection and pipeline tuning.
- Diagnostics, schedules, backup/restore, and interface refinement.
- Cross-architecture checks, fault testing, and published benchmark results.

## 20. Open implementation decisions

- Supported protocol, encoding, and archive compatibility matrix.
- Go NNTP, SQLite, and HTTP libraries.
- Bundled repair/extraction tools and distribution licenses.
- Exact SABnzbd API/version compatibility targets.
- Default memory budget, connection tuning strategy, and worker concurrency.
- Performance acceptance thresholds and benchmark hardware.
- Initial password metadata conventions and compressed NZB formats.

## 21. Out of scope

- Media discovery, library management, or replacement of Sonarr/Radarr.
- Built-in indexer aggregation or replacement of Prowlarr.
- Active queue, partial-download, or history migration from SABnzbd.
- Distributed downloading, external message buses, and Kubernetes worker orchestration.
- External database services.
- Arbitrary imported script execution.
