//go:build unix

package engine

import (
	"context"
	"fmt"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nntptest"
	"github.com/piwi3910/gonzbd/internal/store"
)

// BenchmarkInlineVerify: GONZBD-98 (4). The cost of inline verification on
// the healthy-download path: the same release downloaded with the PAR2 set
// verified inline (OnDownloaded set) and without it.
func BenchmarkInlineVerify(b *testing.B) {
	files := []p2File{{"a.bin", 8 << 20}, {"b.bin", 8 << 20}, {"c.bin", 8 << 20}, {"d.bin", 8 << 20}}
	pr := newP2Release(b, 77, files, []int{8}, 768_000, nil, nil)
	for _, inline := range []bool{false, true} {
		b.Run(fmt.Sprintf("inline=%v", inline), func(b *testing.B) {
			b.SetBytes(32 << 20)
			var cpu time.Duration
			for range b.N {
				cpu += benchOnce(b, pr, inline)
			}
			b.ReportMetric(float64(cpu.Nanoseconds())/float64(b.N), "cpu-ns/op")
		})
	}
}

// benchOnce downloads the release once and returns the process CPU time
// (user+system) the download took.
func benchOnce(b *testing.B, pr p2Release, inline bool) time.Duration {
	b.StopTimer()
	dir := b.TempDir()
	st, err := store.Open(context.Background(), filepath.Join(dir, "gonzbd.db"))
	if err != nil {
		b.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	srv := nntptest.NewServer(b, nntptest.Options{Articles: pr.rel.Articles})
	src := &source{}
	src.set(dl.Server{ID: "s1", Name: "s1", Slots: 8, Fetcher: newConnFetcher(b, srv.Addr(), 8)})
	repo := job.NewRepo(st)
	j, err := repo.Create(context.Background(), job.NewJob{Name: "bench", NZB: pr.rel.NZB})
	if err != nil {
		b.Fatal(err)
	}
	if err := repo.Transition(context.Background(), j.ID, job.Queued, ""); err != nil {
		b.Fatal(err)
	}
	handed := make(chan struct{}, 1)
	e := New(Options{
		Jobs: repo, Store: st, Servers: src, IncompleteDir: filepath.Join(dir, "inc"), CompleteDir: filepath.Join(dir, "out"),
		MemoryBudget: 64 << 20,
		OnDownloaded: func(context.Context, string) { handed <- struct{}{} },
	})
	e.noInline = !inline
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	b.StartTimer()
	c0 := cpuTime()
	go func() { defer close(done); _ = e.Run(ctx) }()
	<-handed
	b.StopTimer()
	cpu := cpuTime() - c0
	cancel()
	<-done
	return cpu
}

func cpuTime() time.Duration {
	var ru syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	return time.Duration(ru.Utime.Nano() + ru.Stime.Nano())
}
