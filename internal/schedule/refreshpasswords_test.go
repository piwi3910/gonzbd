package schedule

import (
	"context"
	"errors"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/settings"
	"github.com/piwi3910/gonzbd/internal/store"
)

// GONZBD-235.5 (TestScheduleRefreshPasswords). The scheduler has a "Refresh
// password lists" action: a rule with it runs the refresh at its time on its
// days, once, takes no window, no value and no categories, never changes a
// switch of the schedule, and a time that passed while gonzbd was not running
// is not made up for.
// Fails if the action is not accepted or fires at another time or twice, it
// disturbs the downloads, bandwidth or post-processing state, a disabled rule
// fires, or a rule saved after its time fires at once.
func TestScheduleRefreshPasswords(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	repo := NewRepo(st)
	off := false
	cfg := Config{Timezone: "Europe/Brussels", Rules: []Rule{
		rule("pause", ActionPause, "23:00"),
		rule("resume", ActionResume, "07:00"),
		rule("refresh", ActionRefreshPasswords, "04:00", "mon", "wed"),
		{ID: "off", Days: dayNames, Time: "05:00", Action: ActionRefreshPasswords, Enabled: &off},
	}}
	if _, err := repo.Save(ctx, cfg); err != nil {
		t.Fatal(err)
	}

	var fired atomic.Int32
	rec := &recorder{}
	// 2026-12-13 is a Sunday; 04:00 in Brussels is 03:00 UTC.
	clock := &fakeClock{now: utc("2026-12-13T12:00:00Z")}
	sched := New(Options{Repo: repo, Apply: rec, Settings: settings.New(st), Clock: clock,
		RefreshPasswords: func(context.Context) { fired.Add(1) }})
	rctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() { defer close(done); _ = sched.Run(rctx) }()
	t.Cleanup(func() { cancel(); <-done })
	h := &harness{t: t, clock: clock, rec: rec}
	h.settle(1)

	wait := func(want int32) {
		t.Helper()
		deadline := time.Now().Add(2 * time.Second)
		for fired.Load() != want && time.Now().Before(deadline) {
			time.Sleep(time.Millisecond)
		}
		if got := fired.Load(); got != want {
			t.Fatalf("refreshes = %d, want %d", got, want)
		}
	}
	wait(0)

	h.goTo("2026-12-13T22:00:00Z") // Sunday 23:00: pause
	// Monday 04:00 Brussels (03:00 UTC): the rule's time.
	h.goTo("2026-12-14T03:00:00Z")
	wait(1)
	h.goTo("2026-12-14T06:00:00Z") // 07:00: resume
	h.goTo("2026-12-14T22:00:00Z") // 23:00: pause
	// Tuesday is not one of its days, and the disabled rule never fires.
	h.goTo("2026-12-15T06:00:00Z")
	h.goTo("2026-12-15T22:00:00Z")
	wait(1)
	// Wednesday.
	h.goTo("2026-12-16T03:00:00Z")
	wait(2)
	h.goTo("2026-12-16T06:00:00Z")

	// The schedule's own switches were driven by the pause and resume rules only.
	if paused, _, _ := rec.snapshot(); paused {
		t.Fatal("the downloads are still paused after the 07:00 resume")
	}
	if got := (Rule{Action: ActionRefreshPasswords}).Dimension(); got != DimTasks {
		t.Fatalf("dimension = %q", got)
	}
	// The task is no stretch of the week: it holds no state in the grid.
	if _, err := sched.Effective(ctx, utc("2026-12-16T12:00:00Z")); err != nil {
		t.Fatalf("effective week: %v", err)
	}

	// Saving a rule whose time has passed today does not replay it.
	cfg.Rules = append(cfg.Rules, Rule{ID: "late", Days: dayNames, Time: "01:00", Action: ActionRefreshPasswords})
	if _, err := sched.Set(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	time.Sleep(30 * time.Millisecond)
	wait(2)
}

// GONZBD-235.5 (TestScheduleRefreshPasswordsValidation). The action takes no
// end, value, percent or categories, and names its field when a rule is wrong.
func TestScheduleRefreshPasswordsValidation(t *testing.T) {
	v := int64(1)
	pct := 50
	for name, tc := range map[string]struct {
		rule  Rule
		field string
	}{
		"an end":     {Rule{Days: dayNames, Time: "04:00", Until: "05:00", Action: ActionRefreshPasswords}, "rules[0].until"},
		"a value":    {Rule{Days: dayNames, Time: "04:00", Action: ActionRefreshPasswords, Value: &v}, "rules[0].value"},
		"a percent":  {Rule{Days: dayNames, Time: "04:00", Action: ActionRefreshPasswords, Percent: &pct}, "rules[0].value"},
		"categories": {Rule{Days: dayNames, Time: "04:00", Action: ActionRefreshPasswords, Categories: []string{"tv"}}, "rules[0].categories"},
		"servers":    {Rule{Days: dayNames, Time: "04:00", Action: ActionRefreshPasswords, Servers: []string{"s1"}}, "rules[0].servers"},
		"no days":    {Rule{Time: "04:00", Action: ActionRefreshPasswords}, "rules[0].days"},
	} {
		_, err := Validate(Config{Rules: []Rule{tc.rule}})
		var ve *ValidationError
		if !errors.As(err, &ve) || ve.Field != tc.field {
			t.Errorf("%s: err = %v, want field %s", name, err, tc.field)
		}
	}
	got, err := Validate(Config{Rules: []Rule{{Days: []string{"wed", "mon"}, Time: "04:00", Action: ActionRefreshPasswords}}})
	if err != nil || got.Rules[0].Action != ActionRefreshPasswords || got.Rules[0].Days[0] != "mon" {
		t.Fatalf("a valid rule: %+v, %v", got, err)
	}
}
