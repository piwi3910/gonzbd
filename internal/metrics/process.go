package metrics

import (
	"os"
	"path/filepath"
	"runtime"
	"runtime/metrics"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// Process and container metric names.
const (
	NameProcessCPU      = "gonzbd_process_cpu_seconds_total"
	NameChildrenCPU     = "gonzbd_process_children_cpu_seconds_total"
	NameProcessRSS      = "gonzbd_process_resident_memory_bytes"
	NameProcessStart    = "gonzbd_process_start_time_seconds"
	NameGoMemory        = "gonzbd_go_memory_bytes"
	NameGoHeap          = "gonzbd_go_heap_bytes"
	NameGoroutines      = "gonzbd_go_goroutines"
	NameCPUCores        = "gonzbd_cpu_cores"
	NameCgroupPresent   = "gonzbd_cgroup_present"
	NameCgroupMemory    = "gonzbd_cgroup_memory_current_bytes"
	NameCgroupMemoryMax = "gonzbd_cgroup_memory_max_bytes"
	NameCgroupCPU       = "gonzbd_cgroup_cpu_usage_seconds_total"
	NameCgroupThrottled = "gonzbd_cgroup_cpu_throttled_seconds_total"
	NameCgroupCPULimit  = "gonzbd_cgroup_cpu_limit_cores"
)

// DefaultCgroupRoot is where a cgroup v2 container sees its own cgroup.
const DefaultCgroupRoot = "/sys/fs/cgroup"

// ProcessCollector reports the CPU and memory use of the process and its
// children (the repair and extract workers) and, when cgroup v2 is mounted,
// of the whole container. Without cgroup v2 only the process figures exist
// (getrusage and the Go runtime); the cgroup families are then absent and
// gonzbd_cgroup_present is 0.
type ProcessCollector struct {
	// CgroupRoot is the cgroup v2 directory to read; empty means
	// DefaultCgroupRoot. Tests point it at a fake tree.
	CgroupRoot string
	// ChildrenCPU reports the CPU time of the repair and extract workers,
	// running ones included (the worker supervisor's CPUTimes). When nil the
	// figure falls back to getrusage(RUSAGE_CHILDREN), which only counts
	// children that have exited and been reaped.
	ChildrenCPU func() (user, system float64)
	start       time.Time
}

// NewProcessCollector returns a collector for this process.
func NewProcessCollector(cgroupRoot string) *ProcessCollector {
	if cgroupRoot == "" {
		cgroupRoot = DefaultCgroupRoot
	}
	return &ProcessCollector{CgroupRoot: cgroupRoot, start: time.Now()}
}

// Collect implements Collector.
func (p *ProcessCollector) Collect() []Family {
	var self, kids syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &self)
	var kidsUser, kidsSys float64
	if p.ChildrenCPU != nil {
		kidsUser, kidsSys = p.ChildrenCPU()
	} else {
		_ = syscall.Getrusage(syscall.RUSAGE_CHILDREN, &kids)
		kidsUser, kidsSys = tv(kids.Utime), tv(kids.Stime)
	}
	fams := []Family{
		{Name: NameProcessCPU, Help: "CPU time of the gonzbd process in seconds, by mode.", Kind: KindCounter, Samples: []Sample{
			{Labels: Labels("mode", "user"), Value: tv(self.Utime)}, {Labels: Labels("mode", "system"), Value: tv(self.Stime)}}},
		{Name: NameChildrenCPU, Help: "CPU time of the worker subprocesses (repair, extract) in seconds, by mode, running workers included on Linux.", Kind: KindCounter, Samples: []Sample{
			{Labels: Labels("mode", "user"), Value: kidsUser}, {Labels: Labels("mode", "system"), Value: kidsSys}}},
		Gauge(NameProcessRSS, "Resident set size of the gonzbd process in bytes (peak RSS where the platform has no current value).", float64(rss(&self))),
		Gauge(NameProcessStart, "Start time of the gonzbd process, seconds since the Unix epoch.", float64(p.start.UnixNano())/1e9),
		Gauge(NameCPUCores, "CPUs available to the Go runtime (GOMAXPROCS).", float64(runtime.GOMAXPROCS(0))),
	}
	rm := []metrics.Sample{
		{Name: "/memory/classes/total:bytes"}, {Name: "/memory/classes/heap/objects:bytes"}, {Name: "/sched/goroutines:goroutines"},
	}
	metrics.Read(rm)
	fams = append(fams,
		Gauge(NameGoMemory, "Memory the Go runtime holds from the OS, in bytes.", sampleValue(rm[0])),
		Gauge(NameGoHeap, "Live and not yet collected heap objects, in bytes.", sampleValue(rm[1])),
		Gauge(NameGoroutines, "Goroutines.", sampleValue(rm[2])),
	)
	return append(fams, p.cgroup()...)
}

