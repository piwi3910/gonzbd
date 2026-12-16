package bench

import (
	"fmt"
	"runtime"
	"strings"
	"time"
)

// Note is printed with every result: the harness measures gonzbd against a
// local synthetic server and must not be read as a provider benchmark.
const Note = "synthetic loopback server (internal/nntptest): measures gonzbd itself, not a provider or a network; no comparison with other downloaders"

// FormatSize renders n with a binary unit, exactly where it divides evenly
// ("1GiB", "256MiB") so benchmark names stay stable.
func FormatSize(n int64) string {
	for _, u := range []struct {
		n    int64
		name string
	}{{1 << 30, "GiB"}, {1 << 20, "MiB"}, {1 << 10, "KiB"}} {
		if n >= u.n && n%u.n == 0 {
			return fmt.Sprintf("%d%s", n/u.n, u.name)
		}
	}
	return fmt.Sprintf("%dB", n)
}

// BenchName is the Go benchmark name of a configuration, GOMAXPROCS suffix
// included so procoder and benchstat read it like any `go test -bench` row.
func BenchName(c Config) string {
	var title strings.Builder
	for _, w := range strings.Split(c.Scenario, "-") {
		if w != "" {
			title.WriteString(strings.ToUpper(w[:1]) + w[1:])
		}
	}
	name := fmt.Sprintf("Benchmark%sDownload/size=%s/files=%d/servers=%d/conns=%d/depth=%d/lat=%dms",
		title.String(), FormatSize(c.Size), c.Files, c.Servers, c.Conns, c.Depth, c.Latency.Milliseconds())
	if c.MemBudget > 0 {
		name += "/mem=" + FormatSize(c.MemBudget)
	}
	return fmt.Sprintf("%s-%d", name, runtime.GOMAXPROCS(0))
}

// BenchLine renders r as one Go benchmark result line.
func BenchLine(r Result) string {
	if r.Direct {
		return directBenchLines(r)
	}
	return fmt.Sprintf("%s\t%8d\t%12.0f ns/op\t%9.2f MB/s\t%9.2f net-MB/s\t%8.3f cpu-s/op\t%12d peak-RSS-B\t%12d heap-peak-B\t%10d mallocs/op\t%12d heap-above-corpus-B",
		BenchName(r.Cfg), 1, float64(r.Wall.Nanoseconds()), r.DecodedMBps, r.NetMBps, r.CPU().Seconds(),
		r.PeakRSS, r.HeapInusePeak, r.Mallocs, max(r.HeapInusePeak-r.HeapBase, 0))
}

// Human renders r as a readable report.
func Human(r Result) string {
	if r.Direct {
		return humanDirect(r)
	}
	c := r.Cfg
	var b strings.Builder
	fmt.Fprintf(&b, "scenario        %s  (%s, %d file(s), %d server(s), %d conns x depth %d, latency %v)\n",
		c.Scenario, FormatSize(c.Size), c.Files, c.Servers, c.Conns, c.Depth, c.Latency)
	fmt.Fprintf(&b, "result          job %s, %d articles (%d missing responses, %d failed attempts), verified=%v\n", r.Final, r.Articles, r.Missing, r.Failed, r.Verified)
	fmt.Fprintf(&b, "corpus          seed %d, NZB sha256 %s...\n", c.Seed, r.Corpus)
	fmt.Fprintf(&b, "wall            %v  (downloading %v, finalize and publish %v)\n", r.Wall.Round(time.Millisecond),
		r.DownloadWall.Round(time.Millisecond), (r.Wall - r.DownloadWall).Round(time.Millisecond))
	if r.SyncWall > 0 {
		fmt.Fprintf(&b, "durable         %v  (wall plus a syncfs of the data volume, which took %v)\n",
			(r.Wall + r.SyncWall).Round(time.Millisecond), r.SyncWall.Round(time.Millisecond))
	}
	if r.WriteCount > 0 {
		fmt.Fprintf(&b, "writes          %d file writes, %.2fs summed (%.2f ms mean); %d checkpoints, %.2fs summed\n",
			r.WriteCount, r.WriteSeconds, 1e3*r.WriteSeconds/float64(r.WriteCount), r.CheckpointCount, r.CheckpointSec)
	}
	fmt.Fprintf(&b, "decoded         %.2f MB/s  (%d bytes published)\n", r.DecodedMBps, r.DecodedBytes)
	fmt.Fprintf(&b, "network         %.2f MB/s  (%d bytes read from sockets)\n", r.NetMBps, r.NetBytes)
	fmt.Fprintf(&b, "cpu             %.3fs user + %.3fs sys = %.3fs  (%.2f s/GB decoded)\n",
		r.CPUUser.Seconds(), r.CPUSys.Seconds(), r.CPU().Seconds(), perGB(r.CPU().Seconds(), r.DecodedBytes))
	fmt.Fprintf(&b, "memory          peak RSS %.1f MiB, Go heap in use peak %.1f MiB, Go sys peak %.1f MiB\n",
		mib(r.PeakRSS), mib(r.HeapInusePeak), mib(r.HeapSysPeak))
	fmt.Fprintf(&b, "                heap above the corpus/harness baseline (%.1f MiB after GC, before the download): %.1f MiB\n",
		mib(r.HeapBase), mib(max(r.HeapInusePeak-r.HeapBase, 0)))
	fmt.Fprintf(&b, "allocations     %d mallocs, %.1f MiB allocated\n", r.Mallocs, mib(int64(r.AllocBytes))) //nolint:gosec // fits
	if r.ServerPeakRSS > 0 {
		fmt.Fprintf(&b, "server process  %.2fs cpu, peak RSS %.1f MiB (not part of the figures above)\n", r.ServerCPU, mib(r.ServerPeakRSS))
	} else {
		fmt.Fprintf(&b, "server process  in-process: its CPU is inside the cpu figure and its corpus inside peak RSS\n")
	}
	fmt.Fprintf(&b, "connections     %d simultaneous at the servers\n", r.ServerMaxConns)
	fmt.Fprintf(&b, "host            %s/%s, %d cpus, GOMAXPROCS %d\n", runtime.GOOS, runtime.GOARCH, runtime.NumCPU(), runtime.GOMAXPROCS(0))
	fmt.Fprintf(&b, "note            %s\n", Note)
	return b.String()
}

func mib(n int64) float64 { return float64(n) / (1 << 20) }

func perGB(sec float64, bytes int64) float64 {
	if bytes <= 0 {
		return 0
	}
	return sec / (float64(bytes) / 1e9)
}
