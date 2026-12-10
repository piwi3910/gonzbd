# What a human decided

Written 2026-12-10 17:39 UTC. procoder reads this
file to avoid asking a question twice; edit an answer here to change what
it believes. Reword the question and it will be asked again.

## [decision] decisions.md

Key: 1acd6e884f66
Question: CLAUDE.md vs AGENTS.md duplication

CLAUDE.md and AGENTS.md currently hold identical project guidance and will drift if edited separately.

- Reduce CLAUDE.md to its header plus `@AGENTS.md` (AGENTS.md becomes the single source) — default
- Keep both as full copies

**Decided (2026-12-10):** reduce CLAUDE.md to header + `@AGENTS.md`; AGENTS.md is the single source.

Answer: Reduce CLAUDE.md to header + @AGENTS.md; AGENTS.md is the single source (user, 2026-12-10).## Q7: [decision] decisions.md

## [decision] decisions.md

Key: 21715923d831
Question: Password metadata conventions

- SABnzbd conventions: `{{password}}` in name, `name / password`, and NZB `<meta type="password">` — default
- NZB meta only

Answer: SABnzbd conventions: password in the name and NZB password meta (user, 2026-12-10).## Q14: [decision] decisions.md

## [decision] decisions.md

Key: 2a1a0a935515
Question: PAR2: built-in vs bundled par2cmdline-turbo (revises GONZBD-ADR-4)

- Inline PAR2 verification during download in Go now; keep par2cmdline-turbo for repair; spike a built-in Go+asm GF16 repair (re-exec `gonzbd repair` subprocess) and switch only if it matches or beats turbo — default
- Fully built-in PAR2 (verify + repair) from the start, no par2cmdline-turbo
- Keep ADR-4 as written (turbo for verify and repair)

**Decided (2026-12-10), by the user:** inline PAR2 verification in Go during download; par2cmdline-turbo kept for repair; spike a built-in Go+asm repair run as a `gonzbd repair` subprocess, adopted only if it matches or beats turbo. User also wants to discuss ADR-3, ADR-4 (extraction) and ADR-5 before they are revised.

Answer: Inline PAR2 verification during download; built-in repair via ParPar GF16 through cgo in gonzbd repair from day one (user, 2026-12-10, revised to cgo everywhere).## Q13: [decision] decisions.md

## [decision] decisions.md

Key: 303b3f832ad3
Question: Bundled repair/extraction tools

- par2cmdline-turbo + 7-Zip (7zz) for RAR/ZIP; no non-free unrar — default
- par2cmdline-turbo + RARLAB unrar (non-free license) + 7-Zip
- Decide after a licensing/compat spike

Answer: Superseded: no bundled tools; PAR2 repair via ParPar GF16 (cgo) in gonzbd repair, RAR via UnRAR library (cgo), ZIP via archive/zip (user, 2026-12-10).## Q6: [decision] decisions.md

## [decision] decisions.md

Key: 384642cd6b05
Question: Backlog shape in Orbit

- Four milestones = spec §19 phases, epics per capability area, stories per testable criterion, no target dates — default
- One milestone per launch, epics per phase

Answer: Four phase milestones, capability epics, criterion-sized stories, no invented dates (user, 2026-12-10).## Q5: [decision] decisions.md

## [decision] decisions.md

Key: 44cd6ba5add6
Question: Scope of "cgo everywhere"

- Where a mature C implementation is the faster option, use it from the start without a benchmark gate: SQLite → mattn/go-sqlite3; yEnc → C SIMD decoder (rapidyenc) from day one; PAR2 repair → ParPar GF16 linked via cgo from day one (no par2cmdline-turbo interim); extraction stays rardecode/Go (no permissive C RAR library with good RAR5 support), 7zz fallback — default
- Only SQLite switches now; yEnc and PAR2 keep the benchmark-gated plan

**Decided (2026-12-10), by the user:** cgo everywhere a mature C implementation is the faster option, no benchmark gate — SQLite mattn/go-sqlite3, yEnc via rapidyenc from day one, PAR2 repair via ParPar GF16 in `gonzbd repair` from day one (par2cmdline-turbo dropped); extraction stays rardecode/Go with 7zz fallback.

