package api

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/activity"
	"github.com/piwi3910/gonzbd/internal/audit"
	"github.com/piwi3910/gonzbd/internal/retention"
)

// archiveEnv is an API with the activity log and the audit log wired, the
// way the app wires them, and a job.Repo observer that records job events.
type archiveEnv struct {
	*env
	act        *activity.Service
	au         *audit.Log
	incomplete string
}

func newArchiveEnv(t *testing.T) *archiveEnv {
	t.Helper()
	e := newEnv(t, 0)
	a := &archiveEnv{env: e, act: activity.New(e.st), au: audit.New(e.st), incomplete: t.TempDir()}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go func() { _ = a.act.Run(ctx) }()
	e.jobs.OnChange(a.act.ObserveJob)
	e.api = New(Options{Jobs: e.jobs, Control: e.ctl, Settings: e.set, Store: e.st, Activity: a.act, IncompleteDir: a.incomplete})
	e.mux = http.NewServeMux()
	e.api.Routes(e.mux)
	return a
}

type bulkOut struct {
	OK, Failed int
	Results    []struct {
		ID, Reason string
		OK         bool
	}
}

// waitEvents polls the activity log until it holds n entries of the type.
func (a *archiveEnv) events(t *testing.T, typ string, n int) []activity.Event {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for {
		pg, err := a.act.List(context.Background(), activity.Filter{Type: typ})
		if err != nil {
			t.Fatal(err)
		}
		if len(pg.Events) >= n || time.Now().After(deadline) {
			return pg.Events
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// TestMarkCompleted: marking a failed job completed by hand changes its state,
// is audited and recorded in the activity log, leaves its files and recorded
// output alone, reports the job folder as its output when it published
// nothing, fires no job.completed and refuses jobs that did not fail.
// Fails if: a job other than a failed one changes, the state stays failed, the
// audit or activity entry is missing, job.completed is emitted, the job folder
// is moved or removed, or the failure is still shown.
func TestMarkCompleted(t *testing.T) {
	a := newArchiveEnv(t)
	published := filepath.Join(t.TempDir(), "Published.Release")
	if err := os.MkdirAll(published, 0o700); err != nil {
		t.Fatal(err)
	}
	root, err := filepath.EvalSymlinks(a.incomplete) // JobDir reports the resolved path
	if err != nil {
		t.Fatal(err)
	}
	folder := filepath.Join(root, "f1")
	if err := os.MkdirAll(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "part.rar"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	fail := func(id, name, out string) seedJob {
		return seedJob{id: id, name: name, state: "failed", output: out, updated: day, trans: []tr{
			{"queued", "downloading", day, ""}, {"downloading", "failed", day.Add(time.Minute), "12 of 100 articles missing on all servers"}}}
	}
	a.seed(t, fail("f1", "Failed.One", ""), fail("f2", "Failed.Two", published),
		seedJob{id: "c1", name: "Done", state: "completed", updated: day, trans: done(day, 60, 20, false)})
	a.exec(t, `UPDATE jobs SET failure_code = 'articles_missing'`)

	var out bulkOut
	a.json(t, "POST", "/api/v1/jobs/bulk", `{"ids":["f1","f2","c1","nope"],"action":"mark_completed"}`, 200, &out)
	if out.OK != 2 || out.Failed != 2 {
		t.Fatalf("bulk = %+v", out)
	}
	for _, r := range out.Results {
		switch r.ID {
		case "c1":
			if r.OK || r.Reason != "invalid_state" {
				t.Errorf("a completed job was accepted: %+v", r)
			}
		case "nope":
			if r.OK || r.Reason != "not_found" {
				t.Errorf("an unknown job was accepted: %+v", r)
			}
		}
	}
	p := a.hist(t, "outcome=completed", 200)
	if names(p) != "Failed.One,Failed.Two,Done" && names(p) != "Failed.Two,Failed.One,Done" {
		t.Fatalf("completed = %q", names(p))
	}
	if p := a.hist(t, "outcome=failed", 200); len(p.Jobs) != 0 {
		t.Fatalf("still failed: %q", names(p))
	}
	for _, r := range a.hist(t, "outcome=completed", 200).Jobs {
		switch r.ID {
		case "f1":
			if r.OutputPath != folder || r.Failure != nil {
				t.Errorf("f1: output %q failure %+v, want the job folder and no failure", r.OutputPath, r.Failure)
			}
		case "f2":
			if r.OutputPath != published {
				t.Errorf("f2 output = %q, want the published path %q", r.OutputPath, published)
			}
		}
	}
	for _, p := range []string{filepath.Join(folder, "part.rar"), published} {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("marking moved or removed %s: %v", p, err)
		}
	}
	var row struct{ OutputPath string }
	if err := a.st.Read().QueryRow(`SELECT output_path FROM jobs WHERE id = 'f1'`).Scan(&row.OutputPath); err != nil || row.OutputPath != "" {
		t.Errorf("the recorded output of f1 was rewritten: %q %v", row.OutputPath, err)
	}

	es, err := a.au.Recent(context.Background(), 10)
	if err != nil || len(es) != 2 {
		t.Fatalf("audit = %+v %v", es, err)
	}
	for _, e := range es {
		if e.Action != "job.mark_completed" || e.TargetType != "job" || (e.TargetID != "f1" && e.TargetID != "f2") || e.Actor == "" {
			t.Errorf("audit entry = %+v", e)
		}
	}
	if evs := a.events(t, "job.marked_completed", 1); len(evs) != 1 || !strings.Contains(evs[0].Title, "2 failed jobs marked completed") {
		t.Fatalf("activity = %+v", evs)
	}
	// No download completion happened: nothing says job.completed.
	time.Sleep(100 * time.Millisecond)
	if evs := a.events(t, "job.completed", 0); len(evs) != 0 {
		t.Fatalf("a mark by hand fired job.completed: %+v", evs)
	}
	a.json(t, "POST", "/api/v1/jobs/bulk", `{"ids":["f1"],"action":"mark_completed"}`, 200, &out)
	if out.OK != 0 || out.Results[0].Reason != "invalid_state" {
		t.Fatalf("marking twice = %+v", out)
	}
}

// TestHistoryArchive: jobs older than the archive age move to the archive,
// which the history list leaves out and archived=true shows, searchable and
// filterable; deleting from the archive works; a retry brings a job back.
// Fails if: archiving is on by default, a young job moves, the history still
// lists an archived job, the archive search or outcome filter is ignored, the
// archive cannot be deleted from, a bad value is accepted, or the summary and
// export disagree with the list.
func TestHistoryArchive(t *testing.T) {
	a := newArchiveEnv(t)
	now := time.Now().UTC()
	old, young := now.AddDate(0, 0, -40), now.AddDate(0, 0, -2)
	a.seed(t,
		seedJob{id: "o1", name: "Old.Show.S01", category: "tv", state: "completed", updated: old, trans: done(old, 60, 20, false)},
		seedJob{id: "o2", name: "Old.Film", category: "movies", state: "failed", updated: old.Add(time.Hour), trans: []tr{
			{"queued", "downloading", old, ""}, {"downloading", "failed", old, "extract failed: boom"}}},
		seedJob{id: "o3", name: "Old.Show.S02", category: "tv", state: "completed", updated: old.Add(2 * time.Hour), trans: done(old, 60, 20, false)},
		seedJob{id: "y1", name: "Young.Show", category: "tv", state: "completed", updated: young, trans: done(young, 60, 20, false)},
	)
	if got := a.hist(t, "archived=all", 200); len(got.Jobs) != 4 {
		t.Fatalf("all = %d", len(got.Jobs))
	}
	var rd retentionDTO
	a.json(t, "GET", "/api/v1/history/retention", "", 200, &rd)
	if rd.ArchiveDays == nil || *rd.ArchiveDays != 0 {
		t.Fatalf("archiving must be off by default: %+v", rd)
	}
	if rd.KeepDeleted == nil || !*rd.KeepDeleted {
		t.Fatalf("keeping deleted jobs in the archive must be on by default: %+v", rd)
	}
	a.json(t, "PUT", "/api/v1/history/retention", `{"history_retention_days":0,"history_retention_count":0,"history_keep_deleted":false}`, 200, &rd)
	if rd.KeepDeleted == nil || *rd.KeepDeleted {
		t.Fatalf("switch off = %+v", rd)
	}
	a.json(t, "PUT", "/api/v1/history/retention", `{"history_retention_days":0,"history_retention_count":0}`, 200, &rd)
	if rd.KeepDeleted == nil || *rd.KeepDeleted {
		t.Fatalf("an absent value changed the switch: %+v", rd)
	}
	a.json(t, "PUT", "/api/v1/history/retention", `{"history_retention_days":0,"history_retention_count":0,"history_keep_deleted":true}`, 200, &rd)
	if a.prune(t); a.archivedCount(t) != 0 {
		t.Fatal("jobs were archived with the age unset")
	}
	a.json(t, "PUT", "/api/v1/history/retention", `{"history_retention_days":0,"history_retention_count":0,"history_archive_days":30}`, 200, &rd)
	if rd.ArchiveDays == nil || *rd.ArchiveDays != 30 {
		t.Fatalf("retention = %+v", rd)
	}
	a.json(t, "PUT", "/api/v1/history/retention", `{"history_retention_days":0,"history_retention_count":0,"history_archive_days":-1}`, 400, nil)
	if a.prune(t); a.archivedCount(t) != 3 {
		t.Fatalf("archived %d jobs, want the 3 older than 30 days", a.archivedCount(t))
	}

	if p := a.hist(t, "", 200); names(p) != "Young.Show" || p.Total != 1 {
		t.Fatalf("history = %q (%d)", names(p), p.Total)
	}
	arch := a.hist(t, "archived=true", 200)
	if arch.Total != 3 {
		t.Fatalf("archive = %q", names(arch))
	}
	for q, want := range map[string]string{
		"archived=true&q=S0":              "Old.Show.S02,Old.Show.S01",
		"archived=true&q=film":            "Old.Film",
		"archived=true&outcome=failed":    "Old.Film",
		"archived=true&category=tv":       "Old.Show.S02,Old.Show.S01",
		"archived=true&q=young":           "",
		"archived=true&sort=name&limit=2": "Old.Film,Old.Show.S01",
	} {
		if p := a.hist(t, q, 200); names(p) != want {
			t.Errorf("%s = %q, want %q", q, names(p), want)
		}
	}
	if p := a.hist(t, "archived=all", 200); p.Total != 4 {
		t.Fatalf("all = %d", p.Total)
	}
	a.hist(t, "archived=maybe", 400)
	for _, r := range a.hist(t, "archived=true", 200).Jobs {
		if !strings.HasPrefix(r.Name, "Old") {
			t.Errorf("unexpected archive row %+v", r)
		}
	}

	var sum struct{ Total int }
	a.json(t, "GET", "/api/v1/history/summary", "", 200, &sum)
	if sum.Total != 1 {
		t.Errorf("summary of the history = %d", sum.Total)
	}
	a.json(t, "GET", "/api/v1/history/summary?archived=true", "", 200, &sum)
	if sum.Total != 3 {
		t.Errorf("summary of the archive = %d", sum.Total)
	}
	if body := a.get("/api/v1/history/export.csv?archived=true").Body.String(); !strings.Contains(body, "Old.Film") || strings.Contains(body, "Young.Show") {
		t.Errorf("export of the archive:\n%s", body)
	}

	// Deleting from the archive, by id and by filter; the history is untouched.
	var del historyDeleteResponse
	a.del(t, `{"ids":["o1"]}`, 200, &del)
	if del.Deleted != 1 {
		t.Fatalf("delete by id = %+v", del)
	}
	a.del(t, `{"filter":{"q":"Film","archived":"true"}}`, 200, &del)
	if del.Deleted != 1 {
		t.Fatalf("delete by filter = %+v", del)
	}
	a.del(t, `{"filter":{"q":"Show","archived":"true"}}`, 200, &del)
	if del.Deleted != 1 { // Old.Show.S02; Young.Show is not archived
		t.Fatalf("delete by filter = %+v", del)
	}
	if p := a.hist(t, "archived=all", 200); names(p) != "Young.Show" {
		t.Fatalf("after deleting the archive: %q", names(p))
	}

	// Archiving by hand and back, and a retry leaves the archive.
	var out bulkOut
	a.json(t, "POST", "/api/v1/jobs/bulk", `{"ids":["y1"],"action":"archive"}`, 200, &out)
	if out.OK != 1 || a.hist(t, "archived=true", 200).Total != 1 {
		t.Fatalf("archive by hand: %+v", out)
	}
	a.json(t, "POST", "/api/v1/jobs/bulk", `{"ids":["y1"],"action":"unarchive"}`, 200, &out)
	if a.hist(t, "", 200).Total != 1 {
		t.Fatal("unarchive did not return the job to the history")
	}
	a.seed(t, seedJob{id: "r1", name: "Retry.Me", state: "failed", updated: old, trans: []tr{{"downloading", "failed", old, "boom"}}})
	a.json(t, "POST", "/api/v1/jobs/bulk", `{"ids":["r1"],"action":"archive"}`, 200, &out)
	a.json(t, "POST", "/api/v1/jobs/bulk", `{"ids":["r1"],"action":"retry"}`, 200, &out)
	if out.OK != 1 || a.hist(t, "archived=true", 200).Total != 0 {
		t.Fatalf("a retried job stayed in the archive: %+v", out)
	}
	// A job in the queue cannot be archived.
	a.json(t, "POST", "/api/v1/jobs/bulk", `{"ids":["r1"],"action":"archive"}`, 200, &out)
	if out.OK != 0 || out.Results[0].Reason != "invalid_state" {
		t.Fatalf("archiving a queued job = %+v", out)
	}
}

// prune runs the retention pruner once, as the app does every hour; it
// archives first, then removes by the retention limits (none are set here).
func (a *archiveEnv) prune(t *testing.T) {
	t.Helper()
	p := &retention.Pruner{Jobs: a.jobs, Settings: a.set}
	if _, err := p.PruneOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func (a *archiveEnv) archivedCount(t *testing.T) int {
	t.Helper()
	var n int
	if err := a.st.Read().QueryRow(`SELECT COUNT(*) FROM jobs WHERE archived_at != ''`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}
