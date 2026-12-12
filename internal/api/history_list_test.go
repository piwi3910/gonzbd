package api

import (
	"context"
	"database/sql"
	"encoding/csv"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// tr is one recorded state change of a seeded job.
type tr struct {
	from, to string
	at       time.Time
	why      string
}

type seedJob struct {
	id, name, category, state, output string
	bytes                             int64
	updated                           time.Time
	trans                             []tr
}

func (e *env) seed(t *testing.T, js ...seedJob) {
	t.Helper()
	err := e.st.Tx(context.Background(), func(tx *sql.Tx) error {
		for i, j := range js {
			if _, err := tx.Exec(`INSERT INTO jobs(id, name, category, priority, state, bytes, position, output_path, created_at, updated_at)
				VALUES (?, ?, ?, 0, ?, ?, ?, ?, ?, ?)`, j.id, j.name, j.category, j.state, j.bytes, i, j.output,
				j.updated.Format(time.RFC3339Nano), j.updated.Format(time.RFC3339Nano)); err != nil {
				return err
			}
			for _, x := range j.trans {
				if _, err := tx.Exec(`INSERT INTO job_history(job_id, from_state, to_state, explanation, at) VALUES (?, ?, ?, ?, ?)`,
					j.id, x.from, x.to, x.why, x.at.Format(time.RFC3339Nano)); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func (e *env) exec(t *testing.T, q string) {
	t.Helper()
	if err := e.st.Tx(context.Background(), func(tx *sql.Tx) error { _, err := tx.Exec(q); return err }); err != nil {
		t.Fatal(err)
	}
}

var day = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

// done builds the transitions of a completed job: download for dl seconds,
// then post for post seconds (via repair when repaired).
func done(start time.Time, dl, post int, repaired bool) []tr {
	mid := start.Add(time.Duration(dl) * time.Second)
	end := mid.Add(time.Duration(post) * time.Second)
	ts := []tr{{"queued", "downloading", start, ""}, {"downloading", "verifying", mid, ""}}
	if repaired {
		ts = append(ts, tr{"verifying", "repairing", mid.Add(time.Second), ""})
	}
	return append(ts, tr{"verifying", "completed", end, ""})
}

type histRow struct {
	ID, Name, Outcome, State string
	ReportedTo               string `json:"reported_to"`
	OutputPath               string `json:"output_path"`
	Bytes                    int64
	DownloadSeconds          int64 `json:"download_seconds"`
	PostprocessSeconds       int64 `json:"postprocess_seconds"`
	Failure                  *struct {
		Stage, Reason, Code string
		ShortBlocks         int `json:"short_blocks"`
		MissingByServer     []struct {
			Server  string
			Missing int
			Total   int
			Percent float64
		} `json:"missing_by_server"`
	}
}

type histPage struct {
	Total int
	Jobs  []histRow
}

func (e *env) hist(t *testing.T, query string, want int) histPage {
	t.Helper()
	var p histPage
	e.json(t, "GET", "/api/v1/history?"+query, "", want, &p)
	return p
}

func names(p histPage) string {
	var n []string
	for _, j := range p.Jobs {
		n = append(n, j.Name)
	}
	return strings.Join(n, ",")
}

// TestHistoryFilters fails if outcome, date range, sort or the extra row
// fields (durations, output path, failure details, reported client) are wrong.
func TestHistoryFilters(t *testing.T) {
	e := newEnv(t, 0)
	ctx := context.Background()
	e.seed(t,
		seedJob{id: "a", name: "Alpha", category: "tv", state: "completed", bytes: 300, output: "/c/tv/Alpha", updated: day.Add(10 * time.Minute), trans: done(day, 60, 20, false)},
		seedJob{id: "b", name: "bravo", category: "movies", state: "completed", bytes: 100, updated: day.Add(2 * time.Hour), trans: done(day, 90, 30, true)},
		seedJob{id: "c", name: "Charlie", category: "tv", state: "failed", bytes: 200, updated: day.Add(26 * time.Hour), trans: []tr{
			{"queued", "downloading", day, ""}, {"downloading", "verifying", day.Add(time.Minute), ""},
			{"verifying", "repairing", day.Add(2 * time.Minute), ""},
			{"repairing", "failed", day.Add(3 * time.Minute), "not enough repair blocks to rebuild the files"}}},
		seedJob{id: "d", name: "Delta", category: "", state: "cancelled", bytes: 50, updated: day.Add(50 * time.Hour)},
		seedJob{id: "e", name: "Echo", category: "tv", state: "failed", bytes: 10, updated: day.Add(51 * time.Hour), trans: []tr{
			{"queued", "downloading", day, ""}, {"downloading", "failed", day.Add(time.Minute), "12 of 100 articles missing on all servers"}}},
		seedJob{id: "f", name: "Foxtrot", state: "downloading", bytes: 1, updated: day.Add(52 * time.Hour)},
	)
	e.exec(t, `INSERT INTO servers(id, name, host, port, max_conns, created_at, updated_at) VALUES ('s1','Alpha EU','h',563,5,'x','x')`)
	if err := e.jobs.RecordMissing(ctx, "e", 100, map[string]int{"s1": 12, "s2": 5}); err != nil {
		t.Fatal(err)
	}
	e.exec(t, `INSERT INTO job_par2(job_id, has_par2, total_blocks, bad_blocks, recovery_available, updated_at) VALUES ('c',1,100,30,20,'x')`)
	if err := e.jobs.RecordClient(ctx, []string{"c", "a"}, "Sonarr"); err != nil {
		t.Fatal(err)
	}

	// Default: terminal jobs only, newest first.
	if p := e.hist(t, "", 200); p.Total != 5 || names(p) != "Echo,Delta,Charlie,bravo,Alpha" {
		t.Fatalf("default: %d %s", p.Total, names(p))
	}
	// Outcome filters.
	for q, want := range map[string]string{
		"outcome=failed":           "Echo,Charlie",
		"outcome=failed,cancelled": "Echo,Delta,Charlie",
		"outcome=completed":        "bravo,Alpha",
		"outcome=repaired":         "bravo",
		"outcome=cancelled":        "Delta",
		"state=failed":             "Echo,Charlie", // the older name still works
	} {
		if p := e.hist(t, q, 200); names(p) != want {
			t.Errorf("%s = %s, want %s", q, names(p), want)
		}
	}
	// Date range: from is inclusive, to is the end of that day.
	if p := e.hist(t, "from=2026-12-02&to=2026-12-02", 200); names(p) != "Charlie" {
		t.Errorf("one day: %s", names(p))
	}
	if p := e.hist(t, "from=2026-12-01&to=2026-12-01&outcome=completed", 200); names(p) != "bravo,Alpha" {
		t.Errorf("first day completed: %s", names(p))
	}
	// Sort.
	for q, want := range map[string]string{
		"sort=name":      "Alpha,bravo,Charlie,Delta,Echo", // case-insensitive
		"sort=-name":     "Echo,Delta,Charlie,bravo,Alpha",
		"sort=size":      "Echo,Delta,bravo,Charlie,Alpha",
		"sort=-size":     "Alpha,Charlie,bravo,Delta,Echo",
		"sort=finished":  "Alpha,bravo,Charlie,Delta,Echo",
		"sort=-finished": "Echo,Delta,Charlie,bravo,Alpha",
	} {
		if p := e.hist(t, q, 200); names(p) != want {
			t.Errorf("%s = %s, want %s", q, names(p), want)
		}
	}
	for _, bad := range []string{"outcome=done", "sort=took", "outcome=repaired,failed", "from=yesterday"} {
		e.hist(t, bad, 400)
	}

	// Row fields.
	byID := map[string]histRow{}
	for _, j := range e.hist(t, "", 200).Jobs {
		byID[j.ID] = j
	}
	if a := byID["a"]; a.Outcome != "completed" || a.DownloadSeconds != 60 || a.PostprocessSeconds != 20 || a.OutputPath != "/c/tv/Alpha" || a.ReportedTo != "Sonarr" || a.Failure != nil {
		t.Errorf("alpha: %+v", a)
	}
	if b := byID["b"]; b.Outcome != "repaired" || b.State != "completed" {
		t.Errorf("bravo: %+v", b)
	}
	c := byID["c"]
	if c.Failure == nil || c.Failure.Stage != "repair" || c.Failure.Code != "repair_insufficient" ||
		c.Failure.ShortBlocks != 10 || len(c.Failure.MissingByServer) != 0 || c.ReportedTo != "Sonarr" {
		t.Errorf("charlie: %+v %+v", c, c.Failure)
	}
	ec := byID["e"]
	if ec.Failure == nil || ec.Failure.Stage != "download" || ec.Failure.Code != "articles_missing" ||
		len(ec.Failure.MissingByServer) != 2 || ec.Failure.MissingByServer[0].Server != "Alpha EU" || ec.Failure.MissingByServer[0].Missing != 12 || ec.Failure.MissingByServer[0].Percent != 12 {
		t.Errorf("echo: %+v %+v", ec, ec.Failure)
	}
	if d := byID["d"]; d.Failure != nil || d.Outcome != "cancelled" {
		t.Errorf("delta: %+v", d)
	}
}

type summary struct {
	Completed, Failed, Cancelled, Total, Repaired int
	SuccessRate                                   float64 `json:"success_rate"`
	MedianDone                                    int64   `json:"median_done_seconds"`
	MedianDownload                                int64   `json:"median_download_seconds"`
	MedianPost                                    int64   `json:"median_postprocess_seconds"`
	BytesDelivered                                int64   `json:"bytes_delivered"`
	BytesPerDay                                   int64   `json:"bytes_per_day"`
	Previous                                      *struct{ Completed, Failed, Cancelled int }
	Daily                                         []struct {
		Day               string
		Completed, Failed int
	}
}

// TestHistorySummary fails if the counts, success rate, medians, bytes, the
// previous period or the version-keyed cache are wrong.
func TestHistorySummary(t *testing.T) {
	e := newEnv(t, 0)
	d := func(n int) time.Time { return day.AddDate(0, 0, n) }
	e.seed(t,
		seedJob{id: "a", name: "a", state: "completed", bytes: 1000, updated: d(1).Add(-time.Hour + 100*time.Second), trans: done(d(1).Add(-time.Hour), 60, 40, false)},   // 100 s
		seedJob{id: "b", name: "b", state: "completed", bytes: 2000, updated: d(2).Add(-time.Hour + 200*time.Second), trans: done(d(2).Add(-time.Hour), 120, 80, true)},   // 200 s
		seedJob{id: "c", name: "c", state: "completed", bytes: 4000, updated: d(3).Add(-time.Hour + 600*time.Second), trans: done(d(3).Add(-time.Hour), 500, 100, false)}, // 600 s
		seedJob{id: "x", name: "x", state: "failed", bytes: 9, updated: d(3).Add(time.Hour), trans: []tr{{"downloading", "failed", d(3), "x"}}},
		seedJob{id: "y", name: "y", state: "cancelled", bytes: 9, updated: d(4)},
		// The 10 days before the range: one completed, two failed.
		seedJob{id: "p1", name: "p1", state: "completed", bytes: 5, updated: d(-5)},
		seedJob{id: "p2", name: "p2", state: "failed", bytes: 5, updated: d(-6)},
		seedJob{id: "p3", name: "p3", state: "failed", bytes: 5, updated: d(-7)},
	)
	get := func(q string) summary {
		var s summary
		e.json(t, "GET", "/api/v1/history/summary?"+q, "", 200, &s)
		return s
	}
	s := get("from=2026-12-02&to=2026-12-11") // 10 days: 12-02 .. 12-11, the day of 12-01+1.. d(1)=12-02
	if s.Completed != 3 || s.Failed != 1 || s.Cancelled != 1 || s.Total != 5 || s.Repaired != 1 {
		t.Fatalf("counts: %+v", s)
	}
	if s.SuccessRate != 75 {
		t.Errorf("success rate %v", s.SuccessRate)
	}
	if s.MedianDone != 200 || s.MedianDownload != 120 || s.MedianPost != 80 {
		t.Errorf("medians done %d download %d post %d", s.MedianDone, s.MedianDownload, s.MedianPost)
	}
	if s.BytesDelivered != 7000 || s.BytesPerDay != 700 {
		t.Errorf("bytes %d per day %d", s.BytesDelivered, s.BytesPerDay)
	}
	if s.Previous == nil || s.Previous.Completed != 1 || s.Previous.Failed != 2 || s.Previous.Cancelled != 0 {
		t.Errorf("previous: %+v", s.Previous)
	}
	if len(s.Daily) != 3 || s.Daily[0].Day != "2026-12-02" || s.Daily[2].Failed != 1 {
		t.Errorf("daily: %+v", s.Daily)
	}
	if o := get(""); o.Total != 8 || o.Previous != nil || o.BytesPerDay != 0 {
		t.Errorf("unbounded: %+v", o)
	}
	var empty summary
	e.json(t, "GET", "/api/v1/history/summary?from=2020-01-01&to=2020-01-02", "", 200, &empty)
	if empty.Total != 0 || empty.SuccessRate != 0 || empty.MedianDone != 0 {
		t.Errorf("empty range: %+v", empty)
	}
	e.json(t, "GET", "/api/v1/history/summary?from=nope", "", 400, nil)

	// A new finished job changes the version, so the cached answer is not served.
	e.seed(t, seedJob{id: "n", name: "n", state: "failed", bytes: 1, updated: d(5), trans: []tr{{"downloading", "failed", d(5), "x"}}})
	if s2 := get("from=2026-12-02&to=2026-12-11"); s2.Failed != 2 {
		t.Errorf("stale summary: %+v", s2)
	}
}

// historyEnv is an env whose API knows the complete and incomplete folders.
func historyEnv(t *testing.T) (e *env, complete, incomplete string) {
	t.Helper()
	e = newEnv(t, 0)
	complete, incomplete = t.TempDir(), t.TempDir()
	e.mux = http.NewServeMux()
	e.api = New(Options{Jobs: e.jobs, Control: e.ctl, Settings: e.set, CompleteDir: complete, IncompleteDir: incomplete})
	e.api.Routes(e.mux)
	return e, complete, incomplete
}

func (e *env) del(t *testing.T, body string, want int, out any) {
	t.Helper()
	e.json(t, "DELETE", "/api/v1/history", body, want, out)
}

func exists(p string) bool { _, err := os.Lstat(p); return err == nil }

type delResp struct {
	Deleted      int
	FilesRemoved int `json:"files_removed"`
	Failed       []struct{ ID, Error string }
}

// TestHistoryBulkDelete fails if a delete removes files by default, removes
// anything outside what the job owns, leaves rows whose files were refused
// out of the count, touches queued jobs, or accepts an ambiguous request.
func TestHistoryBulkDelete(t *testing.T) {
	e, complete, incomplete := historyEnv(t)
	out := func(n string) string {
		p := filepath.Join(complete, "tv", n)
		if err := os.MkdirAll(p, 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(p, "f.mkv"), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	outside := t.TempDir() // not a managed folder
	if err := os.WriteFile(filepath.Join(outside, "precious"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	inc := filepath.Join(incomplete, "f1")
	if err := os.MkdirAll(inc, 0o750); err != nil {
		t.Fatal(err)
	}
	e.seed(t,
		seedJob{id: "a", name: "a", category: "tv", state: "completed", output: out("a"), updated: day},
		seedJob{id: "b", name: "b", category: "tv", state: "completed", output: out("b"), updated: day.Add(time.Hour)},
		seedJob{id: "f1", name: "f1", category: "tv", state: "failed", updated: day.Add(2 * time.Hour)},
		seedJob{id: "f2", name: "f2", category: "movies", state: "failed", updated: day.Add(3 * time.Hour)},
		seedJob{id: "evil", name: "evil", state: "completed", output: outside, updated: day.Add(4 * time.Hour)},
		seedJob{id: "q", name: "q", state: "queued", updated: day},
	)
	count := func() int { return e.hist(t, "", 200).Total }

	e.del(t, `{}`, 400, nil)
	e.del(t, `{"ids":["a"],"filter":{"outcome":"failed"}}`, 400, nil)
	e.del(t, `{"filter":{}}`, 400, nil)
	e.del(t, `{"filter":{"outcome":"bogus"}}`, 400, nil)
	if count() != 5 {
		t.Fatalf("a refused request deleted rows: %d", count())
	}

	// By ids; files stay by default.
	var r delResp
	e.del(t, `{"ids":["a","q","nope"]}`, 200, &r)
	if r.Deleted != 1 || r.FilesRemoved != 0 || len(r.Failed) != 0 {
		t.Fatalf("by ids: %+v", r)
	}
	if !exists(filepath.Join(complete, "tv", "a")) {
		t.Fatal("output removed although delete_files was not set")
	}
	var q struct{ Total int }
	e.json(t, "GET", "/api/v1/queue", "", 200, &q)
	if q.Total != 1 {
		t.Fatalf("the queued job was deleted: %+v", q)
	}

	// By filter with delete_files: output and the incomplete folder go.
	e.del(t, `{"ids":["b"],"delete_files":true}`, 200, &r)
	if r.Deleted != 1 || r.FilesRemoved != 1 || exists(filepath.Join(complete, "tv", "b")) {
		t.Fatalf("delete b: %+v", r)
	}
	if !exists(filepath.Join(complete, "tv")) {
		t.Fatal("the category folder itself must stay")
	}
	e.del(t, `{"filter":{"outcome":"failed","category":"tv"},"delete_files":true}`, 200, &r)
	if r.Deleted != 1 || r.FilesRemoved != 1 || exists(inc) {
		t.Fatalf("filter delete: %+v", r)
	}
	if p := e.hist(t, "", 200); names(p) != "evil,f2" && names(p) != "f2,evil" {
		t.Fatalf("left: %s", names(p))
	}

	// A recorded output outside the managed folders is refused: the row stays.
	e.del(t, `{"filter":{"outcome":"completed"},"delete_files":true}`, 200, &r)
	if r.Deleted != 0 || len(r.Failed) != 1 || r.Failed[0].ID != "evil" || !exists(filepath.Join(outside, "precious")) {
		t.Fatalf("outside output: %+v", r)
	}
	// Without delete_files the row alone goes and the files stay.
	e.del(t, `{"filter":{"q":"evil"}}`, 200, &r)
	if r.Deleted != 1 || !exists(filepath.Join(outside, "precious")) {
		t.Fatalf("rows only: %+v", r)
	}
	e.del(t, `{"filter":{"outcome":"failed"}}`, 200, &r)
	if r.Deleted != 1 || count() != 0 {
		t.Fatalf("clear failed: %+v left %d", r, count())
	}
}

func (e *env) get(path string) *httptest.ResponseRecorder { return e.do("GET", path, nil, "") }

// TestHistoryExportCSV fails if the export is not valid CSV, loses rows
// across pages, ignores the filter, or lets a cell start with a formula
// character.
func TestHistoryExportCSV(t *testing.T) {
	e := newEnv(t, 0)
	seedHistory(t, e) // 5000 rows: more than one export page
	e.seed(t,
		seedJob{id: "z1", name: `=HYPERLINK("http://x","hi"), "quoted"`, category: "tv", state: "completed", output: "+out", updated: day.AddDate(1, 0, 0)},
		seedJob{id: "z2", name: "-cmd|calc\nsecond line", category: "@c", state: "failed", updated: day.AddDate(1, 0, 1),
			trans: []tr{{"downloading", "failed", day, "a,b \"c\""}}},
	)
	rec := e.get("/api/v1/history/export.csv?sort=-finished")
	if rec.Code != 200 || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/csv") || !strings.Contains(rec.Header().Get("Content-Disposition"), "attachment") {
		t.Fatalf("%d %v", rec.Code, rec.Header())
	}
	rows, err := csv.NewReader(rec.Body).ReadAll()
	if err != nil {
		t.Fatalf("not valid CSV: %v", err)
	}
	if len(rows) != historyRows+2+1 {
		t.Fatalf("%d rows, want %d", len(rows), historyRows+3)
	}
	if strings.Join(rows[0][:4], ",") != "id,name,category,outcome" {
		t.Fatalf("header %v", rows[0])
	}
	z2, z1 := rows[1], rows[2]
	if z2[0] != "z2" || z1[0] != "z1" {
		t.Fatalf("order %v %v", z2[0], z1[0])
	}
	if z1[1] != `'=HYPERLINK("http://x","hi"), "quoted"` || z1[8] != "'+out" {
		t.Errorf("formula cells not neutralised: %q %q", z1[1], z1[8])
	}
	if z2[1] != "'-cmd|calc\nsecond line" || z2[2] != "'@c" || z2[3] != "failed" || z2[9] != "download" || z2[11] != `a,b "c"` {
		t.Errorf("z2: %q", z2)
	}
	seen := map[string]bool{}
	for _, r := range rows[1:] {
		if seen[r[0]] {
			t.Fatalf("duplicate row %s across pages", r[0])
		}
		seen[r[0]] = true
	}

	// The same filters as the list.
	rec = e.get("/api/v1/history/export.csv?" + url.Values{"outcome": {"failed"}, "q": {"Release 00"}}.Encode())
	rows, err = csv.NewReader(rec.Body).ReadAll()
	if err != nil || len(rows) != 20+1 { // Release 0000..0099, one in five failed
		t.Fatalf("filtered export: %d rows, %v", len(rows), err)
	}
	if rec := e.get("/api/v1/history/export.csv?sort=bogus"); rec.Code != 400 {
		t.Fatalf("bad sort: %d", rec.Code)
	}
}
