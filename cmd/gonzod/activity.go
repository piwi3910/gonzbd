package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/piwi3910/gonzo/internal/activity"
	"github.com/piwi3910/gonzo/internal/apikeys"
	"github.com/piwi3910/gonzo/internal/auth"
	"github.com/piwi3910/gonzo/internal/crossretry"
	"github.com/piwi3910/gonzo/internal/debrid"
	"github.com/piwi3910/gonzo/internal/events"
	"github.com/piwi3910/gonzo/internal/intake"
	"github.com/piwi3910/gonzo/internal/integrations"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/logring"
	"github.com/piwi3910/gonzo/internal/nntp"
	"github.com/piwi3910/gonzo/internal/notify"
	"github.com/piwi3910/gonzo/internal/qbitapi"
	"github.com/piwi3910/gonzo/internal/queuestate"
	"github.com/piwi3910/gonzo/internal/servers"
	"github.com/piwi3910/gonzo/internal/store"
	"github.com/piwi3910/gonzo/internal/tuning"
)

// logRingPtr holds the in-memory log tail (GONZBD-135). runServe sets it before
// the components start; it stays nil in tests that build the app directly,
// which leaves the log endpoints answering 501. It is an atomic pointer because tests run
// several servers in one process, and a goroutine of one may still read it while the next starts.
var logRingPtr atomic.Pointer[logring.Ring]

// currentLogRing returns the log ring of the running server, or nil.
func currentLogRing() *logring.Ring { return logRingPtr.Load() }

// activityParts are the activity log, the notification dispatcher and the
// watcher that turns polled state changes into entries.
type activityParts struct {
	svc     *activity.Service
	disp    *notify.Dispatcher
	ints    *integrations.Runner
	watcher *activity.Watcher
}

// newActivity builds the activity log (GONZBD-135): job outcomes come from
// the job repo, server and queue changes from a poller, everything else from
// the API and the auth service. Entries reach live clients on topic
// "activity" and the notification channels that subscribe to them.
func newActivity(st *store.Store, jobs *job.Repo, bus *events.Bus, mgr *servers.Manager, qs *queuestate.Tracker, logger *slog.Logger, completeDir string, proxy func(*http.Request) (*url.URL, error), publicURL string) *activityParts {
	svc := activity.New(st)
	svc.SetPublisher(bus)
	// GONZBD-139: Web Push rides on the same dispatcher.
	disp := notify.NewDispatcher(notify.Options{
		Repo: notify.NewRepo(st), Recorder: svc, Logger: logger,
		Push: notify.NewPushRepo(st), Job: jobLookup(jobs, completeDir), Proxy: proxy, // GONZBD-154
		PublicURL: publicURL, Publish: bus.Publish, // GONZBD-207
		PushVisible: pushVisible(st, jobs), // GONZBD-241
	})
	// GONZBD-211: the integrations listen to the same activity themselves; they are not notifications.
	ints := integrations.NewRunner(integrations.Options{
		Repo: integrations.NewRepo(st), Proxy: proxy, Recorder: svc, Logger: logger, Job: jobLookup(jobs, completeDir), Publish: bus.Publish,
	})
	jobs.OnChange(jobAddedObserver(disp, ints))
	jobs.OnChange(notify.NewHeldObserver(jobs.HoldOf, disp.JobHeld)) // GONZBD-256: a job held with a reason
	svc.OnRecord(disp.Notify)
	svc.OnRecord(ints.Notify)
	jobs.OnChange(svc.ObserveJob)
	w := activity.NewWatcher(activity.WatchOptions{
		Service: svc, Logger: logger, Quota: activity.NewQuotaAlerts(st),
		Servers: func() []activity.ServerState { return watchedServers(mgr) },
		ReplyChanges: func() []activity.ReplyChange {
			var out []activity.ReplyChange
			names := map[string]string{}
			for _, s := range mgr.Snapshots() {
				names[s.ID] = s.Name
			}
			for _, t := range mgr.Replies().Transitions() {
				out = append(out, activity.ReplyChange{ServerID: t.ServerID, Name: names[t.ServerID], Started: t.Started, Top: t.Top, Count: t.Count})
			}
			return out
		},
		QueueTotal: func(ctx context.Context) (int, error) {
			s, err := qs.Summary(ctx)
			return s.Total, err
		},
	})
	return &activityParts{svc: svc, disp: disp, ints: ints, watcher: w}
}

