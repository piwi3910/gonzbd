package bench

import (
	"context"
	"os"
	"strconv"
	"testing"
)

// BenchmarkHealthyDownload drives the healthy-download scenario through
// `go test -bench`, which is what `procoder bench` runs and compares.
//
// The servers are in-process with the release pre-generated, so the CPU and
// RSS metrics include the synthetic server; use `gonzbd bench` for figures
// that are gonzbd's alone. ns/op is the download phase only (setup and the
// engine's job-pickup poll excluded) of the fastest iteration, so it stays
// comparable between runs. Go runs packages in parallel, which skews every
// timing benchmark: record and compare baselines with GOFLAGS=-p=1.
// GONZBD_BENCH_SIZE_MIB overrides the 256 MiB release size.
func BenchmarkHealthyDownload(b *testing.B) {
	cfg := Preset("healthy")
	cfg.Size, cfg.Conns, cfg.Verify, cfg.InProcess = 256<<20, 20, false, true
	if v, err := strconv.Atoi(os.Getenv("GONZBD_BENCH_SIZE_MIB")); err == nil && v > 0 {
		cfg.Size = int64(v) << 20
	}
	// Contention (other benchmarks or packages running at the same time)
	// only ever slows a run down, so the fastest iteration is the stable
	// signal; it is what ns/op, MB/s and cpu-s/op report.
	var best Result
	for range b.N {
		b.StopTimer()
		h, err := Prepare(context.Background(), cfg)
		if err != nil {
			b.Fatal(err)
		}
		b.StartTimer()
		res, err := h.Run(context.Background())
		b.StopTimer()
		h.Close()
		if err != nil {
			b.Fatal(err)
		}
		if best.Wall == 0 || res.Wall < best.Wall {
			best = res
		}
		b.StartTimer()
	}
	b.ReportMetric(float64(best.Wall.Nanoseconds()), "ns/op")
	b.ReportMetric(best.DecodedMBps, "MB/s")
	b.ReportMetric(best.NetMBps, "net-MB/s")
	b.ReportMetric(best.CPU().Seconds(), "cpu-s/op")
	b.ReportMetric(float64(best.PeakRSS), "peak-RSS-B")
}

// BenchmarkHealthyDownloadClient is BenchmarkHealthyDownload with the
// synthetic servers in a child process, so ns/op, MB/s, cpu-s/op, allocs/op
// and any -cpuprofile or -memprofile are gonzbd's alone. It needs a gonzbd
// binary for the child:
//
//	GONZBD_BENCH_BIN=/path/to/gonzbd go test ./internal/bench -run '^$' \
//	    -bench HealthyDownloadClient -count 6
//
// See docs/spikes/arm64-download-profile.md (GONZBD-111).
func BenchmarkHealthyDownloadClient(b *testing.B) {
	bin := os.Getenv("GONZBD_BENCH_BIN")
	if bin == "" {
		b.Skip("set GONZBD_BENCH_BIN to a gonzbd binary to serve the corpus from a child process")
	}
	cfg := Preset("healthy")
	cfg.Size, cfg.Conns, cfg.Verify = 512<<20, 20, false
	cfg.ChildCmd = []string{bin, "bench", "-child-server"}
	if v, err := strconv.Atoi(os.Getenv("GONZBD_BENCH_SIZE_MIB")); err == nil && v > 0 {
		cfg.Size = int64(v) << 20
	}
	b.ReportAllocs()
	var best Result
	for range b.N {
		b.StopTimer()
		h, err := Prepare(context.Background(), cfg)
		if err != nil {
			b.Fatal(err)
		}
		b.StartTimer()
		res, err := h.Run(context.Background())
		b.StopTimer()
		h.Close()
		if err != nil {
			b.Fatal(err)
		}
		if best.Wall == 0 || res.Wall < best.Wall {
			best = res
		}
		b.StartTimer()
	}
	b.ReportMetric(best.DecodedMBps, "MB/s")
	b.ReportMetric(best.CPU().Seconds(), "cpu-s/op")
}

// BenchmarkHighLatencyDepth is the high-latency scenario (80 ms to the
// server, 20 connections, 128 MiB) at several pipeline depths: bytes in flight
// are connections x depth x article size, so the speed of a download that is
// not next door is set by the depth until the line or the CPU is. The release
// is served from this process; the time is the download phase of the fastest
// iteration. Run with -benchtime 3x.
func BenchmarkHighLatencyDepth(b *testing.B) {
	for _, depth := range []int{1, 2, 4, 8, 16} {
		b.Run("depth="+strconv.Itoa(depth), func(b *testing.B) {
			cfg := Preset("high-latency")
			cfg.Size, cfg.Conns, cfg.Depth, cfg.Verify, cfg.InProcess = 128<<20, 20, depth, false, true
			var best Result
			for range b.N {
				b.StopTimer()
				h, err := Prepare(context.Background(), cfg)
				if err != nil {
					b.Fatal(err)
				}
				b.StartTimer()
				res, err := h.Run(context.Background())
				b.StopTimer()
				h.Close()
				if err != nil {
					b.Fatal(err)
				}
				if best.Wall == 0 || res.Wall < best.Wall {
					best = res
				}
				b.StartTimer()
			}
			b.ReportMetric(float64(best.Wall.Nanoseconds()), "ns/op")
			b.ReportMetric(best.DecodedMBps, "MB/s")
			b.ReportMetric(best.CPU().Seconds(), "cpu-s/op")
			b.ReportMetric(float64(best.PeakRSS), "peak-RSS-B")
		})
	}
}
