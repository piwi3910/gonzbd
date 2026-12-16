package compare

import (
	"math"
	"testing"
)

// TestParseFastLines: the tail meter's lines are read, a partial last line and
// junk are skipped, and the uptime in centiseconds becomes nanoseconds.
func TestParseFastLines(t *testing.T) {
	out := "12345 100 2000\n12350 200 2500\nnot a line\n12355 300\n12360 400 3000"
	got := parseFastLines(out)
	if len(got) != 3 {
		t.Fatalf("got %d samples, want 3: %+v", len(got), got)
	}
	if got[0].t != 12345*1e7 || got[0].rx != 100 || got[0].cpu != 2000 {
		t.Fatalf("first sample %+v", got[0])
	}
}

// fastSeries builds samples every 50 ms from t=1 s: rx grows by perStep[i]
// bytes in step i and cpu by 10 ms per step.
func fastSeries(perStep []int64) []fastSample {
	var ss []fastSample
	var rx, cpu int64
	for i := 0; i <= len(perStep); i++ {
		ss = append(ss, fastSample{t: 1e9 + int64(i)*50e6, rx: rx, cpu: cpu})
		if i < len(perStep) {
			rx += perStep[i]
			cpu += 10_000
		}
	}
	return ss
}

// TestPhasesSplitAtLastReceivedByte: the download ends at the last interval
// with real traffic; small polling traffic after it does not extend it, and the
// cpu after it is counted up to the end of the window.
func TestPhasesSplitAtLastReceivedByte(t *testing.T) {
	// 10 steps of 1 MB, then 20 steps of 2 KB (API polling), window ends at step 30.
	steps := make([]int64, 30)
	for i := range steps {
		steps[i] = 2 << 10
		if i < 10 {
			steps[i] = 1 << 20
		}
	}
	ss := fastSeries(steps)
	t0, tEnd := int64(1e9), int64(1e9+30*50e6)
	dl, cpu, ok := phases(ss, t0, tEnd)
	if !ok {
		t.Fatal("no download found")
	}
	if math.Abs(dl-0.5) > 1e-9 {
		t.Fatalf("download = %v s, want 0.5 (10 intervals of 50 ms)", dl)
	}
	if math.Abs(cpu-0.2) > 1e-9 {
		t.Fatalf("cpu after = %v s, want 0.2 (20 intervals of 10 ms)", cpu)
	}
}

// TestPhasesIgnoresOutsideTheWindow: traffic before the first submit or after
// the client reported completion is not part of the split, and a window with no
// download traffic reports ok=false.
func TestPhasesIgnoresOutsideTheWindow(t *testing.T) {
	steps := make([]int64, 40)
	steps[2] = 1 << 20  // before t0
	steps[35] = 1 << 20 // after tEnd
	ss := fastSeries(steps)
	if _, _, ok := phases(ss, 1e9+10*50e6, 1e9+30*50e6); ok {
		t.Fatal("traffic outside the window counted as download")
	}
}

// TestPhasesCounterReset: a container restart resets the counters; the
// interval after the reset counts its own bytes.
func TestPhasesCounterReset(t *testing.T) {
	ss := []fastSample{{1e9, 1 << 30, 5_000_000}, {1e9 + 50e6, 10, 100}, {1e9 + 100e6, 2 << 20, 20_000}, {1e9 + 150e6, 2<<20 + 10, 30_000}}
	dl, cpu, ok := phases(ss, 1e9, 1e9+150e6)
	if !ok || math.Abs(dl-0.1) > 1e-9 {
		t.Fatalf("download = %v ok=%v, want 0.1", dl, ok)
	}
	if math.Abs(cpu-0.01) > 1e-9 {
		t.Fatalf("cpu after = %v, want 0.01", cpu)
	}
}

// TestSABSeconds: SABnzbd's stage log texts, including its abbreviations.
func TestSABSeconds(t *testing.T) {
	for _, tc := range []struct {
		text string
		want float64
		ok   bool
	}{
		{"[x] Verified in 1 sec, repair is required", 1, true},
		{"[x] Repaired in 2 min 5 sec", 125, true},
		{"[x] Repaired in 1 hour 2 minutes 3 seconds", 3723, true},
		{"[x] Unpacked 3 files/folders in 0 seconds", 0, true},
		{"[x] Unpacked 3 files/folders in 4 seconds at 100 MB/s", 4, true},
		{"[x] Quick Check OK", 0, false},
		{"Trying RAR renamer", 0, false},
	} {
		got, ok := sabSeconds(tc.text)
		if ok != tc.ok || got != tc.want {
			t.Errorf("sabSeconds(%q) = %v, %v; want %v, %v", tc.text, got, ok, tc.want, tc.ok)
		}
	}
}
