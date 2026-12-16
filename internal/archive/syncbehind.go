package archive

import (
	"os"
	"sync"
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
type syncBehind struct {
	ch chan string
	wg sync.WaitGroup
}

func newSyncBehind() *syncBehind {
	b := &syncBehind{ch: make(chan string, 64)}
	for range syncBehindWorkers {
		b.wg.Go(func() {
			for p := range b.ch {
				if f, err := os.Open(p); err == nil { //nolint:gosec // a file this extraction just created
					_ = syncBehindFile(f)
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
