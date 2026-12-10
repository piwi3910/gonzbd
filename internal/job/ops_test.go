package job

import (
	"context"
	"errors"
	"fmt"
	"testing"
)

func seed(t *testing.T, r *Repo, n int) []string {
	t.Helper()
	var ids []string
	for i := range n {
		j, err := r.Create(context.Background(), NewJob{Name: fmt.Sprintf("job%d", i), Category: []string{"tv", "movies"}[i%2]})
		if err != nil {
			t.Fatal(err)
		}
		if err := r.Transition(context.Background(), j.ID, Queued, ""); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, j.ID)
	}
	return ids
}

func order(t *testing.T, r *Repo) []string {
	t.Helper()
	js, err := r.List(context.Background(), ListFilter{States: QueueStates})
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, j := range js {
		out = append(out, j.ID)
	}
	return out
}

func TestMoveKeepsPositionsDense(t *testing.T) {
	// Fails if Move stops renumbering, mis-orders, or leaves gaps/duplicates in positions.
	ctx := context.Background()
	r, s := newRepo(t)
	ids := seed(t, r, 5)
	if err := r.Move(ctx, ids[4], 0); err != nil {
		t.Fatal(err)
	}
	want := []string{ids[4], ids[0], ids[1], ids[2], ids[3]}
	if got := order(t, r); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("got %v want %v", got, want)
	}
	if err := r.Move(ctx, ids[4], 99); err != nil { // clamps to the end
		t.Fatal(err)
	}
	if got := order(t, r); fmt.Sprint(got) != fmt.Sprint(ids) {
		t.Fatalf("got %v want %v", got, ids)
	}
	rows, err := s.Read().Query(`SELECT position FROM jobs ORDER BY position`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	for i := 1; rows.Next(); i++ {
		var p int
		_ = rows.Scan(&p)
		if p != i {
			t.Fatalf("position %d at rank %d", p, i)
		}
	}
	if err := r.Move(ctx, "nope", 0); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err %v", err)
	}
	_ = r.Cancel(ctx, ids[0])
	if err := r.Move(ctx, ids[0], 0); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("moving a cancelled job: %v", err)
	}
}

func TestPauseResumeCancelPriority(t *testing.T) {
	// Fails if Resume stops requiring paused, or Cancel/SetPriority stop persisting.
	ctx := context.Background()
	r, _ := newRepo(t)
	id := seed(t, r, 1)[0]
	if err := r.Resume(ctx, id); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("resume of queued: %v", err)
	}
	if err := r.Pause(ctx, id); err != nil {
		t.Fatal(err)
	}
	if err := r.Resume(ctx, id); err != nil {
		t.Fatal(err)
	}
	if err := r.SetPriority(ctx, id, 2); err != nil {
		t.Fatal(err)
	}
	if err := r.SetPriority(ctx, "nope", 2); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	if err := r.Cancel(ctx, id); err != nil {
		t.Fatal(err)
	}
	j, _ := r.Get(ctx, id)
	if j.State != Cancelled || j.Priority != 2 {
		t.Fatalf("%+v", j)
	}
	if err := r.Cancel(ctx, id); !errors.Is(err, ErrInvalidTransition) {
		t.Fatal(err)
	}
}

func TestCountAndFilters(t *testing.T) {
	// Fails if Count disagrees with List filtering or search stops escaping LIKE wildcards.
	ctx := context.Background()
	r, _ := newRepo(t)
	seed(t, r, 6)
	if _, err := r.Create(ctx, NewJob{Name: "100%_done"}); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		f    ListFilter
		want int
	}{
		{ListFilter{}, 7},
		{ListFilter{States: []State{Queued}}, 6},
		{ListFilter{Category: "tv"}, 3},
		{ListFilter{Search: "JOB1"}, 1},
		{ListFilter{Search: "%"}, 1},
		{ListFilter{Search: "_"}, 1},
		{ListFilter{States: []State{Queued}, Category: "movies", Search: "job"}, 3},
	}
	for _, c := range cases {
		n, err := r.Count(ctx, c.f)
		if err != nil || n != c.want {
			t.Errorf("Count(%+v) = %d, %v; want %d", c.f, n, err, c.want)
		}
		js, _ := r.List(ctx, c.f)
		if len(js) != c.want {
			t.Errorf("List(%+v) = %d; want %d", c.f, len(js), c.want)
		}
	}
}

func TestSubmitBatchAtomic(t *testing.T) {
	// Fails if SubmitBatch commits per job or leaves rows when the transaction fails before commit.
	ctx := context.Background()
	r, _ := newRepo(t)
	js, err := r.SubmitBatch(ctx, []NewJob{{Name: "a", NZB: []byte("x")}, {Name: "b"}})
	if err != nil || len(js) != 2 || js[0].State != Queued {
		t.Fatalf("%v %+v", err, js)
	}
	h, _ := r.History(ctx, js[0].ID)
	if len(h) != 2 || h[1].To != Queued {
		t.Fatalf("history %+v", h)
	}
	r.beforeCommit = func() error { return errors.New("boom") }
	if _, err := r.SubmitBatch(ctx, []NewJob{{Name: "c"}, {Name: "d"}}); err == nil {
		t.Fatal("want error")
	}
	if n, _ := r.Count(ctx, ListFilter{}); n != 2 {
		t.Fatalf("rolled-back jobs leaked: %d", n)
	}
}
