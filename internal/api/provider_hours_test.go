package api

import (
	"context"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/schedule"
	"github.com/piwi3910/gonzbd/internal/tuning"
)

type hoursStub struct{ servers []tuning.HourServer }

func (s hoursStub) HourServers() []tuning.HourServer { return s.servers }
func (s hoursStub) ServerHours(context.Context, time.Time) ([]tuning.HourRow, error) {
	return nil, nil
}
func (s hoursStub) SetHourAdjust(string, tuning.HourAdjust) {}

func hoursEnv(t *testing.T) *env {
	t.Helper()
	e := newEnv(t, 0)
	sched := schedule.New(schedule.Options{Repo: schedule.NewRepo(e.st), Apply: e.ctl, Settings: e.set})
	if _, err := sched.Set(context.Background(), schedule.Config{Timezone: "Europe/Brussels", Rules: []schedule.Rule{}}); err != nil {
		t.Fatal(err)
	}
	hours := tuning.NewHourTuner(hoursStub{servers: []tuning.HourServer{{ID: "s1", Name: "Alpha", Enabled: true}}}, nil,
		tuning.HourConfig{Zone: sched.Location})
	e.mux = http.NewServeMux()
	e.api = New(Options{
		Jobs: e.jobs, Control: e.ctl, Settings: e.set, Schedule: sched, Hours: hours,
		StorageDirs: []StorageDir{{Role: "complete", Path: t.TempDir()}, {Role: "temp", Path: filepath.Join(t.TempDir(), "missing")}},
	})
	e.api.Routes(e.mux)
	return e
}

// TestProviderHoursAPI: GONZBD-243. The hours of a server read in the schedule's
// zone and default to suggest only; the mode is set and validated; Undo answers 409
// with nothing in force; a learned hour becomes a disable_server rule in the
// schedule.
// Fails if: the default is not suggest, a bad mode or hour is accepted, an unknown
// server is not a 404, or the rule is not added to the schedule in the schedule's
// zone with the right day, window and server.
func TestProviderHoursAPI(t *testing.T) {
	e := hoursEnv(t)
	var st tuning.HourStatus
	e.json(t, "GET", "/api/v1/servers/s1/hours", "", 200, &st)
	if st.Mode != tuning.HoursSuggest || st.AllowHold || st.Zone != "Europe/Brussels" || st.Enough || st.Why == "" || st.Cells == nil || st.Decisions == nil {
		t.Fatalf("GET = %+v, want suggest, no holds, the schedule's zone and 'not enough data' with a reason", st)
	}
	e.json(t, "GET", "/api/v1/servers/nope/hours", "", 404, nil)

	e.json(t, "PUT", "/api/v1/servers/s1/hours", `{"mode":"apply","allow_hold":true}`, 200, &st)
	if st.Mode != tuning.HoursApply || !st.AllowHold {
		t.Fatalf("PUT = %+v", st.HourSetting)
	}
	var bad struct{ Field string }
	e.json(t, "PUT", "/api/v1/servers/s1/hours", `{"mode":"always"}`, 400, &bad)
	if bad.Field != "mode" {
		t.Fatalf("bad mode field = %q", bad.Field)
	}
	e.json(t, "PUT", "/api/v1/servers/s1/hours", `{"mode":"apply","hold":true}`, 400, nil)
	e.json(t, "POST", "/api/v1/servers/s1/hours/undo", `{}`, 409, nil)
	e.json(t, "POST", "/api/v1/servers/nope/hours/undo", `{}`, 404, nil)

	var rule schedule.Rule
	e.json(t, "POST", "/api/v1/servers/s1/hours/schedule-rule", `{"weekday":0,"hour":20,"hours":2}`, 201, &rule)
	if rule.ID == "" || rule.Action != schedule.ActionDisableServer || len(rule.Servers) != 1 || rule.Servers[0] != "s1" ||
		len(rule.Days) != 1 || rule.Days[0] != "mon" || rule.Time != "20:00" || rule.Until != "22:00" {
		t.Fatalf("rule = %+v, want a disable_server rule for s1, Mondays 20:00 to 22:00", rule)
	}
	var sched schedule.State
	e.json(t, "GET", "/api/v1/schedules", "", 200, &sched)
	if len(sched.Rules) != 1 || sched.Rules[0].ID != rule.ID || sched.Timezone != "Europe/Brussels" {
		t.Fatalf("schedule = %+v, want the new rule in the schedule's zone", sched)
	}
	// An hour that runs past midnight is an overnight window.
	e.json(t, "POST", "/api/v1/servers/s1/hours/schedule-rule", `{"weekday":6,"hour":23,"hours":2}`, 201, &rule)
	if rule.Time != "23:00" || rule.Until != "01:00" || rule.Days[0] != "sun" {
		t.Fatalf("overnight rule = %+v", rule)
	}
	for _, body := range []string{`{"weekday":7,"hour":1}`, `{"weekday":1,"hour":24}`, `{"weekday":1,"hour":1,"hours":13}`} {
		var out struct{ Field string }
		e.json(t, "POST", "/api/v1/servers/s1/hours/schedule-rule", body, 400, &out)
		if out.Field == "" {
			t.Errorf("%s: the 400 names no field", body)
		}
	}
	e.json(t, "POST", "/api/v1/servers/nope/hours/schedule-rule", `{"weekday":1,"hour":1}`, 404, nil)
}
