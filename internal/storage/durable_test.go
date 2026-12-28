package storage

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// durableTree writes a small tree whose files are old enough to be vouched for.
func durableTree(t *testing.T) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "job")
	if err := os.MkdirAll(filepath.Join(root, "sub"), 0o750); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-time.Minute)
	for _, n := range []string{"a.bin", "sub/b.bin"} {
		p := filepath.Join(root, n)
		if err := os.WriteFile(p, []byte("data of "+n), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, old, old); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// fsynced records an fsync of path as the engine does at a checkpoint.
func fsynced(t *testing.T, d *DurableSet, path string) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_RDWR, 0) //nolint:gosec // test
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	o := d.Observe(f)
	if err := f.Sync(); err != nil {
		t.Fatal(err)
	}
	d.Commit(f, o)
}

func syncedBy(t *testing.T, root string, d *DurableSet) (files, dirs []string) {
	t.Helper()
	var l syncLog
	o := l.opts(PublishOptions{Durable: d})
	if err := SyncTree(context.Background(), root, o); err != nil {
		t.Fatal(err)
	}
	for _, e := range l.ev {
		switch {
		case strings.HasPrefix(e, "sync "):
			files = append(files, strings.TrimPrefix(e, "sync "))
		case strings.HasPrefix(e, "syncdir "):
			dirs = append(dirs, strings.TrimPrefix(e, "syncdir "))
		}
	}
	slices.Sort(files)
	slices.Sort(dirs)
	return files, dirs
}

// TestSyncTreeSkipsOnlyFilesAnFsyncCovered: a file that was fsynced and not
// touched since is not fsynced at publish; every directory still is, and any
// change since (content, size, mode) puts the file back on the list. Fails if
// a modified file is skipped (its new bytes would be published unsynced), or if
// a directory sync is skipped along with the files.
func TestSyncTreeSkipsOnlyFilesAnFsyncCovered(t *testing.T) {
	root := durableTree(t)
	d := NewDurableSet()
	for _, n := range []string{"a.bin", "sub/b.bin"} {
		fsynced(t, d, filepath.Join(root, n))
	}
	if d.Len() != 2 {
		t.Fatalf("remembered %d files, want 2", d.Len())
	}
	// b.bin is appended to after its fsync; a.bin gets another mode.
	if err := os.WriteFile(filepath.Join(root, "sub/b.bin"), []byte("data of sub/b.bin, and more"), 0o600); err != nil {
		t.Fatal(err)
	}
	files, dirs := syncedBy(t, root, d)
	if !slices.Equal(files, []string{"b.bin"}) {
		t.Fatalf("fsynced %v at publish, want only the modified b.bin", files)
	}
	if !slices.Equal(dirs, []string{"job", "sub"}) {
		t.Fatalf("directories synced %v, want job and sub", dirs)
	}

	// The same set again: a published file is forgotten, so nothing is skipped.
	files, _ = syncedBy(t, root, d)
	if len(files) != 2 {
		t.Fatalf("second publish fsynced %v, want both files", files)
	}

	// A chmod after the fsync is metadata the fsync did not cover.
	fsynced(t, d, filepath.Join(root, "a.bin"))
	if err := os.Chmod(filepath.Join(root, "a.bin"), 0o400); err != nil {
		t.Fatal(err)
	}
	files, _ = syncedBy(t, root, d)
	if !slices.Contains(files, "a.bin") {
		t.Fatalf("a file with a changed mode was skipped: %v", files)
	}
}

// TestDurableNeedsAnOldEnoughFile: a file modified within the margin before its
// fsync is not remembered, because a write right after could carry the same
// timestamp. Fails if a freshly written file is vouched for.
func TestDurableNeedsAnOldEnoughFile(t *testing.T) {
	root := durableTree(t)
	p := filepath.Join(root, "a.bin")
	now := time.Now()
	if err := os.Chtimes(p, now, now); err != nil {
		t.Fatal(err)
	}
	d := NewDurableSet()
	fsynced(t, d, p)
	if d.Len() != 0 {
		t.Fatal("a file written a moment ago was remembered")
	}
}

