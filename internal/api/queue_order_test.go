package api

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/linespeed"
	"github.com/piwi3910/gonzbd/internal/queuepolicy"
)

type orderEnv struct {
	*env
	policy *queuepolicy.Repo
	line   *linespeed.Tracker
}

func newOrderEnv(t *testing.T) *orderEnv {
	t.Helper()
	e := newEnv(t, 0)
	policy := queuepolicy.NewRepo(e.st)
	line, err := linespeed.New(context.Background(), linespeed.Options{Repo: linespeed.NewRepo(e.st)})
	if err != nil {
		t.Fatal(err)
	}
	e.jobs.SetPlacement(func(ctx context.Context) string {
		p, _ := policy.Get(ctx)
		return p.Placement
	})
	e.mux = http.NewServeMux()
	e.api = New(Options{Jobs: e.jobs, Control: e.ctl, Settings: e.set, Store: e.st, QueuePolicy: policy, LineSpeed: line})
	e.api.Routes(e.mux)
	return &orderEnv{env: e, policy: policy, line: line}
}

func (o *orderEnv) submit(t *testing.T, name string, prio int, bytes int64) {
	t.Helper()
	if _, err := o.jobs.SubmitBatch(context.Background(), []job.NewJob{{Name: name, Priority: prio, Bytes: bytes, NZB: []byte(sampleNZB)}}); err != nil {
		t.Fatal(err)
	}
}

func (o *orderEnv) queue(t *testing.T) []string {
	t.Helper()
	var q struct {
		Jobs []struct{ Name string } `json:"jobs"`
	}
	o.json(t, "GET", "/api/v1/queue", "", 200, &q)
	var out []string
	for _, j := range q.Jobs {
		out = append(out, j.Name)
	}
	return out
}

// Fails if the stored placement policy does not decide where new jobs go
// (bottom, top, by priority, by size), is not validated, does not survive the
// round trip, or the small-first setting is not reported with the size it
// means once a line speed is measured.
func TestQueuePlacementPolicy(t *testing.T) {
	o := newOrderEnv(t)

	var p queuepolicy.Policy
	o.json(t, "GET", "/api/v1/queue/order", "", 200, &p)
	if p.Placement != queuepolicy.PlacePriority || p.SmallFirst || p.SmallSeconds != 60 {
		t.Fatalf("default policy %+v, want by priority, small first off, 60 s", p)
	}

	for _, bad := range []string{`{"placement":"middle"}`, `{"small_seconds":1}`, `{"small_seconds":99999}`, `{"nope":1}`} {
		o.json(t, "PUT", "/api/v1/queue/order", bad, 400, nil)
	}

	// a (normal, 1 MB), b (high, 2 MB) and new (normal, 3 MB) are submitted in
	// that order under each mode.
	steps := []struct {
		body string
		want []string
	}{
		{`{"placement":"bottom"}`, []string{"a", "b", "new"}},
		{`{"placement":"top"}`, []string{"new", "b", "a"}},
		{`{"placement":"priority"}`, []string{"b", "a", "new"}}, // b is high priority and goes first; new behind every normal job
		{`{"placement":"size"}`, []string{"a", "b", "new"}},     // 1, 2 and 3 MB: smallest first
	}
	for _, s := range steps {
		fresh := newOrderEnv(t)
		fresh.json(t, "PUT", "/api/v1/queue/order", s.body, 200, nil)
		fresh.submit(t, "a", 0, 1<<20)
		fresh.submit(t, "b", 1, 2<<20)
		fresh.submit(t, "new", 0, 3<<20)
		if got := fresh.queue(t); !slices.Equal(got, s.want) {
			t.Fatalf("%s: queue %v, want %v", s.body, got, s.want)
		}
	}
	// A larger job goes behind a smaller one, a smaller one ahead.
	sz := newOrderEnv(t)
	sz.json(t, "PUT", "/api/v1/queue/order", `{"placement":"size"}`, 200, nil)
	sz.submit(t, "big", 0, 9<<20)
	sz.submit(t, "small", 0, 1<<20)
	sz.submit(t, "mid", 0, 4<<20)
	if got, want := sz.queue(t), []string{"small", "mid", "big"}; !slices.Equal(got, want) {
		t.Fatalf("by size: %v, want %v", got, want)
	}

	// Fields left out keep their value, and the settings persist.
	o.json(t, "PUT", "/api/v1/queue/order", `{"small_first":true,"small_seconds":30}`, 200, &p)
	if p.Placement != queuepolicy.PlacePriority || !p.SmallFirst || p.SmallSeconds != 30 {
		t.Fatalf("after a partial update %+v", p)
	}
	var ls struct {
		Measured   bool  `json:"measured"`
		SmallBytes int64 `json:"small_bytes"`
	}
	o.json(t, "GET", "/api/v1/line-speed", "", 200, &ls)
	if ls.Measured || ls.SmallBytes != 0 {
		t.Fatalf("line speed before any measurement: %+v; small jobs first has nothing to compare with", ls)
	}
}

