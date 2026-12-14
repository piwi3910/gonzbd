package api

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/redact"
	"github.com/piwi3910/gonzbd/internal/settings"
)

// TestPasswordListStoredAPI: GONZBD-174. The password list is written with
// the post-processing settings but only its count comes back; the list itself
// is read through the audited reveal, closed to viewers, a PUT that leaves it
// out keeps it, and a log line that carries it is redacted.
// Fails if the list is echoed by the settings read, replaced by a PUT that
// does not name it, stored with blanks and duplicates, or logged.
func TestPasswordListStoredAPI(t *testing.T) {
	d := newDetailEnv(t)
	var p settings.PostProcess
	d.json(t, "PUT", "/api/v1/settings/postprocess", `{"passwords":["alpha-pw","beta pw","alpha-pw","  ","gamma-pw\r"]}`, 200, &p)
	if p.PasswordCount != 3 || p.PasswordAttempts != settings.DefaultPasswordTries {
		t.Fatalf("settings = %+v", p)
	}
	rec := d.do("GET", "/api/v1/settings/postprocess", nil, "")
	if strings.Contains(rec.Body.String(), "alpha-pw") || !strings.Contains(rec.Body.String(), `"password_count":3`) {
		t.Fatalf("the settings read shows the list: %s", rec.Body)
	}
	var got struct {
		Passwords []string `json:"passwords"`
	}
	d.json(t, "GET", "/api/v1/settings/postprocess/passwords", "", 200, &got)
	if strings.Join(got.Passwords, "|") != "alpha-pw|beta pw|gamma-pw" {
		t.Fatalf("revealed list = %q", got.Passwords)
	}

	d.json(t, "PUT", "/api/v1/settings/postprocess", `{"password_attempts":4}`, 200, &p)
	if p.PasswordCount != 3 || p.PasswordAttempts != 4 {
		t.Fatalf("a PUT without the list changed it: %+v", p)
	}
	d.json(t, "PUT", "/api/v1/settings/postprocess", `{"password_attempts":0}`, 400, nil)
	d.json(t, "PUT", "/api/v1/settings/postprocess", `{"passwords":["`+strings.Repeat("x", 300)+`"]}`, 400, nil)
	d.json(t, "PUT", "/api/v1/settings/postprocess", `{"passwords":[]}`, 200, &p)
	if p.PasswordCount != 0 {
		t.Fatalf("an empty list did not clear it: %+v", p)
	}

	var buf bytes.Buffer
	slog.New(redact.NewHandler(&buf, "text", slog.LevelInfo)).Info("saved", settings.KeyPasswordList, "alpha-pw")
	if strings.Contains(buf.String(), "alpha-pw") {
		t.Fatalf("the list key is not redacted in logs: %s", buf.String())
	}
}

