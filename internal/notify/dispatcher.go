package notify

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/piwi3910/gonzbd/internal/activity"
	"github.com/piwi3910/gonzbd/internal/webpush"
)

// Delivery bounds.
const (
	// QueueSize bounds the deliveries waiting; one beyond it is dropped.
	QueueSize = 256
	// Workers deliver concurrently.
	Workers = 2
	// Attempts is how often a channel or push delivery is tried before it
	// fails for good. A webhook call has WebhookAttempts.
	Attempts = 4
)

// DefaultBackoff is the wait before the second, third and fourth attempt.
var DefaultBackoff = []time.Duration{2 * time.Second, 10 * time.Second, time.Minute}

// Recorder takes the activity entry of a failed delivery.
type Recorder interface {
	Note(ctx context.Context, e activity.Event)
}

// Options configure a Dispatcher.
type Options struct {
	Repo     *Repo
	Sender   *Sender
	Recorder Recorder
	Logger   *slog.Logger
	// Backoff overrides DefaultBackoff and WebhookBackoff (tests).
	Backoff []time.Duration

	// GONZBD-139: webhooks and Web Push. A nil repo leaves that part off.
	Webhooks *WebhookRepo
	Push     *PushRepo
	// PushHTTP performs the push requests; nil makes the default client.
	PushHTTP *http.Client
	// Job looks up the job an event is about, for webhook payloads and the
	// category filter; nil sends events without job details.
	Job func(ctx context.Context, id string) (JobInfo, bool)
	// Proxy is the outbound proxy of webhook calls (GONZBD-154); nil uses
	// none. Ignored when Sender is set.
	Proxy func(*http.Request) (*url.URL, error)
	// PublicURL is the address users reach gonzbd at, for links to jobs in
	// messages (GONZBD-207); empty sends none. Ignored when Sender is set.
	PublicURL string
	// Log records every event and delivery (GONZBD-207); nil makes one on the
	// channel repository's store, and none when there is no repository.
	Log *Log
	// Publish sends an aggregated live event (events.Bus.Publish); optional.
	Publish func(topic, key string, data any)
}

// What a delivery goes to.
const (
	toChannel = iota
	toWebhook
	toPush
)

type delivery struct {
	kind    int
	id      string // channel, webhook or push subscription id
	msg     Message
	job     *JobInfo
	push    []byte // the JSON a push carries
	attempt int
	callID  string // webhook call id, kept over retries
	eventID int64  // the notification log entry of the event; 0 when not logged
}

// Dispatcher sends activity to the channels, webhooks and devices that
// subscribe to it, from one bounded queue.
type Dispatcher struct {
	o           Options
	hookBackoff []time.Duration
	queue       chan delivery
	dropped     atomic.Int64
	wg          sync.WaitGroup
	done        chan struct{}
}

// NewDispatcher returns a Dispatcher; start it with Run.
func NewDispatcher(o Options) *Dispatcher {
	if o.Sender == nil {
		o.Sender = NewSenderVia(o.Proxy)
		o.Sender.PublicURL = o.PublicURL
	}
	if o.Log == nil && o.Repo != nil {
		o.Log = NewLog(o.Repo.st)
	}
	if o.Logger == nil {
		o.Logger = slog.Default()
	}
	hb := WebhookBackoff
	if o.Backoff == nil {
		o.Backoff = DefaultBackoff
	} else {
		hb = o.Backoff
	}
	return &Dispatcher{o: o, hookBackoff: hb, queue: make(chan delivery, QueueSize), done: make(chan struct{})}
}

// Dropped counts deliveries dropped because the queue was full.
func (d *Dispatcher) Dropped() int64 { return d.dropped.Load() }

// Notify is the activity.Service listener: it queues the entry for every
// enabled channel, webhook and device that subscribes to its event. It never
// blocks on delivery. Entries about notifications themselves are not
// notified, so a failing channel cannot feed itself.
func (d *Dispatcher) Notify(e activity.Event) {
	key := EventKey(e.Type)
	if key == "" {
		return
	}
	d.fanOut(key, Message{Type: e.Type, At: e.At, Level: e.Level, Source: e.Source, Title: e.Title, Detail: e.Detail, TargetType: e.TargetType, TargetID: e.TargetID})
}