// Fails if a percent limit is applied without a measured line speed (it must
// do nothing and say so), is not worked out from the measured figure, is not
// refused when out of range or mixed with bytes, or a limit in bytes leaves the
// percent standing.
func TestLineSpeedPercentLimit(t *testing.T) {
	o := newOrderEnv(t)
	type status struct {
		BandwidthLimit   int64  `json:"bandwidth_limit"`
		BandwidthPercent int    `json:"bandwidth_percent"`
		LimitSource      string `json:"limit_source"`
	}
	var st status
	o.json(t, "PUT", "/api/v1/status", `{"bandwidth_percent":50}`, 200, &st)
	if st.BandwidthPercent != 50 || st.BandwidthLimit != 0 || st.LimitSource != "manual" {
		t.Fatalf("with no measured line speed %+v, want the percent stored and no limit", st)
	}
	if got := o.ctl.limits; len(got) == 0 || got[len(got)-1] != 0 {
		t.Fatalf("the engine was told %v, want 0: a percent without a line speed does nothing", got)
	}

	// Measure 100 MB/s over sustained windows.
	const mb = 1_000_000
	var counter int64
	for range 5 * linespeed.WindowSeconds {
		counter += 100 * mb
		o.line.Sample(context.Background(), counter, 0)
	}
	var ls struct {
		BytesPerSec int64 `json:"bytes_per_sec"`
		Measured    bool  `json:"measured"`
	}
	o.json(t, "GET", "/api/v1/line-speed", "", 200, &ls)
	if !ls.Measured || ls.BytesPerSec != 100*mb {
		t.Fatalf("line speed %+v, want 100 MB/s measured", ls)
	}

	o.json(t, "PUT", "/api/v1/status", `{"bandwidth_percent":25}`, 200, &st)
	if st.BandwidthLimit != 25*mb || st.BandwidthPercent != 25 {
		t.Fatalf("status %+v, want 25 MB/s as 25%%", st)
	}
	if got := o.ctl.limits; got[len(got)-1] != 25*mb {
		t.Fatalf("the engine was told %v, want 25 MB/s", got)
	}

	for _, bad := range []string{`{"bandwidth_percent":0}`, `{"bandwidth_percent":101}`, `{"bandwidth_percent":10,"bandwidth_limit":5}`, `{"bandwidth_percent":10,"limit_until":"2999-01-01T00:00:00Z"}`} {
		o.json(t, "PUT", "/api/v1/status", bad, 400, nil)
	}

	o.json(t, "PUT", "/api/v1/status", `{"bandwidth_limit":7000000}`, 200, &st)
	if st.BandwidthPercent != 0 || st.BandwidthLimit != 7*mb {
		t.Fatalf("a limit in bytes must replace the percent: %+v", st)
	}
	o.json(t, "PUT", "/api/v1/status", `{"bandwidth_percent":40}`, 200, nil)
	o.json(t, "PUT", "/api/v1/status", `{"bandwidth_limit":0}`, 200, &st)
	if st.BandwidthPercent != 0 || st.BandwidthLimit != 0 {
		t.Fatalf("unlimited must clear the percent: %+v", st)
	}
}

// Fails if the import endpoint refuses a good folder, accepts a bad path, moves
// the user's files, or does not say what it added and what it could not.
func TestImportFolderEndpoint(t *testing.T) {
	o := newOrderEnv(t)
	dir := filepath.Join(t.TempDir(), "nzbs")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "one.nzb"), []byte(sampleNZB), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "bad.nzb"), []byte("nope"), 0o600); err != nil {
		t.Fatal(err)
	}
	var res struct {
		Path     string `json:"path"`
		Added    int    `json:"added"`
		Failed   int    `json:"failed"`
		Moved    bool   `json:"moved"`
		Failures []struct{ File, Reason string }
	}
	o.json(t, "POST", "/api/v1/queue/import-folder", `{"path":"`+dir+`"}`, 200, &res)
	if res.Added != 1 || res.Failed != 1 || res.Moved || len(res.Failures) != 1 || res.Failures[0].File != "bad.nzb" {
		t.Fatalf("import result %+v", res)
	}
	for _, f := range []string{"one.nzb", "bad.nzb"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Fatalf("%s was moved out of the folder: %v", f, err)
		}
	}
	if got := o.queue(t); len(got) != 1 {
		t.Fatalf("queue %v, want the one job", got)
	}
	var e errorBody
	for _, bad := range []string{"", "relative/dir", dir + "/../nzbs", filepath.Join(dir, "missing"), filepath.Join(dir, "one.nzb")} {
		o.json(t, "POST", "/api/v1/queue/import-folder", `{"path":"`+bad+`"}`, 400, &e)
		if e.Field != "path" || e.Detail == "" {
			t.Fatalf("%q: error %+v, want a path error with a reason", bad, e)
		}
	}
}
