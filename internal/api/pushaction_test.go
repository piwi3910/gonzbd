package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/activity"
	"github.com/piwi3910/gonzbd/internal/auth"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/notify"
)

type pushActionEnv struct {
	*env
	svc       *auth.Service
	act       *activity.Service
	now       time.Time
	admin     int64
	pushedSub string
}

func newPushActionEnv(t *testing.T) *pushActionEnv {
	t.Helper()
	e := newEnv(t, 0)
	p := &pushActionEnv{env: e, now: time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC)}
	p.svc = auth.New(e.st, auth.Options{Now: func() time.Time { return p.now }})
	p.act = activity.New(e.st)
	e.api = New(Options{Jobs: e.jobs, Control: e.ctl, Settings: e.set, Store: e.st, Activity: p.act, PushActions: p.svc})
	e.mux = http.NewServeMux()
	e.api.Routes(e.mux)
	for name, role := range map[string]string{"admin": "admin", "guest": "viewer"} {
		e.exec(t, `INSERT INTO users(username, password_hash, role, created_at, updated_at) VALUES ('`+name+`', 'x', '`+role+`', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`)
	}
	p.admin = p.userID(t, "admin")
	p.pushedSub = p.subscribe(t, p.admin, "Pixel 8")
	// The device remembers whose browser it is, and subscribing again from it moves it to the new user.
	if s, ok, err := e.api.push.Sub(t.Context(), p.pushedSub); err != nil || !ok || s.UserID != p.admin {
		t.Fatalf("subscription = %+v %v %v, want user %d", s, ok, err, p.admin)
	}
	return p
}

