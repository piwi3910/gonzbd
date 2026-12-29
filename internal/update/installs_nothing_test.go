package update

import (
	"encoding/json"
	"go/parser"
	"go/token"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/piwi3910/gonzo/internal/settings"
)

// TestUpdateCheckInstallsNothing covers GONZBD-341.4: Gonzo reports a newer
// release and never fetches, unpacks or runs it, and the check is off until
// an admin turns it on.
// Fails if the check is on by default, a request goes anywhere but the
// release endpoint (an asset or tarball link in the answer is followed), the
// check writes a file, or the package imports anything that runs programs or
// unpacks archives.
func TestUpdateCheckInstallsNothing(t *testing.T) {
	ctx := t.Context()
	f := newFixture(t)
	f.srv.Close()

	var mu sync.Mutex
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		seen = append(seen, r.Method+" "+r.URL.Path)
		mu.Unlock()
		base := "http://" + r.Host
		_ = json.NewEncoder(w).Encode(map[string]any{
			"tag_name": "v9.9.9", "html_url": "https://github.com/piwi3910/gonzo/releases/tag/v9.9.9",
			"tarball_url": base + "/tarball", "zipball_url": base + "/zipball",
			"assets": []map[string]any{{"name": "gonzod", "browser_download_url": base + "/download/gonzod"}},
		})
	}))
	t.Cleanup(srv.Close)

	src := sourceDir(t)
	work := t.TempDir()
	t.Chdir(work)
	c := New(Options{Settings: f.sets, Version: "1.0.0", URL: srv.URL + "/latest", Now: f.clk.now})

	// Off by default: nothing is asked.
	if on, err := f.sets.UpdateCheckEnabled(ctx); err != nil || on {
		t.Fatalf("update check enabled by default = %v (%v)", on, err)
	}
	if ran, _ := c.CheckIfDue(ctx); ran || len(seen) != 0 {
		t.Fatalf("check ran while off: %v", seen)
	}

	if err := f.sets.Set(ctx, settings.KeyUpdateCheck, "true"); err != nil {
		t.Fatal(err)
	}
	if ran, err := c.CheckIfDue(ctx); err != nil || !ran {
		t.Fatalf("check: ran=%v err=%v", ran, err)
	}
	st, _ := c.Status(ctx)
	if !st.Newer || st.Latest != "9.9.9" {
		t.Fatalf("status = %+v, want newer 9.9.9", st)
	}
	mu.Lock()
	got := strings.Join(seen, ",")
	mu.Unlock()
	if got != "GET /latest" {
		t.Errorf("requests = %q, want only GET /latest", got)
	}
	if left, _ := os.ReadDir(work); len(left) != 0 {
		t.Errorf("the check wrote %d file(s) to its working directory", len(left))
	}

	// The package cannot run a program or unpack an archive.
	srcs, err := filepath.Glob(filepath.Join(src, "*.go"))
	if err != nil || len(srcs) == 0 {
		t.Fatalf("no sources: %v", err)
	}
	banned := []string{"os/exec", "archive/tar", "archive/zip", "compress/gzip", "plugin", "syscall"}
	for _, s := range srcs {
		if strings.HasSuffix(s, "_test.go") {
			continue
		}
		af, err := parser.ParseFile(token.NewFileSet(), s, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, im := range af.Imports {
			p := strings.Trim(im.Path.Value, `"`)
			for _, b := range banned {
				if p == b {
					t.Errorf("%s imports %s: the update package must not run or unpack anything", filepath.Base(s), p)
				}
			}
		}
	}
}

func sourceDir(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return wd
}