// JobAdded tells the webhooks that subscribe to job.added about a new job.
func (d *Dispatcher) JobAdded(j JobInfo) {
	d.fanOut(EventJobAdded, Message{
		Type: EventJobAdded, At: time.Now(), Level: "info", Source: "job", Title: j.Name + " added",
		TargetType: "job", TargetID: j.ID,
	})
}

// fanOut queues m for every channel, webhook and device that wants key, and
// records the event and its skipped deliveries in the notification log.
func (d *Dispatcher) fanOut(key string, m Message) {
	ctx := context.Background()
	eid := d.logEvent(ctx, m)
	if d.o.Repo != nil {
		chans, err := d.o.Repo.List(ctx)
		if err != nil {
			d.o.Logger.Warn("notifications: listing channels", "err", err)
		}
		for _, c := range chans {
			if c.Enabled && slices.Contains(c.Events, key) {
				if p, ok := providerOf(c.Kind); ok && len(p.Events) > 0 && !slices.Contains(p.Events, key) {
					d.logSkip(ctx, eid, m, Delivery{Kind: TargetChannel, TargetID: c.ID, TargetName: c.Name, Method: c.Kind}, "this channel type only acts on "+strings.Join(p.Events, ", "))
					continue
				}
				d.enqueue(delivery{kind: toChannel, id: c.ID, msg: m, attempt: 1, eventID: eid})
			}
		}
	}
	if d.o.Webhooks != nil {
		d.fanOutWebhooks(ctx, key, m, eid)
	}
	if d.o.Push != nil {
		d.fanOutPush(ctx, key, m, eid)
	}
}

// logEvent records an event that fired and tells live clients.
func (d *Dispatcher) logEvent(ctx context.Context, m Message) int64 {
	if d.o.Log == nil {
		return 0
	}
	subject := m.Title
	if m.TargetType == "job" && m.TargetID != "" && d.o.Job != nil {
		if j, ok := d.o.Job(ctx, m.TargetID); ok && j.Name != "" {
			subject = j.Name
		}
	}
	mk := m
	mk.Type = logKey(m.Type)
	id, err := d.o.Log.RecordEvent(ctx, mk, subject)
	if err != nil {
		d.o.Logger.Warn("notifications: logging an event", "err", err)
		return 0
	}
	d.publishLog(id)
	return id
}

// logKey is the event key the log files an activity type under.
func logKey(t string) string {
	if k := EventKey(t); k != "" {
		return k
	}
	return t
}

// publishLog tells live clients the log of event id changed. The bus keeps
// the latest per event, so a burst of attempts is one message.
func (d *Dispatcher) publishLog(eventID int64) {
	if d.o.Publish != nil && eventID != 0 {
		d.o.Publish("notifications", strconv.FormatInt(eventID, 10), map[string]int64{"event_id": eventID})
	}
}

// logDelivery records one attempt of x.
func (d *Dispatcher) logDelivery(ctx context.Context, x delivery, row Delivery) {
	if d.o.Log == nil {
		return
	}
	row.EventID, row.Event, row.Attempt = x.eventID, logKey(x.msg.Type), x.attempt
	if row.At.IsZero() {
		row.At = time.Now()
	}
	if _, err := d.o.Log.AddDelivery(context.WithoutCancel(ctx), row); err != nil {
		d.o.Logger.Warn("notifications: logging a delivery", "err", err)
		return
	}
	d.publishLog(x.eventID)
}

// logSkip records a delivery that was not tried, and why.
func (d *Dispatcher) logSkip(ctx context.Context, eventID int64, m Message, row Delivery, reason string) {
	row.Status, row.Reason = StatusSkipped, reason
	d.logDelivery(ctx, delivery{eventID: eventID, msg: m, attempt: 1}, row)
}

