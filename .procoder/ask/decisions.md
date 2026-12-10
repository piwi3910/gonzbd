## CLAUDE.md vs AGENTS.md duplication

CLAUDE.md and AGENTS.md currently hold identical project guidance and will drift if edited separately.

- Reduce CLAUDE.md to its header plus `@AGENTS.md` (AGENTS.md becomes the single source) — default
- Keep both as full copies

**Decided (2026-12-10):** reduce CLAUDE.md to header + `@AGENTS.md`; AGENTS.md is the single source.

## Backlog shape in Orbit

- Four milestones = spec §19 phases, epics per capability area, stories per testable criterion, no target dates — default
- One milestone per launch, epics per phase

## How to resolve spec §20 open decisions

- Decide the clear ones now (ADRs); research-heavy ones become Phase-1 spike stories that each end in an ADR — default
- Decide everything now
- Spike everything

## SQLite driver

- modernc.org/sqlite (pure Go, no cgo, trivial amd64/arm64 builds) — default
- mattn/go-sqlite3 (cgo, C SQLite)

## Bundled repair/extraction tools

- par2cmdline-turbo + 7-Zip (7zz) for RAR/ZIP; no non-free unrar — default
- par2cmdline-turbo + RARLAB unrar (non-free license) + 7-Zip
- Decide after a licensing/compat spike

## NNTP and yEnc implementation

- In-house minimal NNTP client (pipelining, pooling) + in-house yEnc decoder, benchmarked — default
- Adopt existing Go NNTP/yEnc libraries
- Spike first

## SABnzbd API compatibility target

- Current Sonarr v4 and Radarr v5 only, matrix built from integration tests — default
- Also older Sonarr v3 / Radarr v4

## Compressed NZB formats at launch

- .nzb, .nzb.gz, .nzb.bz2, and .zip containing NZBs — default
- .nzb and .nzb.gz only

## Password metadata conventions

- SABnzbd conventions: `{{password}}` in name, `name / password`, and NZB `<meta type="password">` — default
- NZB meta only

## HTTP stack

- Go stdlib net/http (1.22+ routing), no framework — default
- chi router

**Decided (2026-12-10), by the user:** backlog = four phase milestones, capability epics, criterion-sized stories, no invented dates · §20 resolved as a mix (clear items now as ADRs; perf thresholds/benchmark hardware, memory/tuning/concurrency defaults, SQLite durability mode become spike stories ending in ADRs) · SQLite: modernc.org/sqlite · tools: par2cmdline-turbo + 7-Zip 7zz, no unrar · NNTP + yEnc: in-house, benchmarked · API target: Sonarr v4 + Radarr v5 · NZB input: .nzb/.nzb.gz/.nzb.bz2/.zip with SABnzbd password conventions · HTTP: stdlib net/http.

## PAR2: built-in vs bundled par2cmdline-turbo (revises GONZBD-ADR-4)

- Inline PAR2 verification during download in Go now; keep par2cmdline-turbo for repair; spike a built-in Go+asm GF16 repair (re-exec `gonzbd repair` subprocess) and switch only if it matches or beats turbo — default
- Fully built-in PAR2 (verify + repair) from the start, no par2cmdline-turbo
- Keep ADR-4 as written (turbo for verify and repair)

**Decided (2026-12-10), by the user:** inline PAR2 verification in Go during download; par2cmdline-turbo kept for repair; spike a built-in Go+asm repair run as a `gonzbd repair` subprocess, adopted only if it matches or beats turbo. User also wants to discuss ADR-3, ADR-4 (extraction) and ADR-5 before they are revised.

## Extraction approach (ADR-4 extraction half)

- Direct unpack in Go (rardecode + archive/zip) as a `gonzbd extract` subprocess, extracting while volumes download; spike against 7zz first, 7zz kept as fallback until the spike decides — default
- Keep 7zz only, extract after download/repair
- Bundle unrar for direct unpack (non-free license)

