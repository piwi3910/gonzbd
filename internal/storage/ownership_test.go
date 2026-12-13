package storage

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func makeTree(t *testing.T) string {
	t.Helper()
	src := filepath.Join(t.TempDir(), "job")
	if err := os.MkdirAll(filepath.Join(src, "sub"), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"a.mkv", "sub/b.nfo"} {
		if err := os.WriteFile(filepath.Join(src, f), []byte(f), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return src
}

type chownCall struct {
	path     string
	uid, gid int
}

// Fails if published files stop getting the configured mode (directories with
// execute added), if the owner is applied without the privilege to change
// owners, if it is not applied with it (to every file and directory, links
// left alone), or if the reason it was skipped is not reported. The same on
// both publish paths: a rename on one filesystem, staging across filesystems.
func TestPublishOwnership(t *testing.T) {
	for _, cross := range []bool{false, true} {
		name := "same filesystem"
		if cross {
			name = "across filesystems"
		}
		t.Run(name, func(t *testing.T) {
			var mu sync.Mutex
			var calls []chownCall
			var results []OwnershipResult
			opts := func(can bool) PublishOptions {
				return PublishOptions{
					SameFS: func(a, b string) (bool, error) { return !cross, nil },
					Ownership: func() *Ownership {
						return &Ownership{UID: 1000, GID: 1001, FileMode: 0o664, CanChown: can, Chown: func(p string, uid, gid int) error {
							mu.Lock()
							defer mu.Unlock()
							calls = append(calls, chownCall{p, uid, gid})
							return nil
						}}
					},
					OnOwnership: func(r OwnershipResult) { results = append(results, r) },
				}
			}

			// Without the privilege: the mode is applied, the owner is not, and it says why.
			src, dest := makeTree(t), t.TempDir()
			out, err := Publish(context.Background(), src, dest, "Release", opts(false))
			if err != nil {
				t.Fatal(err)
			}
			if len(calls) != 0 {
				t.Fatalf("chown was called without the privilege: %v", calls)
			}
			if len(results) != 1 || !strings.Contains(results[0].OwnerSkipped, "CAP_CHOWN") {
				t.Fatalf("the skipped owner is not reported: %+v", results)
			}
			if m := modeOf(t, filepath.Join(out, "a.mkv")); m != 0o664 {
				t.Fatalf("file mode %o, want 664", m)
			}
			if m := modeOf(t, filepath.Join(out, "sub")); m != 0o775 {
				t.Fatalf("directory mode %o, want 775", m)
			}
			if m := modeOf(t, out); m != 0o775 {
				t.Fatalf("output directory mode %o, want 775", m)
			}

			// With it: every file and directory, before the output is in place.
			calls, results = nil, nil
			src2 := makeTree(t)
			out2, err := Publish(context.Background(), src2, dest, "Release2", opts(true))
			if err != nil {
				t.Fatal(err)
			}
			if len(results) != 1 || results[0].OwnerSkipped != "" || results[0].Files != 2 || results[0].Dirs != 2 {
				t.Fatalf("result %+v", results)
			}
			if len(calls) != 4 {
				t.Fatalf("chown calls %v, want one per file and directory (4)", calls)
			}
			for _, c := range calls {
				if c.uid != 1000 || c.gid != 1001 {
					t.Fatalf("chown %+v", c)
				}
				if !strings.Contains(c.path, filepath.Base(src2)) && !strings.Contains(c.path, ".gonzbd-staging-") {
					t.Fatalf("chown outside the published tree: %s", c.path)
				}
			}
			if m := modeOf(t, filepath.Join(out2, "sub", "b.nfo")); m != 0o664 {
				t.Fatalf("file mode %o", m)
			}
		})
	}
}

func modeOf(t *testing.T, p string) os.FileMode {
	t.Helper()
	fi, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	return fi.Mode().Perm()
}

// Fails if links are followed or changed when ownership is applied: a link
// out of the tree must never change what it points at.
func TestApplyOwnershipLeavesLinksAlone(t *testing.T) {
	outside := filepath.Join(t.TempDir(), "precious")
	if err := os.WriteFile(outside, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	src := makeTree(t)
	if err := os.Symlink(outside, filepath.Join(src, "link")); err != nil {
		t.Fatal(err)
	}
	if _, err := ApplyOwnership(src, Ownership{UID: -1, GID: -1, FileMode: 0o664}); err != nil {
		t.Fatal(err)
	}
	if m := modeOf(t, outside); m != 0o600 {
		t.Fatalf("the link's target was changed to %o", m)
	}
}

// Fails if the settings stop parsing the owner and mode, or accept ones that
// would lock the owner out.
func TestParseOwnerAndMode(t *testing.T) {
	if u, g, err := ParseOwner("1000:1001"); err != nil || u != 1000 || g != 1001 {
		t.Fatalf("owner %d:%d %v", u, g, err)
	}
	if u, _, err := ParseOwner(""); err != nil || u != -1 {
		t.Fatalf("empty owner %d %v", u, err)
	}
	for _, bad := range []string{"1000", "a:b", "-1:5", "1:2:3"} {
		if _, _, err := ParseOwner(bad); err == nil {
			t.Errorf("owner %q accepted", bad)
		}
	}
	if m, err := ParseMode("0664"); err != nil || m != 0o664 {
		t.Fatalf("mode %o %v", m, err)
	}
	for _, bad := range []string{"0444", "9", "1777", "rw"} {
		if _, err := ParseMode(bad); err == nil {
			t.Errorf("mode %q accepted", bad)
		}
	}
	if DirMode(0o664) != 0o775 || DirMode(0o640) != 0o750 {
		t.Fatal("directory modes")
	}
}

// Fails if the reserve factor stops multiplying the archive size of an
// extraction of unknown size, stops being ignored for a known size, or the
// default stops being 1.1.
func TestExtractionReserveFactor(t *testing.T) {
	if e := EstimateExtraction(1000, -1); e.Bytes != 1100 || !e.Uncertain {
		t.Fatalf("default %+v", e)
	}
	if e := EstimateExtractionFactor(1000, -1, 2.5); e.Bytes != 2500 || !strings.Contains(e.Reason, "2.5x") {
		t.Fatalf("2.5x %+v", e)
	}
	if e := EstimateExtractionFactor(1000, 4000, 2.5); e.Bytes != 4400 || e.Uncertain {
		t.Fatalf("a known size does not use the factor: %+v", e)
	}
	in := ForecastInput{Jobs: []ForecastJob{{ID: "a", Total: 1000, Remaining: 0}}}
	if got := schedule(in.Jobs, 1, 3)[0].out; got != 3000 {
		t.Fatalf("the forecast reserves %v, want 3000", got)
	}
}

// Fails if Folders stops resolving a running job's directory to where its
// files are after the incomplete folder changed, or lets the list of earlier
// folders grow without bound.
func TestFoldersJobDirAndMemory(t *testing.T) {
	a, b := t.TempDir(), t.TempDir()
	f := NewFolders(Settings{IncompleteDir: a, CompleteDir: t.TempDir()})
	if err := os.MkdirAll(filepath.Join(a, "job1"), 0o750); err != nil {
		t.Fatal(err)
	}
	s := f.Get()
	s.IncompleteDir = b
	f.Set(s)
	if got, _ := f.JobDir("job1"); !strings.HasSuffix(got, filepath.Join(filepath.Base(a), "job1")) {
		t.Fatalf("a running job's directory moved: %s", got)
	}
	if got, _ := f.JobDir("job2"); !strings.HasSuffix(got, filepath.Join(filepath.Base(b), "job2")) {
		t.Fatalf("a new job's directory: %s", got)
	}
	if _, err := f.JobDir("../x"); err == nil {
		t.Fatal("a job id that climbs out was accepted")
	}
	var prev []string
	for i := 0; i < 20; i++ {
		prev = Remember(prev, filepath.Join("/old", string(rune('a'+i))), "/new")
	}
	if len(prev) != MaxPrevIncomplete {
		t.Fatalf("remembered %d folders", len(prev))
	}
}
