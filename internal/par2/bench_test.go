package par2

import (
	"encoding/binary"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/gf16"
)

// BenchmarkRepair measures the whole repair stage of a damaged PAR2 set on
// disk: parse, verify and repair (the re-check afterwards is outside the
// timer). Every case protects one data set of 4 equal files with 256 KiB
// slices and 2x the damaged share of recovery data; the damage overwrites
// whole slices, chosen pseudo-randomly. The kernels are gf16.Best (the one the
// application uses) and gf16.Reference (portable C), both through par2.GF16 (best-plain is best without the prepared API).
//
// Metrics: ns/op and MB/s are per repair, with MB/s counting the protected
// data (not just the damaged part); cpu-s/op is the process user+system CPU
// time per repair; peak-heap-B is the highest Go heap in use sampled (every
// 5 ms) while repairing. The recovery buffers live on the Go heap here, bounded
// by RepairOptions.MemoryLimit (default 16 MiB). Process RSS is measured by
// `gonzbd bench -scenario par2-repair`, which repairs in a process of its own.
//
// Hosted CI runners are shared: read these as trends, not as capability claims.
func BenchmarkRepair(b *testing.B) {
	type kernel struct {
		name string
		gf   GF16
	}
	best, ref := gf16.Best(), gf16.Reference()
	b.Logf("kernels: best=%s reference=%s, GOMAXPROCS=%d", best.Name(), ref.Name(), runtime.GOMAXPROCS(0))
	cases := []struct {
		sizeMiB int
		damage  []int
		kernels []kernel
	}{
		{64, []int{5, 10}, []kernel{{"best", best}, {"best-plain", plainBest{best}}, {"reference", ref}}},
		{256, []int{5, 10}, []kernel{{"best", best}}},
	}
	for _, c := range cases {
		base := &repairBase{size: c.sizeMiB << 20}
		b.Cleanup(base.close)
		for _, dmg := range c.damage {
			for _, k := range c.kernels {
				b.Run(fmt.Sprintf("size=%dMiB/damage=%d%%/kernel=%s", c.sizeMiB, dmg, k.name), func(b *testing.B) {
					dir := base.get(b)
					benchRepair(b, dir, base.size, dmg, k.gf)
				})
			}
		}
	}
}

// plainBest is the best kernel without its prepared API: Repair then calls
// MulAddMulti on plain buffers, the way it did before it used prepared ones.
type plainBest struct{ gf16.Kernel }

const (
	benchSliceSize = 256 << 10
	benchFiles     = 4
)

// repairBase is the undamaged set of one size, built once on first use.
type repairBase struct {
	size int
	once sync.Once
	dir  string
	err  error
}

func (r *repairBase) get(b *testing.B) string {
	b.Helper()
	r.once.Do(func() {
		b.StopTimer()
		defer b.StartTimer()
		r.dir, r.err = os.MkdirTemp("", "par2-bench-")
		if r.err != nil {
			return
		}
		var seed [32]byte
		binary.LittleEndian.PutUint64(seed[:], uint64(r.size)) //nolint:gosec // positive
		rng := rand.NewChaCha8(seed)
		var paths []string
		per := r.size / benchFiles
		for i := range benchFiles {
			data := make([]byte, per)
			_, _ = rng.Read(data)
			p := filepath.Join(r.dir, fmt.Sprintf("data%d.bin", i))
			if r.err = os.WriteFile(p, data, 0o600); r.err != nil {
				return
			}
			paths = append(paths, p)
		}
		slices := r.size / benchSliceSize
		r.err = Create(CreateOptions{
			Files: paths, SliceSize: benchSliceSize, RecoveryBlocks: slices / 5, Volumes: 4,
			OutDir: r.dir, BaseName: "bench",
		}, gf16.Best())
	})
	if r.err != nil {
		b.Fatal(r.err)
	}
	return r.dir
}

func (r *repairBase) close() {
	if r.dir != "" {
		_ = os.RemoveAll(r.dir)
	}
}

// BenchmarkRepairProgress is BenchmarkRepair for one case with the progress
// hooks a worker passes (coalescing to four calls a second, like the worker's
// emitter), to show what reporting progress costs.
func BenchmarkRepairProgress(b *testing.B) {
	base := &repairBase{size: 64 << 20}
	b.Cleanup(base.close)
	var last atomic.Int64
	var calls atomic.Int64
	hook := func(done, total int64) {
		now := time.Now().UnixNano()
		prev := last.Load()
		if done < total && (now-prev < int64(250*time.Millisecond) || !last.CompareAndSwap(prev, now)) {
			return
		}
		calls.Add(1)
	}
	b.Run("size=64MiB/damage=10%/kernel=best", func(b *testing.B) {
		benchRepairWith(b, base.get(b), base.size, 10, gf16.Best(), hook)
		b.ReportMetric(float64(calls.Load())/float64(b.N), "reports/op")
	})
}

func benchRepair(b *testing.B, baseDir string, size, damagePercent int, gf GF16) {
	benchRepairWith(b, baseDir, size, damagePercent, gf, nil)
}

