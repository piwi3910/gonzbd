package stats

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/store"
)

// TestStageCountsPersist fails if counts are lost across a restart, if the
// window is not the last 30 days, if the mean is not per run, if a cross-device
// copy is not counted on the finalize stage, or if old rows are never pruned.
func TestStageCountsPersist(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "stages.db")
	now := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	clock := now
	open := func() (*store.Store, *StageCounts) {
		st, err := store.Open(ctx, path)
		if err != nil {
			t.Fatal(err)
		}
		return st, NewStageCounts(st, func() time.Time { return clock }, nil)
	}

	st, c := open()
	c.Stage("verify", 30*time.Second, nil)
	c.Stage("verify", 50*time.Second, nil)
	c.Stage("repair", 2*time.Minute, errors.New("not enough blocks"))
	c.Stage("finalize", 4*time.Second, nil)
	c.CrossDevice()
	c.CrossDevice()
	// 40 days ago: outside the window and outside the kept days.
	clock = now.AddDate(0, 0, -40)
	c.Stage("verify", time.Hour, nil)
	// 10 days ago: inside.
	clock = now.AddDate(0, 0, -10)
	c.Stage("verify", 40*time.Second, nil)
	clock = now
	if err := c.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	if err := st.Close(); err != nil { // the restart
		t.Fatal(err)
	}

	st, c = open()
	t.Cleanup(func() { _ = st.Close() })
	if err := c.Prune(ctx); err != nil {
		t.Fatal(err)
	}
	var rows int
	if err := st.Read().QueryRow(`SELECT COUNT(*) FROM stats_day_stage`).Scan(&rows); err != nil || rows != 4 {
		t.Fatalf("rows after prune = %d, %v; want 4 (the 40-day-old row pruned)", rows, err)
	}
	got, err := c.Totals(ctx, 30)
	if err != nil {
		t.Fatal(err)
	}
	by := map[string]StageTotal{}
	var order []string
	for _, s := range got {
		by[s.Stage] = s
		order = append(order, s.Stage)
	}
	if v := by["verify"]; v.Runs != 3 || v.Failed != 0 || v.MeanSeconds != 40 {
		t.Errorf("verify = %+v, want 3 runs, mean 40 s", v)
	}
	if r := by["repair"]; r.Runs != 1 || r.Failed != 1 || r.MeanSeconds != 120 {
		t.Errorf("repair = %+v", r)
	}
	if f := by["finalize"]; f.Runs != 1 || f.CrossDevice != 2 || f.MeanSeconds != 4 {
		t.Errorf("finalize = %+v, want 2 cross-device copies", f)
	}
	if want := []string{"verify", "repair", "finalize"}; len(order) != 3 || order[0] != want[0] || order[1] != want[1] || order[2] != want[2] {
		t.Errorf("order = %v, want %v", order, want)
	}
	if short, _ := c.Totals(ctx, 5); len(short) != 3 || by["verify"].Runs-short[0].Runs != 1 {
		t.Errorf("a 5-day window still counts the run of 10 days ago: %+v", short)
	}

	// Counts not yet flushed show at once, and a failed flush keeps them.
	c.Stage("extract", time.Minute, nil)
	if x, _ := c.Totals(ctx, 30); len(x) != 4 {
		t.Errorf("unflushed extract run missing: %+v", x)
	}
	_ = st.Close()
	if err := c.Flush(ctx); err == nil {
		t.Fatal("flush on a closed store succeeded")
	}
	st2, err := store.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st2.Close() })
	c.st = st2
	if err := c.Flush(ctx); err != nil {
		t.Fatalf("retry: %v", err)
	}
	if x, _ := c.Totals(ctx, 30); len(x) != 4 || x[2].Stage != "extract" || x[2].Runs != 1 {
		t.Errorf("after the retry: %+v", x)
	}
}