// TestDurableFsyncThatSawAWrite: a file that changes between the stamp and the
// end of its fsync is not remembered. Fails if Commit records a stamp that no
// longer matches the file.
func TestDurableFsyncThatSawAWrite(t *testing.T) {
	root := durableTree(t)
	p := filepath.Join(root, "a.bin")
	f, err := os.OpenFile(p, os.O_RDWR, 0) //nolint:gosec // test
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	d := NewDurableSet()
	o := d.Observe(f)
	if _, err := f.WriteAt([]byte("more"), 0); err != nil { // lands during the fsync
		t.Fatal(err)
	}
	d.Commit(f, o)
	if d.Len() != 0 {
		t.Fatal("a file written during its fsync was remembered")
	}
}

// TestPublishWithDurableKeepsTheDirectorySync: the whole publish path still syncs
// the directories and renames after skipping every file.
func TestPublishWithDurableKeepsTheDirectorySync(t *testing.T) {
	root := durableTree(t)
	d := NewDurableSet()
	for _, n := range []string{"a.bin", "sub/b.bin"} {
		fsynced(t, d, filepath.Join(root, n))
	}
	var l syncLog
	o := l.opts(PublishOptions{Durable: d})
	dest, err := Publish(context.Background(), root, t.TempDir(), "out", o)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dest, "sub", "b.bin")); err != nil {
		t.Fatal(err)
	}
	got := strings.Join(l.ev, ",")
	if strings.Contains(got, "sync a.bin") || strings.Contains(got, "sync b.bin") {
		t.Fatalf("files fsynced again: %v", l.ev)
	}
	if !strings.Contains(got, "syncdir job") || !strings.Contains(got, "syncdir sub") {
		t.Fatalf("directories not synced: %v", l.ev)
	}
}

// TestForgetTreeSendsPatchedFilesBackToTheFsync: a repair that patches a file in
// place within the same timestamp tick as the write the fsync covered leaves the
// stamp unchanged (simulated by restoring the modification time); the stage
// drops the job's files from the set, so publish fsyncs them. Fails if a
// patched file is still skipped after ForgetTree.
func TestForgetTreeSendsPatchedFilesBackToTheFsync(t *testing.T) {
	root := durableTree(t)
	d := NewDurableSet()
	p := filepath.Join(root, "a.bin")
	fsynced(t, d, p)
	fi, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	mt := fi.ModTime()
	f, err := os.OpenFile(p, os.O_RDWR, 0) //nolint:gosec // test
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteAt([]byte("PATCH"), 0); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()
	if err := os.Chtimes(p, mt, mt); err != nil {
		t.Fatal(err)
	}
	d.ForgetTree(root)
	if files, _ := syncedBy(t, root, d); !slices.Contains(files, "a.bin") {
		t.Fatalf("a patched file was skipped after ForgetTree: %v", files)
	}
}

// TestAdoptedFilesAreNotSyncedAgainButOthersAre: files a worker fsynced and
// reported are skipped at publish, a file it did not report is fsynced, and a
// reported file that changed afterwards (content, mode) is fsynced again.
// Fails if publish fsyncs a reported untouched file, skips an unreported one,
// or trusts a stamp whose file changed.
func TestAdoptedFilesAreNotSyncedAgainButOthersAre(t *testing.T) {
	root := durableTree(t)
	for _, n := range []string{"c.bin", "d.bin"} {
		p := filepath.Join(root, n)
		if err := os.WriteFile(p, []byte("data of "+n), 0o600); err != nil {
			t.Fatal(err)
		}
		old := time.Now().Add(-time.Minute)
		if err := os.Chtimes(p, old, old); err != nil {
			t.Fatal(err)
		}
	}
	stamp := func(name string) Stamp {
		t.Helper()
		f, err := os.Open(filepath.Join(root, name)) //nolint:gosec // test
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = f.Close() }()
		st, ok := SyncClosed(f, func(f *os.File) error { return f.Sync() })
		if !ok {
			t.Fatalf("no stamp for %s", name)
		}
		return st
	}
	d := NewDurableSet()
	stA, stC, stD := stamp("a.bin"), stamp("c.bin"), stamp("d.bin")
	// b.bin is never reported. d.bin is reported, then its mode changes.
	for name, st := range map[string]Stamp{"a.bin": stA, "c.bin": stC, "d.bin": stD} {
		if !d.Adopt(filepath.Join(root, name), st) {
			t.Fatalf("%s not adopted", name)
		}
	}
	if err := os.Chmod(filepath.Join(root, "d.bin"), 0o640); err != nil { //nolint:gosec // test: a mode change after the fsync
		t.Fatal(err)
	}
	files, _ := syncedBy(t, root, d)
	slices.Sort(files)
	if want := []string{"b.bin", "d.bin"}; !slices.Equal(files, want) {
		t.Fatalf("fsynced %v at publish, want %v (only the unreported and the changed file)", files, want)
	}
}