func benchRepairWith(b *testing.B, baseDir string, size, damagePercent int, gf GF16, progress func(done, total int64)) {
	b.SetBytes(int64(size))
	var cpu, verify, repair time.Duration
	var peak uint64
	for i := range b.N {
		b.StopTimer()
		work := b.TempDir()
		copySet(b, baseDir, work)
		damage(b, work, size, damagePercent, uint64(i)) //nolint:gosec // i is non-negative
		runtime.GC()
		stop, peakc := sampleHeapPeak()
		c0 := cpuTime()
		b.StartTimer()

		set, err := ParseDir(work)
		if err != nil {
			b.Fatal(err)
		}
		tv := time.Now()
		rep, err := VerifyProgress(set, work, progress)
		if err != nil {
			b.Fatal(err)
		}
		if rep.BadBlocks() == 0 {
			b.Fatal("benchmark damage not detected")
		}
		verify += time.Since(tv)
		tr := time.Now()
		if err := Repair(set, work, rep, gf, RepairOptions{Progress: progress}); err != nil {
			b.Fatal(err)
		}
		repair += time.Since(tr)

		b.StopTimer()
		cpu += cpuTime() - c0
		stop()
		peak = max(peak, <-peakc)
		if i == 0 { // check the result once per run; it is not part of the measurement
			again, err := Verify(set, work)
			if err != nil || again.BadBlocks() != 0 || !again.Complete {
				b.Fatalf("set still damaged after repair: %v %+v", err, again)
			}
		}
		b.StartTimer()
	}
	b.ReportMetric(cpu.Seconds()/float64(b.N), "cpu-s/op")
	b.ReportMetric(verify.Seconds()/float64(b.N), "verify-s/op")
	b.ReportMetric(repair.Seconds()/float64(b.N), "repair-s/op")
	b.ReportMetric(float64(peak), "peak-heap-B")
}

func copySet(b *testing.B, from, to string) {
	b.Helper()
	ents, err := os.ReadDir(from)
	if err != nil {
		b.Fatal(err)
	}
	for _, e := range ents {
		src, err := os.Open(filepath.Join(from, e.Name())) //nolint:gosec // benchmark temp dir
		if err != nil {
			b.Fatal(err)
		}
		dst, err := os.Create(filepath.Join(to, e.Name())) //nolint:gosec // benchmark temp dir
		if err != nil {
			b.Fatal(err)
		}
		if _, err := io.Copy(dst, src); err != nil {
			b.Fatal(err)
		}
		_ = src.Close()
		if err := dst.Close(); err != nil {
			b.Fatal(err)
		}
	}
}

// damage overwrites damagePercent of all data slices with noise.
func damage(b *testing.B, dir string, size, damagePercent int, seed uint64) {
	b.Helper()
	slices := size / benchSliceSize
	n := slices * damagePercent / 100
	var cs [32]byte
	binary.LittleEndian.PutUint64(cs[:], seed)
	noiseRNG := rand.NewChaCha8(cs)
	rng := rand.New(rand.NewPCG(seed, 99)) //nolint:gosec // deterministic benchmark damage
	per := size / benchFiles
	perFile := per / benchSliceSize
	noise := make([]byte, benchSliceSize)
	for _, s := range rng.Perm(slices)[:n] {
		_, _ = noiseRNG.Read(noise)
		f, err := os.OpenFile(filepath.Join(dir, fmt.Sprintf("data%d.bin", s/perFile)), os.O_WRONLY, 0) //nolint:gosec // benchmark temp dir
		if err != nil {
			b.Fatal(err)
		}
		if _, err := f.WriteAt(noise, int64(s%perFile)*benchSliceSize); err != nil {
			b.Fatal(err)
		}
		_ = f.Close()
	}
}

// sampleHeapPeak samples the Go heap in use until stop is called, then sends
// the highest value on the channel.
func sampleHeapPeak() (stop func(), peak <-chan uint64) {
	done, out := make(chan struct{}), make(chan uint64, 1)
	go func() {
		var m runtime.MemStats
		var hi uint64
		t := time.NewTicker(5 * time.Millisecond)
		defer t.Stop()
		for {
			runtime.ReadMemStats(&m)
			hi = max(hi, m.HeapInuse)
			select {
			case <-done:
				out <- hi
				return
			case <-t.C:
			}
		}
	}()
	return func() { close(done) }, out
}

func cpuTime() time.Duration {
	var r syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &r); err != nil {
		return 0
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}

// BenchmarkRepairThreads measures how repair scales with the CPU count: run it
// with -cpu 1,2,4,8 (GOMAXPROCS, which is what RepairOptions.Threads and Verify
// default to).
// The "repair" variant times Repair alone (verification is outside the timer);
// "verify+repair" times both, as the repair stage runs them. MB/s counts the
// protected data. Use -benchtime=Nx.
func BenchmarkRepairThreads(b *testing.B) {
	const sizeMiB, dmg = 256, 10
	base := &repairBase{size: sizeMiB << 20}
	b.Cleanup(base.close)
	for _, stage := range []string{"repair", "verify+repair"} {
		b.Run(stage, func(b *testing.B) {
			dir := base.get(b)
			b.SetBytes(int64(base.size))
			var cpu time.Duration
			for i := range b.N {
				b.StopTimer()
				work := b.TempDir()
				copySet(b, dir, work)
				damage(b, work, base.size, dmg, uint64(i)) //nolint:gosec // i is non-negative
				runtime.GC()
				set, err := ParseDir(work)
				if err != nil {
					b.Fatal(err)
				}
				var rep *Report
				if stage == "repair" {
					if rep, err = Verify(set, work); err != nil {
						b.Fatal(err)
					}
				}
				c0 := cpuTime()
				b.StartTimer()
				if stage != "repair" {
					if rep, err = Verify(set, work); err != nil {
						b.Fatal(err)
					}
				}
				if err := Repair(set, work, rep, gf16.Best(), RepairOptions{}); err != nil {
					b.Fatal(err)
				}
				b.StopTimer()
				cpu += cpuTime() - c0
			}
			b.ReportMetric(cpu.Seconds()/float64(b.N), "cpu-s/op")
		})
	}
}
