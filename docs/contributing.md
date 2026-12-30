# Contributing

## Build

cgo is required everywhere: you need a C and C++ toolchain, Go (the version in
`go.mod`) and Node.js with npm (CI uses Node 26).

```sh
make web     # install and build the frontend into internal/web/dist (embedded)
make build   # build bin/gonzod
```

## Test and lint

```sh
make test    # go test -race ./... plus the frontend tests (vitest)
make lint    # go vet, golangci-lint (.golangci.yml) and oxlint
go test ./internal/<pkg> -run TestName          # one Go test
cd web && npx vitest run src/<file>             # one frontend test
```

Other targets: `make plugins` rebuilds and signs the first-party plugin
packages in `plugins/`, and `make extension` lints, tests and packs the browser
extension (`extension/`, not part of the binary or the image).

The suites below `test/` need more than `go test ./internal/...`. Run them
the way CI does:

| Suite                                 | Command                                                                                                                                                                                   | Needs                                                           |
| ------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------- |
| Fault injection (`test/fault`)        | `go test ./test/fault -count=1 -v` ([Fault-injection tests](fault-tests.md))                                                                                                              | nothing but the toolchain                                       |
| Cross-architecture (`test/crossarch`) | `docker build -t gonzo:ci .`, then `GONZO_CROSSARCH_IMAGE=gonzo:ci GONZO_CROSSARCH_ARCH=amd64 go test ./test/crossarch -run '^TestCrossArchCore$' -v -count=1` (`arm64` on an arm64 host) | Docker, the image built natively                                |
| Image hardening (`test/image`)        | `GONZO_IMAGE=gonzo:ci go test ./test/image -run TestImageHardening -v`                                                                                                                    | Docker                                                          |
| Sonarr and Radarr (`test/arr`)        | `GONZO_ARR_IT=1 go test ./test/arr -run '^(TestArrIntegration                                                                                                                             | TestArrQbittorrent)$' -count=1 -v`                              | Docker, internet access |
| UI at scale (`test/uiscale`)          | `make web`, `cd web && npm run test:scale`, then `GONZO_UISCALE=1 go test ./test/uiscale/ -run TestResponsiveUnderPostProcessing`                                                         | the built frontend, Playwright                                  |
| Comparison (`test/compare`)           | `GONZO_COMPARE=1 go test ./test/compare -run '^TestCompare$'` (see the workflow)                                                                                                          | Docker, hours of run time ([Benchmark results](performance.md)) |
| Crash harness (`test/crash`)          | `go run ./test/crash -iterations 1000 -mode FULL`                                                                                                                                         | nothing                                                         |

The frontend has Playwright end-to-end tests (`web/e2e`) that check
accessibility and keyboard use: `cd web && npx playwright install chromium &&
npm run test:a11y`.

## What CI runs

Every workflow is in `.github/workflows/`. Actions are pinned by commit.

| Workflow           | Runs                                                                                                                                                                                                                                                  | When                                                                                                                        |
| ------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------- |
| `ci`               | `go` (vet, golangci-lint, build, the WebAssembly example plugin, `go test -race ./...`; amd64 and arm64), `web` (oxlint, vitest, build), `e2e` (the Playwright suite in 3 shards), `image` (docker build and the hardening check, both architectures) | every pull request and push to `main`                                                                                       |
| `ci`, job `bench`  | `go test -bench`, `gonzod bench` (its report splits the wall time into downloading and finalize-and-publish and, on Linux, adds the durable time) and the PAR2 repair benchmarks, on both architectures                                               | pushes to `main` only, never on a pull request; the numbers are for trend-watching, not a gate or a speed claim             |
| `ci`, step in `go` | the first-party plugin packages are up to date: `make plugins` must leave `plugins/` unchanged                                                                                                                                                        | every pull request                                                                                                          |
| `fault`            | the fault suite and 5 restart cycles on both architectures; nightly and on demand 100 cycles                                                                                                                                                          | pull requests that touch the recovery-critical packages, nightly                                                            |
| `crossarch`        | the image built natively on amd64 and arm64, then `TestCrossArchCore` (download, PAR2 repair, RAR extraction, SIGKILL recovery)                                                                                                                       | pull requests that touch what goes into the image; also the gate of every release                                           |
| `uiscale`          | the web UI with a 5,000-job queue and the API under post-processing load                                                                                                                                                                              | pull requests that touch `web/`, `internal/api`, `internal/events` or `test/uiscale`                                        |
| `arr`              | Sonarr v4 and Radarr v5 against the SABnzbd API ([compatibility matrix](compatibility-matrix.md)) and the qBittorrent API (a torrent grab, import and removal)                                                                                        | weekly, and on pull requests and pushes that touch `internal/sabapi`, `internal/qbitapi`, `test/arr` or the failure reasons |
| `compose`          | the Compose smoke test (`deploy/compose-smoke.sh`)                                                                                                                                                                                                    | changes to `deploy/`, the Dockerfile or the operations page                                                                 |
| `extension`        | lint, unit and end-to-end tests of the browser extension and the Chrome and Firefox packages                                                                                                                                                          | changes to `extension/`                                                                                                     |
| `docs`             | `mkdocs build --strict`; on pushes to `main` it also publishes to GitHub Pages                                                                                                                                                                        | changes to `docs/`, `docs-hooks/`, `api/openapi.yaml`, `mkdocs.yml` or `CHANGELOG.md`                                       |
| `compare`          | the comparison against SABnzbd and NZBGet                                                                                                                                                                                                             | by hand only (`workflow_dispatch`)                                                                                          |
| `release`          | `crossarch` on both architectures, then the multi-arch image to GHCR and the browser extension on the release                                                                                                                                         | a `v*` tag, or by hand as a dry run                                                                                         |

