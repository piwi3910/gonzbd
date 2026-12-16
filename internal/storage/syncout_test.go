package storage

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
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
// before it becomes visible, every file once, and every directory once.
// Fails if the rename (BeforeCommit marks the step just before it) comes
// before any sync of a file or a directory of the tree, or a file is skipped.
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
	got := strings.Join(l.ev[:commit], ",")
	for _, want := range []string{"sync a.bin", "sync b.txt", "syncdir job", "syncdir sub", "syncdir empty"} {
		if strings.Count(got, want) != 1 {
			t.Errorf("%q synced %d times before the commit, want 1: %v", want, strings.Count(got, want), l.ev)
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
