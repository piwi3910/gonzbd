package api

import (
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/engine"
	"github.com/piwi3910/gonzbd/internal/job"
)

// TestStageProgressInQueue (GONZBD-141): the progress a verify, repair or
// extract worker reports reaches GET /api/v1/queue, GET /api/v1/jobs/{id} and
// the "job" event topic, resets when the job enters the next stage, and does
// not reach the database.
// Fails if: the tracker ignores stage reports, a report is attributed to the
// wrong stage, progress carries over into the next stage, an event is sent
// for every report, or a stage report changes the job row.
func TestStageProgressInQueue(t *testing.T) {
	q := newQueueEnv(t)
	js := q.submit(t, 2, 10_000)
	a, b := js[0], js[1]
	q.setState(t, a.ID, job.Verifying, "")
	q.setState(t, b.ID, job.Verifying, "")

	read := func(id string) queueJobDTO {
		t.Helper()
		var page queueResponse
		q.json(t, "GET", "/api/v1/queue", "", 200, &page)
		for _, j := range page.Jobs {
			if j.ID == id {
				return j
			}
		}
		t.Fatalf("job %s not in the queue", id)
		return queueJobDTO{}
	}
	cur := func(id string) job.Job {
		t.Helper()
		j, err := q.jobs.Get(t.Context(), id)
		if err != nil {
			t.Fatal(err)
		}
		return j
	}

	if p := read(a.ID); p.Stage != "verify" || p.StageProgress != 0 {
		t.Fatalf("before any report: stage %q progress %v", p.Stage, p.StageProgress)
	}
	before := cur(a.ID)

	q.qs.StageProgress(cur(a.ID), "verify", 0.4)
	if p := read(a.ID); p.Stage != "verify" || p.StageProgress != 0.4 {
		t.Fatalf("verify 40%%: stage %q progress %v", p.Stage, p.StageProgress)
	}
	if p := read(b.ID); p.StageProgress != 0 {
		t.Fatalf("the other job shows %v", p.StageProgress)
	}
	var detail struct {
		Detail struct {
			Progress queueJobDTO `json:"progress"`
		} `json:"detail"`
	}
	q.json(t, "GET", "/api/v1/jobs/"+a.ID, "", 200, &detail)
	if detail.Detail.Progress.Stage != "verify" || detail.Detail.Progress.StageProgress != 0.4 {
		t.Fatalf("job detail progress = %+v", detail.Detail.Progress)
	}

	// The same value went out on the "job" topic, and a burst of reports
	// publishes once, not once per report.
	evs := q.bus.topic("job")
	last, ok := evs[len(evs)-1].Data.(engine.Progress)
	if !ok || last.JobID != a.ID || last.Stage != "verify" || last.StageProgress != 0.4 {
		t.Fatalf("last job event = %+v", evs[len(evs)-1])
	}
	n := len(evs)
	for i := range 50 {
		q.qs.StageProgress(cur(a.ID), "verify", 0.4+float64(i)/1000)
	}
	if got := len(q.bus.topic("job")) - n; got > 1 {
		t.Fatalf("50 reports in a burst published %d events", got)
	}

	// Progress never goes down within a stage, a report for another stage is
	// ignored, and the next stage starts at zero.
	q.qs.StageProgress(cur(a.ID), "verify", 0.1)
	if p := read(a.ID); p.StageProgress < 0.4 {
		t.Fatalf("progress went down to %v", p.StageProgress)
	}
	q.qs.StageProgress(cur(a.ID), "extract", 0.9)
	if p := read(a.ID); p.StageProgress >= 0.9 {
		t.Fatalf("an extract report moved a verifying job to %v", p.StageProgress)
	}
	q.setState(t, a.ID, job.Repairing, "")
	if p := read(a.ID); p.Stage != "repair" || p.StageProgress != 0 {
		t.Fatalf("repair starts at stage %q progress %v", p.Stage, p.StageProgress)
	}
	time.Sleep(250 * time.Millisecond) // past the publish interval
	q.qs.StageProgress(cur(a.ID), "repair", 0.64)
	if p := read(a.ID); p.Stage != "repair" || p.StageProgress != 0.64 {
		t.Fatalf("repair 64%%: stage %q progress %v", p.Stage, p.StageProgress)
	}
	last = q.bus.topic("job")[len(q.bus.topic("job"))-1].Data.(engine.Progress)
	if last.Stage != "repair" || last.StageProgress != 0.64 {
		t.Fatalf("last job event = %+v", last)
	}

	// Reports are memory only: the job row is what the state changes made.
	after := cur(a.ID)
	if after.UpdatedAt.Before(before.UpdatedAt) || after.State != job.Repairing {
		t.Fatalf("job row = %+v", after)
	}
	q.qs.StageProgress(after, "repair", 0.9)
	if again := cur(a.ID); !again.UpdatedAt.Equal(after.UpdatedAt) {
		t.Fatal("a stage report wrote the job row")
	}

	// A finished job drops what the tracker held.
	q.setState(t, a.ID, job.Finalizing, "")
	if p := read(a.ID); p.Stage != "finalize" || p.StageProgress != 0 {
		t.Fatalf("finalizing: stage %q progress %v", p.Stage, p.StageProgress)
	}
}
