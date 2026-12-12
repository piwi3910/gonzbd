package notify

import (
	"context"
	"log/slog"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/piwi3910/gonzbd/internal/activity"
)

// Delivery bounds.
const (
	// QueueSize bounds the deliveries waiting; one beyond it is dropped.
	QueueSize = 256
	// Workers deliver concurrently.
	Workers = 2
	// Attempts is how often a delivery is tried before it fails for good.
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
}

type delivery struct {
	channelID string
	msg       Message
	attempt   int
}

// Dispatcher sends activity to the channels that subscribe to it.
type Dispatcher struct {
	o       Options
	queue   chan delivery
	dropped atomic.Int64
	wg      sync.WaitGroup
	done    chan struct{}
}

// NewDispatcher returns a Dispatcher; start it with Run.
func NewDispatcher(o Options) *Dispatcher {
	if o.Sender == nil {
		o.Sender = NewSender()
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
// enabled channel that subscribes to its event. It never blocks. Entries
// about notifications themselves are not notified, so a failing channel
// cannot feed itself.
func (d *Dispatcher) Notify(e activity.Event) {
	key := EventKey(e.Type)
	if key == "" {
		return
	}
	chans, err := d.o.Repo.List(context.Background())
	if err != nil {
		d.o.Logger.Warn("notifications: listing channels", "err", err)
		return
	}
	m := Message{Type: e.Type, At: e.At, Level: e.Level, Source: e.Source, Title: e.Title, Detail: e.Detail, TargetType: e.TargetType, TargetID: e.TargetID}
	for _, c := range chans {
		if c.Enabled && slices.Contains(c.Events, key) {
			d.enqueue(delivery{channelID: c.ID, msg: m, attempt: 1})
		}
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
	c, ok, err := d.o.Repo.Get(ctx, x.channelID)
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
		wait := d.o.Backoff[min(x.attempt-1, len(d.o.Backoff)-1)]
		x.attempt++
		time.AfterFunc(wait, func() { d.enqueue(x) })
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