## Worker model (ADR-3)

- Keep subprocess isolation; workers are gonzbd itself re-exec'd in a worker mode where we own the code, external binaries only where we don't — default
- Run our own verify/extract in-process goroutines; subprocesses only for external tools

## yEnc SIMD timing (ADR-5)

- Portable Go decoder first, Go-assembly SIMD (amd64/arm64) only if the benchmark shows decode is the bottleneck — default
- SIMD from the start

**Decided (2026-12-10), by the user:** extraction = direct unpack in Go (rardecode + archive/zip) as a `gonzbd extract` worker, spiked against 7zz, 7zz kept as fallback until the spike decides · workers = gonzbd re-exec subprocesses for own code, external binaries only for tools we don't own, inline verify in-process · yEnc = portable Go first, amd64/arm64 assembly only when benchmarks show decode is the bottleneck.

**Decided (2026-12-10), by the user:** drop the no-cgo constraint — cgo is allowed wherever it makes things measurably faster (new ADR; ADR-3/4/5 revised accordingly; ADR-2 keeps modernc until the SQLite spike measures mattn/go-sqlite3).

**Decided (2026-12-10), by the user:** switch SQLite to the cgo driver (mattn/go-sqlite3), superseding GONZBD-ADR-2; "if we decide on cgo, we use it everywhere".

## Scope of "cgo everywhere"

- Where a mature C implementation is the faster option, use it from the start without a benchmark gate: SQLite → mattn/go-sqlite3; yEnc → C SIMD decoder (rapidyenc) from day one; PAR2 repair → ParPar GF16 linked via cgo from day one (no par2cmdline-turbo interim); extraction stays rardecode/Go (no permissive C RAR library with good RAR5 support), 7zz fallback — default
- Only SQLite switches now; yEnc and PAR2 keep the benchmark-gated plan

**Decided (2026-12-10), by the user:** cgo everywhere a mature C implementation is the faster option, no benchmark gate — SQLite mattn/go-sqlite3, yEnc via rapidyenc from day one, PAR2 repair via ParPar GF16 in `gonzbd repair` from day one (par2cmdline-turbo dropped); extraction stays rardecode/Go with 7zz fallback.

**Decided (2026-12-10), by the user:** licensing is not a constraint — drop license gates (no-GPL-linking rule, license inventory, license criteria).

## RAR extraction now that licensing is not a constraint (revises GONZBD-ADR-4)

- Link RARLAB's UnRAR library (C++, the reference RAR implementation, what SABnzbd/NZBGet use for direct unpack) through cgo in `gonzbd extract` for RAR; archive/zip (Go) for ZIP; drop rardecode and 7zz, and the extraction spike — default
- Keep rardecode (Go) with 7zz fallback and the extraction spike

**Decided (2026-12-10), by the user:** RAR extraction via RARLAB's UnRAR library linked through cgo in `gonzbd extract` (direct unpack); ZIP via Go archive/zip; rardecode, 7zz and the extraction spike dropped.

## Autonomous build: publishing to GitHub (public repo piwi3910/gonzbd)

- Push branches and open/merge PRs per story group on GitHub (CI runs there; procoder evidence links commits) — default
- Local commits only; nothing leaves this machine until asked

## Autonomous build: Orbit story approval

- Enable "Let an agent approve its own work" on GONZBD so closed stories move to done and sprints can close unattended — default
- Keep human review: stories wait in review, sprints close only after the user reviews

## Autonomous build: sprint retrospectives

- Set `[sprint] retro = "off"` so the next sprint opens without a human-written retro — default
- Keep retros required (each new sprint waits for the user to write one in Orbit)

**Decided (2026-12-10), by the user:** push branches and open/merge PRs on the public GitHub repo; enable agent self-approval on GONZBD; keep sprint retros required, written by Claude in Orbit at each sprint close.