// TestAdoptRefusesAStampOfAnotherFile fails if Adopt records a file whose
// content, size or time differs from the stamp, or a file the stamp is not of.
func TestAdoptRefusesAStampOfAnotherFile(t *testing.T) {
	root := durableTree(t)
	a, b := filepath.Join(root, "a.bin"), filepath.Join(root, "sub", "b.bin")
	f, err := os.Open(a) //nolint:gosec // test
	if err != nil {
		t.Fatal(err)
	}
	st, ok := SyncClosed(f, func(f *os.File) error { return f.Sync() })
	_ = f.Close()
	if !ok {
		t.Fatal("no stamp")
	}
	d := NewDurableSet()
	if d.Adopt(b, st) {
		t.Error("adopted the stamp of a.bin for b.bin")
	}
	if err := os.WriteFile(a, []byte("longer content than before, changed"), 0o600); err != nil {
		t.Fatal(err)
	}
	if d.Adopt(a, st) {
		t.Error("adopted a stamp of a file that was rewritten")
	}
	if d.Adopt(filepath.Join(root, "missing"), st) || d.Len() != 0 {
		t.Error("adopted a missing file")
	}
}

// TestSyncClosedRefusesAFreshFile fails if a stamp is vouched for a file
// modified less than the margin before the fsync ended: a write right after it
// could carry the same time.
//
// The margin is measured at the end of the fsync, so a file only stays fresh
// through an fsync shorter than the margin: on a slow disk (a CI runner) the
// fsync of a file written just before alone takes the 100 ms and the file is
// legitimately old enough when it ends. The test therefore does not depend on
// how long the fsync takes: the file's time is set to after the end of any
// fsync, which is "modified less than the margin before it ended" for every
// duration.
func TestSyncClosedRefusesAFreshFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "fresh")
	if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	future := time.Now().Add(time.Hour)
	if err := os.Chtimes(p, future, future); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(p) //nolint:gosec // test
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	var synced bool
	if _, ok := SyncClosed(f, func(f *os.File) error { synced = true; return f.Sync() }); ok {
		t.Error("a file modified within the margin of the fsync end was vouched for")
	}
	if !synced {
		t.Error("the file was not fsynced")
	}
}

// TestObserveOwnedSkipsTheMarginButNotTheStamp: a file written a moment ago is
// remembered when its owner vouches for it, and still refused when the stamp
// moved during the fsync. Fails if ObserveOwned applies the margin, or if
// Commit stops comparing the stamp for an owned file. Observe keeps the margin
// for every other file (TestDurableNeedsAnOldEnoughFile).
func TestObserveOwnedSkipsTheMarginButNotTheStamp(t *testing.T) {
	root := durableTree(t)
	p := filepath.Join(root, "a.bin")
	now := time.Now()
	if err := os.Chtimes(p, now, now); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(p, os.O_RDWR, 0) //nolint:gosec // test
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	d := NewDurableSet()
	o := d.ObserveOwned(f)
	if err := f.Sync(); err != nil {
		t.Fatal(err)
	}
	d.Commit(f, o)
	if d.Len() != 1 {
		t.Fatal("an owned file written a moment ago was not remembered")
	}
	d2 := NewDurableSet()
	o = d2.ObserveOwned(f)
	if _, err := f.WriteAt([]byte("more"), 0); err != nil {
		t.Fatal(err)
	}
	d2.Commit(f, o)
	if d2.Len() != 0 {
		t.Fatal("an owned file that changed during the fsync was remembered")
	}
}