// watchedServers reads what the watcher needs from the server manager.
func watchedServers(mgr *servers.Manager) []activity.ServerState {
	snaps := mgr.Snapshots()
	out := make([]activity.ServerState, 0, len(snaps))
	for _, s := range snaps {
		if !s.Enabled {
			continue
		}
		in := activity.ServerState{ID: s.ID, Name: s.Name}
		if st, ok := mgr.Stats(s.ID); ok {
			in.QuotaUsed, in.QuotaBytes = st.QuotaUsed, st.QuotaBytes
			in.QuotaPeriod = quotaPeriod(st.NextReset)
			if d := st.Down; d != nil {
				in.Down, in.Failures, in.LastError, in.NextRetry = true, d.ConsecutiveFailures, d.LastError, d.NextRetry
			}
		}
		out = append(out, in)
	}
	return out
}

// quotaPeriod names a quota period by its next reset; a quota that never
// renews has none.
func quotaPeriod(next time.Time) string {
	if next.IsZero() {
		return "block"
	}
	return next.UTC().Format(time.RFC3339)
}

// onSignIn records a sign-in attempt.
func (p *activityParts) onSignIn(s auth.SignIn) {
	who := strings.TrimSpace(strings.Join(nonEmpty(s.User, s.Browser, s.IP), " · "))
	if s.OK {
		p.svc.Emit(activity.Event{Type: "auth.signin", Source: activity.SourceAudit, Level: activity.LevelInfo, Title: "Signed in", Detail: who, Actor: s.User})
		return
	}
	p.svc.Emit(activity.Event{Type: "auth.signin_failed", Source: activity.SourceAudit, Level: activity.LevelWarn, Title: "Sign-in failed",
		Detail: strings.TrimSpace(strings.Join(nonEmpty(s.Browser, s.IP), " · "))})
}

// onPasskey records a passkey being added or removed (never its key material).
func (p *activityParts) onPasskey(c auth.PasskeyChange) {
	title, typ, level := "Passkey removed", "auth.passkey_removed", activity.LevelWarn
	if c.Added {
		title, typ, level = "Passkey added", "auth.passkey_added", activity.LevelInfo
	}
	p.svc.Emit(activity.Event{Type: typ, Source: activity.SourceAudit, Level: level, Title: title,
		Detail: strings.TrimSpace(strings.Join(nonEmpty(c.User, c.Name, c.Browser, c.IP), " · ")), Actor: c.User})
}

// onIdleTimeout records an admin changing the idle session timeout.
func (p *activityParts) onIdleTimeout(c auth.IdleTimeoutChange) {
	p.svc.Emit(activity.Event{Type: "audit.settings.idle_timeout", Source: activity.SourceAudit, Level: activity.LevelWarn,
		Title:  "Idle session timeout changed",
		Detail: strings.TrimSpace(strings.Join(nonEmpty(c.From+" to "+c.To, c.User, c.Browser, c.IP), " · ")), Actor: c.User,
		TargetType: "setting", TargetID: "auth.idle_timeout"})
}

