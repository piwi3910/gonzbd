package compare

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/test/compare/results"
)

// meterImage is a pinned Alpine used for the sampler and for volume
// preparation.
const meterImage = "alpine@sha256:69447917796609cfd4bc55d0e4989e311549510ca3c5ee4eb768e25dce5f78bc"

const sampleEvery = 250 * time.Millisecond

// meterScript reads the cgroup v2 counters of the client container and its
// network namespace every 250 ms: time, eth0 rx and tx bytes, cpu
// usage and throttled time (us), anonymous and inactive file memory, and
// current memory (bytes), then the io.stat sums over devices: bytes read,
// bytes written, read and write operations (0 0 0 0 where the io controller is
// not enabled), then the shmem bytes of memory.stat (tmpfs pages are shmem,
// not anon). The time is the VM's uptime in centiseconds (busybox
// date has no sub-second output). The meter runs as its own container with the host
// PID namespace and the cgroup hierarchy mounted read-only, so it adds nothing
// to the client's cgroup. While the client container is stopped (a restart)
// the cgroup is gone and no line is written.
const ioStatAwk = `{for(i=2;i<=NF;i++){split($i,kv,"=");v[kv[1]]+=kv[2]}} END{printf "%d %d %d %d\n", v["rbytes"], v["wbytes"], v["rios"], v["wios"]}`

const meterScript = `CG=/cg/docker/$ID
[ -d $CG ] || CG=/cg/system.slice/docker-$ID.scope
while :; do
  t=$(cut -d' ' -f1 /proc/uptime | tr -d .)
  p=$(head -n1 $CG/cgroup.procs 2>/dev/null)
  if [ -n "$p" ]; then
    n=$(sed -n 's/^ *eth0: *//p' /proc/$p/net/dev 2>/dev/null | awk '{print $1, $9}')
    c=$(awk '/^usage_usec/{u=$2} /^throttled_usec/{h=$2} END{print u, h}' $CG/cpu.stat 2>/dev/null)
    m=$(awk '/^anon /{a=$2} /^inactive_file /{i=$2} END{print a, i}' $CG/memory.stat 2>/dev/null)
    cur=$(cat $CG/memory.current 2>/dev/null)
    io=$(awk '` + ioStatAwk + `' $CG/io.stat 2>/dev/null)
    sh=$(awk '/^shmem /{print $2}' $CG/memory.stat 2>/dev/null)
    echo "$t $n $c $m $cur ${io:-0 0 0 0} ${sh:-0}"
  fi
  sleep 0.25
done`

type rawSample struct {
	t                       int64 // VM uptime, ns
	rx, tx, cpu, thr        int64
	anon, inactive, current int64
	rbytes, wbytes          int64 // cgroup io.stat, cumulative, summed over devices
	rios, wios              int64
	shmem                   int64 // tmpfs and other shared-memory pages charged to the cgroup
}

type meterProc struct{ name string }

// startMeter starts a sampler for the container with the given full id.
func startMeter(ctx context.Context, name, cid string) (*meterProc, error) {
	_, err := dk(ctx, "run", "-d", "--name", name, "--privileged", "--pid=host", "--cgroupns=host",
		"-v", "/sys/fs/cgroup:/cg:ro", "-e", "ID="+cid, meterImage, "sh", "-c", meterScript)
	if err != nil {
		return nil, err
	}
	return &meterProc{name: name}, nil
}

// stop returns the samples and removes the sampler.
func (m *meterProc) stop(ctx context.Context) ([]rawSample, error) {
	out, err := dkOut(ctx, "logs", m.name)
	_, _ = dk(ctx, "rm", "-f", m.name)
	if err != nil {
		return nil, err
	}
	ss := parseMeterLines(out)
	if len(ss) < 4 {
		return nil, fmt.Errorf("meter produced %d samples", len(ss))
	}
	return ss, nil
}

// parseMeterLines reads the meter's output; lines that do not have every
// field (a partial line at the end) are skipped.
func parseMeterLines(out string) []rawSample {
	var ss []rawSample
	for _, l := range strings.Split(out, "\n") {
		f := strings.Fields(l)
		if len(f) != 13 {
			continue
		}
		var v [13]int64
		ok := true
		for i := range v {
			n, err := strconv.ParseInt(f[i], 10, 64)
			if err != nil {
				ok = false
				break
			}
			v[i] = n
		}
		if ok {
			ss = append(ss, rawSample{v[0] * 1e7, v[1], v[2], v[3], v[4], v[5], v[6], v[7], v[8], v[9], v[10], v[11], v[12]})
		}
	}
	return ss
}

