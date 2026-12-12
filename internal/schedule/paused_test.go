package schedule

import (
	"testing"
	"time"
)

func TestPausedScheduleAppliesNothing(t *testing.T) {
	// Fails if a paused schedule still limits or pauses, or loses its rules (they must stay for when it resumes).
	cfg := designWeek()
	cfg.Paused = true
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	eff := Resolve(cfg, now, now)
	if eff.Grid[2].Hours[9].State != StateFull || len(eff.InForce) != 0 || eff.Next != nil || nextBoundary(cfg, now) != nil {
		t.Fatalf("paused schedule still applies: %+v", eff.Grid[2].Hours[9])
	}
	if len(cfg.Rules) != 5 || !cfg.Rules[1].IsEnabled() {
		t.Fatal("pausing changed the stored rules")
	}
}