func (d *Dispatcher) fanOutWebhooks(ctx context.Context, key string, m Message, eid int64) {
	hooks, err := d.o.Webhooks.List(ctx)
	if err != nil {
		d.o.Logger.Warn("webhooks: listing", "err", err)
		return
	}
	var job *JobInfo
	looked := false
	for _, h := range hooks {
		if !h.Enabled || !slices.Contains(h.Events, key) {
			continue
		}
		if !looked && m.TargetType == "job" && m.TargetID != "" && d.o.Job != nil {
			looked = true
			if j, ok := d.o.Job(ctx, m.TargetID); ok {
				job = &j
			}
		}
		if !h.Matches(key, job) {
			d.logSkip(ctx, eid, m, Delivery{Kind: TargetWebhook, TargetID: h.ID, TargetName: h.Name, Method: "webhook"}, "the job's category is not one this webhook is limited to")
			continue
		}
		d.enqueue(delivery{kind: toWebhook, id: h.ID, msg: m, job: job, attempt: 1, callID: newDeliveryID(), eventID: eid})
	}
}

func (d *Dispatcher) fanOutPush(ctx context.Context, key string, m Message, eid int64) {
	if key == EventJobAdded {
		return
	}
	st, err := d.o.Push.Settings(ctx)
	if err != nil || !st.Enabled || !slices.Contains(st.Events, key) {
		return
	}
	subs, err := d.o.Push.Subs(ctx)
	if err != nil || len(subs) == 0 {
		return
	}
	if key != EventJobFailed && st.Quiet(time.Now()) {
		d.logSkip(ctx, eid, m, Delivery{Kind: TargetPush, TargetID: "", TargetName: "Web push", Method: "push"}, "quiet hours")
		return
	}
	payload, _ := json.Marshal(PushFor(m))
	for _, p := range subs {
		d.enqueue(delivery{kind: toPush, id: p.ID, msg: m, push: payload, attempt: 1, eventID: eid})
	}
}

func (d *Dispatcher) enqueue(x delivery) {
	select {
	case <-d.done:
		return
	default:
	}
	select {
	case d.queue <- x:
	default:
		if n := d.dropped.Add(1); n == 1 || n%100 == 0 {
			d.o.Logger.Warn("notifications: queue full, deliveries dropped", "event", x.msg.Type, "dropped", n)
		}
	}
}

// Run delivers until ctx is done.
func (d *Dispatcher) Run(ctx context.Context) error {
	for range Workers {
		d.wg.Add(1)
		go func() {
			defer d.wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case x := <-d.queue:
					d.deliver(ctx, x)
				}
			}
		}()
	}
	if d.o.Log != nil {
		d.wg.Add(1)
		go func() { // the log is also pruned as events arrive; this covers quiet installs
			defer d.wg.Done()
			t := time.NewTicker(time.Hour)
			defer t.Stop()
			for {
				_ = d.o.Log.Prune(ctx, time.Now())
				select {
				case <-ctx.Done():
					return
				case <-t.C:
				}
			}
		}()
	}
	<-ctx.Done()
	close(d.done)
	d.wg.Wait()
	return nil
}

// Idle reports whether nothing is queued (tests).
func (d *Dispatcher) Idle() bool { return len(d.queue) == 0 }

func (d *Dispatcher) deliver(ctx context.Context, x delivery) {
	switch x.kind {
	case toWebhook:
		d.deliverWebhook(ctx, x)
	case toPush:
		d.deliverPush(ctx, x)
	default:
		d.deliverChannel(ctx, x)
	}
}

// retryLater queues x again after its backoff.
func (d *Dispatcher) retryLater(x delivery, backoff []time.Duration) {
	wait := backoff[min(x.attempt-1, len(backoff)-1)]
	x.attempt++
	time.AfterFunc(wait, func() { d.enqueue(x) })
}

