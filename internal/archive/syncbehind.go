package archive

import (
	"os"
	"path/filepath"
	"sync"

	"github.com/piwi3910/gonzbd/internal/storage"
)

// syncBehindMin is the size from which a finished entry is fsynced while the
// extraction goes on with the next one. Smaller files are left to the one
// syncfs of the whole output that publishing takes.
const syncBehindMin = 8 << 20

// syncBehindWorkers bounds the fsyncs of finished entries that run together.
const syncBehindWorkers = 4

// syncBehindFile is what the workers do with a finished entry; tests replace it.
var syncBehindFile = func(f *os.File) error { return f.Sync() }

// syncBehind makes big finished entries durable while the extraction still
// runs, so the sync of the whole output that publishing takes finds most of it
// already on disk instead of starting a gigabyte of write-back after the last
// byte is extracted. It is best effort: an error is not reported, since
// publishing syncs every file again and fails there, where it matters.
//
// It also keeps the stamp of each file it fsynced (storage.SyncClosed), which
// the extract worker reports to the main process so publishing does not fsync
// the file a second time.
type syncBehind struct {
	root string // the extraction's destination; stamps are relative to it
	ch   chan string
	wg   sync.WaitGroup

	mu     sync.Mutex
	synced []Synced
}

// Synced is a file the extraction fsynced after it was finished, with the
// stamp of what the fsync made durable. Path is relative to the destination,
// slash-separated.
type Synced struct {
	Path  string        `json:"path"`
	Stamp storage.Stamp `json:"stamp"`
}

func newSyncBehind(root string) *syncBehind {
	b := &syncBehind{root: root, ch: make(chan string, 64)}
	for range syncBehindWorkers {
		b.wg.Go(func() {
			for p := range b.ch {
				if f, err := os.Open(p); err == nil { //nolint:gosec // a file this extraction just created
					if st, ok := storage.SyncClosed(f, syncBehindFile); ok {
						if rel, err := filepath.Rel(b.root, p); err == nil {
							b.mu.Lock()
							b.synced = append(b.synced, Synced{Path: filepath.ToSlash(rel), Stamp: st})
							b.mu.Unlock()
						}
					}
					_ = f.Close()
				}
			}
		})
	}
	return b
}

// add queues path; it waits when 64 paths are already queued.
func (b *syncBehind) add(path string) { b.ch <- path }

// wait returns when every queued sync has finished.
func (b *syncBehind) wait() {
	close(b.ch)
	b.wg.Wait()
}