func sampleValue(s metrics.Sample) float64 {
	switch s.Value.Kind() {
	case metrics.KindUint64:
		return float64(s.Value.Uint64())
	case metrics.KindFloat64:
		return s.Value.Float64()
	default:
		return 0
	}
}

func tv(t syscall.Timeval) float64 { return float64(t.Sec) + float64(t.Usec)/1e6 }

// rss is the current resident set size from /proc/self/statm where it exists,
// else the peak from getrusage (kilobytes on Linux, bytes on macOS).
func rss(ru *syscall.Rusage) int64 {
	if b, err := os.ReadFile("/proc/self/statm"); err == nil {
		if f := strings.Fields(string(b)); len(f) >= 2 {
			if pages, err := strconv.ParseInt(f[1], 10, 64); err == nil {
				return pages * int64(os.Getpagesize())
			}
		}
	}
	if runtime.GOOS == "darwin" {
		return ru.Maxrss
	}
	return ru.Maxrss * 1024
}

func (p *ProcessCollector) cgroup() []Family {
	root := p.CgroupRoot
	if _, err := os.Stat(filepath.Join(root, "cgroup.controllers")); err != nil {
		return []Family{Gauge(NameCgroupPresent, "1 when cgroup v2 container figures are available, else 0.", 0)}
	}
	fams := []Family{Gauge(NameCgroupPresent, "1 when cgroup v2 container figures are available, else 0.", 1)}
	if v, ok := readInt(filepath.Join(root, "memory.current")); ok {
		fams = append(fams, Gauge(NameCgroupMemory, "Memory used by the container's cgroup in bytes (memory.current).", float64(v)))
	}
	// memory.max reads "max" when there is no limit; the family is then absent.
	if v, ok := readInt(filepath.Join(root, "memory.max")); ok {
		fams = append(fams, Gauge(NameCgroupMemoryMax, "Memory limit of the container's cgroup in bytes (memory.max); absent when unlimited.", float64(v)))
	}
	if kv := readKV(filepath.Join(root, "cpu.stat")); kv != nil {
		if v, ok := kv["usage_usec"]; ok {
			fams = append(fams, Counter(NameCgroupCPU, "CPU time used by the container's cgroup in seconds (cpu.stat usage_usec).", float64(v)/1e6))
		}
		if v, ok := kv["throttled_usec"]; ok {
			fams = append(fams, Counter(NameCgroupThrottled, "Time the container's cgroup was throttled by its CPU quota, in seconds (cpu.stat throttled_usec).", float64(v)/1e6))
		}
	}
	b, err := os.ReadFile(filepath.Join(root, "cpu.max")) //nolint:gosec // fixed file name under a configured root
	if err == nil {
		if f := strings.Fields(string(b)); len(f) == 2 && f[0] != "max" {
			q, e1 := strconv.ParseFloat(f[0], 64)
			per, e2 := strconv.ParseFloat(f[1], 64)
			if e1 == nil && e2 == nil && per > 0 {
				fams = append(fams, Gauge(NameCgroupCPULimit, "CPU quota of the container's cgroup in cores (cpu.max); absent when unlimited.", q/per))
			}
		}
	}
	return fams
}

func readInt(path string) (int64, bool) {
	b, err := os.ReadFile(path) //nolint:gosec // fixed cgroup file names under a configured root
	if err != nil {
		return 0, false
	}
	v, err := strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64)
	return v, err == nil
}

func readKV(path string) map[string]int64 {
	b, err := os.ReadFile(path) //nolint:gosec // fixed cgroup file names under a configured root
	if err != nil {
		return nil
	}
	m := map[string]int64{}
	for _, line := range strings.Split(string(b), "\n") {
		if k, v, ok := strings.Cut(line, " "); ok {
			if n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64); err == nil {
				m[k] = n
			}
		}
	}
	return m
}
