package activity

import (
	"context"
	"reflect"
	"strings"
	"testing"
)

func quotaTitles(t *testing.T, s *Service) []string {
	t.Helper()
	_ = s.st.Settle(context.Background())
	pg, err := s.List(context.Background(), Filter{Type: "quota.low", Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for i := len(pg.Events) - 1; i >= 0; i-- {
		out = append(out, pg.Events[i].Title)
	}
	return out
}

// An alert fires once per period for each of 75, 90 and 100 percent, a restart
// does not repeat it, a new period starts over, and the thresholds can be
// changed or turned off.
func TestQuotaAlerts(t *testing.T) {
	ctx := context.Background()
	s, st := newService(t)
	q := NewQuotaAlerts(st)
	states := []ServerState{{ID: "s1", Name: "Alpha", QuotaBytes: 1000, QuotaUsed: 100, QuotaPeriod: "p1"}}
	newWatcher := func() *Watcher {
		return NewWatcher(WatchOptions{Service: s, Quota: q, Servers: func() []ServerState { return states }})
	}
	w := newWatcher()
	check := func(used int64) {
		states[0].QuotaUsed = used
		w.Check(ctx)
	}

	check(100)
	check(749) // below 75%
	check(750)
	check(760) // nothing new
	check(900)
	check(901)
	check(1000)
	check(1200) // over the quota: still the one 100% alert
	want := []string{"Alpha quota at 75%", "Alpha quota at 90%", "Alpha quota at 100%"}
	if got := quotaTitles(t, s); !reflect.DeepEqual(got, want) {
		t.Fatalf("alerts = %v, want %v", got, want)
	}

	// A restart: a new watcher on the same store announces nothing again.
	w = newWatcher()
	check(1200)
	check(950)
	if got := quotaTitles(t, s); len(got) != 3 {
		t.Fatalf("after a restart: %v", got)
	}

	// The next period starts over; a jump past two thresholds fires the
	// highest one once and counts the lower one as announced.
	states[0].QuotaPeriod = "p2"
	check(950)
	check(960)
	check(1000)
	want = append(want, "Alpha quota at 90%", "Alpha quota at 100%")
	if got := quotaTitles(t, s); !reflect.DeepEqual(got, want) {
		t.Fatalf("second period: %v, want %v", got, want)
	}

	// Changed thresholds: 50 and 100 only.
	if _, err := q.SetSettings(ctx, QuotaAlertSettings{Enabled: true, Thresholds: []int{100, 50, 50}}); err != nil {
		t.Fatal(err)
	}
	if got := q.Settings(ctx); !got.Enabled || !reflect.DeepEqual(got.Thresholds, []int{50, 100}) {
		t.Fatalf("settings = %+v", got)
	}
	states[0].QuotaPeriod = "p3"
	check(400)
	check(600)
	check(800) // 75 and 90 are no longer thresholds
	if got := quotaTitles(t, s); got[len(got)-1] != "Alpha quota at 50%" || len(got) != 6 {
		t.Fatalf("custom thresholds: %v", got)
	}

	// Turned off: nothing fires; the stored thresholds stay.
	if _, err := q.SetSettings(ctx, QuotaAlertSettings{Enabled: false, Thresholds: []int{50, 100}}); err != nil {
		t.Fatal(err)
	}
	states[0].QuotaPeriod = "p4"
	check(1000)
	if got := quotaTitles(t, s); len(got) != 6 {
		t.Fatalf("alerts while off: %v", got)
	}
	if got := q.Settings(ctx); got.Enabled || len(got.Thresholds) != 2 {
		t.Fatalf("settings = %+v", got)
	}
}

func TestQuotaAlertSettingsValidation(t *testing.T) {
	ctx := context.Background()
	_, st := newService(t)
	q := NewQuotaAlerts(st)
	if got := q.Settings(ctx); !got.Enabled || !reflect.DeepEqual(got.Thresholds, DefaultQuotaThresholds) {
		t.Fatalf("defaults = %+v", got)
	}
	for _, bad := range [][]int{nil, {0}, {101}, {1, 2, 3, 4, 5, 6, 7}} {
		if _, err := q.SetSettings(ctx, QuotaAlertSettings{Enabled: true, Thresholds: bad}); err == nil || strings.Contains(err.Error(), "sql") {
			t.Errorf("thresholds %v: err = %v", bad, err)
		}
	}
}
