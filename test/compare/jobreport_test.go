package compare

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/test/compare/results"
)

func jobRun(scenario, client string, n int, jobs []results.JobTime, disk int64) results.Run {
	r := results.Run{Schema: results.SchemaVersion, Scenario: scenario, Client: client, Run: n, Status: results.StatusOK}
	r.Metrics.WallSeconds = 10
	r.Metrics.Jobs = jobs
	r.Metrics.DiskWriteBytes = disk
	if disk > 0 {
		r.Metrics.DiskWriteIOs = disk / 4096
	}
	return r
}

// TestReportPerJobTimes: a scenario with several jobs shows the median
// completion time of each job per client when the runs carry them; results
// without them render the old way (concurrent keeps its job A/B table from
// job_seconds, queue-restarts shows no per-job table) and no disk text.
func TestReportPerJobTimes(t *testing.T) {
	jt := func(a, b float64) []results.JobTime {
		return []results.JobTime{{Name: "bench.rar", Seconds: a}, {Name: "bench.plain", Seconds: b}}
	}
	var withJobs, without []results.Run
	for _, c := range results.Clients {
		for n, a := range []float64{10, 12, 14} {
			withJobs = append(withJobs, jobRun("concurrent", c, n+1, jt(a, a/2), 8_000_000))
			old := jobRun("concurrent", c, n+1, nil, 0)
			old.Schema = 1
			old.Metrics.JobSeconds = []float64{a, a / 2}
			without = append(without, old)
		}
		withJobs = append(withJobs, jobRun("queue-restarts", c, 1,
			[]results.JobTime{{Name: "q000", Seconds: 3}, {Name: "q001", Seconds: 6}}, 0))
		without = append(without, jobRun("queue-restarts", c, 1, nil, 0))
	}

	got := results.Render(withJobs, "docs/benchmarks/results/x", "")
	for _, want := range []string{
		"| Job | gonzbd s | sabnzbd s | nzbget s |",
		"| bench.rar | 12.0 (10.0-14.0) | 12.0 (10.0-14.0) | 12.0 (10.0-14.0) |",
		"| bench.plain | 6.0 (5.0-7.0) |",
		"| q001 | 6.0 | 6.0 | 6.0 |",
		"| Client | Written MB | Write IOs | Read MB |",
		"not fsync",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("report with per-job times lacks %q", want)
		}
	}
	if strings.Contains(got, "| Client | Job A s | Job B s |") {
		t.Error("report with per-job times still has the job A/B table")
	}

	old := results.Render(without, "docs/benchmarks/results/x", "")
	if !strings.Contains(old, "| Client | Job A s | Job B s |") {
		t.Error("report of results without per-job times lost the job A/B table")
	}
	for _, bad := range []string{"| Job |", "q000", "Written MB", "**Disk counters.**"} {
		if strings.Contains(old, bad) {
			t.Errorf("report of results without the new fields contains %q", bad)
		}
	}
}

// TestOldResultsStillLoad: every committed results directory (schema 1 and 2)
// loads, validates the schema, and renders.
func TestOldResultsStillLoad(t *testing.T) {
	dirs, _ := filepath.Glob(filepath.Join(repoRoot(t), "docs", "benchmarks", "results", "*"))
	if len(dirs) == 0 {
		t.Skip("no committed results")
	}
	for _, d := range dirs {
		runs, err := results.LoadDir(d)
		if err != nil {
			t.Fatalf("%s: %v", d, err)
		}
		if len(runs) == 0 {
			continue
		}
		for _, r := range runs {
			if r.Schema < results.MinSchemaVersion || r.Schema > results.SchemaVersion {
				t.Errorf("%s: schema %d", r.File(), r.Schema)
			}
		}
		if out := results.Render(runs, d, ""); !strings.Contains(out, "## Results by scenario") {
			t.Errorf("%s did not render", d)
		}
	}
}
