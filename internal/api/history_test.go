package api

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/postproc"
)

const historyRows = 5000

var historyBase = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

// seedHistory inserts historyRows terminal jobs finished one minute apart:
// job i is named "Release NNNN", has state completed (i%5 in 0,1,2), failed
// (3) or cancelled (4), and category tv, movies or "" (i%3 = 0,1,2).
func seedHistory(t *testing.T, e *env) {
	t.Helper()
	states := []string{"completed", "completed", "completed", "failed", "cancelled"}
	cats := []string{"tv", "movies", ""}
	err := e.st.Tx(context.Background(), func(tx *sql.Tx) error {
		for i := 0; i < historyRows; i++ {
			at := historyBase.Add(time.Duration(i) * time.Minute).Format(time.RFC3339Nano)
			if _, err := tx.Exec(
				`INSERT INTO jobs(id, name, category, priority, state, bytes, position, created_at, updated_at)
				 VALUES (?, ?, ?, 0, ?, 1000, ?, ?, ?)`,
				fmt.Sprintf("nzo_%04d", i), fmt.Sprintf("Release %04d", i), cats[i%3], states[i%5], i, at, at); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

type historyPage struct {
	Total, Limit, Offset int
	Jobs                 []struct{ ID, Name, State, Category string }
}

func (e *env) history(t *testing.T, query url.Values) historyPage {
	t.Helper()
	var p historyPage
	e.json(t, "GET", "/api/v1/history?"+query.Encode(), "", 200, &p)
	return p
}

// TestHistorySearch5000 fails if a filter, the paging or the newest-first
// order is wrong on a 5,000-row history, or if a page takes longer than the
// time bound (which a missing index or a per-row query would exceed).
func TestHistorySearch5000(t *testing.T) {
	e := newEnv(t, 0)
	seedHistory(t, e)

	count := func(f func(i int) bool) int {
		n := 0
		for i := 0; i < historyRows; i++ {
			if f(i) {
				n++
			}
		}
		return n
	}
	// Release 2000..2999, cancelled (i%5 == 4), tv (i%3 == 0), finished on or after 2026-01-02 (i >= 1440).
	combined := func(i int) bool { return i >= 2000 && i < 3000 && i%5 == 4 && i%3 == 0 }
	combinedTotal, combinedFirst := count(combined), ""
	for i := historyRows - 1; i >= 0 && combinedFirst == ""; i-- {
		if combined(i) {
			combinedFirst = fmt.Sprintf("Release %04d", i)
		}
	}
	cases := []struct {
		name  string
		query url.Values
		total int
		first string // newest matching job
	}{
		{"all", url.Values{}, historyRows, "Release 4999"},
		{"failed", url.Values{"state": {"failed"}}, count(func(i int) bool { return i%5 == 3 }), "Release 4998"},
		{"completed", url.Values{"state": {"completed"}}, count(func(i int) bool { return i%5 < 3 }), "Release 4997"},
		{"category", url.Values{"category": {"movies"}}, count(func(i int) bool { return i%3 == 1 }), "Release 4999"},
		{"category and state", url.Values{"category": {"tv"}, "state": {"failed"}}, count(func(i int) bool { return i%3 == 0 && i%5 == 3 }), "Release 4998"},
		{"search", url.Values{"q": {"release 123"}}, 10, "Release 1239"},
		{"search no match", url.Values{"q": {"nothing like this"}}, 0, ""},
		// Job i finished at base+i minutes: [from, to) by RFC 3339 covers 60 jobs...
		{"time range", url.Values{"from": {historyBase.Add(1000 * time.Minute).Format(time.RFC3339)}, "to": {historyBase.Add(1059 * time.Minute).Format(time.RFC3339)}}, 60, "Release 1059"},
		// ...and a date range covers whole days (1,440 jobs per day, UTC).
		{"date range", url.Values{"from": {"2026-01-02"}, "to": {"2026-01-02"}}, 1440, "Release 2879"},
		{"everything combined", url.Values{"q": {"Release 2"}, "state": {"cancelled"}, "category": {"tv"}, "from": {"2026-01-02"}}, combinedTotal, combinedFirst},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			start := time.Now()
			q := url.Values{"limit": {"50"}}
			for k, v := range c.query {
				q[k] = v
			}
			p := e.history(t, q)
			if took := time.Since(start); took > time.Second {
				t.Errorf("query took %v, want under 1s", took)
			}
			if p.Total != c.total {
				t.Errorf("total = %d, want %d", p.Total, c.total)
			}
			if want := min(c.total, 50); len(p.Jobs) != want {
				t.Fatalf("page has %d jobs, want %d", len(p.Jobs), want)
			}
			if c.first != "" && p.Jobs[0].Name != c.first {
				t.Errorf("first = %q, want %q", p.Jobs[0].Name, c.first)
			}
		})
	}

	t.Run("paging walks every row once, newest first", func(t *testing.T) {
		seen := map[string]bool{}
		prev := ""
		for off := 0; off < historyRows; off += 500 {
			p := e.history(t, url.Values{"limit": {"500"}, "offset": {fmt.Sprint(off)}})
			if p.Total != historyRows || p.Offset != off || len(p.Jobs) != 500 {
				t.Fatalf("offset %d: total %d offset %d len %d", off, p.Total, p.Offset, len(p.Jobs))
			}
			for _, j := range p.Jobs {
				if seen[j.ID] {
					t.Fatalf("%s listed twice", j.ID)
				}
				seen[j.ID] = true
				if prev != "" && j.ID >= prev {
					t.Fatalf("%s after %s: not newest first", j.ID, prev)
				}
				prev = j.ID
			}
		}
		if len(seen) != historyRows {
			t.Fatalf("saw %d rows, want %d", len(seen), historyRows)
		}
		if p := e.history(t, url.Values{"offset": {"4990"}, "limit": {"50"}}); len(p.Jobs) != 10 {
			t.Errorf("last page has %d jobs, want 10", len(p.Jobs))
		}
	})

	t.Run("bad input is a 400", func(t *testing.T) {
		for _, q := range []string{"state=queued", "from=yesterday", "to=2026-13-40", "limit=0", "offset=-1"} {
			e.json(t, "GET", "/api/v1/history?"+q, "", 400, nil)
		}
	})

	t.Run("timing", func(t *testing.T) {
		const runs = 20
		start := time.Now()
		for i := 0; i < runs; i++ {
			e.history(t, url.Values{"q": {"release 12"}, "state": {"completed"}, "limit": {"50"}, "offset": {"50"}})
		}
		per := time.Since(start) / runs
		t.Logf("filtered 5,000-row history page: %v per request", per)
		if per > 100*time.Millisecond {
			t.Errorf("a filtered page takes %v, want under 100ms", per)
		}
	})
}

// TestJobLogs fails if the logs endpoint drops the output path, the attempts
// or their captured logs, or serves a log that is not valid UTF-8.
func TestJobLogs(t *testing.T) {
	e := newEnv(t, 0)
	e.api.stageLogs = func(_ context.Context, id string) ([]postproc.AttemptLog, error) {
		a := postproc.Attempt{JobID: id, Stage: "repair", Number: 2, StartedAt: historyBase, Finished: true, FinishedAt: historyBase.Add(time.Second), Error: "boom", ExitCode: 3}
		return []postproc.AttemptLog{{Attempt: a, Log: []byte("par2 says \xff no")}}, nil
	}
	e.json(t, "GET", "/api/v1/jobs/nope/logs", "", 404, nil)
	seedHistory(t, e)
	err := e.st.Tx(context.Background(), func(tx *sql.Tx) error {
		_, err := tx.Exec(`UPDATE jobs SET output_path = '/complete/Release 0001' WHERE id = 'nzo_0001'`)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		JobID      string `json:"job_id"`
		OutputPath string `json:"output_path"`
		Stages     []struct {
			Stage, Error, Log string
			Attempt           int
			ExitCode          int        `json:"exit_code"`
			FinishedAt        *time.Time `json:"finished_at"`
		}
	}
	e.json(t, "GET", "/api/v1/jobs/nzo_0001/logs", "", 200, &got)
	if got.OutputPath != "/complete/Release 0001" || len(got.Stages) != 1 {
		t.Fatalf("got %+v", got)
	}
	s := got.Stages[0]
	if s.Stage != "repair" || s.Attempt != 2 || s.ExitCode != 3 || s.Error != "boom" || s.FinishedAt == nil || s.Log != "par2 says \uFFFD no" {
		t.Errorf("stage = %+v", s)
	}
}
