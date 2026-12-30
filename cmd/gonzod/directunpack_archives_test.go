package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/piwi3910/gonzo/internal/nntptest"
)

// TestServeDirectUnpacksArchives is the pipeline matrix of 7z and ZIP sets with
// direct unpack on and off, end to end through serve: a multi-volume 7z, a
// byte-split ZIP, a spanned ZIP and a password-protected byte-split ZIP are
// downloaded, extracted (while the download runs, or by the extract stage
// after it when direct unpack is off for the archives or altogether) and
// published as the source tree with the volumes left out. Fails if a set is
// published different from the source in any mode, direct unpack runs when it
// is switched off (for 7z and ZIP alone, or all of it), or does not run when it
// is on.
func TestServeDirectUnpacksArchives(t *testing.T) {
	t.Parallel() // its own server, state and ports; the hooks it relies on are the same for every test (hooks_test.go)
	want := map[string]string{}
	f, err := os.Open("../../testdata/direct/SHA256SUMS")
	if err != nil {
		t.Fatal(err)
	}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if fs := strings.Fields(sc.Text()); len(fs) == 3 {
			want[fs[2]] = fs[0]
		}
	}
	_ = f.Close()

	sets := []struct {
		name, job string
		files     []string
	}{
		{"7z", "Direct.7z", []string{"d7z.7z.001", "d7z.7z.002", "d7z.7z.003", "d7z.7z.004"}},
		{"zip split", "Direct.Zip.Split", []string{"dzip.zip.001", "dzip.zip.002", "dzip.zip.003", "dzip.zip.004"}},
		{"zip spanned", "Direct.Zip.Span", []string{"dspan.z01", "dspan.z02", "dspan.z03", "dspan.zip"}},
		{"zip encrypted", "Direct.Zip.Enc{{secret-pass}}", []string{"dzipenc.zip.001", "dzipenc.zip.002", "dzipenc.zip.003", "dzipenc.zip.004"}},
	}
	modes := []struct {
		name   string
		env    []string
		pane   bool // switch 7z and ZIP off in the post-processing setting
		direct bool
	}{
		{"direct unpack on", nil, false, true},
		{"archives off", nil, true, false},
		{"direct unpack off", []string{"GONZO_DIRECT_UNPACK=false"}, false, false},
	}
	for _, set := range sets {
		for _, mode := range modes {
			t.Run(set.name+"/"+mode.name, func(t *testing.T) {
				files := map[string][]byte{}
				for _, n := range set.files {
					b, err := os.ReadFile(filepath.Join("../../testdata/direct", n)) //nolint:gosec // fixed fixture names
					if err != nil {
						t.Fatal(err)
					}
					files[n] = b
				}
				rel := nntptest.ReleaseFromFiles(set.job, files)
				r, c, _ := serveWith(t, rel, nil, append([]string{"GONZO_API_KEY=" + testMainKey}, mode.env...)...)
				if mode.pane {
					if code := c.json("PUT", "/api/v1/settings/postprocess", map[string]any{"direct_unpack_archives": false}, nil); code != http.StatusOK {
						t.Fatalf("settings = %d", code)
					}
				}
				id := submitNZB(c, set.job, rel.NZB)
				if state, why := waitTerminal(t, c, id); state != "completed" {
					t.Fatalf("job %s: %s\nlogs:\n%s", state, why, r.logs)
				}
				if ran := strings.Contains(r.logs.String(), "direct unpack finished"); ran != mode.direct {
					t.Fatalf("direct unpack ran = %v, want %v; logs:\n%s", ran, mode.direct, r.logs)
				}
				out := outputDir(t, r)
				n := 0
				err := filepath.WalkDir(out, func(p string, d os.DirEntry, err error) error {
					if err != nil || d.IsDir() {
						return err
					}
					rel, _ := filepath.Rel(out, p)
					rel = filepath.ToSlash(rel)
					b, err := os.ReadFile(p) //nolint:gosec // test temp dir
					if err != nil {
						return err
					}
					h := sha256.Sum256(b)
					if w, ok := want[rel]; !ok || w != hex.EncodeToString(h[:]) {
						t.Errorf("%s: unexpected file or checksum", rel)
					}
					n++
					return nil
				})
				if err != nil || n != len(want) {
					t.Fatalf("walk output: %v, %d files, want %d", err, n, len(want))
				}
			})
		}
	}
}
