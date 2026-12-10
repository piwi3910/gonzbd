package job

import (
	"context"
	"testing"
)

// TestOnChangeNotifiesCommittedChanges: observers see every committed
// transition, priority change and move with the stored job, and nothing for
// a rejected change.
// Fails if: Transition, SetPriority or Move stop notifying, notify before
// commit (stale state), or notify on failure.
func TestOnChangeNotifiesCommittedChanges(t *testing.T) {
	ctx := context.Background()
	r, _ := newRepo(t)
	var seen []Job
	r.OnChange(func(j Job) { seen = append(seen, j) })
	jobs, err := r.SubmitBatch(ctx, []NewJob{{Name: "a", NZB: []byte("<nzb/>")}, {Name: "b", NZB: []byte("<nzb/>")}})
	if err != nil {
		t.Fatal(err)
	}
	a := jobs[0]
	seen = nil
	if err := r.Transition(ctx, a.ID, Downloading, ""); err != nil {
		t.Fatal(err)
	}
	if err := r.SetPriority(ctx, a.ID, 2); err != nil {
		t.Fatal(err)
	}
	if err := r.Move(ctx, jobs[1].ID, 0); err != nil {
		t.Fatal(err)
	}
	if err := r.Transition(ctx, a.ID, Submitted, ""); err == nil {
		t.Fatal("invalid transition accepted")
	}
	if len(seen) != 3 {
		t.Fatalf("observer called %d times, want 3: %+v", len(seen), seen)
	}
	if seen[0].State != Downloading || seen[1].Priority != 2 || seen[2].ID != jobs[1].ID {
		t.Fatalf("observer saw stale or wrong jobs: %+v", seen)
	}
}