// vmClockOffset returns the VM's uptime minus the host's Unix time, measured by
// reading /proc/uptime through the meter container. Samples carry the uptime,
// so host times map to sample times by adding this offset.
func vmClockOffset(ctx context.Context, meter string) (time.Duration, error) {
	before := time.Now()
	out, err := dkOut(ctx, "exec", meter, "cut", "-d", " ", "-f1", "/proc/uptime")
	after := time.Now()
	if err != nil {
		return 0, err
	}
	up, err := strconv.ParseFloat(out, 64)
	if err != nil {
		return 0, err
	}
	mid := before.Add(after.Sub(before) / 2)
	return time.Duration(up*1e9) - time.Duration(mid.UnixNano()), nil
}

// reduce turns samples into window metrics. t0 and tEnd are VM-clock times in
// ns. Counters that go backwards (the container restarted) are summed across
// the reset.
func reduce(ss []rawSample, t0, tEnd int64, wall float64) (m results.Metrics, series []results.Sample) {
	sort.Slice(ss, func(i, j int) bool { return ss[i].t < ss[j].t })
	base := 0
	for i, s := range ss {
		if s.t <= t0 {
			base = i
		}
	}
	end := len(ss) - 1
	for i := base; i < len(ss); i++ {
		if ss[i].t >= tEnd {
			end = i
			break
		}
	}
	win := ss[base : end+1]
	delta := func(get func(rawSample) int64) int64 {
		var sum int64
		for i := 1; i < len(win); i++ {
			d := get(win[i]) - get(win[i-1])
			if d < 0 {
				d = get(win[i])
			}
			sum += d
		}
		return sum
	}
	m.WallSeconds = wall
	m.NetRxBytes = delta(func(s rawSample) int64 { return s.rx })
	m.AvgNetMBps = float64(m.NetRxBytes) / wall / 1e6
	m.CPUSeconds = float64(delta(func(s rawSample) int64 { return s.cpu })) / 1e6
	m.DiskReadBytes = delta(func(s rawSample) int64 { return s.rbytes })
	m.DiskWriteBytes = delta(func(s rawSample) int64 { return s.wbytes })
	m.DiskWriteIOs = delta(func(s rawSample) int64 { return s.wios })
	m.ThrottledSeconds = float64(delta(func(s rawSample) int64 { return s.thr })) / 1e6
	var cum int64
	var cumCPU, cumW, cumWIO, cumR int64
	for i, s := range win {
		m.PeakMemMiB = math.Max(m.PeakMemMiB, float64(s.anon)/(1<<20))
		m.PeakWorkingSetMiB = math.Max(m.PeakWorkingSetMiB, float64(s.current-s.inactive)/(1<<20))
		m.PeakShmemMiB = math.Max(m.PeakShmemMiB, float64(s.shmem)/(1<<20))
		if i > 0 {
			d := s.rx - win[i-1].rx
			if d < 0 {
				d = s.rx
			}
			cum += d
			dc := s.cpu - win[i-1].cpu
			if dc < 0 {
				dc = s.cpu
			}
			cumCPU += dc
			cumW += counterDelta(s.wbytes, win[i-1].wbytes)
			cumWIO += counterDelta(s.wios, win[i-1].wios)
			cumR += counterDelta(s.rbytes, win[i-1].rbytes)
		}
		// A rate over about one second, not over one sample, so a single
		// scheduling hiccup does not become the peak.
		for j := i + 1; j < len(win); j++ {
			dt := float64(win[j].t-s.t) / 1e9
			if dt >= 1 {
				var rx int64
				for k := i + 1; k <= j; k++ {
					d := win[k].rx - win[k-1].rx
					if d < 0 {
						d = win[k].rx
					}
					rx += d
				}
				m.PeakNetMBps = math.Max(m.PeakNetMBps, float64(rx)/dt/1e6)
				break
			}
		}
		if i%4 == 0 {
			series = append(series, results.Sample{
				T: float64(s.t-ss[base].t) / 1e9, RxBytes: cum, CPUSec: float64(cumCPU) / 1e6, MemMiB: float64(s.anon) / (1 << 20),
				WBytes: cumW, WIOs: cumWIO, RBytes: cumR,
			})
		}
	}
	return m, series
}

// counterDelta is the increase of a cumulative counter; a counter that went
// backwards was reset by a container restart and restarts from its new value.
func counterDelta(cur, prev int64) int64 {
	if cur < prev {
		return cur
	}
	return cur - prev
}