func (d *Dispatcher) deliverChannel(ctx context.Context, x delivery) {
	c, ok, err := d.o.Repo.Get(ctx, x.id)
	if err != nil || !ok || !c.Enabled {
		return // deleted or switched off while waiting
	}
	tr, err := d.o.Sender.SendTraced(ctx, c, x.msg)
	row := Delivery{Kind: TargetChannel, TargetID: c.ID, TargetName: c.Name, Method: c.Kind, Status: StatusOK,
		DurationMS: tr.Duration.Milliseconds(), HTTPMethod: tr.Method, Target: tr.Target, Signed: tr.Signed,
		Request: tr.Request, ResponseCode: tr.Code, ResponseBody: tr.Response}
	if err == nil {
		d.logDelivery(ctx, x, row)
		_ = d.o.Repo.SetResult(context.WithoutCancel(ctx), c.ID, time.Now(), true, "")
		return
	}
	if ctx.Err() != nil {
		return
	}
	row.Error = err.Error()
	if x.attempt < Attempts {
		row.Status = StatusRetrying
		d.logDelivery(ctx, x, row)
		d.retryLater(x, d.o.Backoff)
		_ = d.o.Repo.SetResult(context.WithoutCancel(ctx), c.ID, time.Now(), false, err.Error()+" (retrying)")
		return
	}
	row.Status = StatusFailed
	d.logDelivery(ctx, x, row)
	_ = d.o.Repo.SetResult(context.WithoutCancel(ctx), c.ID, time.Now(), false, err.Error())
	d.o.Logger.Warn("notification delivery failed", "channel", c.Name, "kind", c.Kind, "event", x.msg.Type, "err", err)
	if d.o.Recorder != nil {
		d.o.Recorder.Note(ctx, activity.Event{
			Type: "notify.failed", Source: activity.SourceNotification, Level: activity.LevelWarn,
			Title:  "Notification to " + c.Name + " failed",
			Detail: err.Error() + ". Event: " + x.msg.Title, TargetType: "channel", TargetID: c.ID,
		})
	}
}

func webhookRow(res WebhookResult, x delivery) Delivery {
	return Delivery{At: time.Now(), EventID: x.eventID, Event: logKey(x.msg.Type), Attempt: x.attempt, Status: StatusOK,
		DurationMS: res.Duration.Milliseconds(), ResponseCode: res.Code, ResponseBody: res.Body, Error: res.Err,
		HTTPMethod: res.Method, Target: res.Target, Signed: res.Signed, Request: res.Request}
}

func (d *Dispatcher) deliverWebhook(ctx context.Context, x delivery) {
	w, ok, err := d.o.Webhooks.Get(ctx, x.id)
	if err != nil || !ok || !w.Enabled {
		return
	}
	res := d.callWebhook(ctx, w, x.msg, x.job, x.callID)
	if ctx.Err() != nil {
		return
	}
	row := webhookRow(res, x)
	retry := !res.OK() && res.Retry && x.attempt < WebhookAttempts
	switch {
	case retry:
		row.Status = StatusRetrying
	case !res.OK():
		row.Status = StatusFailed
	}
	_ = d.o.Webhooks.Log(context.WithoutCancel(ctx), w.ID, row)
	d.publishLog(x.eventID)
	if retry {
		d.retryLater(x, d.hookBackoff)
		return
	}
	if res.OK() {
		return
	}
	d.o.Logger.Warn("webhook delivery failed", "webhook", w.Name, "event", x.msg.Type, "attempts", x.attempt, "err", res.Err)
	if d.o.Recorder != nil {
		d.o.Recorder.Note(ctx, activity.Event{
			Type: "notify.failed", Source: activity.SourceNotification, Level: activity.LevelWarn,
			Title:  "Webhook " + w.Name + " failed",
			Detail: res.Err + ". Event: " + x.msg.Title, TargetType: "webhook", TargetID: w.ID,
		})
	}
}

// callWebhook resolves w's secrets and calls it once.
func (d *Dispatcher) callWebhook(ctx context.Context, w Webhook, m Message, job *JobInfo, callID string) WebhookResult {
	secrets, err := d.o.Webhooks.secretValues(ctx, w)
	if err != nil {
		return WebhookResult{Err: err.Error()}
	}
	return d.o.Sender.SendWebhook(ctx, w, secrets, m, job, callID)
}

