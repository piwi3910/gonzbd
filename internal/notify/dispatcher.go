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
	// Backoff overrides DefaultBackoff (tests).
	Backoff []time.Duration

	// GONZBD-139: Web Push. A nil repo leaves that part off. (Webhooks are
	// integrations since GONZBD-211.)
	Push *PushRepo
	// PushHTTP performs the push requests; nil makes the default client.
	PushHTTP *http.Client
	// Job looks up the job an event is about, for the notification log; nil
	// logs the event title.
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
	// PushVisible says whether the device of a user may be told about the event (GONZBD-241): a
	// user of the user role gets the events about its own jobs and none about the rest of the
	// system. The channels an admin sets up (Discord, webhooks, e-mail and the like) are not
	// limited: they get every event. Nil tells every device everything.
	PushVisible func(ctx context.Context, userID int64, m Message) bool
	// HeldWindow is how long holds are gathered into one job.held message; zero is HeldWindow.
	HeldWindow time.Duration
}

// What a delivery goes to.
const (
	toChannel = iota
	toPush
)

type delivery struct {
	kind    int
	id      string // channel or push subscription id
	msg     Message
	push    []byte // the JSON a push carries
	attempt int
	eventID int64 // the notification log entry of the event; 0 when not logged
}

// Dispatcher sends activity to the channels and devices that
// subscribe to it, from one bounded queue.
type Dispatcher struct {
	o       Options
	queue   chan delivery
	dropped atomic.Int64
	wg      sync.WaitGroup
	done    chan struct{}
	issuer  ActionIssuer // GONZBD-239; nil leaves the pushes plain
	held    heldState    // GONZBD-256: the holds of the window that is open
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
	if o.Backoff == nil {
		o.Backoff = DefaultBackoff
	}
	return &Dispatcher{o: o, queue: make(chan delivery, QueueSize), done: make(chan struct{})}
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

// JobAdded tells the channels that subscribe to job.added about a new job.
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
	d.logEvent(ctx, m, func(eid int64) {
		d.fanOutChannels(ctx, key, m, eid)
		if d.o.Push != nil {
			d.fanOutPush(ctx, key, m, eid, nil)
		}
	})
}

// fanOutChannels queues m for every enabled channel that subscribes to key.
func (d *Dispatcher) fanOutChannels(ctx context.Context, key string, m Message, eid int64) {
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
}

// logEvent records an event that fired and goes on with then, which gets the
// event's id, once the event is stored: the log row is written with the next
// batch of the writer, so the deliveries (which refer to the row) and the
// tell-tale to live clients wait for its commit and run off the writer. When
// the event cannot be stored it is logged, then runs with id 0 so that the
// notification itself is still sent, without a log row.
func (d *Dispatcher) logEvent(ctx context.Context, m Message, then func(id int64)) {
	if d.o.Log == nil {
		then(0)
		return
	}
	subject := m.Title
	if m.TargetType == "job" && m.TargetID != "" && d.o.Job != nil {
		if j, ok := d.o.Job(ctx, m.TargetID); ok && j.Name != "" {
			subject = j.Name
		}
	}
	mk := m
	mk.Type = logKey(m.Type)
	err := d.o.Log.RecordEventAsync(ctx, mk, subject, func(id int64, err error) {
		if err != nil {
			d.o.Logger.Warn("notifications: logging an event", "err", err)
			then(0)
			return
		}
		d.publishLog(id)
		then(id)
	})
	if err != nil {
		d.o.Logger.Warn("notifications: logging an event", "err", err)
		then(0)
	}
}

// logEventWait is logEvent for a caller that needs the id before it goes on.
func (d *Dispatcher) logEventWait(ctx context.Context, m Message) int64 {
	ch := make(chan int64, 1)
	d.logEvent(ctx, m, func(id int64) { ch <- id })
	if d.o.Log != nil {
		_ = d.o.Log.st.Flush(ctx)
	}
	select {
	case id := <-ch:
		return id
	case <-ctx.Done():
		return 0
	}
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

// fanOutPush queues a push to every device. per says what a device is told: the message m, a
// version of it, or nothing (ok false); nil tells each device m when PushVisible lets it.
func (d *Dispatcher) fanOutPush(ctx context.Context, key string, m Message, eid int64, per func(PushSub) (Message, bool)) {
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
	for _, p := range subs {
		pm := m
		if per != nil {
			var ok bool
			if pm, ok = per(p); !ok {
				continue
			}
		} else if d.o.PushVisible != nil && !d.o.PushVisible(ctx, p.UserID, m) {
			continue
		}
		d.enqueue(delivery{kind: toPush, id: p.ID, msg: pm, push: d.pushPayload(ctx, pm, p), attempt: 1, eventID: eid})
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
	if err != nil {
		d.lostChannel(ctx, x, err)
		return
	}
	if !ok || !c.Enabled {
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

// lostChannel handles a delivery whose channel could not be read: a notification never
// vanishes without a trace. It is tried again while attempts remain, then recorded as failed
// in the notification log (the error redacted like every other) and warned about.
func (d *Dispatcher) lostChannel(ctx context.Context, x delivery, err error) {
	if ctx.Err() != nil {
		return
	}
	text := cleanText("the channel could not be read: "+err.Error(), nil)
	row := Delivery{Kind: TargetChannel, TargetID: x.id, TargetName: x.id, Status: StatusRetrying, Error: text}
	if x.attempt < Attempts {
		d.logDelivery(ctx, x, row)
		d.retryLater(x, d.o.Backoff)
		return
	}
	row.Status = StatusFailed
	d.logDelivery(ctx, x, row)
	d.o.Logger.Warn("notification delivery failed: channel unreadable", "channel", x.id, "event", x.msg.Type, "err", text)
	if d.o.Recorder != nil {
		d.o.Recorder.Note(ctx, activity.Event{
			Type: "notify.failed", Source: activity.SourceNotification, Level: activity.LevelWarn,
			Title:  "Notification to channel " + x.id + " failed",
			Detail: text + ". Event: " + x.msg.Title, TargetType: "channel", TargetID: x.id,
		})
	}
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
	d.logDelivery(ctx, delivery{msg: m, attempt: 1, eventID: d.logEventWait(ctx, m)}, row)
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
	case TargetPush:
		if d.o.Push == nil {
			return false, nil
		}
		var sub PushSub
		if sub, found, err = d.o.Push.Sub(ctx, row.TargetID); err != nil || !found {
			return false, err
		}
		x.kind, x.push = toPush, d.pushPayload(ctx, m, sub)
	default:
		return false, nil
	}
	// The queue is bounded; a full queue drops like any other delivery.
	d.enqueue(x)
	return true, nil
}