**Decided (2026-12-10), by the user:** licensing is not a constraint — drop license gates (no-GPL-linking rule, license inventory, license criteria).

Answer: C from the start wherever a mature C/C++ implementation is faster; licensing is not a constraint (user, 2026-12-10).## Q18: [decision] decisions.md

## [decision] decisions.md

Key: 4c1d94c1a0d1
Question: RAR extraction now that licensing is not a constraint (revises GONZBD-ADR-4)

- Link RARLAB's UnRAR library (C++, the reference RAR implementation, what SABnzbd/NZBGet use for direct unpack) through cgo in `gonzbd extract` for RAR; archive/zip (Go) for ZIP; drop rardecode and 7zz, and the extraction spike — default
- Keep rardecode (Go) with 7zz fallback and the extraction spike

**Decided (2026-12-10), by the user:** RAR extraction via RARLAB's UnRAR library linked through cgo in `gonzbd extract` (direct unpack); ZIP via Go archive/zip; rardecode, 7zz and the extraction spike dropped.

Answer: Link RARLAB's UnRAR library via cgo in gonzbd extract; ZIP via archive/zip; drop rardecode, 7zz and the extraction spike (user, 2026-12-10).## Q15: [decision] decisions.md

## [decision] decisions.md

Key: 5c2e0f34e630
Question: Extraction approach (ADR-4 extraction half)

- Direct unpack in Go (rardecode + archive/zip) as a `gonzbd extract` subprocess, extracting while volumes download; spike against 7zz first, 7zz kept as fallback until the spike decides — default
- Keep 7zz only, extract after download/repair
- Bundle unrar for direct unpack (non-free license)

Answer: Superseded by the UnRAR decision: direct unpack in gonzbd extract, RAR via UnRAR library (cgo), ZIP via archive/zip (user, 2026-12-10).## Q9: [decision] decisions.md

## [decision] decisions.md

Key: 6b9a962148e3
Question: Autonomous build: publishing to GitHub (public repo piwi3910/gonzbd)

- Push branches and open/merge PRs per story group on GitHub (CI runs there; procoder evidence links commits) — default
- Local commits only; nothing leaves this machine until asked

Answer: Push branches and open/merge PRs on the public GitHub repo (user, 2026-12-10).## Q3: [decision] decisions.md

## [decision] decisions.md

Key: 6bb3102d10a3
Question: SQLite driver

- modernc.org/sqlite (pure Go, no cgo, trivial amd64/arm64 builds) — default
- mattn/go-sqlite3 (cgo, C SQLite)

Answer: mattn/go-sqlite3 (cgo, C SQLite), superseding the earlier modernc choice (user, 2026-12-10).## Q17: [decision] decisions.md

## [decision] decisions.md

Key: 775a682bb4bf
Question: Worker model (ADR-3)

- Keep subprocess isolation; workers are gonzbd itself re-exec'd in a worker mode where we own the code, external binaries only where we don't — default
- Run our own verify/extract in-process goroutines; subprocesses only for external tools

Answer: gonzbd re-exec subprocesses for own code; inline verify in-process (user, 2026-12-10).## Q19: [decision] decisions.md

## [decision] decisions.md

Key: 95366633540d
Question: NNTP and yEnc implementation

- In-house minimal NNTP client (pipelining, pooling) + in-house yEnc decoder, benchmarked — default
- Adopt existing Go NNTP/yEnc libraries
- Spike first

Answer: In-house NNTP client; yEnc via rapidyenc through cgo (user, 2026-12-10).## Q12: [decision] decisions.md

## [decision] decisions.md

Key: 9aac505de788
Question: HTTP stack

- Go stdlib net/http (1.22+ routing), no framework — default
- chi router