// TestWebhook calls w at once with a sample event, without retries, and logs
// the attempt like any other.
func (d *Dispatcher) TestWebhook(ctx context.Context, w Webhook) (Delivery, error) {
	if d.o.Webhooks == nil {
		return Delivery{}, errors.New("webhooks are not available")
	}
	m, job := SampleMessage("test", time.Now())
	x := delivery{msg: m, attempt: 1, eventID: d.logEvent(ctx, m)}
	res := d.callWebhook(ctx, w, m, job, newDeliveryID())
	row := webhookRow(res, x)
	if !res.OK() {
		row.Status = StatusFailed
	}
	if err := d.o.Webhooks.Log(context.WithoutCancel(ctx), w.ID, row); err != nil {
		return row, err
	}
	d.publishLog(x.eventID)
	return row, nil
}

func (d *Dispatcher) pushClient(ctx context.Context) (*webpush.Client, error) {
	keys, err := d.o.Push.Keys(ctx)
	if err != nil {
		return nil, err
	}
	h := d.o.PushHTTP
	if h == nil {
		h = newPushClient()
	}
	return &webpush.Client{HTTP: h, Keys: keys}, nil
}

// pushTo sends payload to one device; an expired subscription is removed.
func (d *Dispatcher) pushTo(ctx context.Context, c *webpush.Client, p PushSub, payload []byte, urgency string) error {
	err := c.Send(ctx, webpush.Subscription{Endpoint: p.Endpoint, P256dh: p.P256dh, Auth: p.Auth}, payload, 24*time.Hour, urgency)
	bg := context.WithoutCancel(ctx)
	switch {
	case errors.Is(err, webpush.ErrGone):
		_, _ = d.o.Push.DeleteSub(bg, p.ID)
		d.o.Logger.Info("push: removed an expired subscription", "device", p.Device)
	case err != nil:
		_ = d.o.Push.SetSubResult(bg, p.ID, false, err.Error())
	default:
		_ = d.o.Push.SetSubResult(bg, p.ID, true, "")
	}
	return err
}

func (d *Dispatcher) deliverPush(ctx context.Context, x delivery) {
	p, ok, err := d.o.Push.Sub(ctx, x.id)
	if err != nil || !ok {
		return
	}
	c, err := d.pushClient(ctx)
	if err != nil {
		d.o.Logger.Warn("push: VAPID key", "err", err)
		return
	}
	urgency := webpush.UrgencyNormal
	if x.msg.Type == EventJobFailed {
		urgency = webpush.UrgencyHigh
	}
	start := time.Now()
	err = d.pushTo(ctx, c, p, x.push, urgency)
	row := Delivery{Kind: TargetPush, TargetID: p.ID, TargetName: "Web push · " + p.Device, Method: "push", Status: StatusOK,
		DurationMS: time.Since(start).Milliseconds(), HTTPMethod: http.MethodPost, Target: pushTarget(p.Endpoint)}
	if err == nil || errors.Is(err, webpush.ErrGone) || ctx.Err() != nil {
		if err != nil && !errors.Is(err, webpush.ErrGone) {
			return
		}
		if err != nil {
			row.Status, row.Error = StatusFailed, "the device's subscription expired and was removed"
		}
		d.logDelivery(ctx, x, row)
		return
	}
	row.Error = cleanText(err.Error(), []string{p.Endpoint})
	if x.attempt < Attempts {
		row.Status = StatusRetrying
		d.logDelivery(ctx, x, row)
		d.retryLater(x, d.o.Backoff)
		return
	}
	row.Status = StatusFailed
	d.logDelivery(ctx, x, row)
	d.o.Logger.Warn("push delivery failed", "device", p.Device, "event", x.msg.Type, "err", err)
}

// pushTarget is the host of a push endpoint, which otherwise is a capability URL.
func pushTarget(endpoint string) string {
	if u, err := url.Parse(endpoint); err == nil {
		return u.Host
	}
	return ""
}

