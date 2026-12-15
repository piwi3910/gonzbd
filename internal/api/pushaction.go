package api

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strings"

	"github.com/piwi3910/gonzbd/internal/audit"
	"github.com/piwi3910/gonzbd/internal/auth"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/notify"
	"github.com/piwi3910/gonzbd/internal/owner"
)

// Actions on a push notification (GONZBD-239). The button of a notification posts its token
// here from the service worker, which has no session cookie and may run with the app closed. The
// token is the credential, so the route is open to callers without a session; everything it may do
// is in the token (see auth.UsePushAction) and in the role of the user it was made for, read now.

// PushActionUser checks and spends the token of a notification action; auth.Service is one.
type PushActionUser interface {
	UsePushAction(ctx context.Context, token, remote string) (auth.PushActionClaims, auth.User, error)
}

func (a *API) pushActionRoutes(h func(string, http.HandlerFunc)) {
	h("POST /api/v1/push/actions", a.postPushAction)
}

type pushActionResult struct {
	// Action is what was done: retry, remove or resume.
	Action string `json:"action"`
	// Target is the job id, or "queue".
	Target string `json:"target"`
	// Name is the job's name; empty for the queue.
	Name string `json:"name,omitempty"`
	// State is the job's state after the action; empty for the queue.
	State string `json:"state,omitempty"`
}

// errPushRefused is an action the token allowed but the app does not: the state moved on.
type errPushRefused struct {
	status      int
	msg, detail string
}

func (e *errPushRefused) Error() string { return e.msg }

