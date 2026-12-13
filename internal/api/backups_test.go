package api

import (
	"context"
	"database/sql"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/apikeys"
	"github.com/piwi3910/gonzbd/internal/backup"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/servers"
)

type backupItem struct {
	Name          string    `json:"name"`
	Kind          string    `json:"kind"`
	Size          int64     `json:"size"`
	CreatedAt     time.Time `json:"created_at"`
	SchemaVersion int       `json:"schema_version"`
}

// TestRestoreDryRunAndApply: GONZBD-137. The backup list, download and
// delete work on validated names; a dry run compares the backup with the live
// state and changes nothing; the apply pauses downloads, backs up the current
// state, replaces the database while the app keeps running, re-checks the
// queue and resumes.
// Fails if a name can reach outside the backup folder, the dry run changes
// state, the apply does not make the backup first or keep the live handle
// working, the pause/resume hooks run in the wrong order or not at all, or a
// bad archive gets as far as pausing downloads.
func TestRestoreDryRunAndApply(t *testing.T) {
	ctx := context.Background()
	var events []string
	var svc *backup.Service
	e, _, _ := newPanesEnv(t, func(o *Options) {})
	dir := filepath.Join(t.TempDir(), "backups")
	svc, err := backup.NewService(backup.ServiceOptions{
		Store: e.st, Dir: dir, AppVersion: "v0.8.4", TempDir: t.TempDir(),
		BeforeRestore: func(context.Context) (func(context.Context) (backup.RestoreOutcome, error), error) {
			events = append(events, "pause")
			return func(context.Context) (backup.RestoreOutcome, error) {
				events = append(events, "recheck+resume")
				return backup.RestoreOutcome{WasPaused: false, Resumed: true, Requeued: 2}, nil
			}, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	e.api.backups = svc

	// State to go back to: one server, one category, one key, no history.
	srvRepo := servers.NewRepo(e.st)
	if _, err := srvRepo.Create(ctx, servers.Server{Name: "Alpha", Host: "news.alpha.example", Port: 563, TLS: true, Username: "u", Password: "p", MaxConns: 10, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	e.json(t, "PUT", "/api/v1/categories/tv", `{"dir":"tv","priority":0}`, 200, nil)
	if err := apikeys.NewRepo(e.st).Set(ctx, apikeys.ScopeMain, "fake-main-key-before-0000"); err != nil {
		t.Fatal(err)
	}
	// A login session must survive the restore.
	if err := e.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO auth_sessions(token_hash, csrf_token, created_at, last_seen, expires_at) VALUES ('h','c','2026-01-01','2026-01-01','2999-01-01')`)
		return err
	}); err != nil {
		t.Fatal(err)
	}

	var made backupItem
	e.json(t, "POST", "/api/v1/backups", `{"include_secrets":true,"passphrase":"fake passphrase 1"}`, 201, &made)
	if made.Kind != "manual" || made.Size <= 0 || made.SchemaVersion == 0 || !backup.ValidName(made.Name) {
		t.Fatalf("created %+v", made)
	}
	if fi, err := os.Stat(filepath.Join(dir, made.Name)); err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("backup file %v %v: it holds secrets and must be 0600", fi, err)
	}

	// The state moves on: a second server, changed and extra categories, a
	// new key, and finished jobs in the history.
	if _, err := srvRepo.Create(ctx, servers.Server{Name: "Delta", Host: "news.delta.example", Port: 563, Username: "u", Password: "p", MaxConns: 5, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	e.json(t, "PUT", "/api/v1/categories/tv", `{"dir":"tv-new","priority":2}`, 200, nil)
	e.json(t, "PUT", "/api/v1/categories/movies", `{"dir":"movies"}`, 200, nil)
	if err := apikeys.NewRepo(e.st).Set(ctx, apikeys.ScopeMain, "fake-main-key-after-0000"); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"a", "b"} {
		j, err := e.jobs.Create(ctx, job.NewJob{Name: n, NZB: []byte(sampleNZB)})
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range []job.State{job.Queued, job.Downloading, job.Verifying, job.Finalizing, job.Completed} {
			if err := e.jobs.Transition(ctx, j.ID, s, ""); err != nil {
				t.Fatal(err)
			}
		}
	}

	// ---- the list ----
	var list struct{ Backups []backupItem }
	e.json(t, "GET", "/api/v1/backups", "", 200, &list)
	if len(list.Backups) != 1 || list.Backups[0].Name != made.Name {
		t.Fatalf("list = %+v", list)
	}

	// ---- the dry run: the comparison the dialog shows, nothing changes ----
	var pv struct {
		Name            string
		Kind            string
		AppVersion      string `json:"app_version"`
		ContainsSecrets bool   `json:"contains_secrets"`
		Secrets         string `json:"secrets"`
		Comparison      struct {
			Servers struct {
				Backup, Now int
				OnlyNow     []string `json:"only_now"`
				OnlyBackup  []string `json:"only_backup"`
			}
			Categories struct{ Backup, Now, Changed int }
			APIKeys    struct{ Backup, Now, Changed int } `json:"api_keys"`
			History    struct{ Backup, Now int }
		}
		PauseSecondsEstimate int      `json:"pause_seconds_estimate"`
		Warnings             []string `json:"warnings"`
	}
	e.json(t, "POST", "/api/v1/backups/"+made.Name+"/restore", `{"dry_run":true}`, 200, &pv)
	c := pv.Comparison
	if pv.Name != made.Name || pv.Kind != "manual" || pv.AppVersion != "v0.8.4" || pv.ContainsSecrets || pv.Secrets != "encrypted" || pv.PauseSecondsEstimate <= 0 || len(pv.Warnings) == 0 ||
		c.Servers.Backup != 1 || c.Servers.Now != 2 || strings.Join(c.Servers.OnlyNow, ",") != "Delta" || len(c.Servers.OnlyBackup) != 0 ||
		c.Categories.Backup != 1 || c.Categories.Now != 2 || c.Categories.Changed != 1 ||
		c.APIKeys.Backup != 1 || c.APIKeys.Now != 1 || c.APIKeys.Changed != 1 ||
		c.History.Backup != 0 || c.History.Now != 2 {
		t.Fatalf("dry run = %+v", pv)
	}
	if len(events) != 0 {
		t.Fatalf("a dry run touched the app: %v", events)
	}
	e.json(t, "GET", "/api/v1/backups", "", 200, &list)
	if len(list.Backups) != 1 {
		t.Fatalf("a dry run made a backup: %+v", list)
	}
	if got, _ := srvRepo.List(ctx); len(got) != 2 {
		t.Fatalf("a dry run changed the servers: %d", len(got))
	}

	// ---- names ----
	for _, bad := range []string{"..%2F..%2Fetc%2Fpasswd", "x.tar.gz", "backup-20200101T000000Z.tar.gz%00", "..", "backup-20200101T000000Z.tar.gz%2F..%2Fx", "backup-1.tar.gz"} {
		for _, m := range []string{"GET", "DELETE"} {
			if rec := e.do(m, "/api/v1/backups/"+bad, nil, ""); rec.Code < 300 { // 4xx, or the mux redirecting a path it cleans
				t.Errorf("%s %s = %d, want a refusal", m, bad, rec.Code)
			}
		}
		if rec := e.do("POST", "/api/v1/backups/"+bad+"/restore", strings.NewReader(`{"dry_run":true}`), "application/json"); rec.Code == http.StatusOK {
			t.Errorf("restore of %s = %d, want a refusal", bad, rec.Code)
		}
	}
	e.json(t, "GET", "/api/v1/backups/..%2Fapi.db", "", 400, nil)
	e.json(t, "GET", "/api/v1/backups/backup-20200101T000000Z.tar.gz", "", 404, nil)
	e.json(t, "POST", "/api/v1/backups/backup-20200101T000000Z.tar.gz/restore", `{"dry_run":true}`, 404, nil)
	// A file with a valid name that is not a backup is neither listed nor restorable.
	junk := "backup-20200101T000000Z.tar.gz"
	if err := os.WriteFile(filepath.Join(dir, junk), []byte("not an archive"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	e.json(t, "GET", "/api/v1/backups", "", 200, &list)
	if len(list.Backups) != 1 {
		t.Fatalf("junk listed: %+v", list)
	}
	e.json(t, "POST", "/api/v1/backups/"+junk+"/restore", `{"dry_run":true}`, 422, nil)
	e.json(t, "POST", "/api/v1/backups/"+junk+"/restore", `{"dry_run":false}`, 422, nil)
	if len(events) != 0 {
		t.Fatalf("a bad archive paused downloads: %v", events)
	}

	// ---- the download ----
	rec := e.do("GET", "/api/v1/backups/"+made.Name, nil, "")
	if rec.Code != 200 || rec.Header().Get("X-Gonzbd-Backup-Contains-Secrets") != "false" || rec.Header().Get("X-Gonzbd-Backup-Secrets") != "encrypted" || rec.Header().Get("Cache-Control") != "no-store" ||
		!strings.Contains(rec.Header().Get("Content-Disposition"), made.Name) || rec.Body.Len() != int(made.Size) {
		t.Fatalf("download: %d %v (%d bytes, want %d)", rec.Code, rec.Header(), rec.Body.Len(), made.Size)
	}

	// ---- the apply ----
	var res struct {
		Restored       bool
		Name           string
		PreviousBackup string `json:"previous_backup"`
		WasPaused      bool   `json:"was_paused"`
		Resumed        bool
		Requeued       int
	}
	e.json(t, "POST", "/api/v1/backups/"+made.Name+"/restore", `{"dry_run":false,"passphrase":"fake passphrase 1"}`, 200, &res)
	if !res.Restored || res.Name != made.Name || !res.Resumed || res.WasPaused || res.Requeued != 2 || !backup.ValidName(res.PreviousBackup) {
		t.Fatalf("restore = %+v", res)
	}
	if strings.Join(events, ",") != "pause,recheck+resume" {
		t.Fatalf("events = %v", events)
	}
	// The state is the backup's, through the live handle (reads and writes).
	if got, _ := srvRepo.List(ctx); len(got) != 1 || got[0].Name != "Alpha" {
		t.Fatalf("servers after restore: %+v", got)
	}
	var tv struct {
		Dir      string
		Priority int
	}
	e.json(t, "GET", "/api/v1/categories/tv", "", 200, &tv)
	if tv.Dir != "tv" || tv.Priority != 0 {
		t.Fatalf("tv = %+v", tv)
	}
	e.json(t, "GET", "/api/v1/categories/movies", "", 404, nil)
	if k, _ := apikeys.NewRepo(e.st).Get(ctx, apikeys.ScopeMain); k != "fake-main-key-before-0000" {
		t.Fatalf("main key = %q", k)
	}
	if n, _ := e.jobs.Count(ctx, job.ListFilter{}); n != 0 {
		t.Fatalf("%d jobs after the restore, the backup had none", n)
	}
	var sessions int
	if err := e.st.Read().QueryRow(`SELECT COUNT(*) FROM auth_sessions WHERE token_hash = 'h'`).Scan(&sessions); err != nil || sessions != 1 {
		t.Fatalf("the login session was dropped by the restore (%d, %v)", sessions, err)
	}
	if _, err := e.jobs.Create(ctx, job.NewJob{Name: "after", NZB: []byte(sampleNZB)}); err != nil {
		t.Fatalf("the store is not writable after the restore: %v", err)
	}
	if _, err := srvRepo.Create(ctx, servers.Server{Name: "Echo", Host: "news.echo.example", Port: 563, Username: "u", Password: "p", MaxConns: 5, Enabled: true}); err != nil {
		t.Fatalf("write after restore: %v", err)
	}

	// The state before the restore was saved first and can be restored too.
	e.json(t, "GET", "/api/v1/backups", "", 200, &list)
	var prev *backupItem
	for i := range list.Backups {
		if list.Backups[i].Name == res.PreviousBackup {
			prev = &list.Backups[i]
		}
	}
	if prev == nil || prev.Kind != "before_restore" {
		t.Fatalf("no before_restore backup in %+v", list)
	}
	events = nil
	e.json(t, "POST", "/api/v1/backups/"+prev.Name+"/restore", `{"dry_run":false}`, 200, &res)
	if got, _ := srvRepo.List(ctx); len(got) != 2 || got[1].Name != "Delta" && got[0].Name != "Delta" {
		t.Fatalf("restoring the state before the restore: %+v", got)
	}
	if n, _ := e.jobs.Count(ctx, job.ListFilter{}); n != 2 {
		t.Fatalf("jobs = %d, want the 2 finished ones back", n)
	}

	// ---- a failing hook stops the restore before anything changes ----
	svc2, _ := backup.NewService(backup.ServiceOptions{
		Store: e.st, Dir: dir, TempDir: t.TempDir(),
		BeforeRestore: func(context.Context) (func(context.Context) (backup.RestoreOutcome, error), error) {
			return nil, context.DeadlineExceeded
		},
	})
	e.api.backups = svc2
	e.json(t, "POST", "/api/v1/backups/"+made.Name+"/restore", `{"dry_run":false}`, 422, nil)
	if got, _ := srvRepo.List(ctx); len(got) != 2 {
		t.Fatalf("a failed pause still restored: %d servers", len(got))
	}
	e.api.backups = svc

	// ---- delete ----
	var del struct{ Deleted string }
	e.json(t, "DELETE", "/api/v1/backups/"+made.Name, "", 200, &del)
	e.json(t, "DELETE", "/api/v1/backups/"+made.Name, "", 404, nil)
	if _, err := os.Stat(filepath.Join(dir, made.Name)); !os.IsNotExist(err) {
		t.Fatalf("not deleted: %v", err)
	}
}

// TestBackupSettings covers the automatic backup setting and the nightly
// backup: one a day at the time, made up when missed, pruned after keep_days,
// and only nightly ones pruned.
func TestBackupSettings(t *testing.T) {
	ctx := context.Background()
	e, _, _ := newPanesEnv(t, nil)
	dir := filepath.Join(t.TempDir(), "backups")
	now := time.Date(2026, 12, 12, 11, 0, 0, 0, time.Local)
	svc, err := backup.NewService(backup.ServiceOptions{Store: e.st, Dir: dir, TempDir: t.TempDir(), Now: func() time.Time { return now }})
	if err != nil {
		t.Fatal(err)
	}
	e.api.backups = svc
	var b struct {
		NightlyAt string `json:"nightly_at"`
		KeepDays  int    `json:"keep_days"`
		Folder    string
	}
	e.json(t, "GET", "/api/v1/settings/backup", "", 200, &b)
	if b.NightlyAt != "" || b.KeepDays != 14 || b.Folder != dir {
		t.Fatalf("defaults: %+v", b)
	}
	e.json(t, "PUT", "/api/v1/settings/backup", `{"nightly_at":"12:00","keep_days":3}`, 200, &b)
	if b.NightlyAt != "12:00" || b.KeepDays != 3 {
		t.Fatalf("stored: %+v", b)
	}
	for _, body := range []string{`{"nightly_at":"25:00"}`, `{"nightly_at":"noon"}`, `{"keep_days":0}`, `{"keep_days":4000}`, `{"x":1}`} {
		e.json(t, "PUT", "/api/v1/settings/backup", body, 400, nil)
	}
	sched := func(ctx context.Context) (string, int, error) {
		s, err := e.set.BackupSchedule(ctx)
		return s.NightlyAt, s.KeepDays, err
	}
	nightly := func() int {
		items, _ := svc.List()
		n := 0
		for _, it := range items {
			if it.Kind == backup.KindNightly {
				n++
			}
		}
		return n
	}
	svc.NightlyOnce(ctx, sched) // 11:00, before the time: nothing
	if nightly() != 0 {
		t.Fatal("a nightly backup before its time")
	}
	now = now.Add(2 * time.Hour) // 13:00: the time passed
	svc.NightlyOnce(ctx, sched)
	svc.NightlyOnce(ctx, sched)
	if nightly() != 1 {
		t.Fatalf("%d nightly backups after two checks on one day, want 1", nightly())
	}
	// Old nightly ones go, manual ones stay.
	old := now
	now = now.Add(-10 * 24 * time.Hour)
	if _, err := svc.Create(ctx, backup.KindNightly); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Create(ctx, backup.KindManual); err != nil {
		t.Fatal(err)
	}
	now = old.Add(24 * time.Hour)
	svc.NightlyOnce(ctx, sched)
	items, _ := svc.List()
	kinds := map[backup.Kind]int{}
	for _, it := range items {
		kinds[it.Kind]++
	}
	if kinds[backup.KindManual] != 1 || kinds[backup.KindNightly] != 2 {
		t.Fatalf("kinds after pruning = %v, want the 10 day old nightly gone, the manual kept, today's and yesterday's nightly kept", kinds)
	}
	e.json(t, "PUT", "/api/v1/settings/backup", `{"nightly_at":""}`, 200, &b)
	if b.NightlyAt != "" {
		t.Fatalf("turn off: %+v", b)
	}
}
