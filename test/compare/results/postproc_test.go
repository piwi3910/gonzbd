package results

import (
	"encoding/json"
	"strings"
	"testing"
)

func f64(v float64) *float64 { return &v }

func phaseRun(scenario, client string, schema int, dl, post, cpu float64, ct *ClientTimes) Run {
	r := Run{Schema: schema, Scenario: scenario, Client: client, Run: 1, Status: StatusOK}
	r.Metrics = Metrics{WallSeconds: dl + post}
	if schema >= 5 {
		r.Metrics.DownloadSeconds, r.Metrics.PostprocessSeconds, r.Metrics.CPUAfterDownloadSeconds = dl, post, cpu
		r.Metrics.Client = ct
	}
	return r
}

// TestPostprocessingSection: the section shows the harness-measured split and
// the client-reported stages of schema 5 runs, and em dashes for a run from
// before schema 5; a stage a client does not report is a dash too.
func TestPostprocessingSection(t *testing.T) {
	var runs []Run
	runs = append(runs,
		phaseRun("par2-verify", "gonzbd", 5, 2, 0.5, 0.4, &ClientTimes{Source: "x", VerifySeconds: f64(0.31)}),
		phaseRun("par2-verify", "sabnzbd", 5, 2.5, 1.5, 1.2, &ClientTimes{Source: "x", DownloadSeconds: f64(2)}),
		phaseRun("par2-verify", "nzbget", 5, 3, 2, 0.3, nil),
		phaseRun("par2-repair", "gonzbd", 4, 2, 0.5, 0, nil),
	)
	gs := groups(runs)
	out := postprocSection(runs, gs, Applicable(runs))
	for _, want := range []string{
		"## Post-processing",
		"| [PAR2 verify, intact release](#par2-verify) | 0.50 | 1.50 | 2.00 |",
		"gonzbd took less time",
		"| gonzbd | 1/1 | 2.50 | 2.00 | 0.50 | 0.40 | \u2014 | 0.3 | \u2014 | \u2014 |",
		"| sabnzbd | 1/1 | 4.00 | 2.50 | 1.50 | 1.20 | 2.0 | \u2014 | \u2014 | \u2014 |",
		"| nzbget | 1/1 | 5.00 | 3.00 | 2.00 | 0.30 | \u2014 | \u2014 | \u2014 | \u2014 |",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("section lacks %q:\n%s", want, out)
		}
	}
	// the schema 4 run of par2-repair has no split
	if !strings.Contains(out, "| gonzbd | 1/1 | 2.50 | \u2014 | \u2014 | \u2014 |") {
		t.Errorf("a schema 4 run is not shown with dashes:\n%s", out)
	}
}

// TestSchema4FilesStayReadable: a raw run of schema 4 (no phase fields) still
// loads and validates its schema, reports no phases and keeps its scenarios.
func TestSchema4FilesStayReadable(t *testing.T) {
	old := `{"schema":4,"scenario":"par2-repair","client":"gonzbd","run":1,"status":"ok","metrics":{"wall_seconds":4.5,"durable_seconds":4.6,"cpu_seconds":12}}`
	var r Run
	if err := json.Unmarshal([]byte(old), &r); err != nil {
		t.Fatal(err)
	}
	if r.HasPhases() || r.Metrics.Client != nil {
		t.Fatalf("a schema 4 run claims phases: %+v", r.Metrics)
	}
	// the scenarios added with schema 5 are not expected of schema 4 results
	for _, sc := range Applicable([]Run{r}) {
		if sc.Since > 4 {
			t.Errorf("schema 4 results are expected to cover %s", sc.ID)
		}
	}
	if len(Applicable([]Run{{Schema: 5}})) != len(Scenarios) {
		t.Error("schema 5 results should cover every scenario")
	}
}

// TestValidateRequiresDownloadTimeFromSchema5.
func TestValidateRequiresDownloadTimeFromSchema5(t *testing.T) {
	r := phaseRun("healthy", "gonzbd", 5, 2, 1, 0, nil)
	r.Metrics.DownloadSeconds = 0
	r.Metrics.DurableSeconds = 4
	if err := r.Validate(); err == nil || !strings.Contains(err.Error(), "download time") {
		t.Fatalf("Validate = %v, want a missing download time", err)
	}
	r.Metrics.DownloadSeconds = 9 // beyond the wall time of 3
	if err := r.Validate(); err == nil || !strings.Contains(err.Error(), "download time") {
		t.Fatalf("Validate = %v, want a download time beyond the wall time", err)
	}
}
