# Releasing

A release is cut from `main` by pushing a `v<version>` tag; `.github/workflows/release.yml`
builds and publishes the images. Before you tag, the docs are checked as carefully as the code,
because pages that describe an older behaviour are the most common defect of a release.

## Checklist

1. **Changelog.** Move `[Unreleased]` in `CHANGELOG.md` under the new version and date. `docs/changelog.md`
   shows the same file.
2. **Docs map against the previous tag.** Every area that changed since the last release needs
   its pages updated (the pull-request check passes per change, this catches what slipped
   through a waiver):

   ```sh
   go run ./scripts/docmap --base v<previous>
   ```

   Read each `MISSING` line: either update the page it names or confirm that the change needs no
   page. The rules are in [`docs/doc-map.yml`](https://github.com/piwi3910/gonzo/blob/main/docs/doc-map.yml).

3. **Feature families.** Read the release's section of `CHANGELOG.md` and confirm that every
   entry falls under a family in
   [`docs/features.yml`](https://github.com/piwi3910/gonzo/blob/main/docs/features.yml). A new
   family gets an entry there (its page, keywords and the phrase `docs/index.md` and the README
   carry), and `go test ./test/compare -run TestFeatureFamilies` must pass.
4. **procoder docs crosscheck.** With the procoder plugin, run `procoder docs --external`: it
   checks references, drift, README structure and every external link. No finding may be a
   `BLOCK`; a dead link is replaced by the current official URL, or by the project home page
   when the vendor has no page for it.
5. **Version-tracked pages.** `README.md` and `docs/index.md` name the current image tag and
   version; check that they agree with the new version.
6. **Gate.** `procoder check`, `make test` and `make lint` pass, and the `ci`, `docs`, `arr` and
   `compare` workflows are green on the commit to tag.
7. **Tag.** `git tag -a v<version> -m "gonzo <version>"` and push the tag.

## Country data

The image carries one month of the DB-IP IP to Country Lite database (CC BY 4.0), pinned in the
`Dockerfile` (`GEO_MONTH`, `GEO_SHA256`). The workflow `geo-data.yml` runs on the 3rd of each month and
opens a pull request for the new month; it never commits to `main`. Merge that pull request before a
release to ship the current month. A pull request opened with the workflow token does not start the
checks: close and reopen it (the image build verifies the checksum).

## Docs in every change

Each pull request already answers for its docs: the `docs-map` workflow fails
when code of a mapped area changes without one of its pages. See
[Contributing](contributing.md#documentation).
