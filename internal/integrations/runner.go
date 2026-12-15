package integrations

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/piwi3910/gonzbd/internal/activity"
	"github.com/piwi3910/gonzbd/internal/notify"
)

// Delivery bounds.
const (
	// QueueSize bounds the runs waiting; one beyond it is dropped.
	QueueSize = 256
	// Workers run actions concurrently.
	Workers = 2
)

// Backoff is the wait before each retry of a run.
var Backoff = []time.Duration{2 * time.Second, 10 * time.Second, time.Minute, 5 * time.Minute, 15 * time.Minute}

// Recorder takes the activity entry of a run that failed for good.
type Recorder interface {
	Note(ctx context.Context, e activity.Event)
}

// Options configure a Runner.
type Options struct {
	Repo   *Repo
	Sender *notify.Sender // its webhook client carries the outbound proxy, the timeout and the redirect rules
	// Proxy is the outbound proxy; ignored when Sender is set.
	Proxy    func(*http.Request) (*url.URL, error)
	Recorder Recorder
	Logger   *slog.Logger
	Backoff  []time.Duration // overrides Backoff (tests)
	// Job looks up the job an event is about, for the category filter, the
	// output path and payloads; nil runs actions without job details.
	Job func(ctx context.Context, id string) (notify.JobInfo, bool)
	// Publish sends an aggregated live event (events.Bus.Publish); optional.
	Publish func(topic, key string, data any)
	// Probes check the connection of the kinds that keep one open (MQTT) instead of
	// sending an HTTP request: they connect, and return a line about the peer. The
	// error text must hold no secret; it is scrubbed again here.
	Probes map[string]func(ctx context.Context, i Integration) (info string, err error)
}

type task struct {
	integrationID string
	trigger       string
	action        string
	msg           notify.Message
	job           *notify.JobInfo
	attempt       int
	callID        string
}

// Runner runs the actions of integrations when their triggers fire. It
// listens to the activity stream itself (Notify, JobAdded), queues work in a
// bounded queue and runs it on a few workers; it never blocks the event it
// listens to.
type Runner struct {
	o       Options
	queue   chan task
	dropped atomic.Int64
	wg      sync.WaitGroup
	done    chan struct{}
}

// NewRunner returns a Runner; start it with Run.
func NewRunner(o Options) *Runner {
	if o.Sender == nil {
		o.Sender = notify.NewSenderVia(o.Proxy)
	}
	if o.Logger == nil {
		o.Logger = slog.Default()
	}
	if o.Backoff == nil {
		o.Backoff = Backoff
	}
	return &Runner{o: o, queue: make(chan task, QueueSize), done: make(chan struct{})}
}

// SetProbe sets the connection test of a kind that keeps a connection open
// instead of making HTTP requests (MQTT); see Options.Probes.
func (r *Runner) SetProbe(kind string, f func(ctx context.Context, i Integration) (string, error)) {
	if r.o.Probes == nil {
		r.o.Probes = map[string]func(context.Context, Integration) (string, error){}
	}
	r.o.Probes[kind] = f
}

// Dropped counts runs dropped because the queue was full.
func (r *Runner) Dropped() int64 { return r.dropped.Load() }

// Notify is the activity listener: an entry that is a trigger runs the rules
// that name it. It does no I/O on the caller's goroutine beyond reading the
// integrations.
func (r *Runner) Notify(e activity.Event) {
	trigger := notify.EventKey(e.Type)
	if !slices.Contains(Triggers, trigger) {
		return
	}
	r.fire(trigger, notify.Message{Type: trigger, At: e.At, Level: e.Level, Source: e.Source, Title: e.Title, Detail: e.Detail, TargetType: e.TargetType, TargetID: e.TargetID})
}

// JobAdded runs the rules of the trigger job.added for a new job.
func (r *Runner) JobAdded(j notify.JobInfo) {
	r.fire(JobAdded, notify.Message{Type: JobAdded, At: time.Now(), Level: "info", Source: "job", Title: j.Name + " added", TargetType: "job", TargetID: j.ID})
}

