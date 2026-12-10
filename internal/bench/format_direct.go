package bench

import (
	"fmt"
	"runtime"
	"strings"
	"time"
)

// directBenchLines renders the download and post-processing steps of a
// direct scenario as Go benchmark lines (one each).
func directBenchLines(r Result) string {
	c := r.Cfg
	procs := runtime.GOMAXPROCS(0)
	size := "fixtures"
	if c.Scenario != "rar" {
		size = FormatSize(c.Size)
	}
	dl := fmt.Sprintf("Benchmark%sDownload/size=%s/files=%d/conns=%d/depth=%d-%d\t%8d\t%12.0f ns/op\t%9.2f MB/s\t%9.2f net-MB/s\t%8.3f cpu-s/op\t%12d peak-RSS-B",
		directTitle(c.Scenario), size, c.Files, c.Conns, c.Depth, procs,
		1, float64(r.Wall.Nanoseconds()), r.DecodedMBps, r.NetMBps, r.CPU().Seconds(), r.PeakRSS)
	switch {
	case r.Repair != nil:
		p := r.Repair
		return dl + "\n" + fmt.Sprintf("BenchmarkPar2Repair/size=%s/missing=%.0f%%/recovery=%d%%/kernel=%s-%d\t%8d\t%12.0f ns/op\t%9.2f MB/s\t%8.3f cpu-s/op\t%12d peak-RSS-B",
			FormatSize(p.DataBytes), c.MissingRatio*100, recoveryPercent(c), p.Kernel, procs,
			1, float64(p.RepairWall.Nanoseconds()), p.RepairMBps, p.RepairCPU.Seconds(), p.PeakRSS)
	case r.Extract != nil:
		e := r.Extract
		return dl + "\n" + fmt.Sprintf("BenchmarkRarExtract/sets=%d-%d\t%8d\t%12.0f ns/op\t%8.3f cpu-s/op",
			e.Sets, procs, 1, float64(e.Wall.Nanoseconds()), e.CPU.Seconds())
	}
	return dl
}

func directTitle(s string) string {
	if s == "rar" {
		return "Rar"
	}
	return "Par2Repair"
}

func recoveryPercent(c Config) int {
	if c.RecoveryPercent > 0 {
		return c.RecoveryPercent
	}
	return int(c.MissingRatio*100*3) + 2
}

func humanDirect(r Result) string {
	c := r.Cfg
	var b strings.Builder
	fmt.Fprintf(&b, "scenario        %s  (%d file(s), %d conns x depth %d, one server)\n", c.Scenario, c.Files, c.Conns, c.Depth)
	fmt.Fprintf(&b, "download        direct pool+yEnc+write loop, not the engine (its post-processing hand-off is not wired yet)\n")
	fmt.Fprintf(&b, "result          %d articles, %d answered missing (430), verified=%v\n", r.Articles, r.Missing, r.Verified)
	fmt.Fprintf(&b, "corpus          seed %d, NZB sha256 %s...\n", c.Seed, r.Corpus)
	fmt.Fprintf(&b, "wall            %v  (download only)\n", r.Wall.Round(time.Millisecond))
	fmt.Fprintf(&b, "decoded         %.2f MB/s  (%d bytes written)\n", r.DecodedMBps, r.DecodedBytes)
	fmt.Fprintf(&b, "network         %.2f MB/s  (%d bytes read from sockets)\n", r.NetMBps, r.NetBytes)
	fmt.Fprintf(&b, "cpu             %.3fs user + %.3fs sys = %.3fs  (download)\n", r.CPUUser.Seconds(), r.CPUSys.Seconds(), r.CPU().Seconds())
	fmt.Fprintf(&b, "memory          peak RSS %.1f MiB (process lifetime, download)\n", mib(r.PeakRSS))
	if p := r.Repair; p != nil {
		fmt.Fprintf(&b, "par2 set        %d data slices, %d recovery slices (%d%% requested), %d bad (%.1f%%), %s of data\n",
			p.Slices, p.RecoverySlices, recoveryPercent(c), p.BadSlices, 100*float64(p.BadSlices)/float64(max(p.Slices, 1)), FormatSize(p.DataBytes))
		fmt.Fprintf(&b, "repair kernel   %s on %s/%s\n", p.Kernel, p.GOOS, p.GOARCH)
		fmt.Fprintf(&b, "parse           %v\n", p.ParseWall.Round(time.Millisecond))
		fmt.Fprintf(&b, "verify          %v wall, %.3fs cpu\n", p.VerifyWall.Round(time.Millisecond), p.VerifyCPU.Seconds())
		fmt.Fprintf(&b, "repair          %v wall, %.3fs cpu, %.1f MB/s of protected data (repair step only)\n", p.RepairWall.Round(time.Millisecond), p.RepairCPU.Seconds(), p.RepairMBps)
		fmt.Fprintf(&b, "re-verify       %v wall (confirms the set is whole again)\n", p.ReverifyWall.Round(time.Millisecond))
		scope := "repair process alone (verify + repair + re-verify)"
		if p.InProcess {
			scope = "this process: includes the download"
		}
		fmt.Fprintf(&b, "repair total    %.3fs cpu, peak RSS %.1f MiB, %s; repair working memory limit %.0f MiB\n", p.TotalCPU.Seconds(), mib(p.PeakRSS), scope, mib(p.MemoryLimit))
	}
	if e := r.Extract; e != nil {
		fmt.Fprintf(&b, "extract         %d RAR set(s), %d files, %d bytes: %v wall, %.3fs cpu (in-process; the corpus is the tiny rar5 fixtures, so no throughput claim)\n",
			e.Sets, e.Files, e.Bytes, e.Wall.Round(time.Millisecond), e.CPU.Seconds())
	}
	if r.Kept != "" {
		fmt.Fprintf(&b, "kept            %s (damaged set in damaged/, repaired files in dl/)\n", r.Kept)
	}
	if r.ServerPeakRSS > 0 {
		fmt.Fprintf(&b, "server process  %.2fs cpu, peak RSS %.1f MiB (not part of the figures above)\n", r.ServerCPU, mib(r.ServerPeakRSS))
	}
	fmt.Fprintf(&b, "host            %s/%s, %d cpus, GOMAXPROCS %d\n", runtime.GOOS, runtime.GOARCH, runtime.NumCPU(), runtime.GOMAXPROCS(0))
	fmt.Fprintf(&b, "note            %s\n", Note)
	return b.String()
}