The `ci`, `compose` and `crossarch` workflows log in to Docker Hub before building, only to
raise the pull rate limit for base images (a pull request from a fork skips the login); nothing
is ever pushed there.
When the repository variable `DOCKER_MIRROR` names a pull-through cache of Docker Hub, those
workflows pull the base images through it, on pull requests, on `main` and for releases; Docker
falls back to Docker Hub when the cache fails, and every pull is still checked against its digest.
Leave the variable empty to pull from Docker Hub directly.

## The procoder gate

The repository is governed by procoder: run `procoder check` before
committing (formatting, hygiene) and `procoder test` for the suite. Commit
messages are imperative. Do not commit `.procoder/`.

## Rules that shape changes

Read `AGENTS.md` first. In short:

- one container, one Go process, SQLite as the only persistence and only the
  main process writes to it;
- bounded in-process queues, aggregated events;
- a new Go module must be added to `THIRD_PARTY_NOTICES.md` with
  `scripts/gen-notices.sh > THIRD_PARTY_NOTICES.md` (a test enforces it). The script finds the licence
  file of a module through `go list` (so module paths with capital letters work), takes `LICENSE`,
  `LICENCE` and `COPYING` files, and skips a module that `go.mod` replaces with a directory of this
  repository (`third_party/llsqlite-stub`, our own stub, which has no notice);
- every API route must be documented in `api/openapi.yaml`;
- archive fixtures are committed and made by the scripts in `scripts/`
  (`gen-archive-fixtures.sh`, `gen-direct-fixtures.sh` for the direct unpack
  sets in `testdata/direct/`), which CI never runs;
- any throughput claim needs benchmarks against SABnzbd and NZBGet on the same
  hardware ([Benchmark results](performance.md)).

## Documentation

This site is built with MkDocs Material from `docs/` and `mkdocs.yml`. The
API reference is generated from `api/openapi.yaml` by a hook in `docs-hooks/`.
CI pins the same version:

```sh
python3 -m venv /tmp/mkdocs-venv
/tmp/mkdocs-venv/bin/pip install mkdocs-material==9.8.2
/tmp/mkdocs-venv/bin/mkdocs serve          # live preview
/tmp/mkdocs-venv/bin/mkdocs build --strict # what CI runs
```

Pull requests that touch the docs build the site; pushes to `main` publish it
to GitHub Pages. `docs/compatibility-matrix.md` is generated by `go run
./test/arr/cmd/matrix` from the `arr` run and is not edited by hand;
`docs/benchmarks/` is generated by the benchmark report tool.

### Docs change with the code

A change to behaviour, settings, the API, the interface or a supported format
updates the pages that describe it in the same pull request.
[`docs/doc-map.yml`](https://github.com/piwi3910/gonzo/blob/main/docs/doc-map.yml) maps
code paths to pages, and the `docs-map` check fails a pull request that changes
mapped code without one of its pages. To see what it expects before you push:

```sh
go run ./scripts/docmap --base origin/main
```

It prints each area you touched and the pages of which one must change. If
nothing a reader sees changes (a refactor, a log line, a dependency bump), put a
line `Docs: none — <reason>` in the pull request body; the reason must not be
empty. Tests and `CHANGELOG.md` alone never need docs. A new feature family also
gets an entry in `docs/features.yml`, and a new `internal/` package a rule in
the map (a test fails otherwise). Releases run the docs checks of
[Releasing](releasing.md).
