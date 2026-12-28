# AGENTS.md

Shared guidance for AI coding agents working in this repository.

## Project status

Gonzo is a self-hosted multi-protocol downloader (Go backend, React + TypeScript frontend). Usenet comes first and replaces SABnzbd as the download client for Sonarr/Radarr; HTTP(S) and Metalink, remote files (FTP, FTPS, SFTP, WebDAV, S3), debrid services and BitTorrent are in scope per GONZBD-ADR-19 (2026-12-15). Every job has a source kind (`nzb`, `http`, `remote`, `debrid`, `torrent`) and shares the queue, post-processing and publishing. `gonzo-spec.md` is the original product spec (its Usenet-only scope is widened by the section on GONZBD-ADR-19); the living spec, ADRs and backlog are in the Kuvryn Orbit project whose ids are GONZBD-* (procoder's backlog backend, see `.procoder/config.toml`). Read the relevant ADR before changing an area it governs.

## Commands

cgo is required everywhere (GONZBD-ADR-8): builds need a C and C++ toolchain.

- `make web` — install and build the frontend into `internal/web/dist` (embedded by the Go binary).
- `make build` — build `bin/gonzod`.
- `make test` — `go test -race ./...` plus the frontend tests (vitest).
- `go test ./internal/<pkg> -run TestName` — one Go test; `cd web && npx vitest run src/<file>` — one frontend test.
- `make lint` — `go vet`, golangci-lint (`.golangci.yml`) and oxlint.
- procoder gate before committing: `procoder check`; suite: `procoder test`.

## Layout

- `cmd/gonzod` — single binary: `serve`, plus worker modes `repair` and `extract` that Gonzo starts itself (GONZBD-ADR-3).
- `internal/` — one package per component; `internal/web` embeds the Vite build.
- `web/` — Vite + React + TypeScript frontend.
- `extension/` — the browser extension (Manifest V3, Chrome/Edge/Firefox). A separate artefact built in CI (`make extension`, `.github/workflows/extension.yml`) and attached to releases; it is not in the binary or the image, so the no-Node-in-production rule is untouched. It sends links through the native API only.

## Fixed architectural constraints

These cut across the whole design. Violating any of them is out of scope:

- **One Docker container, one Go process.** It serves the built frontend as static assets. Production has no Node.js runtime, no external DB, no NATS or other message bus, and no Kubernetes or distributed workers. Images target linux/amd64 and linux/arm64, run as non-root, and must work with a read-only root filesystem.
- **SQLite is the only persistence, and only the main Go process writes to it.** PAR2 repair and archive extraction run as supervised subprocesses. They report results back to the app and never touch the DB. The app must kill whole process groups on cancel or shutdown, and must leave no orphans.
- **Internal components talk through bounded in-process queues and explicit interfaces.** The download, decode, and write pipeline uses backpressure and reusable buffers. Telemetry and UI events are aggregated, never emitted per article or per buffer.
- **Durability ordering:** an API submission is acknowledged only after it is durably recorded. Download progress is checkpointed at bounded intervals. Output is published only after processing and validation succeed. On the same filesystem that means an atomic rename. Across filesystems it means staging, validating, then publishing. At startup the app reconciles jobs, incomplete files, and interrupted worker stages.
- **No arbitrary server-count limit.** Several server entries on the same provider account can share one connection allowance. Configured connection counts are ceilings, not targets. Adaptive tuning decides actual usage.
- **The SABnzbd API is a compatibility layer, not full parity.** It covers what supported Sonarr/Radarr versions actually use (§11). It is validated through integration tests against real Sonarr/Radarr.
- **The qBittorrent-compatible API (`internal/qbitapi`) is a second compatibility layer**, for Sonarr/Radarr/Prowlarr as torrent clients. Same rule: what those apps use, not full parity, validated against the real apps.
- **SABnzbd import covers config only:** servers, credentials, API keys (main and NZB-only scopes kept separate), categories, and paths. It uses preview-then-apply with a rollback copy. It never migrates queue, partial downloads, or history, and never runs imported scripts.

## Safety rules that shape the code

- Cleanup only touches files owned by the job. Source files needed for a retry are kept until output is published, unless the user explicitly asks for deletion.
- A finished torrent keeps seeding from the job's own files after publish; cleanup removes only what the job's post-processing made there. Remote copies are deleted only when opted in, only after publish, and only the files that were fetched.
- Torrent traffic uses the default route unless a network path (interface or SOCKS5) is chosen; with one chosen, the kill switch stops it when the path is down. Torrents added by feeds are opt-in per feed; web seeds are off; a `.torrent` file and magnet metadata are untrusted input.
- Archive paths are guarded against traversal, symlink, and absolute-path writes. NZBs, filenames, and user-provided destinations are validated.
- Credentials, API keys, and sensitive URL parameters are redacted from logs and diagnostics. Masking in the UI is not encryption, so do not describe it as encryption.
- Unsupported NZB, encoding, or archive inputs fail clearly. They never silently corrupt output.

## Docs

Any change to behaviour, settings, the API, the UI or a supported format updates the pages that describe it in the same PR. `docs/doc-map.yml` maps code paths to pages; the `docs-map` CI check fails a PR that changes mapped code without one of its pages, unless the PR body has a line `Docs: none — <reason>`. Check locally with `go run ./scripts/docmap --base origin/main`. A new feature family goes in `docs/features.yml`. Releases run the docs crosscheck in `docs/releasing.md`.

## Performance claims

Any throughput or resource claim must come from benchmarks against SABnzbd and NZBGet on the same hardware, providers, and corpus (§17). Being written in Go does not justify a speed claim.

## Delivery order

Phases in §19: (1) download foundation, (2) PAR2/extraction pipeline and workers, (3) SABnzbd API and config import, (4) adaptive tuning, diagnostics, and hardening. Launch acceptance criteria are in §18.
