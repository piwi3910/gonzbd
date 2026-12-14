package api

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
)

// holdingControl is a Controller that holds every queued job for propagation
// until a fixed time.
type holdingControl struct {
	*fakeControl
	until time.Time
}

func (h holdingControl) PropagationHold(j job.Job) (time.Time, bool) {
	return h.until, j.State == job.Queued
}

// TestPropagationDelaySetting: the delay is part of the download settings, a
// PUT that names only one field keeps the other, and a value outside 0 to a
// day is refused with its field.
// Fails if: the delay is not stored, saving it resets the cancel policy, or an
// invalid value is accepted.
func TestPropagationDelaySetting(t *testing.T) {
	e := newEnv(t, 0)
	var got struct {
		CancelPolicy string `json:"cancel_policy"`
		Delay        int    `json:"propagation_delay_minutes"`
	}
	e.json(t, "PUT", "/api/v1/settings/downloads", `{"cancel_policy":"delete"}`, 200, &got)
	e.json(t, "PUT", "/api/v1/settings/downloads", `{"propagation_delay_minutes":15}`, 200, &got)
	if got.CancelPolicy != "delete" || got.Delay != 15 {
		t.Fatalf("after saving the delay: %+v", got)
	}
	e.json(t, "GET", "/api/v1/settings/downloads", "", 200, &got)
	if got.CancelPolicy != "delete" || got.Delay != 15 {
		t.Fatalf("stored: %+v", got)
	}
	e.json(t, "PUT", "/api/v1/settings/downloads", `{"propagation_delay_minutes":-1}`, 400, nil)
	e.json(t, "PUT", "/api/v1/settings/downloads", `{"propagation_delay_minutes":1441}`, 400, nil)
	e.json(t, "PUT", "/api/v1/settings/downloads", `{}`, 400, nil)
}

// TestQueueShowsPropagationHold: a queued job held for propagation says so in
// held_by, with the time it starts.
// Fails if: the queue omits the hold or its end.
func TestQueueShowsPropagationHold(t *testing.T) {
	e := newEnv(t, 0)
	until := time.Now().Add(10 * time.Minute).Truncate(time.Second)
	e.mux = http.NewServeMux()
	e.api = New(Options{Jobs: e.jobs, Control: holdingControl{e.ctl, until}, Settings: e.set, Store: e.st})
	e.api.Routes(e.mux)
	if _, err := e.jobs.SubmitBatch(context.Background(), []job.NewJob{{Name: "new post", NZB: []byte(sampleNZB)}}); err != nil {
		t.Fatal(err)
	}
	var q struct {
		Jobs []struct {
			HeldBy *struct {
				Kind    string     `json:"kind"`
				Until   *time.Time `json:"until"`
				Message string     `json:"message"`
			} `json:"held_by"`
		} `json:"jobs"`
	}
	e.json(t, "GET", "/api/v1/queue", "", 200, &q)
	if len(q.Jobs) != 1 || q.Jobs[0].HeldBy == nil {
		t.Fatalf("queue = %+v", q)
	}
	h := q.Jobs[0].HeldBy
	if h.Kind != "propagation" || h.Until == nil || !h.Until.Equal(until) || h.Message != "Waiting for propagation until "+until.Local().Format("15:04") {
		t.Fatalf("held_by = %+v", h)
	}
}