// percentile returns the p-th percentile (0-1) of v, which it sorts.
func percentile(v []float64, p float64) float64 {
	if len(v) == 0 {
		return 0
	}
	sort.Float64s(v)
	i := int(math.Ceil(p*float64(len(v)))) - 1
	return v[max(0, min(i, len(v)-1))]
}

// fastScript is the tail meter: a second, much lighter sampler next to the
// 250 ms one, so the end of the download is found to a few tens of
// milliseconds. Each line is the VM uptime in centiseconds, the bytes the
// client's network namespace received (eth0) and the client cgroup's cpu usage
// in microseconds. Everything but the sleep is a shell builtin (no process is
// started per sample), so the sampler costs the VM next to nothing. While the
// client container is stopped no line is written.
const fastScript = `CG=/cg/docker/$ID
[ -d $CG ] || CG=/cg/system.slice/docker-$ID.scope
while :; do
  p=
  read p < $CG/cgroup.procs 2>/dev/null
  if [ -n "$p" ]; then
    read t _ < /proc/uptime
    rx=0 cpu=0
    while read l; do case $l in eth0:*) set -- ${l#*:}; rx=$1;; esac; done < /proc/$p/net/dev 2>/dev/null
    while read k v; do [ "$k" = usage_usec ] && cpu=$v; done < $CG/cpu.stat 2>/dev/null
    echo "${t%.*}${t#*.} $rx $cpu"
  fi
  sleep 0.05
done`

// fastSample is one line of the tail meter.
type fastSample struct {
	t   int64 // VM uptime, ns
	rx  int64 // bytes received on eth0, cumulative
	cpu int64 // cgroup cpu usage, microseconds, cumulative
}

// startFastMeter starts the tail meter for the container with the given full id.
func startFastMeter(ctx context.Context, name, cid string) error {
	_, err := dk(ctx, "run", "-d", "--name", name, "--privileged", "--pid=host", "--cgroupns=host",
		"-v", "/sys/fs/cgroup:/cg:ro", "-e", "ID="+cid, meterImage, "sh", "-c", fastScript)
	return err
}

// stopFastMeter returns the tail meter's samples and removes it.
func stopFastMeter(ctx context.Context, name string) ([]fastSample, error) {
	out, err := dkOut(ctx, "logs", name)
	_, _ = dk(ctx, "rm", "-f", name)
	if err != nil {
		return nil, err
	}
	ss := parseFastLines(out)
	if len(ss) < 4 {
		return nil, fmt.Errorf("tail meter produced %d samples", len(ss))
	}
	return ss, nil
}

// parseFastLines reads the tail meter's output; lines without all three
// numbers (a partial line at the end) are skipped.
func parseFastLines(out string) []fastSample {
	var ss []fastSample
	for _, l := range strings.Split(out, "\n") {
		f := strings.Fields(l)
		if len(f) != 3 {
			continue
		}
		var v [3]int64
		ok := true
		for i := range v {
			n, err := strconv.ParseInt(f[i], 10, 64)
			if err != nil {
				ok = false
				break
			}
			v[i] = n
		}
		if ok {
			ss = append(ss, fastSample{v[0] * 1e7, v[1], v[2]})
		}
	}
	return ss
}

// downloadMinBytes is how many bytes one tail-meter interval must have
// received to count as download traffic. The API polling of the harness and
// TCP acknowledgements are a few kilobytes per interval; an article is
// hundreds of kilobytes.
const downloadMinBytes = 16 << 10

// phases splits the window at the end of the download: the last tail-meter
// interval in (t0, tEnd] that received downloadMinBytes or more. t0 and tEnd
// are VM-clock times in ns. download is the seconds from t0 to the end of that
// interval; cpuAfter is the cgroup cpu time used after it up to tEnd. ok is
// false when no interval carried download traffic.
func phases(ss []fastSample, t0, tEnd int64) (download, cpuAfter float64, ok bool) {
	sort.Slice(ss, func(i, j int) bool { return ss[i].t < ss[j].t })
	last := -1
	for i := 1; i < len(ss); i++ {
		if ss[i].t <= t0 || ss[i-1].t >= tEnd {
			continue
		}
		if counterDelta(ss[i].rx, ss[i-1].rx) >= downloadMinBytes {
			last = i
		}
	}
	if last < 0 {
		return 0, 0, false
	}
	end := len(ss) - 1
	for i := last; i < len(ss); i++ {
		if ss[i].t >= tEnd {
			end = i
			break
		}
	}
	var cpu int64
	for i := last + 1; i <= end; i++ {
		cpu += counterDelta(ss[i].cpu, ss[i-1].cpu)
	}
	return math.Max(float64(ss[last].t-t0)/1e9, 0), float64(cpu) / 1e6, true
}
