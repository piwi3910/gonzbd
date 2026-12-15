package api

import (
	"errors"
	"net/http"
	"strconv"
	"testing"

	"github.com/piwi3910/gonzbd/internal/auth"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/owner"
)

// held makes a job and holds it, as the pipeline does, for kind.
func (p *pushActionEnv) held(t *testing.T, name, kind, reason string, as ...owner.Actor) job.Job {
	t.Helper()
	ctx := t.Context()
	if len(as) > 0 {
		ctx = owner.With(ctx, as[0])
	}
	j, err := p.jobs.Create(ctx, job.NewJob{Name: name, Bytes: 1000, NZB: []byte(sampleNZB)})
	if err != nil {
		t.Fatal(err)
	}
	if err := p.jobs.Transition(ctx, j.ID, job.Queued, ""); err != nil {
		t.Fatal(err)
	}
	if err := p.jobs.Hold(ctx, j.ID, kind, reason); err != nil {
		t.Fatal(err)
	}
	return j
}

// TestHeldResumeButton covers GONZBD-256. Fails if the button resumes a job held for a reason
// where resuming can lose data or go past a limit (an unwanted file, a health check, a quota, a
// full disk), if it resumes a job the user paused by hand, or if it fails to resume a job held for
// a missing password or a duplicate to check.
func TestHeldResumeButton(t *testing.T) {
	p := newPushActionEnv(t)

	for kind, resumes := range map[string]bool{
		job.HoldEncrypted: true, job.HoldDuplicate: true,
		job.HoldUnwanted: false, job.HoldHealth: false, job.HoldQuota: false, job.HoldBackup: false,
	} {
		j := p.held(t, "Held for "+kind, kind, "because")
		rec := p.post(p.token(t, p.admin, p.pushedSub, j.ID, auth.PushResume))
		want, state := http.StatusConflict, job.Paused
		if resumes {
			want, state = http.StatusOK, job.Queued
		}
		if rec.Code != want || p.state(t, j.ID) != state {
			t.Errorf("resume of a %s hold = %d %s, job %s; want %d, %s", kind, rec.Code, rec.Body, p.state(t, j.ID), want, state)
		}
	}

	// A full disk is a state of its own, not a pause: no button resumes it.
	waiting := p.job(t, "No room", job.Queued, job.Downloading, job.WaitingForSpace)
	if rec := p.post(p.token(t, p.admin, p.pushedSub, waiting.ID, auth.PushResume)); rec.Code != http.StatusConflict || p.state(t, waiting.ID) != job.WaitingForSpace {
		t.Errorf("resume of a job waiting for space = %d %s, job %s", rec.Code, rec.Body, p.state(t, waiting.ID))
	}
	// A pause by hand is the user's own: the token of an older hold does not undo it.
	hand := p.job(t, "By hand", job.Queued, job.Paused)
	if rec := p.post(p.token(t, p.admin, p.pushedSub, hand.ID, auth.PushResume)); rec.Code != http.StatusConflict || p.state(t, hand.ID) != job.Paused {
		t.Errorf("resume of a job paused by hand = %d %s, job %s", rec.Code, rec.Body, p.state(t, hand.ID))
	}
	// The hold it has now counts, not the one the push was about: held for a password at push
	// time, held for an unwanted file by the time the button is tapped.
	j := p.held(t, "Changed its mind", job.HoldEncrypted, "pw")
	tok := p.token(t, p.admin, p.pushedSub, j.ID, auth.PushResume)
	p.exec(t, `UPDATE jobs SET hold = 'unwanted' WHERE id = '`+j.ID+`'`)
	if rec := p.post(tok); rec.Code != http.StatusConflict || p.state(t, j.ID) != job.Paused {
		t.Errorf("resume after the hold changed = %d %s, job %s", rec.Code, rec.Body, p.state(t, j.ID))
	}
	// The audit log says what was done from the notification.
	if got := p.activityTitles(t, "audit.push."); len(got) == 0 {
		t.Error("no audit entry for the resume")
	}
}

