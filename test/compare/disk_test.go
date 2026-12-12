package compare

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// fixtureIOStat is a cgroup v2 io.stat of a container that touched two block
// devices.
const fixtureIOStat = `8:0 rbytes=1000 wbytes=5000 rios=10 wios=20 dbytes=0 dios=0
253:0 rbytes=24 wbytes=1000 rios=1 wios=3 dbytes=0 dios=0
`

func runIOStatAwk(t *testing.T, content string) string {
	t.Helper()
	if _, err := exec.LookPath("awk"); err != nil {
		t.Skip("no awk")
	}
	f := filepath.Join(t.TempDir(), "io.stat")
	if err := os.WriteFile(f, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("awk", ioStatAwk, f).CombinedOutput() //nolint:gosec // fixed script, temp file
	if err != nil {
		t.Fatalf("awk: %v: %s", err, out)
	}
	return strings.TrimSpace(string(out))
}

// TestDiskCountersSampled: the meter's io.stat reduction sums the devices of a
// fixture io.stat, an idle cgroup (empty io.stat) reads as zeros, and the
// samples flow through the line parser and reduce into the run's metrics and
// the 1 Hz series, across a counter reset (container restart).
func TestDiskCountersSampled(t *testing.T) {
	if got := runIOStatAwk(t, fixtureIOStat); got != "1024 6000 11 23" {
		t.Fatalf("io.stat sums = %q, want rbytes wbytes rios wios = 1024 6000 11 23", got)
	}
	if got := runIOStatAwk(t, ""); got != "0 0 0 0" {
		t.Fatalf("empty io.stat = %q", got)
	}

	// time, rx tx, cpu throttled, anon inactive current, rbytes wbytes rios wios, shmem.
	lines := []string{
		"100 0 0 0 0 100 0 200 0 0 0 0 0",
		"125 10 0 1000 0 100 0 200 0 1000 0 10 0",
		"150 20 0 2000 0 100 0 200 0 3000 0 25 0",
		"175 30 0 3000 0 100 0 200 0 3000 0 25 0",
		"200 40 0 4000 0 100 0 200 0 100 0 2 0", // the container restarted: counters start again
		"225 50 0 5000 0 100 0 200 0 600 0 7 0",
		"not a sample",
		"250 60 0", // partial line
	}
	ss := parseMeterLines(strings.Join(lines, "\n"))
	if len(ss) != 6 {
		t.Fatalf("parsed %d samples, want 6", len(ss))
	}
	if ss[1].wbytes != 1000 || ss[1].wios != 10 || ss[1].rbytes != 0 {
		t.Fatalf("sample 1 = %+v", ss[1])
	}
	m, series := reduce(ss, ss[0].t, ss[len(ss)-1].t, 1.25)
	// Increase over the window: 1000 + 2000 + 0, then the reset (100), then 500.
	if m.DiskWriteBytes != 3600 {
		t.Errorf("DiskWriteBytes = %d, want 3600", m.DiskWriteBytes)
	}
	if m.DiskWriteIOs != 32 {
		t.Errorf("DiskWriteIOs = %d, want 32", m.DiskWriteIOs)
	}
	last := series[len(series)-1]
	if len(series) < 2 || last.WBytes == 0 || last.WIOs == 0 {
		t.Fatalf("series carries no disk counters: %+v", series)
	}
	for i := 1; i < len(series); i++ {
		if series[i].WBytes < series[i-1].WBytes {
			t.Errorf("series WBytes went backwards at %d: %+v", i, series)
		}
	}
}
