package integrations

import (
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/activity"
)

// TestUpdateAvailableTrigger fails if the update.available entry of the
// activity stream no longer runs the rules that name it (webhooks that
// subscribed to it in v0.1.0 were moved with that rule), or if a rule on
// another trigger runs for it.
func TestUpdateAvailableTrigger(t *testing.T) {
	e := newEnv(t)
	srv, hits := hookServer(t, 200)
	other, otherHits := hookServer(t, 200)
	e.save(t, custom("Update", srv.URL, nil, UpdateAvail))
	e.save(t, custom("Other", other.URL, nil, JobFailed))

	e.runner.Notify(activity.Event{Type: "update.available", Source: "settings", Level: "info", Title: "gonzbd 9.9.9 is available", At: time.Now()})

	waitFor(t, "the update webhook to be called", func() bool { return len(hits()) == 1 })
	time.Sleep(60 * time.Millisecond)
	if got := hits()[0].header.Get("X-Gonzbd-Event"); got != "update.available" {
		t.Errorf("event header = %q", got)
	}
	if n := len(otherHits()); n != 0 {
		t.Errorf("a job.failed rule ran for update.available: %d calls", n)
	}
}
