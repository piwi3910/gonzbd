package compare

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/test/compare/results"
)

func durableRun(scenario, client string, n int, wall, durable float64) results.Run {
	r := results.Run{Schema: results.SchemaVersion, Scenario: scenario, Client: client, Run: n, Status: results.StatusOK}
	r.Metrics.WallSeconds = wall
	r.Metrics.DurableSeconds = durable
	if durable > 0 {
		r.Metrics.SyncSeconds = durable - wall
	}
	return r
}

// TestDurableTimeInRawJSON: the field is written under its documented name and
// survives a save and load; a record without it reads back as zero.
func TestDurableTimeInRawJSON(t *testing.T) {
	r := durableRun("slow-storage", "sabnzbd", 1, 19.2, 21.4)
	b, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"wall_seconds":19.2`, `"durable_seconds":21.4`, `"sync_seconds":`} {
		if !strings.Contains(string(b), want) {
			t.Errorf("raw JSON lacks %s: %s", want, b)
		}
	}
	dir := t.TempDir()
	if err := r.Save(dir); err != nil {
		t.Fatal(err)
	}
	got, err := results.LoadDir(dir)
	if err != nil || len(got) != 1 {
		t.Fatalf("load: %v (%d runs)", err, len(got))
	}
	if got[0].Metrics.DurableSeconds != 21.4 || got[0].Metrics.WallSeconds != 19.2 {
		t.Errorf("round trip lost the times: %+v", got[0].Metrics)
	}
	old := []byte(`{"schema":3,"scenario":"healthy","client":"gonzbd","run":1,"status":"ok","metrics":{"wall_seconds":3}}`)
	var o results.Run
	if err := json.Unmarshal(old, &o); err != nil || o.Metrics.DurableSeconds != 0 {
		t.Errorf("schema 3 record: err %v, durable %v", err, o.Metrics.DurableSeconds)
	}
}

// TestDurableTimeValidation: a schema 4 run needs a durable time that is not
// below the wall time; older schemas do not.
func TestDurableTimeValidation(t *testing.T) {
	has := func(r results.Run) bool {
		err := r.Validate()
		return err != nil && strings.Contains(err.Error(), "durable time")
	}
	if has(durableRun("healthy", "gonzbd", 1, 3, 3.1)) {
		t.Error("a durable time above the wall time was rejected")
	}
	if !has(durableRun("healthy", "gonzbd", 1, 3, 0)) {
		t.Error("a schema 4 run without a durable time was accepted")
	}
	if !has(durableRun("healthy", "gonzbd", 1, 3, 2)) {
		t.Error("a durable time below the wall time was accepted")
	}
	old := durableRun("healthy", "gonzbd", 1, 3, 0)
	old.Schema = 3
	if has(old) {
		t.Error("a schema 3 run was required to have a durable time")
	}
	failed := durableRun("healthy", "gonzbd", 1, 0, 0)
	failed.Status = results.StatusFailed
	if has(failed) {
		t.Error("a failed run was required to have a durable time")
	}
}

// TestReportShowsDurableTime: with the field the per-scenario tables get a
// Durable s column and the summary a durable table with the comparison;
// without it (an older result directory) the same cells are an em dash and
// nothing else changes.
func TestReportShowsDurableTime(t *testing.T) {
	var with, without []results.Run
	for ci, c := range results.Clients {
		for n, w := range []float64{20, 21, 22} {
			w += float64(ci)
			with = append(with, durableRun("slow-storage", c, n+1, w, w+float64(3-ci)))
			old := durableRun("slow-storage", c, n+1, w, 0)
			old.Schema = 3
			without = append(without, old)
		}
	}
	got := results.Render(with, "docs/benchmarks/results/x", "")
	for _, want := range []string{
		"| Client | Runs ok | Wall s | Durable s |",
		"| gonzbd | 3/3 | 21.0 (20.0-22.0) | 24.0 (23.0-25.0) |",
		"| nzbget | 3/3 | 23.0 (22.0-24.0) | 24.0 (23.0-25.0) |",
		"Median durable time in seconds",
		"**Durable completion.**",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("report with durable times lacks %q", want)
		}
	}
	if !strings.Contains(got, "| [Slow storage](#slow-storage) | 24.0 | 24.0 | 24.0 |") {
		t.Errorf("durable summary row missing or wrong:\n%s", got)
	}

	old := results.Render(without, "docs/benchmarks/results/x", "")
	if !strings.Contains(old, "| gonzbd | 3/3 | 21.0 (20.0-22.0) | — |") {
		t.Error("an old result does not show an em dash in the durable column")
	}
	if !strings.Contains(old, "| [Slow storage](#slow-storage) | — | — | — | — |") {
		t.Error("an old result does not show an em dash in the durable summary")
	}
	if !strings.Contains(old, "| [Slow storage](#slow-storage) | 21.0 | 22.0 | 23.0 |") {
		t.Error("the wall-time summary changed for an old result")
	}
}

// TestDurableDoesNotChangeWallChart: the wall-time chart stays as it was; the
// durable time is not drawn in it.
func TestDurableDoesNotChangeWallChart(t *testing.T) {
	a := []results.Run{durableRun("healthy", "gonzbd", 1, 3, 3.1), durableRun("healthy", "sabnzbd", 1, 4, 4.1), durableRun("healthy", "nzbget", 1, 5, 5.1)}
	b := []results.Run{durableRun("healthy", "gonzbd", 1, 3, 9), durableRun("healthy", "sabnzbd", 1, 4, 9), durableRun("healthy", "nzbget", 1, 5, 9)}
	wall := func(runs []results.Run) string {
		for _, c := range results.Charts(runs) {
			if c.ID == results.ChartWall {
				return c.SVG
			}
		}
		return ""
	}
	if wall(a) == "" || wall(a) != wall(b) {
		t.Error("the wall-time chart depends on the durable time")
	}
}
