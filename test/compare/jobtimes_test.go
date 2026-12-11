package compare

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/test/compare/results"
)

// jobTracker turns the state maps a driver returns on each poll into the
// completion time of every job. Times are seconds from t0, the submit of the
// first job; a job's time is that of the first poll that saw it done.
type jobTracker struct {
	t0     time.Time
	names  []string
	ids    []string
	have   []bool
	failed []bool
	at     []float64
	detail []string
}

func newJobTracker(t0 time.Time, names, ids []string) *jobTracker {
	n := len(ids)
	return &jobTracker{t0: t0, names: names, ids: ids, have: make([]bool, n), failed: make([]bool, n), at: make([]float64, n), detail: make([]string, n)}
}

// observe records the jobs st reports done at time now and returns how many
// jobs are done in total.
func (j *jobTracker) observe(st map[string]jobState, now time.Time) int {
	n := 0
	for i, id := range j.ids {
		s, ok := st[id]
		if !ok || !s.Done {
			continue
		}
		n++
		if !j.have[i] {
			j.have[i], j.at[i] = true, now.Sub(j.t0).Seconds()
			j.failed[i], j.detail[i] = s.Failed, s.Detail
		}
	}
	return n
}

// times returns the recorded jobs in submit order; a job that never finished
// is left out.
func (j *jobTracker) times() []results.JobTime {
	var out []results.JobTime
	for i, name := range j.names {
		if j.have[i] {
			out = append(out, results.JobTime{Name: name, Seconds: j.at[i], Failed: j.failed[i]})
		}
	}
	return out
}

// failures lists the jobs the client reported as failed.
func (j *jobTracker) failures() []string {
	var out []string
	for i, name := range j.names {
		if j.have[i] && j.failed[i] {
			out = append(out, fmt.Sprintf("%s: %s", name, j.detail[i]))
		}
	}
	return out
}

// seconds returns the completion times in submit order (0 for a job that
// never finished), the schema 1 job_seconds field.
func (j *jobTracker) seconds() []float64 { return append([]float64(nil), j.at...) }

// TestJobTimesRecorded feeds the history responses of all three clients
// (SABnzbd-style API for gonzbd and SABnzbd, NZBGet JSON-RPC) through the
// drivers' own state parsing and the tracker, and checks the recorded names
// and times. Each poll advances a fake clock by a known step, so the expected
// seconds are exact.
func TestJobTimesRecorded(t *testing.T) {
	sab := func(slots string) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Query().Get("mode") {
			case "queue":
				_, _ = fmt.Fprint(w, `{"queue":{"slots":[{"nzo_id":"A"},{"nzo_id":"B"},{"nzo_id":"C"}]}}`)
			case "history":
				_, _ = fmt.Fprintf(w, `{"history":{"slots":[%s]}}`, slots)
			}
		})
	}
	// Poll 1: nothing done. Poll 2: B done. Poll 3: A and B done, C failed.
	sabPolls := []string{
		``,
		`{"nzo_id":"B","status":"Completed"}`,
		`{"nzo_id":"A","status":"Completed"},{"nzo_id":"B","status":"Completed"},{"nzo_id":"C","status":"Failed","fail_message":"missing articles"}`,
	}
	nzbPolls := []string{
		`[]`,
		`[{"NZBID":2,"Status":"SUCCESS/ALL"}]`,
		`[{"NZBID":1,"Status":"SUCCESS/UNPACK"},{"NZBID":2,"Status":"SUCCESS/ALL"},{"NZBID":3,"Status":"FAILURE/HEALTH"}]`,
	}

	type fake struct {
		name string
		ids  []string
		drv  func(base string) driver
		poll func(i int) http.Handler
	}
	sabDrv := func(base string) driver {
		d := newSAB("img")
		d.attach(base, nil)
		return d
	}
	gonzbdDrv := func(base string) driver {
		d := newGonzbd("img")
		d.attach(base, nil)
		return d
	}
	nzbDrv := func(base string) driver {
		d := newNZBGet("img")
		d.attach(base, nil)
		return d
	}
	fakes := []fake{
		{"sabnzbd", []string{"A", "B", "C"}, sabDrv, func(i int) http.Handler { return sab(sabPolls[i]) }},
		{"gonzbd", []string{"A", "B", "C"}, gonzbdDrv, func(i int) http.Handler { return sab(sabPolls[i]) }},
		{"nzbget", []string{"1", "2", "3"}, nzbDrv, func(i int) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var req struct {
					Method string `json:"method"`
				}
				_ = json.NewDecoder(r.Body).Decode(&req)
				if req.Method == "listgroups" {
					_, _ = fmt.Fprint(w, `{"result":[{"NZBID":1},{"NZBID":2},{"NZBID":3}]}`)
					return
				}
				_, _ = fmt.Fprintf(w, `{"result":%s}`, nzbPolls[i])
			})
		}},
	}
	names := []string{"bench.rar", "bench.plain", "bench.missing"}
	want := []results.JobTime{
		{Name: "bench.rar", Seconds: 0.75},
		{Name: "bench.plain", Seconds: 0.5},
		{Name: "bench.missing", Seconds: 0.75, Failed: true},
	}
	for _, f := range fakes {
		t.Run(f.name, func(t *testing.T) {
			var cur int
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { f.poll(cur).ServeHTTP(w, r) }))
			defer srv.Close()
			d := f.drv(srv.URL)
			t0 := time.Unix(1000, 0)
			tr := newJobTracker(t0, names, f.ids)
			for cur = 0; cur < 3; cur++ {
				st, err := d.states(context.Background(), cur == 0)
				if err != nil {
					t.Fatal(err)
				}
				// Polls at 0.25 s, 0.5 s and 0.75 s from the first submit.
				now := t0.Add(time.Duration(cur+1) * 250 * time.Millisecond)
				tr.observe(st, now)
			}
			got := tr.times()
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("times = %+v, want %+v", got, want)
			}
			if f := tr.failures(); len(f) != 1 || f[0] == "" {
				t.Fatalf("failures = %v", f)
			}
		})
	}
}

// TestJobTimesFirstSightWins: a job keeps the time of the first poll that saw
// it done, later polls do not move it, and a job that never finishes is not
// recorded.
func TestJobTimesFirstSightWins(t *testing.T) {
	t0 := time.Unix(2000, 0)
	tr := newJobTracker(t0, []string{"a", "b", "c"}, []string{"1", "2", "3"})
	if n := tr.observe(map[string]jobState{"2": {Done: true}}, t0.Add(1500*time.Millisecond)); n != 1 {
		t.Fatalf("done = %d, want 1", n)
	}
	if n := tr.observe(map[string]jobState{"1": {Done: true}, "2": {Done: true}, "3": {}}, t0.Add(4*time.Second)); n != 2 {
		t.Fatalf("done = %d, want 2", n)
	}
	want := []results.JobTime{{Name: "a", Seconds: 4}, {Name: "b", Seconds: 1.5}}
	if got := tr.times(); !reflect.DeepEqual(got, want) {
		t.Fatalf("times = %+v, want %+v", got, want)
	}
	if got := tr.seconds(); !reflect.DeepEqual(got, []float64{4, 1.5, 0}) {
		t.Fatalf("seconds = %v", got)
	}
}