func (p *pushActionEnv) userID(t *testing.T, name string) int64 {
	t.Helper()
	var id int64
	if err := p.st.Read().QueryRow(`SELECT id FROM users WHERE username = ?`, name).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// subscribe stores a push subscription of user, as POST /api/v1/push/subscriptions does.
func (p *pushActionEnv) subscribe(t *testing.T, user int64, device string) string {
	t.Helper()
	s := notify.PushSub{Endpoint: "https://push.example.test/" + device, P256dh: "k", Auth: "a", Device: device, UserID: user}
	s.ID = notify.SubID(s.Endpoint)
	if err := p.api.push.Upsert(t.Context(), s); err != nil {
		t.Fatal(err)
	}
	return s.ID
}

func (p *pushActionEnv) job(t *testing.T, name string, path ...job.State) job.Job {
	t.Helper()
	ctx := t.Context()
	j, err := p.jobs.Create(ctx, job.NewJob{Name: name, Bytes: 1000, NZB: []byte(sampleNZB)})
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range path {
		why := ""
		if job.RequiresExplanation(s) {
			why = "because"
		}
		if err := p.jobs.Transition(ctx, j.ID, s, why); err != nil {
			t.Fatal(err)
		}
	}
	return j
}

func (p *pushActionEnv) token(t *testing.T, user int64, sub, target, action string) string {
	t.Helper()
	m, err := p.svc.IssuePushActions(t.Context(), user, sub, target, []string{action})
	if err != nil || m[action] == "" {
		t.Fatalf("token for %s: %v %v", action, m, err)
	}
	return m[action]
}

func (p *pushActionEnv) post(token string) *httptest.ResponseRecorder {
	return p.do("POST", "/api/v1/push/actions", strings.NewReader(`{"token":"`+token+`"}`), "application/json")
}

// activityTitles lists the titles of the activity entries of type prefix, oldest first.
func (p *pushActionEnv) activityTitles(t *testing.T, prefix string) []string {
	t.Helper()
	pg, err := p.act.List(t.Context(), activity.Filter{Type: prefix, Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for i := len(pg.Events) - 1; i >= 0; i-- {
		out = append(out, pg.Events[i].Title+" | "+pg.Events[i].Actor+" | "+pg.Events[i].Detail)
	}
	return out
}

func (p *pushActionEnv) state(t *testing.T, id string) job.State {
	t.Helper()
	j, err := p.jobs.Get(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	return j.State
}

// TestPushActionAudit covers GONZBD-239. Fails if a button does not do its action, if an action or a
// refusal of a signed token is missing from the audit log and the activity log, if an unsigned
// token leaves a trace there, if Remove touches the files of a finished job, or if a resume does
// not reach the queue.
func TestPushActionAudit(t *testing.T) {
	p := newPushActionEnv(t)
	ctx := t.Context()

	// Retry: a failed job is queued again, as the user "admin", from the device named in the entry.
	failed := p.job(t, "Elephants.Dream", job.Queued, job.Downloading, job.Failed)
	rec := p.post(p.token(t, p.admin, p.pushedSub, failed.ID, auth.PushRetry))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"action":"retry"`) || !strings.Contains(rec.Body.String(), `"state":"queued"`) {
		t.Fatalf("retry = %d %s", rec.Code, rec.Body)
	}
	if got := p.state(t, failed.ID); got != job.Queued {
		t.Fatalf("job state after Retry = %s", got)
	}

	// Remove: the history row goes, the output stays.
	dir := t.TempDir()
	out := filepath.Join(dir, "Finished.Show")
	if err := os.MkdirAll(out, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(out, "a.mkv"), []byte("keep me"), 0o600); err != nil {
		t.Fatal(err)
	}
	finished := p.job(t, "Finished.Show", job.Queued, job.Downloading, job.Finalizing, job.Completed)
	p.exec(t, `UPDATE jobs SET output_path = '`+out+`' WHERE id = '`+finished.ID+`'`)
	rec = p.post(p.token(t, p.admin, p.pushedSub, finished.ID, auth.PushRemove))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"action":"remove"`) {
		t.Fatalf("remove = %d %s", rec.Code, rec.Body)
	}
	if _, err := p.jobs.Get(ctx, finished.ID); err == nil {
		t.Fatal("the job is still in the history after Remove")
	}
	b, err := os.ReadFile(filepath.Join(out, "a.mkv")) //nolint:gosec // a path of this test
	if err != nil || string(b) != "keep me" {
		t.Fatalf("Remove touched the output: %q %v", b, err)
	}

	// Resume: a queue paused by hand runs again.
	if err := p.set.SetDownloadsPaused(ctx, true); err != nil {
		t.Fatal(err)
	}
	rec = p.post(p.token(t, p.admin, p.pushedSub, auth.PushQueue, auth.PushResume))
	if rec.Code != 200 {
		t.Fatalf("resume = %d %s", rec.Code, rec.Body)
	}
	if paused, _ := p.set.DownloadsPaused(ctx); paused {
		t.Fatal("the queue is still paused")
	}
	if n := len(p.ctl.downloads); n == 0 || p.ctl.downloads[n-1] {
		t.Fatalf("the engine was not told to run: %v", p.ctl.downloads)
	}

	// Every action is in the audit log and in the activity log, with who did it and from which device.
	audit, err := p.api.audit.Recent(ctx, 20)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]string{}
	for _, a := range audit {
		seen[a.Action] = a.Actor + " | " + a.TargetID + " | " + a.Detail
	}
	for action, target := range map[string]string{"push.retry": failed.ID, "push.remove": finished.ID, "push.resume": "queue"} {
		line, ok := seen[action]
		if !ok || !strings.HasPrefix(line, "admin | "+target) || !strings.Contains(line, "Pixel 8") {
			t.Errorf("audit %s = %q", action, line)
		}
	}
	got := strings.Join(p.activityTitles(t, "audit.push."), "\n")
	for _, want := range []string{"Job retried from a notification | admin", "Job removed from the history from a notification | admin", "Downloads resumed from a notification | admin"} {
		if !strings.Contains(got, want) {
			t.Errorf("the activity log lacks %q:\n%s", want, got)
		}
	}
	if !strings.Contains(got, "Elephants.Dream (Pixel 8)") {
		t.Errorf("the activity log does not name the job and the device:\n%s", got)
	}

	// A token used twice: the second is refused, the job is not retried again, and the attempt is recorded.
	again := p.job(t, "Twice", job.Queued, job.Downloading, job.Failed)
	tok := p.token(t, p.admin, p.pushedSub, again.ID, auth.PushRetry)
	if rec := p.post(tok); rec.Code != 200 {
		t.Fatalf("first use = %d %s", rec.Code, rec.Body)
	}
	if err := p.jobs.Transition(ctx, again.ID, job.Downloading, ""); err != nil {
		t.Fatal(err)
	}
	if err := p.jobs.Transition(ctx, again.ID, job.Failed, "again"); err != nil {
		t.Fatal(err)
	}
	if rec := p.post(tok); rec.Code != http.StatusConflict {
		t.Fatalf("second use = %d %s, want 409", rec.Code, rec.Body)
	}
	if got := p.state(t, again.ID); got != job.Failed {
		t.Fatalf("a reused token changed the job to %s", got)
	}
	refused := strings.Join(p.activityTitles(t, "audit.push.refused"), "\n")
	if !strings.Contains(refused, "Notification action refused | admin") || !strings.Contains(refused, "already used") {
		t.Fatalf("the refusal is not in the activity log:\n%s", refused)
	}

	// A token that is not signed leaves no trace: anyone on the network can post one.
	before := len(p.activityTitles(t, "audit.push."))
	if rec := p.post("v1.bm9wZQ.bm9wZQ"); rec.Code != http.StatusUnauthorized {
		t.Fatalf("unsigned token = %d %s, want 401", rec.Code, rec.Body)
	}
	if n := len(p.activityTitles(t, "audit.push.")); n != before {
		t.Fatalf("an unsigned token wrote %d entries", n-before)
	}
}

// TestPushActionRefusals fails if an action is done for a device that was removed, a viewer, a
// job that moved on, or a target that does not fit the action, or if the answer does not say why.
func TestPushActionRefusals(t *testing.T) {
	p := newPushActionEnv(t)
	ctx := t.Context()

	running := p.job(t, "Running", job.Queued, job.Downloading)
	if rec := p.post(p.token(t, p.admin, p.pushedSub, running.ID, auth.PushRetry)); rec.Code != http.StatusConflict {
		t.Fatalf("retry of a job that is not failed = %d %s, want 409", rec.Code, rec.Body)
	}
	if got := p.state(t, running.ID); got != job.Downloading {
		t.Fatalf("state = %s", got)
	}
	failed := p.job(t, "Failed", job.Queued, job.Downloading, job.Failed)
	if rec := p.post(p.token(t, p.admin, p.pushedSub, failed.ID, auth.PushRemove)); rec.Code != http.StatusConflict {
		t.Fatalf("remove of a failed job = %d %s, want 409 (only a finished job is removed)", rec.Code, rec.Body)
	}
	if _, err := p.jobs.Get(ctx, failed.ID); err != nil {
		t.Fatalf("the failed job is gone: %v", err)
	}
	if rec := p.post(p.token(t, p.admin, p.pushedSub, "nzo_gone", auth.PushRetry)); rec.Code != http.StatusNotFound {
		t.Fatalf("retry of a job that is gone = %d %s, want 404", rec.Code, rec.Body)
	}
	if rec := p.post(p.token(t, p.admin, p.pushedSub, auth.PushQueue, auth.PushRetry)); rec.Code != http.StatusConflict {
		t.Fatalf("retry aimed at the queue = %d %s, want 409", rec.Code, rec.Body)
	}
	if rec := p.post(p.token(t, p.admin, p.pushedSub, failed.ID, auth.PushResume)); rec.Code != http.StatusConflict {
		t.Fatalf("resume aimed at a job = %d %s, want 409", rec.Code, rec.Body)
	}

	// Expired: 410, and the job is untouched.
	tok := p.token(t, p.admin, p.pushedSub, failed.ID, auth.PushRetry)
	p.now = p.now.Add(auth.PushActionTTL + time.Second)
	if rec := p.post(tok); rec.Code != http.StatusGone {
		t.Fatalf("expired = %d %s, want 410", rec.Code, rec.Body)
	}
	if got := p.state(t, failed.ID); got != job.Failed {
		t.Fatalf("an expired token changed the job to %s", got)
	}

	// Role: demoted after the push, 403.
	tok = p.token(t, p.admin, p.pushedSub, failed.ID, auth.PushRetry)
	p.exec(t, `UPDATE users SET role = 'viewer' WHERE id = `+strconv.FormatInt(p.admin, 10))
	if rec := p.post(tok); rec.Code != http.StatusForbidden {
		t.Fatalf("a demoted user = %d %s, want 403", rec.Code, rec.Body)
	}
	p.exec(t, `UPDATE users SET role = 'admin' WHERE id = `+strconv.FormatInt(p.admin, 10))
	if rec := p.post(tok); rec.Code != 200 {
		t.Fatalf("after the role is back = %d %s", rec.Code, rec.Body)
	}

	// The device was removed from the settings after the push: its tokens stop.
	failed2 := p.job(t, "Failed2", job.Queued, job.Downloading, job.Failed)
	tok = p.token(t, p.admin, p.pushedSub, failed2.ID, auth.PushRetry)
	if _, err := p.api.push.DeleteSub(ctx, p.pushedSub); err != nil {
		t.Fatal(err)
	}
	if rec := p.post(tok); rec.Code != http.StatusForbidden {
		t.Fatalf("a removed device = %d %s, want 403", rec.Code, rec.Body)
	}
	if got := p.state(t, failed2.ID); got != job.Failed {
		t.Fatalf("a removed device changed the job to %s", got)
	}
}