// TestUnwantedExtensionsIntake: GONZBD-176.1. A new job whose NZB lists a
// file the block list refuses is paused with the reason on the job, or failed
// with code unwanted_extension, as the action says; resuming accepts it; the
// NZB's PAR2 files and, with an allow list, its archive volumes pass.
// Fails if the NZB's file names are not checked, the action is ignored, the
// reason is missing, or an allow list pauses a job for its own archives.
func TestUnwantedExtensionsIntake(t *testing.T) {
	ctx := context.Background()
	d := newDetailEnv(t)
	wait := func(id string, want job.State) job.Job {
		t.Helper()
		cur, err := d.jobs.Get(ctx, id)
		if err != nil || cur.State != want {
			t.Fatalf("job is %s (%s), want %s (%v)", cur.State, cur.Explanation, want, err)
		}
		return cur
	}
	d.json(t, "PUT", "/api/v1/settings/postprocess", `{"unwanted_mode":"block","unwanted_extensions":["*.exe","scr"],"unwanted_action":"pause"}`, 200, nil)

	j := d.create(t, "bad", nzbOf(nzbSpec{"movie.mkv", 2}, nzbSpec{"Setup.EXE", 1}))
	d.api.runUnwantedCheck(ctx, j)
	cur := wait(j.ID, job.Paused)
	if !strings.Contains(cur.Explanation, "Setup.EXE") || !strings.Contains(cur.Explanation, "block list") {
		t.Fatalf("explanation %q does not name the file and the list", cur.Explanation)
	}
	if hold, _ := d.jobs.HoldOf(ctx, j.ID); hold != job.HoldUnwanted {
		t.Fatalf("hold = %q", hold)
	}
	// Resuming accepts the file.
	if err := d.jobs.Resume(ctx, j.ID); err != nil {
		t.Fatal(err)
	}
	if ok, _ := d.jobs.HoldReleased(ctx, j.ID, job.HoldUnwanted); !ok {
		t.Fatal("resuming a held job did not release the hold")
	}

	d.json(t, "PUT", "/api/v1/settings/postprocess", `{"unwanted_action":"fail"}`, 200, nil)
	j = d.create(t, "bad2", nzbOf(nzbSpec{"a.scr", 1}))
	d.api.runUnwantedCheck(ctx, j)
	cur = wait(j.ID, job.Failed)
	hist, _ := d.jobs.HistoryDetails(ctx, map[string]job.State{j.ID: job.Failed})
	if got := hist[j.ID].Failure; got == nil || got.Code != "unwanted_extension" || cur.Explanation == "" {
		t.Fatalf("failure = %+v (%s)", got, cur.Explanation)
	}

	j = d.create(t, "clean", nzbOf(nzbSpec{"movie.mkv", 2}, nzbSpec{"movie.vol01+02.par2", 1}))
	d.api.runUnwantedCheck(ctx, j)
	if cur, _ = d.jobs.Get(ctx, j.ID); cur.State != job.Queued {
		t.Fatalf("a clean job is %s: %s", cur.State, cur.Explanation)
	}

	d.json(t, "PUT", "/api/v1/settings/postprocess", `{"unwanted_mode":"allow","unwanted_extensions":["mkv","nfo"],"unwanted_action":"pause"}`, 200, nil)
	j = d.create(t, "allow", nzbOf(nzbSpec{"movie.part01.rar", 1}, nzbSpec{"movie.r00", 1}, nzbSpec{"a.par2", 1}, nzbSpec{"movie.nfo", 1}))
	d.api.runUnwantedCheck(ctx, j)
	if cur, _ = d.jobs.Get(ctx, j.ID); cur.State != job.Queued {
		t.Fatalf("an allow list paused a job for its archives: %s %s", cur.State, cur.Explanation)
	}
	j = d.create(t, "allow-bad", nzbOf(nzbSpec{"movie.part01.rar", 1}, nzbSpec{"virus.bat", 1}))
	d.api.runUnwantedCheck(ctx, j)
	wait(j.ID, job.Paused)
}

// TestEncryptedArchiveActionCategory: GONZBD-176.2. A category carries its
// own encrypted archive action; leaving it out of a PUT keeps it, an empty
// string follows the global default again, and an unknown one is refused.
func TestEncryptedArchiveActionCategory(t *testing.T) {
	e, _, _ := newPanesEnv(t, nil)
	var got struct {
		EncryptedAction string `json:"encrypted_action"`
	}
	e.json(t, "PUT", "/api/v1/categories/tv", `{"dir":"tv","post_process":3,"encrypted_action":"pause"}`, 200, &got)
	if got.EncryptedAction != "pause" {
		t.Fatalf("encrypted_action = %q", got.EncryptedAction)
	}
	e.json(t, "PUT", "/api/v1/categories/tv", `{"dir":"tv2"}`, 200, &got)
	if got.EncryptedAction != "pause" {
		t.Fatalf("a PUT without the field reset it to %q", got.EncryptedAction)
	}
	e.json(t, "PUT", "/api/v1/categories/tv", `{"dir":"tv2","encrypted_action":"continue"}`, 200, &got)
	e.json(t, "GET", "/api/v1/categories/tv", "", 200, &got)
	if got.EncryptedAction != "continue" {
		t.Fatalf("encrypted_action = %q after a GET", got.EncryptedAction)
	}
	e.json(t, "PUT", "/api/v1/categories/tv", `{"dir":"tv2","encrypted_action":""}`, 200, &got)
	if got.EncryptedAction != "" {
		t.Fatalf("empty did not clear it: %q", got.EncryptedAction)
	}
	e.json(t, "PUT", "/api/v1/categories/tv", `{"dir":"tv2","encrypted_action":"ignore"}`, 400, nil)
	var p settings.PostProcess
	e.json(t, "PUT", "/api/v1/settings/postprocess", `{"encrypted_action":"pause"}`, 200, &p)
	if p.EncryptedAction != "pause" {
		t.Fatalf("global action = %q", p.EncryptedAction)
	}
	e.json(t, "PUT", "/api/v1/settings/postprocess", `{"encrypted_action":"maybe"}`, 400, nil)
}
