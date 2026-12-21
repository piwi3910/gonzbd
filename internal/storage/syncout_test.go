package storage

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// syncLog records the order of the syncs and the publish step.
type syncLog struct {
	mu sync.Mutex
	ev []string
}

func (l *syncLog) add(s string) {
	l.mu.Lock()
	l.ev = append(l.ev, s)
	l.mu.Unlock()
}

func (l *syncLog) opts(o PublishOptions) PublishOptions {
	o.SyncFile = func(p string) error { l.add("sync " + filepath.Base(p)); return nil }
	o.SyncDir = func(p string) error { l.add("syncdir " + filepath.Base(p)); return nil }
	return o
}

// TestPublishSyncsBeforeTheRename: the output of the stages is made durable
// before it becomes visible, every file once, and every directory once. The
// files are on disk before the destination record starts; the directories are
// synced next to it, and both are done when Publish returns (the rename is its
// last step). Fails if a file is synced after the record started, the record
// has not run when Publish returns, or a file or directory is skipped or synced
// twice.
func TestPublishSyncsBeforeTheRename(t *testing.T) {
	src := filepath.Join(t.TempDir(), "job")
	tree(t, src)
	var l syncLog
	o := l.opts(PublishOptions{})
	o.BeforeCommit = func(string) error { l.add("commit"); return nil }
	if _, err := Publish(context.Background(), src, t.TempDir(), "out", o); err != nil {
		t.Fatal(err)
	}
	commit := -1
	for i, e := range l.ev {
		if e == "commit" {
			commit = i
		}
	}
	if commit < 0 {
		t.Fatalf("no commit in %v", l.ev)
	}
	for _, want := range []string{"sync a.bin", "sync b.txt"} {
		if strings.Count(strings.Join(l.ev[:commit], ","), want) != 1 {
			t.Errorf("%q not synced exactly once before the commit: %v", want, l.ev)
		}
	}
	all := strings.Join(l.ev, ",")
	for _, want := range []string{"sync a.bin", "sync b.txt", "syncdir job", "syncdir sub", "syncdir empty"} {
		if strings.Count(all, want) != 1 {
			t.Errorf("%q synced %d times, want 1: %v", want, strings.Count(all, want), l.ev)
		}
	}
}

// TestPublishFailedSyncPublishesNothing: a failing sync stops the publish, and nothing is
// published. Fails if a failed sync still publishes.
func TestPublishFailedSyncPublishesNothing(t *testing.T) {
	src := filepath.Join(t.TempDir(), "job")
	tree(t, src)
	dst := t.TempDir()
	o := PublishOptions{SyncFile: func(string) error { return fmt.Errorf("disk gone") }}
	if _, err := Publish(context.Background(), src, dst, "out", o); err == nil {
		t.Fatal("publish succeeded although a file could not be synced")
	}
	if ents, _ := os.ReadDir(dst); len(ents) != 0 {
		t.Fatalf("destination not empty: %v", ents)
	}
	if _, err := os.Stat(filepath.Join(src, "a.bin")); err != nil {
		t.Fatalf("source damaged: %v", err)
	}
}

// TestPublishFilesSyncsBeforeTheNameAppears: for a sorted job a file is on the
// disk before its name exists in the destination, for linked and copied files.
// Fails if a file is linked into place before its sync.
func TestPublishFilesSyncsBeforeTheNameAppears(t *testing.T) {
	for _, name := range []string{"link", "copy"} {
		t.Run(name, func(t *testing.T) {
			root, stage := t.TempDir(), t.TempDir()
			dest := filepath.Join(root, "Show")
			var moves []FileMove
			for i := range 20 {
				put(t, stage, fmt.Sprintf("f%d.mkv", i), "x")
				moves = append(moves, FileMove{From: fmt.Sprintf("f%d.mkv", i), To: fmt.Sprintf("e%d.mkv", i)})
			}
			var l syncLog
			o := PublishOptions{}
			o.SyncFile = func(p string) error {
				// a linked file is synced at its staged name, a copy at its staging name
				for i := range 20 {
					if _, err := os.Lstat(filepath.Join(dest, fmt.Sprintf("e%d.mkv", i))); err == nil {
						return fmt.Errorf("a name appeared before the sync of %s", p)
					}
				}
				l.add("sync")
				return nil
			}
			if name == "copy" {
				o.SameFS = func(a, b string) (bool, error) { return false, nil }
			}
			if err := PublishFiles(context.Background(), root, stage, dest, moves, o, false); err != nil {
				t.Fatal(err)
			}
			if name == "link" && len(l.ev) != 20 {
				t.Fatalf("%d syncs for 20 linked files", len(l.ev))
			}
			if got := list(t, dest); len(got) != 20 {
				t.Fatalf("destination holds %d files", len(got))
			}
		})
	}
}

