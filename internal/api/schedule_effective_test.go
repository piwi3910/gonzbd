package api

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/schedule"
)

func TestEffectiveScheduleAPI(t *testing.T) {
	// Fails if the endpoint does not return the resolved 7 x 24 week, the rule in force now and the next change, if
	// the week parameter is ignored or accepted when malformed, or if a timed pause is missing from the answer.
	e := schedEnv(t)
	var put schedule.State
	e.json(t, "PUT", "/api/v1/schedules", `{"timezone":"UTC","rules":[
		{"name":"Workday","days":["mon","tue","wed","thu","fri"],"from":"07:00","until":"18:00","action":"bandwidth","value":100000000},
		{"name":"Night","days":["mon","tue","wed","thu","fri","sat","sun"],"from":"23:00","until":"07:00","action":"bandwidth","value":0}]}`, 200, &put)
	if len(put.Rules) != 2 || put.Rules[0].Name != "Workday" || put.Rules[0].Until != "18:00" || put.Rules[0].Time != "07:00" {
		t.Fatalf("PUT returned %+v", put.Rules)
	}

	var eff schedule.Effective
	e.json(t, "GET", "/api/v1/schedules/effective?week=2026-12-09", "", 200, &eff)
	if eff.WeekStart != "2026-12-07" || len(eff.Grid) != 7 || len(eff.Grid[0].Hours) != 24 {
		t.Fatalf("week %s, %d rows", eff.WeekStart, len(eff.Grid))
	}
	if c := eff.Grid[2].Hours[9]; c.State != schedule.StateLimited || c.Limit != 100_000_000 || c.RuleName != "Workday" {
		t.Fatalf("wednesday 09:00 = %+v", c)
	}
	if c := eff.Grid[5].Hours[9]; c.State != schedule.StateFull {
		t.Fatalf("saturday 09:00 = %+v", c)
	}
	if eff.Next == nil || eff.Timezone != "UTC" {
		t.Fatalf("next = %+v zone %q", eff.Next, eff.Timezone)
	}

	until := time.Now().Add(time.Hour).UTC().Truncate(time.Second)
	e.json(t, "PUT", "/api/v1/status", fmt.Sprintf(`{"pause_until":%q}`, until.Format(time.RFC3339)), 200, nil)
	eff = schedule.Effective{}
	e.json(t, "GET", "/api/v1/schedules/effective", "", 200, &eff)
	if eff.Timed.PauseUntil == nil || !eff.Timed.PauseUntil.Equal(until) {
		t.Fatalf("timed = %+v, want the pause until %s", eff.Timed, until)
	}

	var bad struct{ Field string }
	e.json(t, "GET", "/api/v1/schedules/effective?week=next", "", 400, &bad)
	if bad.Field != "week" {
		t.Fatalf("bad week: %+v", bad)
	}
}

func TestRuleSetLimitIsReportedAsRule(t *testing.T) {
	// Fails if the status reports "manual" for a limit a schedule rule set, or "rule" once someone changed it by hand.
	e := schedEnv(t)
	sched := e.api.schedule
	var put schedule.State
	e.json(t, "PUT", "/api/v1/schedules", `{"timezone":"UTC","rules":[
		{"name":"Always","days":["mon","tue","wed","thu","fri","sat","sun"],"from":"00:00","action":"bandwidth","value":2000000}]}`, 200, &put)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); _ = sched.Run(ctx) }()
	defer func() { cancel(); <-done }()

	var st statusDTO
	deadline := time.Now().Add(5 * time.Second)
	for st.LimitSource != "rule" {
		if time.Now().After(deadline) {
			t.Fatalf("status = %+v, want limit_source rule", st)
		}
		time.Sleep(5 * time.Millisecond)
		e.json(t, "GET", "/api/v1/status", "", 200, &st)
	}
	if st.BandwidthLimit != 2_000_000 {
		t.Fatalf("limit = %d", st.BandwidthLimit)
	}
	e.json(t, "PUT", "/api/v1/status", `{"bandwidth_limit":1000000}`, 200, &st)
	if st.LimitSource != "manual" {
		t.Fatalf("after a manual change: %+v", st)
	}
}

func TestForceRefusedByScheduleRule(t *testing.T) {
	// Fails if a pause rule that does not let forced jobs ignore it is bypassed by POST /jobs/{id}/force, or the
	// refusal lacks the schedule_rule reason.
	q := newQueueEnv(t)
	js := q.submit(t, 1, 1_000)
	fc := &forceControl{fakeControl: q.ctl}
	q.api.control = fc
	sched := schedule.New(schedule.Options{Repo: schedule.NewRepo(q.st), Apply: q.ctl, Settings: q.set})
	q.api.schedule = sched
	q.json(t, "PUT", "/api/v1/schedules", `{"timezone":"UTC","rules":[
		{"name":"Strict","days":["mon","tue","wed","thu","fri","sat","sun"],"from":"00:00","action":"pause","ignore_force":false}]}`, 200, nil)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); _ = sched.Run(ctx) }()
	defer func() { cancel(); <-done }()
	deadline := time.Now().Add(5 * time.Second)
	for {
		if _, blocked := sched.ForceBlocked(ctx, ""); blocked {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the pause rule never came into force")
		}
		time.Sleep(5 * time.Millisecond)
	}
	var body errorBody
	q.json(t, "POST", "/api/v1/jobs/"+js[0].ID+"/force", "", 409, &body)
	if body.Reason != "schedule_rule" || !strings.Contains(body.Detail, "Strict") || len(fc.ids) != 0 {
		t.Fatalf("409 body = %+v, forced %v", body, fc.ids)
	}
}