// TestPush sends a test push to every subscribed device at once, ignoring
// quiet hours and the switch, and reports how many devices took it.
func (d *Dispatcher) TestPush(ctx context.Context) (sent, failed int, err error) {
	if d.o.Push == nil {
		return 0, 0, errors.New("push is not available")
	}
	subs, err := d.o.Push.Subs(ctx)
	if err != nil {
		return 0, 0, err
	}
	if len(subs) == 0 {
		return 0, 0, ErrPushOff
	}
	c, err := d.pushClient(ctx)
	if err != nil {
		return 0, 0, err
	}
	payload, _ := json.Marshal(PushMessage{Title: "gonzbd test notification", Body: "If you can read this, push works on this device.", URL: "#/settings/webhooks", Event: "test", Tag: "test"})
	for _, p := range subs {
		if d.pushTo(ctx, c, p, payload, webpush.UrgencyNormal) == nil {
			sent++
		} else {
			failed++
		}
	}
	return sent, failed, nil
}

// Test sends a test message through c at once, without retries, records the
// outcome on the stored channel and in the notification log.
func (d *Dispatcher) Test(ctx context.Context, c Channel) error {
	m := Message{
		Type: "test", At: time.Now(), Level: "info", Source: "notification",
		Title: "gonzbd test notification", Detail: "If you can read this, " + c.Name + " works.",
	}
	tr, err := d.o.Sender.SendTraced(ctx, c, m)
	text := ""
	row := Delivery{Kind: TargetChannel, TargetID: c.ID, TargetName: c.Name, Method: c.Kind, Status: StatusOK,
		DurationMS: tr.Duration.Milliseconds(), HTTPMethod: tr.Method, Target: tr.Target, Signed: tr.Signed,
		Request: tr.Request, ResponseCode: tr.Code, ResponseBody: tr.Response}
	if err != nil {
		text = err.Error()
		row.Status, row.Error = StatusFailed, text
	}
	d.logDelivery(ctx, delivery{msg: m, attempt: 1, eventID: d.logEvent(ctx, m)}, row)
	_ = d.o.Repo.SetResult(context.WithoutCancel(ctx), c.ID, time.Now(), err == nil, text)
	return err
}

// ErrNotResendable is returned by Resend for a delivery that did not fail.
var ErrNotResendable = errors.New("notify: only a failed delivery can be sent again")

// Resend queues a failed delivery of the log again, as a new attempt of the
// same event. ok is false when the delivery, its event or its target is gone.
func (d *Dispatcher) Resend(ctx context.Context, deliveryID int64) (ok bool, err error) {
	if d.o.Log == nil {
		return false, errors.New("the notification log is not available")
	}
	row, found, err := d.o.Log.Delivery(ctx, deliveryID)
	if err != nil || !found {
		return false, err
	}
	if row.Status != StatusFailed {
		return true, ErrNotResendable
	}
	m, found, err := d.o.Log.Event(ctx, row.EventID)
	if err != nil || !found {
		return false, err
	}
	x := delivery{id: row.TargetID, msg: m, attempt: 1, eventID: row.EventID}
	switch row.Kind {
	case TargetChannel:
		if d.o.Repo == nil {
			return false, nil
		}
		if _, found, err = d.o.Repo.Get(ctx, row.TargetID); err != nil || !found {
			return false, err
		}
		x.kind = toChannel
	case TargetWebhook:
		if d.o.Webhooks == nil {
			return false, nil
		}
		if _, found, err = d.o.Webhooks.Get(ctx, row.TargetID); err != nil || !found {
			return false, err
		}
		x.kind, x.callID = toWebhook, newDeliveryID()
		if m.TargetType == "job" && m.TargetID != "" && d.o.Job != nil {
			if j, ok := d.o.Job(ctx, m.TargetID); ok {
				x.job = &j
			}
		}
	case TargetPush:
		if d.o.Push == nil {
			return false, nil
		}
		if _, found, err = d.o.Push.Sub(ctx, row.TargetID); err != nil || !found {
			return false, err
		}
		payload, _ := json.Marshal(PushFor(m))
		x.kind, x.push = toPush, payload
	default:
		return false, nil
	}
	// The queue is bounded; a full queue drops like any other delivery.
	d.enqueue(x)
	return true, nil
}