// TestPublishOverlapsDirSyncWithTheDestinationRecord: the fsync of the
// directories and the destination record (BeforeCommit) run together, files are
// on disk before either starts, and the rename waits for both. Fails if the two
// run one after the other (each waits for the other to have started, which
// only a concurrent run satisfies), if the record starts before a file is
// synced, or if the rename happens while either is still running.
func TestPublishOverlapsDirSyncWithTheDestinationRecord(t *testing.T) {
	for _, slow := range []string{"dir", "commit"} {
		t.Run("slow "+slow, func(t *testing.T) {
			src := filepath.Join(t.TempDir(), "job")
			tree(t, src)
			destParent := t.TempDir()
			dest := filepath.Join(destParent, "out")
			var filesDone, dirStarted, commitStarted atomic.Int32
			var fileTotal int32
			bothStarted := make(chan struct{})
			var once sync.Once
			started := func() {
				if dirStarted.Load() > 0 && commitStarted.Load() > 0 {
					once.Do(func() { close(bothStarted) })
				}
			}
			wait := func(who string) {
				select {
				case <-bothStarted:
				case <-time.After(5 * time.Second):
					t.Errorf("%s never saw the other start: the directory sync and the destination record do not overlap", who)
				}
				if who == slow {
					time.Sleep(100 * time.Millisecond)
				}
				if _, err := os.Stat(dest); err == nil {
					t.Errorf("the rename happened before the %s finished", who)
				}
			}
			var dirs, commitDone atomic.Int32
			o := PublishOptions{
				SyncFile: func(string) error { filesDone.Add(1); return nil },
				SyncDir: func(string) error {
					if dirStarted.Add(1) == 1 {
						started()
						wait("dir")
					}
					dirs.Add(1)
					return nil
				},
				BeforeCommit: func(string) error {
					fileTotal = filesDone.Load()
					commitStarted.Add(1)
					started()
					wait("commit")
					commitDone.Add(1)
					return nil
				},
			}
			if _, err := Publish(context.Background(), src, destParent, "out", o); err != nil {
				t.Fatal(err)
			}
			if fileTotal != 2 {
				t.Errorf("%d files synced when the record started, want 2: files must be on disk before the record", fileTotal)
			}
			if dirs.Load() != 3 || commitDone.Load() != 1 {
				t.Errorf("dirs synced %d, record committed %d times", dirs.Load(), commitDone.Load())
			}
			if _, err := os.Stat(dest); err != nil {
				t.Errorf("not published: %v", err)
			}
		})
	}
}

// TestPublishCommitFailureWaitsForDirSyncAndPublishesNothing: a failing
// destination record stops the publish only after the directory sync that runs
// next to it has ended, and nothing is renamed. Fails if the sync is left
// running past Publish or the output appears anyway.
func TestPublishCommitFailureWaitsForDirSyncAndPublishesNothing(t *testing.T) {
	src := filepath.Join(t.TempDir(), "job")
	tree(t, src)
	dst := t.TempDir()
	var running atomic.Int32
	o := PublishOptions{
		SyncFile: func(string) error { return nil },
		SyncDir:  func(string) error { running.Add(1); time.Sleep(50 * time.Millisecond); running.Add(-1); return nil },
		BeforeCommit: func(string) error {
			return fmt.Errorf("database busy")
		},
	}
	if _, err := Publish(context.Background(), src, dst, "out", o); err == nil {
		t.Fatal("publish succeeded although the destination could not be recorded")
	}
	if n := running.Load(); n != 0 {
		t.Fatalf("%d directory syncs still running after Publish returned", n)
	}
	if ents, _ := os.ReadDir(dst); len(ents) != 0 {
		t.Fatalf("destination not empty: %v", ents)
	}
}
