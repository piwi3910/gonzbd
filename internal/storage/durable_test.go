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