func (r *Runner) fire(trigger string, m notify.Message) {
	ctx := context.Background()
	all, err := r.o.Repo.List(ctx)
	if err != nil {
		r.o.Logger.Warn("integrations: listing", "err", err)
		return
	}
	var job *notify.JobInfo
	looked := false
	for _, i := range all {
		if !i.Enabled {
			continue
		}
		for _, rule := range i.Rules {
			if rule.Trigger != trigger {
				continue
			}
			if !looked && m.TargetType == "job" && m.TargetID != "" && r.o.Job != nil {
				looked = true
				if j, ok := r.o.Job(ctx, m.TargetID); ok {
					job = &j
				}
			}
			if !i.Matches(job) {
				r.add(ctx, Run{IntegrationID: i.ID, IntegrationName: i.Name, Kind: i.Kind, Trigger: trigger, Action: rule.Action, Status: StatusSkipped,
					Reason: "the job's category is not one this integration is limited to", JobID: m.TargetID, JobName: jobName(job)})
				continue
			}
			r.enqueue(task{integrationID: i.ID, trigger: trigger, action: rule.Action, msg: m, job: job, attempt: 1, callID: notify.NewDeliveryID()})
		}
	}
}

func jobName(j *notify.JobInfo) string {
	if j == nil {
		return ""
	}
	return j.Name
}

func (r *Runner) enqueue(x task) {
	select {
	case <-r.done:
		return
	default:
	}
	select {
	case r.queue <- x:
	default:
		if n := r.dropped.Add(1); n == 1 || n%100 == 0 {
			r.o.Logger.Warn("integrations: queue full, runs dropped", "trigger", x.trigger, "dropped", n)
		}
	}
}

// Run runs queued actions until ctx is done.
func (r *Runner) Run(ctx context.Context) error {
	for range Workers {
		r.wg.Add(1)
		go func() {
			defer r.wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case x := <-r.queue:
					r.deliver(ctx, x)
				}
			}
		}()
	}
	<-ctx.Done()
	close(r.done)
	r.wg.Wait()
	return nil
}

// Idle reports whether nothing is queued (tests).
func (r *Runner) Idle() bool { return len(r.queue) == 0 }

func (r *Runner) retryLater(x task) {
	wait := r.o.Backoff[min(x.attempt-1, len(r.o.Backoff)-1)]
	x.attempt++
	time.AfterFunc(wait, func() { r.enqueue(x) })
}

// add stores a run and tells live clients, once per integration however many attempts follow.
func (r *Runner) add(ctx context.Context, d Run) {
	if _, err := r.o.Repo.AddRun(context.WithoutCancel(ctx), d); err != nil {
		r.o.Logger.Warn("integrations: recording a run", "err", err)
		return
	}
	if r.o.Publish != nil {
		r.o.Publish("integrations", d.IntegrationID, map[string]string{"id": d.IntegrationID})
	}
}

func (r *Runner) deliver(ctx context.Context, x task) {
	i, ok, err := r.o.Repo.Get(ctx, x.integrationID)
	if err != nil || !ok || !i.Enabled {
		return // deleted or switched off while waiting
	}
	res := r.execute(ctx, i, x.action, x.trigger, x.msg, x.job, x.callID)
	if ctx.Err() != nil {
		return
	}
	row := res.run(i, x.trigger, x.action, x.attempt, x.job, x.msg)
	retry := !res.res.OK() && res.res.Retry && x.attempt < Attempts
	switch {
	case retry:
		row.Status = StatusRetrying
	case !res.res.OK():
		row.Status = StatusFailed
	}
	r.add(ctx, row)
	_ = r.o.Repo.SetResult(context.WithoutCancel(ctx), i.ID, time.Now(), row.Status, row.ResponseCode, row.Error)
	if retry {
		r.retryLater(x)
		return
	}
	if res.res.OK() {
		return
	}
	r.o.Logger.Warn("integration run failed", "integration", i.Name, "trigger", x.trigger, "action", x.action, "attempts", x.attempt, "err", row.Error)
	if r.o.Recorder != nil {
		r.o.Recorder.Note(ctx, activity.Event{
			Type: "integration.failed", Source: activity.SourceNotification, Level: activity.LevelWarn,
			Title:  i.Name + " failed",
			Detail: row.Error + ". Trigger: " + TriggerLabels[x.trigger], TargetType: "integration", TargetID: i.ID,
		})
	}
}

// outcome is the result of one run before it becomes a Run row.
type outcome struct{ res notify.WebhookResult }

