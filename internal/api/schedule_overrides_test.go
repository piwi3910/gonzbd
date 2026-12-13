package api

import (
	"context"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/schedule"
)

// holdControl is a controller that reports a free-space hold and one forced job.
type holdControl struct {
	*fakeControl
	why    string
	forced string
}

func (h *holdControl) StartHold() (string, bool) { return h.why, h.why != "" }
func (h *holdControl) IsForced(id string) bool   { return id == h.forced }

// TestScheduleOverridesAPI: GONZBD-145. GET and PUT /api/v1/schedule/overrides
// read and store vacation mode, the free-space threshold and the
// worker-priority window, name the field a bad value is in, accept a GET body
// back with its read-only fields, and report the live free-space hold.
// Fails if: a value is not stored or not read back, a bad one is accepted or
// lacks the field, the defaults are not nice 15 from 08:00 to 23:00 with
// everything off, or the hold is missing from the answer.
func TestScheduleOverridesAPI(t *testing.T) {
	e := schedEnv(t)
	var got schedule.Overrides
	e.json(t, "GET", "/api/v1/schedule/overrides", "", 200, &got)
	if got.Vacation.Enabled || got.LowDisk.MinFreeBytes != 0 || got.WorkerPriority.Enabled ||
		got.WorkerPriority.Nice != 15 || got.WorkerPriority.From != "08:00" || got.WorkerPriority.Until != "23:00" {
		t.Fatalf("defaults = %+v", got)
	}

	tomorrow := time.Now().UTC().AddDate(0, 0, 1).Format("2006-01-02")
	e.json(t, "PUT", "/api/v1/schedule/overrides", `{
		"vacation":{"enabled":true,"until":"`+tomorrow+`"},
		"low_disk":{"min_free_bytes":53687091200},
		"worker_priority":{"enabled":true,"nice":10,"from":"09:00","until":"22:00"}}`, 200, &got)
	if !got.Vacation.Enabled || got.Vacation.Until != tomorrow || got.Vacation.EndsAt == nil ||
		got.LowDisk.MinFreeBytes != 53687091200 || got.WorkerPriority.Nice != 10 || got.WorkerPriority.From != "09:00" {
		t.Fatalf("PUT returned %+v", got)
	}
	var again schedule.Overrides
	e.json(t, "GET", "/api/v1/schedule/overrides", "", 200, &again)
	if again.Vacation.Until != tomorrow || again.LowDisk.MinFreeBytes != 53687091200 || !again.WorkerPriority.Enabled {
		t.Fatalf("GET returned %+v", again)
	}

	// What was read can be sent back, read-only fields included.
	body := `{"vacation":{"enabled":false,"until":"","active":false},"low_disk":{"min_free_bytes":0,"held":false},
		"worker_priority":{"enabled":false,"nice":15,"from":"08:00","until":"23:00","active":false}}`
	e.json(t, "PUT", "/api/v1/schedule/overrides", body, 200, &got)
	if got.Vacation.Enabled || got.LowDisk.MinFreeBytes != 0 {
		t.Fatalf("after switching off: %+v", got)
	}

	for field, body := range map[string]string{
		"vacation.until":          `{"vacation":{"enabled":true,"until":"2020-01-01"}}`,
		"low_disk.min_free_bytes": `{"low_disk":{"min_free_bytes":-1}}`,
		"worker_priority.nice":    `{"worker_priority":{"nice":99,"from":"08:00","until":"23:00"}}`,
		"worker_priority.from":    `{"worker_priority":{"nice":15,"from":"8","until":"23:00"}}`,
	} {
		var bad errorBody
		e.json(t, "PUT", "/api/v1/schedule/overrides", body, 400, &bad)
		if bad.Field != field {
			t.Errorf("%s: field %q (%s)", body, bad.Field, bad.Detail)
		}
	}
	e.json(t, "PUT", "/api/v1/schedule/overrides", `{"nonsense":1}`, 400, nil)
	e.json(t, "GET", "/api/v1/schedule/overrides", "", 200, &again)
	if again.Vacation.Enabled || again.LowDisk.MinFreeBytes != 0 {
		t.Fatalf("a refused PUT changed the stored overrides: %+v", again)
	}

	// The live free-space hold rides along.
	e.api.control = &holdControl{fakeControl: e.ctl, why: "only 3 GB free on /incomplete"}
	e.json(t, "GET", "/api/v1/schedule/overrides", "", 200, &again)
	if !again.LowDisk.Held || again.LowDisk.Reason == "" {
		t.Fatalf("hold missing: %+v", again.LowDisk)
	}
}

// TestQueueShowsWhatHoldsAJob: GONZBD-144 and GONZBD-145. The queue names the
// schedule rule holding a job of a paused category back, leaves other
// categories alone, drops the mark for a forced job the rule lets through, and
// shows the free-space reason on queued jobs.
// Fails if: held_by is missing, wrong, or set on jobs nothing holds.
func TestQueueShowsWhatHoldsAJob(t *testing.T) {
	q := newQueueEnv(t)
	ctx := context.Background()
	js, err := q.jobs.SubmitBatch(ctx, []job.NewJob{
		{Name: "Show.S01", Bytes: 1000, NZB: []byte("<nzb/>"), Category: "TV"},
		{Name: "Movie.2026", Bytes: 1000, NZB: []byte("<nzb/>"), Category: "movies"},
		{Name: "Show.S02", Bytes: 1000, NZB: []byte("<nzb/>"), Category: "tv"},
	})
	if err != nil {
		t.Fatal(err)
	}
	hc := &holdControl{fakeControl: q.ctl, forced: js[2].ID}
	q.api.control = hc
	sched := schedule.New(schedule.Options{Repo: schedule.NewRepo(q.st), Apply: q.ctl, Settings: q.set})
	q.api.schedule = sched
	q.json(t, "PUT", "/api/v1/schedules", `{"timezone":"UTC","rules":[
		{"name":"Kids","days":["mon","tue","wed","thu","fri","sat","sun"],"from":"00:00","action":"pause","categories":["tv"]}]}`, 200, nil)
	rctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() { defer close(done); _ = sched.Run(rctx) }()
	defer func() { cancel(); <-done }()
	deadline := time.Now().Add(5 * time.Second)
	for {
		if _, ok := sched.HoldFor("tv"); ok {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the category rule never came into force")
		}
		time.Sleep(5 * time.Millisecond)
	}

	var list struct{ Jobs []queueJobDTO }
	q.json(t, "GET", "/api/v1/queue", "", 200, &list)
	by := map[string]*heldBy{}
	for _, j := range list.Jobs {
		by[j.Name] = j.HeldBy
	}
	if h := by["Show.S01"]; h == nil || h.Kind != "schedule_rule" || h.RuleName != "Kids" || len(h.Categories) != 1 || h.RuleID == "" {
		t.Fatalf("held tv job: %+v", h)
	}
	if by["Movie.2026"] != nil {
		t.Fatalf("a movie is held: %+v", by["Movie.2026"])
	}
	if by["Show.S02"] != nil {
		t.Fatalf("a forced job the rule lets through is held: %+v", by["Show.S02"])
	}

	// Too little free space holds every queued job, and says why.
	hc.why = "only 3 GB free on /incomplete, below the 50 GB threshold"
	q.json(t, "GET", "/api/v1/queue", "", 200, &list)
	for _, j := range list.Jobs {
		if j.Category == "movies" && (j.HeldBy == nil || j.HeldBy.Kind != "low_disk" || j.HeldBy.Message != hc.why) {
			t.Fatalf("movie with a free-space hold: %+v", j.HeldBy)
		}
	}
}
