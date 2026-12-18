package unimported

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/activity"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/store"
)

type notes struct {
	mu sync.Mutex
	ev []activity.Event
}

func (n *notes) Note(_ context.Context, e activity.Event) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.ev = append(n.ev, e)
}

func (n *notes) list() []activity.Event {
	n.mu.Lock()
	defer n.mu.Unlock()
	return append([]activity.Event(nil), n.ev...)
}

type env struct {
	st    *store.Store
	jobs  *job.Repo
	svc   *Service
	notes *notes
	now   time.Time
	root  string
	after time.Duration
}

func newEnv(t *testing.T) *env {
	t.Helper()
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	e := &env{st: st, jobs: job.NewRepo(st), notes: &notes{}, now: time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC),
		root: t.TempDir(), after: 2 * time.Hour}
	e.svc = New(Options{
		Store: st, After: func() time.Duration { return e.after }, Notes: e.notes, Now: func() time.Time { return e.now },
	})
	return e
}

// finished adds a completed job of the category whose output folder exists
// under the test's complete folder and that finished ago before now.
func (e *env) finished(t *testing.T, name, category string, viaAPI bool, ago time.Duration) (job.Job, string) {
	t.Helper()
	ctx := context.Background()
	j, err := e.jobs.Create(ctx, job.NewJob{Name: name, Category: category, Bytes: 8 << 30, NZB: []byte("<nzb/>")})
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(e.root, name)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "movie.mkv"), []byte("data"), 0o600); err != nil {
		t.Fatal(err)
	}
	via := 0
	if viaAPI {
		via = 1
	}
	err = e.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE jobs SET state = 'completed', output_path = ?, via_api = ?, updated_at = ? WHERE id = ?`,
			dir, via, e.now.Add(-ago).UTC().Format(time.RFC3339Nano), j.ID)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return j, dir
}

func (e *env) marked(t *testing.T, id string) bool {
	t.Helper()
	var state string
	err := e.st.Read().QueryRow(`SELECT state FROM job_unimported WHERE job_id = ?`, id).Scan(&state)
	if err == sql.ErrNoRows {
		return false
	}
	if err != nil {
		t.Fatal(err)
	}
	return state == "unimported"
}

func (e *env) seen(category string) {
	e.svc.NoteCategory(context.Background(), category)
}

// Fails if a finished job whose folder is still there past the configured time is not
// marked, if a younger one is marked too early, or if a job whose folder is gone is marked.
func TestUnimportedOutputDetected(t *testing.T) {
	e := newEnv(t)
	e.seen("tv")
	old, _ := e.finished(t, "Old.Show.S01E01", "tv", true, 3*time.Hour)
	young, _ := e.finished(t, "Young.Show.S01E02", "tv", true, 30*time.Minute)
	gone, dir := e.finished(t, "Gone.Show.S01E03", "tv", true, 5*time.Hour)
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	if n := e.svc.Scan(context.Background()); n != 1 {
		t.Fatalf("marked %d jobs, want 1", n)
	}
	if !e.marked(t, old.ID) {
		t.Error("the old job whose folder is still there is not marked")
	}
	if e.marked(t, young.ID) {
		t.Error("a job younger than the time is marked")
	}
	if e.marked(t, gone.ID) {
		t.Error("a job whose folder is gone is marked")
	}
	// The young job is marked once it is old enough.
	e.now = e.now.Add(2 * time.Hour)
	if n := e.svc.Scan(context.Background()); n != 1 || !e.marked(t, young.ID) {
		t.Fatalf("later scan marked %d, young marked %v", n, e.marked(t, young.ID))
	}
	tot, err := e.svc.Totals(context.Background())
	if err != nil || tot.Jobs != 2 || tot.Bytes != 16<<30 {
		t.Fatalf("totals %+v, %v", tot, err)
	}
	// Time 0 is off: nothing new is marked.
	e.after = 0
	late, _ := e.finished(t, "Late.Show.S01E04", "tv", true, 9*time.Hour)
	if n := e.svc.Scan(context.Background()); n != 0 || e.marked(t, late.ID) {
		t.Fatalf("a scan with the time at 0 marked %d jobs", n)
	}
}

// Fails if the mark stays after the folder was moved or deleted, or if a folder that comes
// back is marked again.
func TestUnimportedClearsOnRemove(t *testing.T) {
	e := newEnv(t)
	e.seen("movies")
	j, dir := e.finished(t, "A.Movie.2160p", "movies", true, 4*time.Hour)
	e.svc.Scan(context.Background())
	if !e.marked(t, j.ID) {
		t.Fatal("not marked")
	}
	moved := dir + ".imported"
	if err := os.Rename(dir, moved); err != nil {
		t.Fatal(err)
	}
	e.now = e.now.Add(time.Minute)
	e.svc.Scan(context.Background())
	if e.marked(t, j.ID) {
		t.Fatal("the mark stays after the folder was moved")
	}
	tot, _ := e.svc.Totals(context.Background())
	if tot.Jobs != 0 || tot.Bytes != 0 {
		t.Fatalf("totals %+v after the folder moved", tot)
	}
	// It is not marked again when a folder of that name comes back.
	if err := os.Rename(moved, dir); err != nil {
		t.Fatal(err)
	}
	e.svc.Scan(context.Background())
	if e.marked(t, j.ID) {
		t.Fatal("a job that was cleared is marked again")
	}
}

// Fails if a missing parent folder (an unmounted share) is taken for "the output was imported".
func TestUnimportedUnmountedShareClearsNothing(t *testing.T) {
	e := newEnv(t)
	e.seen("tv")
	j, dir := e.finished(t, "Show.S01E01", "tv", true, 4*time.Hour)
	e.svc.Scan(context.Background())
	if !e.marked(t, j.ID) {
		t.Fatal("not marked")
	}
	away := e.root + ".away"
	if err := os.Rename(e.root, away); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Rename(away, e.root) })
	e.svc.Scan(context.Background())
	if !e.marked(t, j.ID) {
		t.Fatalf("the mark cleared while %s could not be looked at", dir)
	}
}

// Fails if one job is announced twice (a second scan, a restart on the same database) or if
// the entry lacks the name, the category, the size or the path.
func TestUnimportedNotifiesOnce(t *testing.T) {
	e := newEnv(t)
	e.seen("tv")
	j, dir := e.finished(t, "Show.S01E01.BR-DISK", "tv", true, 3*time.Hour)
	e.svc.Scan(context.Background())
	e.now = e.now.Add(time.Hour)
	e.svc.Scan(context.Background())
	// A restart: a new service on the same store.
	again := New(Options{Store: e.st, After: func() time.Duration { return e.after }, Notes: e.notes, Now: func() time.Time { return e.now }})
	again.Scan(context.Background())
	ev := e.notes.list()
	if len(ev) != 1 {
		t.Fatalf("%d entries, want 1: %+v", len(ev), ev)
	}
	got := ev[0]
	if got.Type != "job.not_imported" || got.TargetType != "job" || got.TargetID != j.ID || got.Level != activity.LevelWarn {
		t.Fatalf("event %+v", got)
	}
	for _, want := range []string{j.Name, "tv", "8.0 GB", dir} {
		if !strings.Contains(got.Title+" "+got.Detail, want) {
			t.Errorf("%q is missing %q", got.Title+" "+got.Detail, want)
		}
	}
	for _, bad := range []string{"Sonarr", "Radarr"} {
		if strings.Contains(got.Title+got.Detail, bad) {
			t.Errorf("the text names %s", bad)
		}
	}
}

// Fails if an old job (finished before the notify window) sends a message of its own, which
// would flood the channels on the first scan after an upgrade.
func TestUnimportedOldJobsAreMarkedWithoutNotice(t *testing.T) {
	e := newEnv(t)
	e.seen("tv")
	j, _ := e.finished(t, "Ancient.Show.S01E01", "tv", true, 30*24*time.Hour)
	e.svc.Scan(context.Background())
	if !e.marked(t, j.ID) {
		t.Fatal("an old job whose folder is there is not marked")
	}
	if ev := e.notes.list(); len(ev) != 0 {
		t.Fatalf("%d entries for an old job", len(ev))
	}
}

// Fails if a category no app uses (no key named it within a week), or a job nobody added
// through the API, is ever marked: manual downloads must never warn.
func TestUnimportedSkipsManualCategories(t *testing.T) {
	e := newEnv(t)
	e.seen("tv")
	manual, _ := e.finished(t, "Manual.Download", "software", true, 5*time.Hour)
	byHand, _ := e.finished(t, "Added.By.Hand", "tv", false, 5*time.Hour)
	none, _ := e.finished(t, "No.Category", "", true, 5*time.Hour)
	used, _ := e.finished(t, "Used.Category", "TV", true, 5*time.Hour) // a category is matched in any case
	e.svc.Scan(context.Background())
	for _, j := range []job.Job{manual, byHand, none} {
		if e.marked(t, j.ID) {
			t.Errorf("%s is marked", j.Name)
		}
	}
	if !e.marked(t, used.ID) {
		t.Error("the job in a category an app uses is not marked")
	}
	// A week later nobody named the category any more: it counts as manual again.
	e.now = e.now.Add(ConsumerWindow + time.Hour)
	later, _ := e.finished(t, "Later.Show", "tv", true, 5*time.Hour)
	e.svc.Scan(context.Background())
	if e.marked(t, later.ID) {
		t.Error("a category no key named for a week still has a consumer")
	}
	if ok, err := e.svc.HasConsumer(context.Background(), "tv"); err != nil || ok {
		t.Errorf("HasConsumer after the window = %v, %v", ok, err)
	}
	// The default category and "" say nothing.
	e.seen("*")
	e.seen("")
	var n int
	if err := e.st.Read().QueryRow(`SELECT COUNT(*) FROM category_api_use WHERE category IN ('*', '')`).Scan(&n); err != nil || n != 0 {
		t.Errorf("%d rows for the default category, %v", n, err)
	}
}

// Fails if the scan ever removes, moves or changes anything in the output folder, or if it
// stops at a symlink in the way (it only looks at the path).
func TestUnimportedNeverDeletes(t *testing.T) {
	e := newEnv(t)
	e.seen("tv")
	j, dir := e.finished(t, "Keep.This.S01E01", "tv", true, 6*time.Hour)
	link := filepath.Join(e.root, "link-to-keep")
	if err := os.Symlink(dir, link); err != nil {
		t.Fatal(err)
	}
	linked, _ := e.finished(t, "Other.S01E01", "tv", true, 6*time.Hour)
	if err := e.st.Tx(context.Background(), func(tx *sql.Tx) error {
		_, err := tx.ExecContext(context.Background(), `UPDATE jobs SET output_path = ? WHERE id = ?`, link, linked.ID)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, e.root)
	for range 3 {
		e.now = e.now.Add(15 * time.Minute)
		e.svc.Scan(context.Background())
	}
	if !e.marked(t, j.ID) || !e.marked(t, linked.ID) {
		t.Fatal("not marked")
	}
	if after := snapshot(t, e.root); after != before {
		t.Fatalf("the output changed:\nbefore %s\nafter  %s", before, after)
	}
	if b, err := os.ReadFile(filepath.Join(dir, "movie.mkv")); err != nil || string(b) != "data" { //nolint:gosec // a path inside the test's own folder
		t.Fatalf("the file changed: %q, %v", b, err)
	}
}

// snapshot lists every path below root with its size and mode, and where a symlink points.
func snapshot(t *testing.T, root string) string {
	t.Helper()
	var b strings.Builder
	err := filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		b.WriteString(p + " " + info.Mode().String() + " " + time.Duration(info.Size()).String())
		if info.Mode()&os.ModeSymlink != 0 {
			to, _ := os.Readlink(p)
			b.WriteString(" -> " + to)
		}
		b.WriteString("\n")
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// Fails if the history filter and flag stop following the mark.
func TestUnimportedHistoryFilter(t *testing.T) {
	e := newEnv(t)
	e.seen("tv")
	j, _ := e.finished(t, "Show.S01E01", "tv", true, 3*time.Hour)
	other, _ := e.finished(t, "Show.S01E02", "tv", false, 3*time.Hour)
	e.svc.Scan(context.Background())
	got, total, err := e.jobs.ListHistory(context.Background(), job.HistoryFilter{Unimported: true})
	if err != nil || total != 1 || got[0].ID != j.ID {
		t.Fatalf("filter returned %d, %v, %v", total, got, err)
	}
	det, err := e.jobs.HistoryDetails(context.Background(), map[string]job.State{j.ID: job.Completed, other.ID: job.Completed})
	if err != nil {
		t.Fatal(err)
	}
	if !det[j.ID].NotImported || det[other.ID].NotImported {
		t.Fatalf("details %+v", det)
	}
}