func nonEmpty(in ...string) []string {
	var out []string
	for _, s := range in {
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

// onKeyRegenerated records that an API key was replaced; the key itself is
// never recorded.
func (p *activityParts) onKeyRegenerated(r *http.Request, scope apikeys.Scope) {
	p.svc.Note(r.Context(), activity.Event{
		Type: "audit.apikey.regenerate", Source: activity.SourceAudit, Level: activity.LevelWarn,
		Title:  "API key regenerated",
		Detail: "The " + string(scope) + " key was replaced; the old key stopped working at once.", TargetType: "apikey", TargetID: string(scope),
	})
}

// onClientKey records that a client API key was created, rotated, revoked or
// changed; the key itself is never recorded.
func (p *activityParts) onClientKey(r *http.Request, action string, k apikeys.ClientKey) {
	p.svc.Note(r.Context(), activity.Event{
		Type: "audit.apikey." + action, Source: activity.SourceAudit, Level: activity.LevelWarn,
		Title:  "API key " + action,
		Detail: k.Name + " (" + string(k.Scope) + ")", TargetType: "apikey", TargetID: k.ID,
	})
}

// onAPICall records a state-changing call made with a personal token or a per-app key on the
// native API (GONZBD-214): who, which credential (name and prefix, never the secret), and what.
func (p *activityParts) onAPICall(c auth.APICall) {
	title, level := "API call", activity.LevelInfo
	if c.Denied {
		title, level = "API call refused", activity.LevelWarn
	}
	actor, user := c.User, ""
	if actor == "" {
		actor = c.Credential.Name
	} else {
		user = "user " + c.User
	}
	detail := strings.Join(nonEmpty(c.Method+" "+c.Path+" "+strconv.Itoa(c.Status), c.Credential.Describe(), user, c.IP), " · ")
	p.svc.Note(context.Background(), activity.Event{
		Type: "audit.api.call", Source: activity.SourceAudit, Level: level, Title: title, Detail: detail, Actor: actor,
		TargetType: "api_" + c.Credential.Kind, TargetID: c.Credential.ID,
	})
}

// removeOldQbitSignIn deletes the separate user name and password the qBittorrent-compatible API had
// before it signed in with the API keys (GONZBD-290), and says so once in the activity log, naming
// that apps signed in with it must use an API key. A start without one writes nothing.
func (p *activityParts) removeOldQbitSignIn(ctx context.Context, r qbitapi.Remover) error {
	removed, err := qbitapi.RemoveOldSignIn(ctx, r)
	if err != nil {
		return fmt.Errorf("remove the old qBittorrent API sign-in: %w", err)
	}
	if removed {
		p.svc.Note(ctx, activity.Event{
			Type: "settings.qbit_sign_in_removed", Source: activity.SourceSettings, Level: activity.LevelWarn,
			Title:  "qBittorrent API sign-in removed",
			Detail: "the separate user name and password are gone; apps that signed in with them must use an API key as the password (any user name)",
		})
	}
	return nil
}

// onQbitCall records a login to the qBittorrent-compatible API and the calls of it that change
// something (GONZBD-231): who (the credential's name and prefix, never the secret), what and from where.
func (p *activityParts) onQbitCall(e qbitapi.AuditEvent) {
	title, typ, level := "qBittorrent API call", "audit.qbit.call", activity.LevelInfo
	switch {
	case e.Action == "login":
		title, typ = "qBittorrent API login", "audit.qbit.login"
	case e.Action == "login_failed":
		title, typ, level = "qBittorrent API login failed", "audit.qbit.login_failed", activity.LevelWarn
	case e.Denied:
		title, level = "qBittorrent API call refused", activity.LevelWarn
	}
	detail := strings.Join(nonEmpty(e.Method+" "+e.Path+" "+strconv.Itoa(e.Status), e.Client, e.IP), " · ")
	p.svc.Note(context.Background(), activity.Event{
		Type: typ, Source: activity.SourceAudit, Level: level, Title: title, Detail: detail, Actor: e.Credential,
		TargetType: "api_qbittorrent",
	})
}

// onToken records a personal API token being made or revoked; never the token itself.
func (p *activityParts) onToken(c auth.TokenChange) {
	title, typ, level := "API token revoked", "audit.token.revoked", activity.LevelWarn
	if c.Created {
		title, typ, level = "API token created", "audit.token.created", activity.LevelInfo
	}
	owner := ""
	if c.Owner != c.By {
		owner = "owner " + c.Owner
	}
	p.svc.Note(context.Background(), activity.Event{
		Type: typ, Source: activity.SourceAudit, Level: level, Title: title,
		Detail: strings.Join(nonEmpty(`"`+c.Name+`" (`+c.Prefix+`, `+c.Scope+`)`, owner, c.IP), " · "), Actor: c.By,
		TargetType: "api_token",
	})
}

// pushVisible is notify.Options.PushVisible (GONZBD-241): a device that subscribed before accounts
// had roles (user 0), and the devices of admins and viewers, are told everything; the device of a
// user of the user role is told about the jobs that user owns, and nothing else.
func pushVisible(st *store.Store, jobs *job.Repo) func(context.Context, int64, notify.Message) bool {
	return func(ctx context.Context, userID int64, m notify.Message) bool {
		if userID == 0 {
			return true
		}
		var role string
		if err := st.Read().QueryRowContext(ctx, `SELECT role FROM users WHERE id = ?`, userID).Scan(&role); err != nil {
			return false // a device of a user that is gone is told nothing
		}
		if role != string(auth.RoleUser) {
			return true
		}
		if m.TargetType != "job" || m.TargetID == "" {
			return false
		}
		o, ok := jobs.OwnerOf(ctx, m.TargetID)
		return ok && o == userID
	}
}

// endpointEvent records a server's endpoint going down or coming back
// (GONZBD-247): one entry per transition.
func (p *activityParts) endpointEvent(s servers.Server, ev nntp.EndpointEvent) {
	name := ev.Endpoint.Name()
	if ev.Down {
		detail := "Connections use " + ev.Using.Name() + " until " + name + " answers again."
		if ev.Reason != "" {
			detail = ev.Reason + ". " + detail
		}
		detail += suppressedNote(ev.Suppressed)
		p.svc.Emit(activity.Event{Type: "server.endpoint_down", Source: activity.SourceServer, Level: activity.LevelWarn,
			Title: s.Name + " endpoint " + name + " is down", Detail: detail, TargetType: "server", TargetID: s.ID})
		return
	}
	p.svc.Emit(activity.Event{Type: "server.endpoint_up", Source: activity.SourceServer, Level: activity.LevelSuccess,
		Title: s.Name + " endpoint " + name + " is back", Detail: ev.Reason, TargetType: "server", TargetID: s.ID})
}

// endpointDecision records the tuner moving an endpoint to the front, with the
// numbers behind it.
func (p *activityParts) endpointDecision(sv tuning.EndpointServer, d tuning.EndpointDecision) {
	p.svc.Emit(activity.Event{Type: "tuning.endpoint_order", Source: activity.SourceServer, Level: activity.LevelInfo,
		Title: "Tuning reordered the endpoints of " + sv.Name, Detail: d.Reason, TargetType: "server", TargetID: sv.ID})
}

// hourDecision records the provider-hours tuner lowering or holding a server in
// a bad hour, or ending it, with the numbers behind it (GONZBD-243).
func (p *activityParts) hourDecision(sv tuning.HourServer, d tuning.HourDecision) {
	title := "Tuning lowered " + sv.Name + " in priority for this hour"
	level := activity.LevelInfo
	switch d.Kind {
	case tuning.KindHourHold:
		title = "Tuning is holding " + sv.Name + " for this hour"
		level = activity.LevelWarn
	case tuning.KindHourRestore:
		title = "Tuning ended the provider-hour change for " + sv.Name
	}
	p.svc.Emit(activity.Event{Type: "tuning." + d.Kind, Source: activity.SourceServer, Level: level,
		Title: title, Detail: d.Reason, TargetType: "server", TargetID: sv.ID})
}

// suppressedNote says how many transitions of an endpoint went unreported
// since the last entry (at most one down/up pair is recorded per 10 minutes).
func suppressedNote(n int) string {
	if n <= 0 {
		return ""
	}
	return fmt.Sprintf(" It changed state %d more times since the last entry.", n)
}

// routeActivity is the activity log's entry for the route a torrent took (GONZBD-293): which way it
// went and why, or that it was refused. The event is queued, never written here.
func routeActivity(svc *activity.Service) func(context.Context, intake.RouteEvent) {
	return func(_ context.Context, e intake.RouteEvent) {
		ev := activity.Event{Type: "job.route", Source: activity.SourceJob, Level: activity.LevelInfo, Detail: e.Route.Reason}
		switch {
		case e.Refused:
			ev.Type, ev.Level, ev.Title = "job.route_refused", activity.LevelWarn, e.Name+" was not added"
		case e.Route.Route == job.RouteTorrent:
			ev.Title = e.Name + " downloads with the BitTorrent client"
		default:
			ev.Title = e.Name + " goes to " + e.Route.Service
		}
		if e.JobID != "" {
			ev.TargetType, ev.TargetID = "job", e.JobID
		}
		svc.Emit(ev)
	}
}

// crossRetryActivity is the activity log's entry for a finished attempt of the cross-protocol retry
// (GONZBD-320): job.retry_added when another release was added, job.retry_none when none was, with the
// code of why and the values for the text in params; the web app words both. The title and detail are
// the English fallback for a client that does not. The event is queued, never written here.
func crossRetryActivity(svc *activity.Service) func(context.Context, job.Job, crossretry.Attempt) {
	return func(_ context.Context, failed job.Job, a crossretry.Attempt) {
		params := map[string]any{"name": failed.Name, "from_kind": string(failed.Kind.OrNZB()), "to_kind": a.Target}
		for k, v := range a.Params {
			params[k] = v
		}
		ev := activity.Event{Source: activity.SourceJob, TargetType: "job", TargetID: failed.ID, Params: params}
		if a.State == crossretry.StateAdded {
			params["new_job_id"], params["release"] = a.NewJobID, a.Title
			ev.Type, ev.Level = "job.retry_added", activity.LevelInfo
			ev.Title = failed.Name + " failed; another release was added"
			ev.Detail = "Added " + a.Title + " as " + a.Target + "."
			svc.Emit(ev)
			return
		}
		params["code"] = a.Code
		ev.Type, ev.Level = "job.retry_none", activity.LevelInfo
		if a.State == crossretry.StateError {
			ev.Level = activity.LevelWarn
		}
		ev.Title = failed.Name + " failed; no other release was added"
		ev.Detail = "Looked in " + a.Target + ": " + strings.ReplaceAll(a.Code, "_", " ") + "."
		svc.Emit(ev)
	}
}

// debridPremiumNotice records the notice of a debrid premium that nears its end or ended (GONZBD-295,
// GONZBD-328): one activity entry for each, once for each end date, which reaches the bell and the
// notification channels that subscribe to debrid.premium_expiring. The entry carries a code and
// params, never a sentence.
func debridPremiumNotice(svc *activity.Service) func(debrid.Notice) {
	return func(n debrid.Notice) {
		svc.Emit(notify.DebridPremiumEvent(n.Account.ID, n.Account.Name, string(n.Account.Service), n.Expires, n.DaysLeft, n.State == debrid.ExpiryEnded))
	}
}

// debridFailoverNote records a debrid job moving to the next account of its group, with the reason.
func debridFailoverNote(svc *activity.Service) func(job.Job, string, string, string) {
	return func(j job.Job, from, to, reason string) {
		svc.Emit(activity.Event{Type: "debrid.failover", Source: activity.SourceJob, Level: activity.LevelWarn,
			Title: j.Name + " moved to the debrid account " + to, Detail: "Account " + from + " failed before the transfer started: " + reason,
			TargetType: "job", TargetID: j.ID})
	}
}
