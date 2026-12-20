package job

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/store"
)

func newRepo(t *testing.T) (*Repo, *store.Store) {
	t.Helper()
	s, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return NewRepo(s), s
}

// spec lists the allowed transitions independently of the implementation table.
var spec = map[State]string{
	Submitted:       "fetching_nzb queued failed cancelled",
	FetchingNZB:     "queued failed cancelled",
	Queued:          "downloading paused cancelled failed",
	Downloading:     "verifying finalizing paused waiting_for_space failed cancelled queued",
	Verifying:       "repairing extracting finalizing failed cancelled waiting_for_space",
	Repairing:       "extracting finalizing verifying failed cancelled waiting_for_space",
	Extracting:      "finalizing failed cancelled waiting_for_space",
	Finalizing:      "completed failed waiting_for_space",
	Paused:          "queued downloading cancelled",
	WaitingForSpace: "queued downloading verifying repairing extracting finalizing cancelled failed",
	Failed:          "queued verifying repairing extracting",
	Completed:       "",
	Cancelled:       "",
}

func TestJobStateMachine(t *testing.T) {
	// Fails if any state pair's CanTransition differs from the spec table.
	if len(AllStates) != len(spec) {
		t.Fatalf("AllStates has %d states, spec %d", len(AllStates), len(spec))
	}
	for _, from := range AllStates {
		allowed := map[State]bool{}
		for _, s := range strings.Fields(spec[from]) {
			allowed[State(s)] = true
		}
		for _, to := range AllStates {
			if got := CanTransition(from, to); got != allowed[to] {
				t.Errorf("CanTransition(%s,%s) = %v, want %v", from, to, got, allowed[to])
			}
		}
	}

	// Fails if Transition stops enforcing the table, or stops writing history with a timestamp.
	ctx := context.Background()
	r, _ := newRepo(t)
	j, err := r.Create(ctx, NewJob{Name: "x", NZB: []byte("<nzb/>")})
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Transition(ctx, j.ID, Completed, ""); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("submitted->completed: got %v", err)
	}
	for _, to := range []State{Queued, Downloading, Verifying} {
		if err := r.Transition(ctx, j.ID, to, ""); err != nil {
			t.Fatalf("-> %s: %v", to, err)
		}
	}
	got, err := r.Get(ctx, j.ID)
	if err != nil || got.State != Verifying {
		t.Fatalf("state = %v, %v", got.State, err)
	}
	h, err := r.History(ctx, j.ID)
	if err != nil {
		t.Fatal(err)
	}
	want := []State{Submitted, Queued, Downloading, Verifying}
	if len(h) != len(want) {
		t.Fatalf("history len %d, want %d: %+v", len(h), len(want), h)
	}
	prev := State("")
	for i, tr := range h {
		if tr.To != want[i] || tr.From != prev || tr.At.IsZero() || time.Since(tr.At) > time.Minute {
			t.Errorf("history[%d] = %+v", i, tr)
		}
		prev = tr.To
	}
	// Fails if a rejected transition leaves a history row.
	if len(h) != 4 {
		t.Fatalf("rejected transition recorded")
	}
	if err := r.Transition(ctx, "nzo_missing", Queued, ""); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing job: %v", err)
	}
}

func TestBlockedAndFailedCarryExplanation(t *testing.T) {
	ctx := context.Background()
	r, _ := newRepo(t)
	for _, s := range AllStates {
		want := s == Failed || s == WaitingForSpace
		// Fails if the set of states requiring an explanation changes.
		if RequiresExplanation(s) != want {
			t.Errorf("RequiresExplanation(%s) = %v", s, !want)
		}
	}
	j, _ := r.Create(ctx, NewJob{Name: "x"})
	// Fails if failed is accepted without (or with whitespace-only) explanation.
	for _, e := range []string{"", "  "} {
		if err := r.Transition(ctx, j.ID, Failed, e); !errors.Is(err, ErrExplanationRequired) {
			t.Fatalf("explanation %q: got %v", e, err)
		}
	}
	if got, _ := r.Get(ctx, j.ID); got.State != Submitted {
		t.Fatalf("state changed despite error: %s", got.State)
	}
	// Fails if the explanation is not persisted on the job and in history.
	if err := r.Transition(ctx, j.ID, Failed, "no servers configured"); err != nil {
		t.Fatal(err)
	}
	got, _ := r.Get(ctx, j.ID)
	h, _ := r.History(ctx, j.ID)
	if got.Explanation != "no servers configured" || h[len(h)-1].Explanation != "no servers configured" {
		t.Fatalf("explanation lost: %+v %+v", got, h)
	}
	// Fails if a later transition keeps a stale explanation.
	if err := r.Transition(ctx, j.ID, Queued, ""); err != nil {
		t.Fatal(err)
	}
	if got, _ := r.Get(ctx, j.ID); got.Explanation != "" {
		t.Fatalf("stale explanation %q", got.Explanation)
	}
}

func TestJobIDStableAcrossReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "t.db")
	s, err := store.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	j, err := NewRepo(s).Create(ctx, NewJob{Name: "n", Category: "tv", Password: "pw", Priority: 2, Bytes: 42, NZB: []byte("<nzb/>")})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(j.ID, "nzo_") || len(j.ID) != 4+16 {
		t.Fatalf("bad id %q", j.ID)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	// Fails if Create returns before the row is durably committed or ids are regenerated on load.
	s, err = store.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	got, err := NewRepo(s).Get(ctx, j.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != j.ID || got.Name != "n" || got.Category != "tv" || got.Password != "pw" || got.Priority != 2 || got.Bytes != 42 || got.State != Submitted {
		t.Fatalf("got %+v", got)
	}
	if !got.CreatedAt.Equal(j.CreatedAt) {
		t.Fatalf("created %v != %v", got.CreatedAt, j.CreatedAt)
	}
}

func TestListFilterAndOrder(t *testing.T) {
	ctx := context.Background()
	r, _ := newRepo(t)
	var ids []string
	for _, n := range []string{"a", "b", "c", "d"} {
		j, err := r.Create(ctx, NewJob{Name: n})
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, j.ID)
	}
	if err := r.Transition(ctx, ids[1], Queued, ""); err != nil {
		t.Fatal(err)
	}
	if err := r.Transition(ctx, ids[2], Queued, ""); err != nil {
		t.Fatal(err)
	}
	// Fails if ordering is not by queue position (creation order here).
	all, _ := r.List(ctx, ListFilter{})
	if len(all) != 4 || all[0].Name != "a" || all[3].Name != "d" {
		t.Fatalf("order: %+v", all)
	}
	// Fails if the state filter is ignored.
	q, _ := r.List(ctx, ListFilter{States: []State{Queued}})
	if len(q) != 2 || q[0].Name != "b" || q[1].Name != "c" {
		t.Fatalf("filter: %+v", q)
	}
	// Fails if Limit/Offset pagination is wrong.
	p, _ := r.List(ctx, ListFilter{Limit: 2, Offset: 1})
	if len(p) != 2 || p[0].Name != "b" || p[1].Name != "c" {
		t.Fatalf("page: %+v", p)
	}
	// Fails if Get on an unknown id does not return ErrNotFound.
	if _, err := r.Get(ctx, "nzo_none"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("got %v", err)
	}
}

// TestTransitionLazyCommitsWithoutLogSync: TransitionLazy validates and records
// a move like Transition (history row included) but its commit does not wait
// for the log; Transition's does. Fails if the lazy move syncs the log, or
// skips the state-machine check.
func TestTransitionLazyCommitsWithoutLogSync(t *testing.T) {
	ctx := context.Background()
	r, st := newRepo(t)
	j, err := r.Create(ctx, NewJob{Name: "x", NZB: []byte("<nzb/>")})
	if err != nil {
		t.Fatal(err)
	}
	for _, to := range []State{Queued, Downloading} {
		if err := r.Transition(ctx, j.ID, to, ""); err != nil {
			t.Fatal(err)
		}
	}
	total0, lazy0 := st.Commits()
	if err := r.TransitionLazy(ctx, j.ID, Finalizing, ""); err != nil {
		t.Fatal(err)
	}
	if total, lazy := st.Commits(); total-total0 != 1 || lazy-lazy0 != 1 {
		t.Fatalf("TransitionLazy made %d commits, %d lazy; want one, lazy", total-total0, lazy-lazy0)
	}
	got, err := r.Get(ctx, j.ID)
	if err != nil || got.State != Finalizing {
		t.Fatalf("state %v, %v", got.State, err)
	}
	h, err := r.History(ctx, j.ID)
	if err != nil || len(h) == 0 || h[len(h)-1].To != Finalizing || h[len(h)-1].From != Downloading {
		t.Fatalf("history %+v, %v", h, err)
	}
	if err := r.TransitionLazy(ctx, j.ID, Queued, ""); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("finalizing->queued lazily: %v", err)
	}
	if err := r.Transition(ctx, j.ID, Completed, ""); err != nil {
		t.Fatal(err)
	}
	if total, lazy := st.Commits(); total-total0 != 2 || lazy-lazy0 != 1 {
		t.Fatalf("after Transition: %d commits, %d lazy; want 2, 1 (a rejected move commits nothing)", total-total0, lazy-lazy0)
	}
}