func (a *API) postPushAction(w http.ResponseWriter, r *http.Request) {
	if a.pushActions == nil || a.push == nil {
		writeErr(w, http.StatusNotImplemented, "notification actions are not available", "")
		return
	}
	var in struct {
		Token string `json:"token"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	ctx := r.Context()
	c, u, err := a.pushActions.UsePushAction(ctx, in.Token, host)
	if err != nil {
		a.refusePushAction(ctx, w, c, u, err)
		return
	}
	sub, ok, serr := a.push.Sub(ctx, c.Sub)
	switch {
	case serr != nil:
		a.fail(w, serr)
		return
	case !ok:
		a.refusePushAction(ctx, w, c, u, errPushDeviceGone)
		return
	}
	device := sub.Device
	res, err := a.doPushAction(ctx, c, u)
	var refused *errPushRefused
	if errors.As(err, &refused) {
		a.auditPush(ctx, "push.refused", c, u, c.Action+" refused: "+refused.msg+" ("+device+")")
		writeErr(w, refused.status, refused.msg, refused.detail)
		return
	}
	if err != nil {
		a.fail(w, err)
		return
	}
	a.auditPush(ctx, "push."+c.Action, c, u, res.Name+" ("+device+")")
	writeJSON(w, http.StatusOK, res)
}

var errPushDeviceGone = errors.New("the device that was sent this notification is no longer subscribed")

// refusePushAction answers a token that did not pass. A token with a bad signature says nothing
// about who sent it, so only a signed one is recorded.
func (a *API) refusePushAction(ctx context.Context, w http.ResponseWriter, c auth.PushActionClaims, u auth.User, err error) {
	var status int
	var why string
	switch {
	case errors.Is(err, auth.ErrPushActionExpired):
		status, why = http.StatusGone, "expired"
	case errors.Is(err, auth.ErrPushActionReused):
		status, why = http.StatusConflict, "already used"
	case errors.Is(err, auth.ErrPushActionRole):
		status, why = http.StatusForbidden, "role does not allow it"
	case errors.Is(err, errPushDeviceGone):
		status, why = http.StatusForbidden, "device no longer subscribed"
	case errors.Is(err, auth.ErrPushActionInvalid):
		status, why = http.StatusUnauthorized, ""
	default:
		a.fail(w, err)
		return
	}
	if c.ID != "" && why != "" {
		a.auditPush(ctx, "push.refused", c, u, c.Action+" refused: "+why)
	}
	writeErr(w, status, err.Error(), "open the job in the app instead")
}

// auditPush records an action of a notification in the audit log, which the activity log mirrors.
func (a *API) auditPush(ctx context.Context, action string, c auth.PushActionClaims, u auth.User, detail string) {
	if a.audit == nil {
		return
	}
	who := u.Username
	if who == "" {
		who = "user"
	}
	tt := "job"
	if c.Target == auth.PushQueue {
		tt = "queue"
	}
	if err := a.audit.Append(ctx, audit.Entry{Actor: who, Action: action, TargetType: tt, TargetID: c.Target, Detail: strings.TrimSpace("from a notification: " + detail)}); err != nil {
		a.log.Warn("api: recording a notification action", "err", err)
	}
}

// doPushAction does what a verified token allows. The token's target must fit its action.
func (a *API) doPushAction(ctx context.Context, c auth.PushActionClaims, u auth.User) (pushActionResult, error) {
	res := pushActionResult{Action: c.Action, Target: c.Target}
	switch c.Action {
	case auth.PushResume:
		if c.Target != auth.PushQueue {
			return a.pushResumeJob(ctx, c, u, res)
		}
		if a.settings == nil {
			return res, &errPushRefused{http.StatusConflict, "nothing to resume", ""}
		}
		if err := a.settings.SetDownloadsPaused(ctx, false); err != nil {
			return res, err
		}
		if a.control != nil {
			a.control.PauseDownloads(false)
		}
		if a.timer != nil {
			a.timer.Reschedule()
		}
		a.qs.Invalidate()
		if s, err := a.readStatus(ctx); err == nil && a.bus != nil {
			a.bus.Publish("status", "global", s)
		}
		return res, nil
	case auth.PushRetry, auth.PushRemove:
		if c.Target == auth.PushQueue {
			return res, &errPushRefused{http.StatusConflict, "no such job", ""}
		}
		j, err := a.jobs.Get(ctx, c.Target)
		if errors.Is(err, job.ErrNotFound) {
			return res, &errPushRefused{http.StatusNotFound, "the job is gone", ""}
		} else if err != nil {
			return res, err
		}
		res.Name = j.Name
		if c.Action == auth.PushRetry {
			return a.pushRetry(ctx, j, res)
		}
		// Remove takes the history row only: the files of a finished job are its output, which is
		// never deleted from a notification.
		if j.State != job.Completed {
			return res, &errPushRefused{http.StatusConflict, "only a finished job can be removed", "this one is " + string(j.State)}
		}
		if _, err := a.jobs.DeleteHistory(ctx, []string{j.ID}); err != nil {
			return res, err
		}
		return res, nil
	}
	return res, &errPushRefused{http.StatusBadRequest, "unknown action", ""}
}

// pushResumeJob resumes a job that gonzbd held (GONZBD-256), for the reasons where that is safe
// (notify.HoldReasons). It looks at the hold the job has now, not the one the notification was
// about: a job that was resumed and held again for another reason, or paused by hand, or that waits
// for space or a quota, is not resumed here. A user of the user role sees only its own jobs, so
// another user's job is "gone" to it, as everywhere else.
func (a *API) pushResumeJob(ctx context.Context, c auth.PushActionClaims, u auth.User, res pushActionResult) (pushActionResult, error) {
	if u.Role == auth.RoleUser {
		ctx = owner.With(ctx, owner.Actor{ID: u.ID, Scoped: true})
	}
	j, err := a.jobs.Get(ctx, c.Target)
	if errors.Is(err, job.ErrNotFound) {
		return res, &errPushRefused{http.StatusNotFound, "the job is gone", ""}
	} else if err != nil {
		return res, err
	}
	res.Name = j.Name
	if j.State != job.Paused {
		return res, &errPushRefused{http.StatusConflict, "the job is no longer held", "this one is " + string(j.State)}
	}
	hold, err := a.jobs.HoldOf(ctx, j.ID)
	if err != nil {
		return res, err
	}
	switch {
	case hold == "":
		return res, &errPushRefused{http.StatusConflict, "the job is no longer held", "it was paused by hand"}
	case !notify.HoldResumable(hold):
		return res, &errPushRefused{http.StatusConflict, "this hold needs a decision in the app", "held for: " + hold}
	}
	if err := a.jobs.Resume(ctx, j.ID); err != nil {
		if errors.Is(err, job.ErrInvalidTransition) {
			return res, &errPushRefused{http.StatusConflict, "invalid state transition", err.Error()}
		}
		return res, err
	}
	a.qs.Invalidate()
	a.publish(ctx, j.ID)
	res.State = string(job.Queued)
	return res, nil
}

// pushRetry queues a failed job again, as retry with mode "download" does.
func (a *API) pushRetry(ctx context.Context, j job.Job, res pushActionResult) (pushActionResult, error) {
	if j.State != job.Failed {
		return res, &errPushRefused{http.StatusConflict, "only a failed job can be retried", "this one is " + string(j.State)}
	}
	if err := a.jobs.Transition(ctx, j.ID, job.Queued, ""); err != nil {
		if errors.Is(err, job.ErrInvalidTransition) {
			return res, &errPushRefused{http.StatusConflict, "invalid state transition", err.Error()}
		}
		return res, err
	}
	a.qs.Invalidate()
	a.publish(ctx, j.ID)
	res.State = string(job.Queued)
	return res, nil
}
