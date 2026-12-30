package geo

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// TestGeoDataPinned covers how the data gets into the image: one month pinned
// with the SHA-256 of its file, fetched by the build (never at run time) with
// the checksum enforced, copied to the read-only path the code reads, and kept
// current by a scheduled workflow that opens a pull request and never pushes
// to main.
// Fails if: the pin loses the month or the checksum, the build stops enforcing
// the checksum, the file lands elsewhere than DefaultPath, or the workflow can
// write to main.
func TestGeoDataPinned(t *testing.T) {
	read := func(p string) string {
		b, err := os.ReadFile(p) //nolint:gosec // a file of this repository
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	df := read("../../Dockerfile")
	month := regexp.MustCompile(`(?m)^ARG GEO_MONTH=(\d{4}-(0[1-9]|1[0-2]))$`).FindStringSubmatch(df)
	sum := regexp.MustCompile(`(?m)^ARG GEO_SHA256=([0-9a-f]{64})$`).FindStringSubmatch(df)
	if month == nil || sum == nil {
		t.Fatal("the Dockerfile must pin ARG GEO_MONTH=YYYY-MM and ARG GEO_SHA256=<64 hex digits>")
	}
	for _, want := range []string{
		"ADD --checksum=sha256:${GEO_SHA256} https://download.db-ip.com/free/dbip-country-lite-${GEO_MONTH}.mmdb.gz ",
		"COPY --from=geo /geo/dbip-country-lite.mmdb " + DefaultPath,
	} {
		if !strings.Contains(df, want) {
			t.Errorf("the Dockerfile lacks %q", want)
		}
	}
	// Nothing at run time: the runtime stage is distroless and the code has no fetch (TestGeoLookupNoNetwork).
	if strings.Contains(df[strings.Index(df, "FROM gcr.io/distroless"):], "download.db-ip.com") {
		t.Error("the runtime stage must not fetch the database")
	}

	wf := read("../../.github/workflows/geo-data.yml")
	for _, want := range []string{"schedule:", "cron:", "ARG GEO_MONTH", "ARG GEO_SHA256", "gh pr create", "--base main --head", "sha256sum"} {
		if !strings.Contains(wf, want) {
			t.Errorf("the monthly workflow lacks %q", want)
		}
	}
	for _, bad := range []string{"push origin main", "HEAD:main", "git push --force", "gh pr merge", "--admin"} {
		if strings.Contains(wf, bad) {
			t.Errorf("the monthly workflow must never touch main: contains %q", bad)
		}
	}
	if !strings.Contains(wf, `git push origin "$branch"`) || !strings.Contains(wf, `branch="geo-data-${MONTH}"`) {
		t.Error("the workflow must push a geo-data-<month> branch")
	}
}