// TestHeldResumeOwnership fails if a user of the user role is given a Resume button for a job it
// does not own, or can resume another user's job with one, or if a viewer is offered the button; and
// fails if a user cannot resume its own job held for a password.
func TestHeldResumeOwnership(t *testing.T) {
	p := newPushActionEnv(t)
	for _, name := range []string{"ann", "bob"} {
		p.exec(t, `INSERT INTO users(username, password_hash, role, created_at, updated_at) VALUES ('`+name+`', 'x', 'user', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`)
	}
	ann, bob, guest := p.userID(t, "ann"), p.userID(t, "bob"), p.userID(t, "guest")
	annDev := p.subscribe(t, ann, "Ann phone")
	bobDev := p.subscribe(t, bob, "Bob phone")
	guestDev := p.subscribe(t, guest, "Guest phone")
	annsJob := p.held(t, "Anns", job.HoldEncrypted, "pw", owner.Actor{ID: ann, Scoped: true})
	bobsJob := p.held(t, "Bobs", job.HoldEncrypted, "pw", owner.Actor{ID: bob, Scoped: true})

	// A token is not made for another user's job, nor for a viewer.
	for _, c := range []struct {
		user int64
		dev  string
		job  string
	}{{ann, annDev, bobsJob.ID}, {bob, bobDev, annsJob.ID}, {guest, guestDev, annsJob.ID}} {
		m, err := p.svc.IssuePushActions(t.Context(), c.user, c.dev, c.job, []string{auth.PushResume})
		if err != nil || len(m) != 0 {
			t.Errorf("user %d got a Resume token for job %s: %v %v", c.user, c.job, m, err)
		}
	}
	// A user may not resume the queue, only its own jobs.
	if m, _ := p.svc.IssuePushActions(t.Context(), ann, annDev, auth.PushQueue, []string{auth.PushResume}); len(m) != 0 {
		t.Errorf("a user got a token to resume the queue: %v", m)
	}
	// Even a token that somehow named another user's job finds it gone.
	_, err := p.api.pushResumeJob(t.Context(), auth.PushActionClaims{Target: bobsJob.ID, Action: auth.PushResume}, auth.User{ID: ann, Role: auth.RoleUser}, pushActionResult{})
	var re *errPushRefused
	if !errors.As(err, &re) || re.status != http.StatusNotFound {
		t.Errorf("another user's job = %v, want 404", err)
	}
	if p.state(t, bobsJob.ID) != job.Paused {
		t.Error("Bob's job was resumed by Ann")
	}

	// Its own job resumes.
	rec := p.post(p.token(t, ann, annDev, annsJob.ID, auth.PushResume))
	if rec.Code != http.StatusOK || p.state(t, annsJob.ID) != job.Queued {
		t.Errorf("a user's resume of its own job = %d %s, job %s", rec.Code, rec.Body, p.state(t, annsJob.ID))
	}
	// A user demoted to viewer after the push is refused.
	again := p.held(t, "Anns again", job.HoldEncrypted, "pw", owner.Actor{ID: ann, Scoped: true})
	tok := p.token(t, ann, annDev, again.ID, auth.PushResume)
	p.exec(t, `UPDATE users SET role = 'viewer' WHERE id = `+strconv.FormatInt(ann, 10))
	if rec := p.post(tok); rec.Code != http.StatusForbidden || p.state(t, again.ID) != job.Paused {
		t.Errorf("a demoted user = %d %s, job %s", rec.Code, rec.Body, p.state(t, again.ID))
	}
	// A job whose owner changed (the account was deleted and its jobs went to the system) is not the user's.
	p.exec(t, `UPDATE users SET role = 'user' WHERE id = `+strconv.FormatInt(ann, 10))
	tok = p.token(t, ann, annDev, again.ID, auth.PushResume)
	p.exec(t, `UPDATE jobs SET owner_id = `+strconv.FormatInt(bob, 10)+` WHERE id = '`+again.ID+`'`)
	if rec := p.post(tok); rec.Code != http.StatusForbidden || p.state(t, again.ID) != job.Paused {
		t.Errorf("a job that changed owner = %d %s, job %s", rec.Code, rec.Body, p.state(t, again.ID))
	}
}
