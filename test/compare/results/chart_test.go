package results

import (
	"encoding/xml"
	"errors"
	"flag"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite the golden SVG files in testdata/")

// fixture is a tiny set of runs: three clients, three runs of "healthy" and
// one run each of the scenarios that need samples or job times.
func fixture() []Run {
	var runs []Run
	add := func(scenario, client string, run int, wall float64) Run {
		r := Run{Scenario: scenario, Client: client, Run: run, Status: StatusOK}
		r.Metrics = Metrics{WallSeconds: wall, CPUSeconds: wall * 2, PeakMemMiB: 10 * (1 + float64(len(client))), APIP95Ms: 5 + wall}
		return r
	}
	for ci, c := range Clients {
		base := 2 + float64(ci)*1.5
		for run, d := range []float64{0.3, -0.2, 0.1} {
			runs = append(runs, add("healthy", c, run+1, base+d))
		}
		q := add("queue-restarts", c, 1, 6+float64(ci)*4)
		for k := 1; k <= 6; k++ {
			q.Metrics.Jobs = append(q.Metrics.Jobs, JobTime{Name: "q", Seconds: q.Metrics.WallSeconds * float64(k) / 6})
		}
		runs = append(runs, q)
		s := add("slow-storage", c, 1, 8+float64(ci))
		for k := 0; k <= 4; k++ {
			s.Samples = append(s.Samples, Sample{T: float64(k) * 2, RxBytes: int64(k) * (1 << 28)})
		}
		runs = append(runs, s)
	}
	return runs
}

func TestChartsGolden(t *testing.T) {
	charts := Charts(fixture())
	if len(charts) != 4 {
		t.Fatalf("%d charts, want 4", len(charts))
	}
	for _, ch := range charts {
		path := filepath.Join("testdata", ch.File)
		if *update {
			if err := os.WriteFile(path, []byte(ch.SVG), 0o644); err != nil { //nolint:gosec // test data
				t.Fatal(err)
			}
			continue
		}
		want, err := os.ReadFile(path) //nolint:gosec // test data
		if err != nil {
			t.Fatal(err)
		}
		if string(want) != ch.SVG {
			t.Errorf("%s differs from its golden file; run `go test ./test/compare/results -run TestChartsGolden -update` and look at the result", ch.File)
		}
	}
}

func TestChartsDeterministic(t *testing.T) {
	a, b := Charts(fixture()), Charts(fixture())
	// the order of the input runs must not matter either
	runs := fixture()
	for i, j := 0, len(runs)-1; i < j; i, j = i+1, j-1 {
		runs[i], runs[j] = runs[j], runs[i]
	}
	c := Charts(runs)
	for i := range a {
		if a[i].SVG != b[i].SVG || a[i].SVG != c[i].SVG {
			t.Errorf("%s: output depends on more than the data", a[i].File)
		}
	}
}

func TestChartsAreWellFormedSVG(t *testing.T) {
	for _, ch := range Charts(fixture()) {
		dec := xml.NewDecoder(strings.NewReader(ch.SVG))
		for {
			_, err := dec.Token()
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				t.Errorf("%s: %v", ch.File, err)
				break
			}
		}
		for _, want := range []string{"<title", "<desc", "prefers-color-scheme:dark", `role="img"`} {
			if !strings.Contains(ch.SVG, want) {
				t.Errorf("%s lacks %s", ch.File, want)
			}
		}
		if strings.Contains(ch.SVG, "<script") || strings.Contains(ch.SVG, "NaN") || strings.Contains(ch.SVG, "Inf") {
			t.Errorf("%s holds a script or a non-finite number", ch.File)
		}
		if ch.Alt == "" || ch.Caption == "" || strings.Contains(ch.Caption, ". ") {
			t.Errorf("%s needs alt text and a one-sentence caption", ch.File)
		}
	}
}

func TestChartsWithoutDataAreLeftOut(t *testing.T) {
	if got := Charts(nil); len(got) != 0 {
		t.Fatalf("%d charts from no runs", len(got))
	}
	// no samples and no job times: only the dot plots can be drawn
	var runs []Run
	for _, r := range fixture() {
		if r.Scenario == "healthy" {
			runs = append(runs, r)
		}
	}
	got := Charts(runs)
	if len(got) != 2 || got[0].ID != ChartWall || got[1].ID != ChartResources {
		t.Fatalf("charts = %v", got)
	}
}

