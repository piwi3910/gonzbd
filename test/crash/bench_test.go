package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/store"
)

type benchMode struct {
	name      string
	sync      string
	fullfsync bool // PRAGMA fullfsync=ON: F_FULLFSYNC on macOS, no-op elsewhere
}

var benchModes = []benchMode{
	{"NORMAL", "NORMAL", false},
	{"FULL", "FULL", false},
	{"NORMAL+fullfsync", "NORMAL", true},
	{"FULL+fullfsync", "FULL", true},
}

// Set GONZBD_BENCH_DIR to benchmark a specific volume; the default is the
// system temp dir.
func benchStore(b *testing.B, m benchMode) (*store.Store, *job.Repo) {
	b.Helper()
	dir := b.TempDir()
	if d := os.Getenv("GONZBD_BENCH_DIR"); d != "" {
		var err error
		if dir, err = os.MkdirTemp(d, "bench-"); err != nil {
			b.Fatal(err)
		}
		b.Cleanup(func() { _ = os.RemoveAll(dir) }) //nolint:gosec // benchmark scratch dir
	}
	st, err := store.OpenWith(context.Background(), filepath.Join(dir, "b.db"), store.Options{Synchronous: m.sync, FullFsync: m.fullfsync})
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() { _ = st.Close() })
	return st, job.NewRepo(st)
}

// BenchmarkSubmit measures acknowledged job submissions per second:
// one Create (one commit) per op.
func BenchmarkSubmit(b *testing.B) {
	for _, m := range benchModes {
		b.Run(m.name, func(b *testing.B) {
			_, repo := benchStore(b, m)
			ctx := context.Background()
			b.ResetTimer()
			for range b.N {
				if _, err := repo.Create(ctx, newJob("bench")); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// BenchmarkCheckpointBatch measures one checkpoint transaction of N
// download_files upserts with a 1 KiB blob each (the engine's flush shape,
// minus the file fsync that precedes it).
func BenchmarkCheckpointBatch(b *testing.B) {
	for _, m := range benchModes {
		for _, rows := range []int{1, 10, 100} {
			b.Run(fmt.Sprintf("%s/rows=%d", m.name, rows), func(b *testing.B) {
				st, repo := benchStore(b, m)
				ctx := context.Background()
				j, err := repo.Create(ctx, newJob("owner"))
				if err != nil {
					b.Fatal(err)
				}
				b.ResetTimer()
				for n := range b.N {
					if err := writeCheckpointRows(ctx, st, j.ID, uint64(n)+1, rows); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}