func (o outcome) run(i Integration, trigger, action string, attempt int, job *notify.JobInfo, m notify.Message) Run {
	d := Run{IntegrationID: i.ID, IntegrationName: i.Name, Kind: i.Kind, Trigger: trigger, Action: action, At: time.Now(), Attempt: attempt, Status: StatusOK,
		DurationMS: o.res.Duration.Milliseconds(), HTTPMethod: o.res.Method, Target: o.res.Target, Signed: o.res.Signed, Request: o.res.Request,
		ResponseCode: o.res.Code, ResponseBody: o.res.Body, Error: o.res.Err, JobID: m.TargetID, JobName: jobName(job)}
	if job != nil {
		d.JobID = job.ID
	}
	if m.TargetType != "job" {
		d.JobID = ""
	}
	return d
}

// execute makes the requests of one action once.
func (r *Runner) execute(ctx context.Context, i Integration, action, trigger string, m notify.Message, job *notify.JobInfo, callID string) outcome {
	if i.Kind == KindCustom {
		secrets, err := r.o.Repo.secretValues(ctx, i)
		if err != nil {
			return outcome{notify.WebhookResult{Err: err.Error()}}
		}
		return outcome{r.o.Sender.SendWebhook(ctx, i.Custom.webhook(i.Name), secrets, m, job, callID)}
	}
	app, ok := AppOf(i.Kind)
	act, found := app.action(action)
	if !ok || !found {
		return outcome{notify.WebhookResult{Err: "this integration has no action " + action}}
	}
	in := Input{Fields: i.Fields, Trigger: trigger, Msg: m, Job: job}
	if job != nil {
		in.Path = mapPath(i.Fields, job.OutputPath)
	}
	reqs, err := act.Build(in)
	if err != nil {
		return outcome{notify.WebhookResult{Err: err.Error()}}
	}
	return outcome{r.do(ctx, app, i, reqs)}
}

// do sends reqs in order and stops at the first that fails.
func (r *Runner) do(ctx context.Context, app *App, i Integration, reqs []Req) notify.WebhookResult {
	var last notify.WebhookResult
	for _, q := range reqs {
		last, _ = r.send(ctx, app, i.Secrets(), q)
		if !last.OK() {
			return last
		}
	}
	return last
}

// send makes one request. The result carries no secret.
func (r *Runner) send(ctx context.Context, app *App, secrets []string, q Req) (notify.WebhookResult, []byte) {
	start := time.Now()
	scrub := append(slices.Clone(secrets), notify.URLSecrets(q.URL)...)
	about := notify.WebhookResult{Method: q.Method, Target: notify.SafeTarget(q.URL, scrub)}
	if q.Body != nil {
		about.Request = notify.SafePreview(q.Body, scrub)
	}
	fail := func(err error, retry bool) notify.WebhookResult {
		o := about
		o.Err, o.Duration, o.Retry = notify.CleanText(err.Error(), scrub), time.Since(start), retry
		return o
	}
	var body io.Reader
	if q.Body != nil {
		body = bytes.NewReader(q.Body)
	}
	req, err := http.NewRequestWithContext(ctx, q.Method, q.URL, body)
	if err != nil {
		return fail(errors.New("the address is not valid"), false), nil
	}
	req.Header.Set("User-Agent", "gonzbd")
	for k, v := range q.Header {
		req.Header.Set(k, v)
	}
	client := r.o.Sender.Webhooks
	if client == nil {
		client = notify.NewWebhookClient()
	}
	resp, err := client.Do(req)
	if err != nil {
		return fail(err, ctx.Err() == nil), nil
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 2*notify.MaxResponseBody))
	res := about
	res.Code, res.Body, res.Duration = resp.StatusCode, notify.CleanBody(string(raw), scrub), time.Since(start)
	switch {
	case resp.StatusCode < 200 || resp.StatusCode > 299:
		res.Err = "the app answered " + resp.Status
		res.Retry = resp.StatusCode >= 500 || resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == http.StatusRequestTimeout
	case app != nil && app.Verify != nil:
		if err := app.Verify(raw); err != nil {
			res.Err = notify.CleanText(err.Error(), scrub)
		}
	}
	return res, raw
}

// TestResult is the answer of a connection test.
type TestResult struct {
	OK bool `json:"ok"`
	// Info is what the app said about itself ("Sonarr 4.0.9").
	Info string `json:"info,omitempty"`
	// Read says the check only read from the app. False means an event was
	// sent because the app has no read-only call for this setup.
	Read bool `json:"read"`
	Run  Run  `json:"run"`
}