**Decided (2026-12-10), by the user:** backlog = four phase milestones, capability epics, criterion-sized stories, no invented dates · §20 resolved as a mix (clear items now as ADRs; perf thresholds/benchmark hardware, memory/tuning/concurrency defaults, SQLite durability mode become spike stories ending in ADRs) · SQLite: modernc.org/sqlite · tools: par2cmdline-turbo + 7-Zip 7zz, no unrar · NNTP + yEnc: in-house, benchmarked · API target: Sonarr v4 + Radarr v5 · NZB input: .nzb/.nzb.gz/.nzb.bz2/.zip with SABnzbd password conventions · HTTP: stdlib net/http.

Answer: Go stdlib net/http, no framework (user, 2026-12-10).## Q10: [decision] decisions.md

## [decision] decisions.md

Key: c15479418b6c
Question: Autonomous build: sprint retrospectives

- Set `[sprint] retro = "off"` so the next sprint opens without a human-written retro — default
- Keep retros required (each new sprint waits for the user to write one in Orbit)

**Decided (2026-12-10), by the user:** push branches and open/merge PRs on the public GitHub repo; enable agent self-approval on GONZBD; keep sprint retros required, written by Claude in Orbit at each sprint close.

Answer: Keep retros required; Claude writes each retrospective in Orbit at sprint close (user, 2026-12-10).## Q4: [decision] decisions.md

## [decision] decisions.md

Key: e6cd112acaa7
Question: yEnc SIMD timing (ADR-5)

- Portable Go decoder first, Go-assembly SIMD (amd64/arm64) only if the benchmark shows decode is the bottleneck — default
- SIMD from the start

**Decided (2026-12-10), by the user:** extraction = direct unpack in Go (rardecode + archive/zip) as a `gonzbd extract` worker, spiked against 7zz, 7zz kept as fallback until the spike decides · workers = gonzbd re-exec subprocesses for own code, external binaries only for tools we don't own, inline verify in-process · yEnc = portable Go first, amd64/arm64 assembly only when benchmarks show decode is the bottleneck.

**Decided (2026-12-10), by the user:** drop the no-cgo constraint — cgo is allowed wherever it makes things measurably faster (new ADR; ADR-3/4/5 revised accordingly; ADR-2 keeps modernc until the SQLite spike measures mattn/go-sqlite3).

**Decided (2026-12-10), by the user:** switch SQLite to the cgo driver (mattn/go-sqlite3), superseding GONZBD-ADR-2; "if we decide on cgo, we use it everywhere".

Answer: Superseded by cgo everywhere: rapidyenc C SIMD decoder from day one (user, 2026-12-10).

## [decision] decisions.md

Key: ee7fd95489eb
Question: Autonomous build: Orbit story approval

- Enable "Let an agent approve its own work" on GONZBD so closed stories move to done and sprints can close unattended — default
- Keep human review: stories wait in review, sprints close only after the user reviews

Answer: Enable agent self-approval on GONZBD (user, 2026-12-10).## Q2: [decision] decisions.md

## [decision] decisions.md

Key: eee14e25f635
Question: Compressed NZB formats at launch

- .nzb, .nzb.gz, .nzb.bz2, and .zip containing NZBs — default
- .nzb and .nzb.gz only

Answer: .nzb, .nzb.gz, .nzb.bz2 and .zip of NZBs (user, 2026-12-10).## Q8: [decision] decisions.md

## [decision] decisions.md

Key: f0281722c3bf
Question: SABnzbd API compatibility target

- Current Sonarr v4 and Radarr v5 only, matrix built from integration tests — default
- Also older Sonarr v3 / Radarr v4

Answer: Sonarr v4 and Radarr v5 only (user, 2026-12-10).## Q16: [decision] decisions.md

## [decision] decisions.md

Key: f2e5f44cf410
Question: How to resolve spec §20 open decisions

- Decide the clear ones now (ADRs); research-heavy ones become Phase-1 spike stories that each end in an ADR — default
- Decide everything now
- Spike everything

Answer: Mix: decide clear items now as ADRs; perf targets/benchmark hardware, memory/tuning/concurrency defaults and SQLite durability mode become spike stories ending in ADRs (user, 2026-12-10).## Q11: [decision] decisions.md
