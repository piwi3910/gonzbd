package notify

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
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

// fanOut queues m for every channel, webhook and device that wants key.
func (d *Dispatcher) fanOut(key string, m Message) {
	ctx := context.Background()
	if d.o.Repo != nil {
		chans, err := d.o.Repo.List(ctx)
		if err != nil {
			d.o.Logger.Warn("notifications: listing channels", "err", err)
		}
		for _, c := range chans {
			if c.Enabled && slices.Contains(c.Events, key) {
				d.enqueue(delivery{kind: toChannel, id: c.ID, msg: m, attempt: 1})
			}
		}
	}
	if d.o.Webhooks != nil {
		d.fanOutWebhooks(ctx, key, m)
	}
	if d.o.Push != nil {
		d.fanOutPush(ctx, key, m)
	}
}

func (d *Dispatcher) fanOutWebhooks(ctx context.Context, key string, m Message) {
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
			continue
		}
		d.enqueue(delivery{kind: toWebhook, id: h.ID, msg: m, job: job, attempt: 1, callID: newDeliveryID()})
	}
}

func (d *Dispatcher) fanOutPush(ctx context.Context, key string, m Message) {
	if key == EventJobAdded {
		return
	}
	st, err := d.o.Push.Settings(ctx)
	if err != nil || !st.Enabled || !slices.Contains(st.Events, key) {
		return
	}
	if key != EventJobFailed && st.Quiet(time.Now()) {
		return
	}
	subs, err := d.o.Push.Subs(ctx)
	if err != nil || len(subs) == 0 {
		return
	}
	payload, _ := json.Marshal(PushFor(m))
	for _, p := range subs {
		d.enqueue(delivery{kind: toPush, id: p.ID, msg: m, push: payload, attempt: 1})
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
	err = d.o.Sender.Send(ctx, c, x.msg)
	if err == nil {
		_ = d.o.Repo.SetResult(context.WithoutCancel(ctx), c.ID, time.Now(), true, "")
		return
	}
	if ctx.Err() != nil {
		return
	}
	if x.attempt < Attempts {
		d.retryLater(x, d.o.Backoff)
		_ = d.o.Repo.SetResult(context.WithoutCancel(ctx), c.ID, time.Now(), false, err.Error()+" (retrying)")
		return
	}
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

func (d *Dispatcher) deliverWebhook(ctx context.Context, x delivery) {
	w, ok, err := d.o.Webhooks.Get(ctx, x.id)
	if err != nil || !ok || !w.Enabled {
		return
	}
	res := d.callWebhook(ctx, w, x.msg, x.job, x.callID)
	if ctx.Err() != nil {
		return
	}
	row := Delivery{At: time.Now(), Event: x.msg.Type, Attempt: x.attempt, Status: StatusOK,
		DurationMS: res.Duration.Milliseconds(), ResponseCode: res.Code, ResponseBody: res.Body, Error: res.Err}
	retry := !res.OK() && res.Retry && x.attempt < WebhookAttempts
	switch {
	case retry:
		row.Status = StatusRetrying
	case !res.OK():
		row.Status = StatusFailed
	}
	_ = d.o.Webhooks.Log(context.WithoutCancel(ctx), w.ID, row)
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
	res := d.callWebhook(ctx, w, m, job, newDeliveryID())
	row := Delivery{At: time.Now(), Event: "test", Attempt: 1, Status: StatusOK, DurationMS: res.Duration.Milliseconds(),
		ResponseCode: res.Code, ResponseBody: res.Body, Error: res.Err}
	if !res.OK() {
		row.Status = StatusFailed
	}
	if err := d.o.Webhooks.Log(context.WithoutCancel(ctx), w.ID, row); err != nil {
		return row, err
	}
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
	err = d.pushTo(ctx, c, p, x.push, urgency)
	if err == nil || errors.Is(err, webpush.ErrGone) || ctx.Err() != nil {
		return
	}
	if x.attempt < Attempts {
		d.retryLater(x, d.o.Backoff)
		return
	}
	d.o.Logger.Warn("push delivery failed", "device", p.Device, "event", x.msg.Type, "err", err)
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

// Test sends a test message through c at once, without retries, and records
// the outcome on the stored channel.
func (d *Dispatcher) Test(ctx context.Context, c Channel) error {
	err := d.o.Sender.Send(ctx, c, Message{
		Type: "test", At: time.Now(), Level: "info", Source: "notification",
		Title: "gonzbd test notification", Detail: "If you can read this, " + c.Name + " works.",
	})
	text := ""
	if err != nil {
		text = err.Error()
	}
	_ = d.o.Repo.SetResult(context.WithoutCancel(ctx), c.ID, time.Now(), err == nil, text)
	return err
}
