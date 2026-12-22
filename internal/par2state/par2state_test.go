package par2state

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/par2"
	"github.com/piwi3910/gonzbd/internal/store"
)

// TestSaveLoad fails if state does not round-trip, an upsert does not
// replace the previous row, or a missing job is not ErrNotFound.
func TestSaveLoad(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	j, err := job.NewRepo(st).Create(ctx, job.NewJob{Name: "x", NZB: []byte("<nzb/>")})
	if err != nil {
		t.Fatal(err)
	}
	r := NewRepo(st)
	if _, err := r.Load(ctx, j.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Load before Save: %v, want ErrNotFound", err)
	}
	want := State{HasPar2: true, InlineComplete: true, TotalBlocks: 40, BadBlocks: 0, RecoveryAvailable: 8}
	if err := r.Save(ctx, j.ID, want); err != nil {
		t.Fatal(err)
	}
	want.BadBlocks, want.RecoveryFetched = 3, 4
	if err := r.Save(ctx, j.ID, want); err != nil {
		t.Fatal(err)
	}
	got, err := r.Load(ctx, j.ID)
	if err != nil {
		t.Fatal(err)
	}
	got.UpdatedAt = want.UpdatedAt
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	if got.Healthy() {
		t.Fatal("state with bad blocks reported healthy")
	}
}

// TestSaveWithoutInlineForgetsTheReport: a state saved without a report
// replaces the one saved with it, and TakeInline hands a report out once.
// Fails if: a stale report survives a later Save, or is handed out twice.
func TestSaveWithoutInlineForgetsTheReport(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	mk := func(name string) string {
		j, err := job.NewRepo(st).Create(ctx, job.NewJob{Name: name, NZB: []byte("<nzb/>")})
		if err != nil {
			t.Fatal(err)
		}
		return j.ID
	}
	r := NewRepo(st)
	jID, kID := mk("j"), mk("k")
	rep := &par2.InlineReport{SliceSize: 4}
	if err := r.Save(ctx, jID, State{HasPar2: true, Inline: rep}); err != nil {
		t.Fatal(err)
	}
	if st, _ := r.Load(ctx, jID); st.Inline != rep {
		t.Fatal("the report is not kept")
	}
	if err := r.Save(ctx, jID, State{HasPar2: true}); err != nil {
		t.Fatal(err)
	}
	if st, _ := r.Load(ctx, jID); st.Inline != nil {
		t.Fatal("a stale report survived a Save without one")
	}
	_ = r.Save(ctx, kID, State{HasPar2: true, Inline: rep})
	if r.TakeInline(kID) != rep || r.TakeInline(kID) != nil {
		t.Fatal("TakeInline must hand the report out once")
	}
}

// TestSaveCommitsOnlyTheHealthyHintLazily: the healthy state, the hint that
// skips the verify, is saved between the last article and the final flush and
// commits lazily; every other state is an ordinary commit. Fails if a healthy
// save waits for a log fsync, or if an unhealthy one is lazy (a lost one could
// leave an older healthy row in force).
func TestSaveCommitsOnlyTheHealthyHintLazily(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	j, err := job.NewRepo(st).Create(ctx, job.NewJob{Name: "x", NZB: []byte("<nzb/>")})
	if err != nil {
		t.Fatal(err)
	}
	r := NewRepo(st)
	_, l0 := st.Commits()
	if err := r.Save(ctx, j.ID, State{HasPar2: true, InlineComplete: true, TotalBlocks: 10}); err != nil {
		t.Fatal(err)
	}
	if _, l1 := st.Commits(); l1 != l0+1 {
		t.Fatalf("healthy save: %d lazy commits, want 1", l1-l0)
	}
	if err := r.Save(ctx, j.ID, State{HasPar2: true, InlineComplete: true, TotalBlocks: 10, BadBlocks: 2}); err != nil {
		t.Fatal(err)
	}
	if _, l2 := st.Commits(); l2 != l0+1 {
		t.Fatal("an unhealthy save committed lazily")
	}
}