// Test checks the connection and the credentials of i with a read-only call
// where the app has one (Sonarr: GET /api/v3/system/status). Where it has
// none (a Home Assistant webhook, a custom webhook) a sample event is sent
// instead. The run is logged like any other.
func (r *Runner) Test(ctx context.Context, i Integration) (TestResult, error) {
	start := time.Now()
	m, job := notify.SampleMessage("test", start)
	var res notify.WebhookResult
	out := TestResult{}
	action := "status"
	if i.Kind == KindCustom {
		action = ActionRequest
		secrets, err := r.o.Repo.secretValues(ctx, i)
		if err != nil {
			res = notify.WebhookResult{Err: err.Error()}
		} else {
			res = r.o.Sender.SendWebhook(ctx, i.Custom.webhook(i.Name), secrets, m, job, notify.NewDeliveryID())
		}
	} else if probe := r.o.Probes[i.Kind]; probe != nil {
		out.Read = true
		info, err := probe(ctx, i)
		res = notify.WebhookResult{Duration: time.Since(start), Target: notify.SafeTarget(i.Fields["url"], i.Secrets())}
		if err != nil {
			res.Err = notify.CleanText(err.Error(), i.Secrets())
		} else {
			out.Info = info
		}
	} else {
		app, _ := AppOf(i.Kind)
		q, ok := Req{}, false
		if app.Status != nil {
			q, ok = app.Status(i.Fields)
		}
		if ok {
			out.Read = true
			var raw []byte
			res, raw = r.send(ctx, app, i.Secrets(), q)
			if res.OK() && app.Info != nil {
				out.Info = app.Info(raw)
			}
		} else {
			// No read-only call: send the first action that can run.
			res = notify.WebhookResult{Err: "this setup has no action to test"}
			for _, a := range app.Actions {
				if !needsMet(a, i.Fields) {
					continue
				}
				reqs, err := a.Build(Input{Fields: i.Fields, Trigger: "test", Msg: m, Job: nil})
				if err == nil {
					action, res = a.Key, r.do(ctx, app, i, reqs)
					out.Info = "No read-only check exists for this setup, so a test event was sent."
					break
				}
			}
		}
	}
	row := outcome{res}.run(i, "test", action, 1, nil, notify.Message{})
	if !res.OK() {
		row.Status = StatusFailed
	}
	id, err := r.o.Repo.AddRun(context.WithoutCancel(ctx), row)
	if err != nil {
		return out, err
	}
	row.ID = id
	if r.o.Publish != nil {
		r.o.Publish("integrations", i.ID, map[string]string{"id": i.ID})
	}
	if i.ID != "" {
		_ = r.o.Repo.SetResult(context.WithoutCancel(ctx), i.ID, time.Now(), row.Status, row.ResponseCode, row.Error)
	}
	out.OK, out.Run = res.OK(), row
	if !out.OK {
		out.Info = ""
	}
	return out, nil
}

func needsMet(a Action, f map[string]string) bool {
	for _, n := range a.Needs {
		if f[n] == "" {
			return false
		}
	}
	return true
}

// ErrNotRerunnable is returned by Rerun for a run that did not fail.
var ErrNotRerunnable = errors.New("integrations: only a failed or skipped run can be run again")

// Rerun queues the action of a stored run again as a new attempt. ok is false
// when the run or its integration is gone.
func (r *Runner) Rerun(ctx context.Context, runID int64) (ok bool, err error) {
	d, found, err := r.o.Repo.Run(ctx, runID)
	if err != nil || !found {
		return false, err
	}
	if d.Trigger == "test" || d.Kind == KindMQTT { // a connection or a command is not an action to run again

		return true, ErrNotRerunnable
	}
	if d.Status != StatusFailed && d.Status != StatusSkipped {
		return true, ErrNotRerunnable
	}
	if _, found, err = r.o.Repo.Get(ctx, d.IntegrationID); err != nil || !found {
		return false, err
	}
	m := notify.Message{Type: d.Trigger, At: time.Now(), Level: "info", Source: "job", Title: d.JobName, TargetType: "job", TargetID: d.JobID}
	x := task{integrationID: d.IntegrationID, trigger: d.Trigger, action: d.Action, msg: m, attempt: 1, callID: notify.NewDeliveryID()}
	if d.JobID == "" {
		x.msg.TargetType = ""
	} else if r.o.Job != nil {
		if j, ok := r.o.Job(ctx, d.JobID); ok {
			x.job = &j
		}
	}
	r.enqueue(x)
	return true, nil
}
