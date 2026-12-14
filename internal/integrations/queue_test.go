package integrations

import (
	"context"
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/activity"
	"github.com/piwi3910/gonzbd/internal/notify"
)

// TestQueuePauseResumeTriggers covers GONZBD-212.
// Fails if pausing or resuming the queue is not an entry of the activity log
// with its reason; if it does not reach an integration rule on queue.paused or
// queue.resumed with that reason in the payload; if the events are not
// selectable for notifications; if a change seen twice (by the control and by
// the watcher) is recorded twice; or if the first observation, a pause stored
// before the start, is announced.
func TestQueuePauseResumeTriggers(t *testing.T) {
	for _, k := range []string{"queue.paused", "queue.resumed"} {
		if !slices.Contains(Triggers, k) || TriggerLabels[k] == "" {
			t.Errorf("%s is not an integration trigger", k)
		}
		if !slices.Contains(notify.Events, k) || notify.EventKey(k) != k {
			t.Errorf("%s is not a notification event", k)
		}
	}

	e := newEnv(t)
	svc := activity.New(e.st)
	svc.OnRecord(e.runner.Notify)
	app := newCapture(t, 200, `{}`)
	e.save(t, Integration{Kind: "homeassistant", Name: "HA hook", Fields: map[string]string{"url": app.srv.URL, "webhook_id": "queue-hook-9876"},
		Rules: []Rule{{QueuePaused, "webhook"}, {QueueResumed, "webhook"}}})

	state := activity.QueueState{Paused: true, Kind: activity.PauseManual} // stored before the start
	svc.SetQueueState(func(context.Context) (activity.QueueState, error) { return state, nil })
	ctx := context.Background()
	svc.ObserveQueue(ctx)
	if got := len(app.all()); got != 0 {
		t.Fatalf("the baseline was announced: %d calls", got)
	}

	next := func(want int) (typ, detail string) {
		t.Helper()
		waitFor(t, "the integration call", func() bool { return len(app.all()) >= want })
		var p struct{ Event, Detail string }
		if err := json.Unmarshal(app.all()[want-1].Body, &p); err != nil {
			t.Fatal(err)
		}
		return p.Event, p.Detail
	}

	state = activity.QueueState{}
	svc.ObserveQueue(ctx)
	svc.ObserveQueue(ctx) // the control and the watcher both see it
	if typ, d := next(1); typ != "queue.resumed" || d != "Resumed" {
		t.Errorf("resume = %q %q", typ, d)
	}

	until := time.Now().Add(2 * time.Hour)
	state = activity.QueueState{Paused: true, Kind: activity.PauseTimed, Until: until}
	svc.ObserveQueue(ctx)
	if typ, d := next(2); typ != "queue.paused" || d != "Timed pause until "+until.Local().Format("15:04") {
		t.Errorf("timed pause = %q %q", typ, d)
	}

	state = activity.QueueState{}
	state.Kind = activity.PauseManual
	svc.ObserveQueue(ctx)
	if typ, d := next(3); typ != "queue.resumed" || d != "Resumed manually" {
		t.Errorf("manual resume = %q %q", typ, d)
	}

	state = activity.QueueState{Paused: true, Kind: activity.PauseRule, Name: "Night"}
	svc.ObserveQueue(ctx)
	if typ, d := next(4); typ != "queue.paused" || d != `Schedule rule "Night"` {
		t.Errorf("rule pause = %q %q", typ, d)
	}
	state = activity.QueueState{}
	svc.ObserveQueue(ctx)
	if typ, d := next(5); typ != "queue.resumed" || d != `Schedule rule "Night" ended` {
		t.Errorf("rule resume = %q %q", typ, d)
	}

	// Each change is one entry of the activity log, in order, once.
	pg, err := svc.List(ctx, activity.Filter{Source: activity.SourceQueue, Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, ev := range pg.Events {
		got = append(got, ev.Type)
	}
	want := []string{"queue.resumed", "queue.paused", "queue.resumed", "queue.paused", "queue.resumed"}
	if !slices.Equal(got, want) {
		t.Errorf("activity entries (newest first) = %v, want %v", got, want)
	}
	if n := len(app.all()); n != 5 {
		t.Errorf("%d integration calls, want 5", n)
	}
}
