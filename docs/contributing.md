# Contributing

## Build

cgo is required everywhere: you need a C and C++ toolchain, Go (the version in
`go.mod`) and Node.js with npm.

```sh
make web     # install and build the frontend into internal/web/dist (embedded)
make build   # build bin/gonzbd
```

## Test and lint

```sh
make test    # go test -race ./... plus the frontend tests (vitest)
make lint    # go vet, golangci-lint (.golangci.yml) and oxlint
go test ./internal/<pkg> -run TestName          # one Go test
cd web && npx vitest run src/<file>             # one frontend test
```

The frontend also has Playwright end-to-end tests (`web/e2e`), which CI runs
with an accessibility check.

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
  `scripts/gen-notices.sh > THIRD_PARTY_NOTICES.md` (a test enforces it);
- every API route must be documented in `api/openapi.yaml`;
- any throughput claim needs benchmarks against SABnzbd and NZBGet on the same
  hardware ([Benchmark results](performance.md)).

## Documentation

This site is built with MkDocs Material from `docs/` and `mkdocs.yml`:

```sh
python3 -m venv /tmp/mkdocs-venv
/tmp/mkdocs-venv/bin/pip install mkdocs-material
/tmp/mkdocs-venv/bin/mkdocs serve          # live preview
/tmp/mkdocs-venv/bin/mkdocs build --strict # what CI runs
```

Pull requests that touch the docs build the site; pushes to `main` publish it
to GitHub Pages.

### Docs change with the code

A change to behaviour, settings, the API, the interface or a supported format
updates the pages that describe it in the same pull request.
[`docs/doc-map.yml`](https://github.com/piwi3910/gonzbd/blob/main/docs/doc-map.yml) maps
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