func TestScale(t *testing.T) {
	lin := scale{lo: 0, hi: 10, p0: 100, p1: 200}
	if lin.at(0) != 100 || lin.at(10) != 200 || lin.at(2.5) != 125 {
		t.Errorf("linear scale: %v %v %v", lin.at(0), lin.at(10), lin.at(2.5))
	}
	inv := scale{lo: 0, hi: 4, p0: 300, p1: 100} // y axis: larger values higher up
	if inv.at(0) != 300 || inv.at(4) != 100 {
		t.Errorf("inverted scale: %v %v", inv.at(0), inv.at(4))
	}
	lg := scale{lo: 1, hi: 100, p0: 0, p1: 200, log: true}
	if lg.at(1) != 0 || math.Abs(lg.at(10)-100) > 1e-9 || math.Abs(lg.at(100)-200) > 1e-9 {
		t.Errorf("log scale: %v %v %v", lg.at(1), lg.at(10), lg.at(100))
	}
}

func TestLogTicksLeaveRoomOnBothSides(t *testing.T) {
	cases := []struct {
		min, max float64
		want     []float64
	}{
		{4.4, 650, []float64{3, 10, 30, 100, 300, 1000}},
		{1.1, 24.5, []float64{1, 3, 10, 30}},
		{3.5, 9, []float64{3, 10}},
		{3, 9, []float64{1, 3, 10}}, // a value on a tick gets a tick beyond it
		{0.2, 0.9, []float64{0.1, 0.3, 1}},
	}
	for _, c := range cases {
		got := logTicks(c.min, c.max)
		if len(got) != len(c.want) {
			t.Errorf("logTicks(%v, %v) = %v, want %v", c.min, c.max, got, c.want)
			continue
		}
		for i := range got {
			if math.Abs(got[i]-c.want[i]) > 1e-9 {
				t.Errorf("logTicks(%v, %v) = %v, want %v", c.min, c.max, got, c.want)
				break
			}
		}
		if got[0] >= c.min || got[len(got)-1] <= c.max {
			t.Errorf("logTicks(%v, %v) = %v does not enclose the data", c.min, c.max, got)
		}
	}
}

func TestNiceCeil(t *testing.T) {
	for _, c := range []struct{ v, step, want float64 }{{0, 5, 5}, {5, 5, 5}, {5.1, 5, 10}, {107.4, 20, 120}, {1.03, 0.25, 1.25}} {
		if got := niceCeil(c.v, c.step); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("niceCeil(%v, %v) = %v, want %v", c.v, c.step, got, c.want)
		}
	}
}

func TestMedianRunIsTheMiddleRunNotTheBest(t *testing.T) {
	g := &group{}
	for i, w := range []float64{5.0, 2.0, 9.0} {
		g.ok = append(g.ok, Run{Run: i + 1, Metrics: Metrics{WallSeconds: w}})
	}
	if r, _ := medianRun(g); r.Run != 1 {
		t.Errorf("median of 5, 2 and 9 s is run %d, want run 1 (5 s)", r.Run)
	}
	// ties go to the lower run number
	g = &group{ok: []Run{{Run: 2, Metrics: Metrics{WallSeconds: 3}}, {Run: 1, Metrics: Metrics{WallSeconds: 3}}}}
	if r, _ := medianRun(g); r.Run != 1 {
		t.Errorf("tie went to run %d, want run 1", r.Run)
	}
	if _, ok := medianRun(&group{}); ok {
		t.Error("a group without successful runs has no representative run")
	}
}

func TestWallChartNamesTheReference(t *testing.T) {
	var ch Chart
	for _, c := range Charts(fixture()) {
		if c.ID == ChartWall {
			ch = c
		}
	}
	// gonzbd's median of 2.3, 1.8 and 2.1 s is the fastest of the three clients
	if !strings.Contains(ch.SVG, "fastest 2.1 s") {
		t.Error("the row label does not name the fastest median")
	}
}

func TestJobCurveStepsAndIgnoresFailed(t *testing.T) {
	r := Run{Metrics: Metrics{Jobs: []JobTime{{Seconds: 2}, {Seconds: 1}, {Seconds: 3, Failed: true}, {Seconds: 2}}}}
	got := jobCurve(r)
	want := [][2]float64{{0, 0}, {1, 0}, {1, 1}, {2, 1}, {2, 2}, {2, 2}, {2, 3}}
	if len(got) != len(want) {
		t.Fatalf("curve = %v, want %v", got, want)
	}
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("curve = %v, want %v", got, want)
		}
	}
}

func TestSampleIntervalIsMeasuredFromTheSamples(t *testing.T) {
	if got := SampleInterval(nil); got != "no samples recorded" {
		t.Errorf("no runs: %q", got)
	}
	r := Run{Samples: []Sample{{T: 0}, {T: 1}, {T: 2.5}, {T: 3.5}}}
	want := "measured median interval 1.00 s (1.00-1.50 s) over 3 intervals in 1 runs"
	if got := SampleInterval([]Run{r}); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestNum(t *testing.T) {
	for in, want := range map[float64]string{0: "0", 1: "1", 1.234: "1.23", 1.5: "1.5", -0.001: "0", 100.0: "100"} {
		if got := num(in); got != want {
			t.Errorf("num(%v) = %q, want %q", in, got, want)
		}
	}
}
