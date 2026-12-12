package storage

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func putFile(t *testing.T, p, body string, age time.Duration) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-age)
	if err := os.Chtimes(p, old, old); err != nil {
		t.Fatal(err)
	}
}

func lexists(p string) bool { _, err := os.Lstat(p); return err == nil }

type orphanTree struct{ inc, tmp, comp, outside string }

func newOrphanTree(t *testing.T) orphanTree {
	t.Helper()
	root := t.TempDir()
	tr := orphanTree{filepath.Join(root, "incomplete"), filepath.Join(root, "temp"), filepath.Join(root, "complete"), filepath.Join(root, "outside")}
	const old = 3 * time.Hour
	putFile(t, filepath.Join(tr.inc, "nzo_owned", "a.bin"), "owned", 0)
	putFile(t, filepath.Join(tr.inc, "nzo_gone", "a.bin"), "12345", 0)
	putFile(t, filepath.Join(tr.inc, "nzo_gone", "sub", "b.bin"), "123", 0)
	putFile(t, filepath.Join(tr.inc, "stray.txt"), "xy", 0)
	putFile(t, filepath.Join(tr.outside, "precious.txt"), "do not touch", old)
	if err := os.Symlink(tr.outside, filepath.Join(tr.inc, "link")); err != nil {
		t.Fatal(err)
	}
	putFile(t, filepath.Join(tr.tmp, "gonzbd-backup-1", "snap"), "snapshot", old)
	if err := os.Chtimes(filepath.Join(tr.tmp, "gonzbd-backup-1"), time.Now().Add(-old), time.Now().Add(-old)); err != nil {
		t.Fatal(err)
	}
	putFile(t, filepath.Join(tr.tmp, "gonzbd-young.tmp"), "in use", 0)
	putFile(t, filepath.Join(tr.tmp, "someone-elses.dat"), "other software", old)
	putFile(t, filepath.Join(tr.comp, StagingPrefix+"top", "x"), "half published", old)
	putFile(t, filepath.Join(tr.comp, "tv", StagingPrefix+"sub", "y"), "half published", old)
	putFile(t, filepath.Join(tr.comp, "tv", "Show", "ep.mkv"), "media", old)
	putFile(t, filepath.Join(tr.comp, "movie.mkv"), "media", old)
	for _, d := range []string{filepath.Join(tr.comp, StagingPrefix+"top"), filepath.Join(tr.comp, "tv", StagingPrefix+"sub")} {
		if err := os.Chtimes(d, time.Now().Add(-old), time.Now().Add(-old)); err != nil {
			t.Fatal(err)
		}
	}
	return tr
}

func (tr orphanTree) scan() OrphanScan {
	return OrphanScan{
		Roots:  []OrphanRoot{{"incomplete", tr.inc}, {"temp", tr.tmp}, {"complete", tr.comp}},
		Owned:  func(name string) bool { return name == "nzo_owned" },
		MinAge: time.Hour, Now: time.Now(),
	}
}

func pathMap(os []Orphan) map[string]Orphan {
	m := map[string]Orphan{}
	for _, o := range os {
		m[o.Path] = o
	}
	return m
}

// Fails if the orphan list includes anything a job owns, anything young,
// anything gonzbd did not create in the temp and complete directories, or
// if a symlink is followed or sized by its target.
func TestFindOrphansOnlyUnowned(t *testing.T) {
	tr := newOrphanTree(t)
	got, err := FindOrphans(tr.scan())
	if err != nil {
		t.Fatal(err)
	}
	m := pathMap(got)
	want := map[string]struct {
		kind  string
		bytes int64
	}{
		filepath.Join(tr.inc, "nzo_gone"):                 {"dir", 8},
		filepath.Join(tr.inc, "stray.txt"):                {"file", 2},
		filepath.Join(tr.inc, "link"):                     {"symlink", 0},
		filepath.Join(tr.tmp, "gonzbd-backup-1"):          {"dir", 8},
		filepath.Join(tr.comp, StagingPrefix+"top"):       {"dir", 14},
		filepath.Join(tr.comp, "tv", StagingPrefix+"sub"): {"dir", 14},
	}
	if len(m) != len(want) {
		t.Fatalf("got %d orphans: %v", len(m), got)
	}
	for p, w := range want {
		o, ok := m[p]
		if !ok || o.Kind != w.kind || o.Bytes != w.bytes {
			t.Errorf("%s: %+v, want %v", p, o, w)
		}
	}
}

// Fails if removal touches anything outside the exact selection of current
// orphans: owned data, young temp files, other software's files, media in
// the complete directory, the target of a symlink, or a path that was never
// listed (including ones that climb out of the managed directory).
func TestRemoveOrphansExactSelection(t *testing.T) {
	tr := newOrphanTree(t)
	found, err := FindOrphans(tr.scan())
	if err != nil {
		t.Fatal(err)
	}
	sel := []string{
		filepath.Join(tr.inc, "nzo_gone"),
		filepath.Join(tr.inc, "link"),
		filepath.Join(tr.comp, "tv", StagingPrefix+"sub"),
		// not orphans, or not listed:
		filepath.Join(tr.inc, "nzo_owned"),
		filepath.Join(tr.tmp, "someone-elses.dat"),
		filepath.Join(tr.comp, "movie.mkv"),
		filepath.Join(tr.outside, "precious.txt"),
		filepath.Join(tr.inc, "..", "outside", "precious.txt"),
		filepath.Join(tr.inc, "link", "precious.txt"),
	}
	removed, skipped, err := RemoveOrphans(found, sel)
	if err != nil {
		t.Fatal(err)
	}
	if len(removed) != 3 || len(skipped) != 5 {
		t.Fatalf("removed %d skipped %d: %v", len(removed), len(skipped), skipped)
	}
	for _, gone := range sel[:3] {
		if lexists(gone) {
			t.Errorf("%s should be gone", gone)
		}
	}
	for _, kept := range []string{
		filepath.Join(tr.inc, "nzo_owned", "a.bin"), filepath.Join(tr.inc, "stray.txt"),
		filepath.Join(tr.tmp, "gonzbd-backup-1"), filepath.Join(tr.tmp, "gonzbd-young.tmp"),
		filepath.Join(tr.tmp, "someone-elses.dat"), filepath.Join(tr.comp, StagingPrefix+"top"),
		filepath.Join(tr.comp, "tv", "Show", "ep.mkv"), filepath.Join(tr.comp, "movie.mkv"),
		filepath.Join(tr.outside, "precious.txt"), // the symlink was unlinked, its target left alone
	} {
		if !lexists(kept) {
			t.Errorf("%s was removed", kept)
		}
	}
}

// Fails if an orphan that turned into something else between the scan and
// the removal (a directory replaced by a file) is removed anyway.
func TestRemoveOrphansRechecksType(t *testing.T) {
	tr := newOrphanTree(t)
	found, _ := FindOrphans(tr.scan())
	victim := filepath.Join(tr.inc, "nzo_gone")
	if err := os.RemoveAll(victim); err != nil {
		t.Fatal(err)
	}
	putFile(t, victim, "now a file", 0)
	removed, skipped, _ := RemoveOrphans(found, []string{victim})
	if len(removed) != 0 || skipped[victim] == "" || !lexists(victim) {
		t.Fatalf("removed %v skipped %v", removed, skipped)
	}
}
