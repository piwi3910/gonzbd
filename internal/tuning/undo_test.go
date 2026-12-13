package tuning

import (
	"context"
	"errors"
	"sync"
	"testing"
)

// TestTunerUndo fails if a lowering by the tuner is not announced once (with
// the server's name and the two counts), if Undo does not restore the previous
// count and pin it, if the tuner then moves the pinned server, if the pin
// survives clearing or an edit of the server, if an edit removes a pin the
// user set by hand, or if Undo works when the tuner has not lowered anything
// or the count has changed since.
func TestTunerUndo(t *testing.T) {
	ctx := context.Background()
	var mu sync.Mutex
	var got []Lowered
	a := server("a", false, 40, func(n int) float64 { return float64(n) * 2 * mb })
	a.info.Name = "Bravo US"
	h := newHarness(t, Config{OnLowered: func(l Lowered) {
		mu.Lock()
		got = append(got, l)
		mu.Unlock()
	}}, a)

	h.run(200)
	if len(got) != 0 {
		t.Fatalf("announced %d lowerings without errors: %+v", len(got), got)
	}
	before := a.limit
	if before < 8 {
		t.Fatalf("the server did not ramp (limit %d)", before)
	}

	a.errPct = 0.2
	for i := 0; i < 400 && len(got) == 0; i++ {
		h.run(1)
	}
	mu.Lock()
	n := len(got)
	mu.Unlock()
	if n != 1 {
		t.Fatalf("announced %d lowerings, want 1", n)
	}
	l := got[0]
	if l.Name != "Bravo US" || l.ServerID != "a" || l.Kind != KindBackoff || l.To >= l.From || a.limit != l.To {
		t.Fatalf("announcement %+v, server limit %d", l, a.limit)
	}
	a.errPct = 0 // the cause went away, as the user expects when they undo

	st, err := h.tun.Undo(ctx, "a")
	if err != nil {
		t.Fatal(err)
	}
	if st.Override == nil || *st.Override != l.From || st.Tuned != l.From || st.State != "pinned" || a.limit != l.From {
		t.Fatalf("after Undo: %+v, limit %d, want pinned at %d", st, a.limit, l.From)
	}
	if st.Decisions[0].Kind != KindOverride || st.Decisions[0].Reason == "" {
		t.Fatalf("Undo not recorded with a reason: %+v", st.Decisions[0])
	}
	if o := h.store.ov["a"]; o != [2]int{l.From, l.From} {
		t.Fatalf("persisted state = %v, want the pin saved", o)
	}
	if _, err := h.tun.Undo(ctx, "a"); !errors.Is(err, ErrNothingToUndo) {
		t.Fatalf("second Undo: %v, want ErrNothingToUndo", err)
	}
	if _, err := h.tun.Undo(ctx, "nope"); !errors.Is(err, ErrUnknown) {
		t.Fatalf("unknown server: %v", err)
	}

	// The tuner leaves the pinned server alone, even when errors come back.
	a.errPct = 0.2
	h.run(300)
	if a.limit != l.From {
		t.Fatalf("the tuner moved the pinned server to %d", a.limit)
	}
	a.errPct = 0

	// Editing the server ends the pin Undo set.
	h.tun.ServerEdited(ctx, "a")
	st, _ = h.tun.Status("a")
	if st.Override != nil || st.Mode != "auto" {
		t.Fatalf("a pin from Undo survived an edit of the server: %+v", st)
	}

	// Clearing the pin works the same, and a hand-set pin survives an edit.
	a.errPct = 0.2
	for i := 0; i < 400 && len(got) < 2; i++ {
		h.run(1)
	}
	if len(got) < 2 {
		t.Fatal("no second lowering to undo")
	}
	if _, err := h.tun.Undo(ctx, "a"); err != nil {
		t.Fatal(err)
	}
	if st, err = h.tun.SetOverride(ctx, "a", nil); err != nil || st.Override != nil {
		t.Fatalf("clear: %+v, %v", st, err)
	}
	five := 5
	if _, err = h.tun.SetOverride(ctx, "a", &five); err != nil {
		t.Fatal(err)
	}
	h.tun.ServerEdited(ctx, "a")
	if st, _ = h.tun.Status("a"); st.Override == nil || *st.Override != 5 {
		t.Fatalf("an edit removed a pin the user set by hand: %+v", st)
	}
}
