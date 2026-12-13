package job

import (
	"context"
	"fmt"
	"slices"
	"testing"
)

// Fails if a placement mode puts a new job anywhere but where its name says:
// the bottom, the top, behind the jobs of its priority or higher, or by size.
func TestPlacementModes(t *testing.T) {
	ctx := context.Background()
	add := func(r *Repo, name string, prio int, bytes int64) string {
		t.Helper()
		js, err := r.SubmitBatch(ctx, []NewJob{{Name: name, Priority: prio, Bytes: bytes, NZB: []byte("x")}})
		if err != nil {
			t.Fatal(err)
		}
		return js[0].ID
	}
	names := func(r *Repo) []string {
		t.Helper()
		js, err := r.List(ctx, ListFilter{States: QueueStates})
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, j := range js {
			out = append(out, j.Name)
		}
		return out
	}
	// Four jobs: a normal 500, a high 300, a normal 100, a low 900 (the queue
	// order after each mode's own placement is checked below).
	cases := []struct {
		mode string
		want []string
	}{
		{PlaceBottom, []string{"n500", "h300", "n100", "l900", "new"}},
		{PlaceTop, []string{"new", "n500", "h300", "n100", "l900"}},
		// "new" is normal priority: it goes behind every job of normal or high priority.
		{PlacePriority, []string{"n500", "h300", "n100", "new", "l900"}},
		// Behind the last job that is no larger than it (450 bytes): n100, not n500.
		{PlaceSize, []string{"n500", "h300", "n100", "new", "l900"}},
	}
	for _, c := range cases {
		t.Run(c.mode, func(t *testing.T) {
			r, _ := newRepo(t)
			r.SetPlacement(func(context.Context) string { return PlaceBottom })
			for _, j := range []struct {
				n string
				p int
				b int64
			}{{"n500", 0, 500}, {"h300", 1, 300}, {"n100", 0, 100}, {"l900", -1, 900}} {
				add(r, j.n, j.p, j.b)
			}
			r.SetPlacement(func(context.Context) string { return c.mode })
			add(r, "new", 0, 450)
			if got := names(r); !slices.Equal(got, c.want) {
				t.Fatalf("%s: %v, want %v", c.mode, got, c.want)
			}
		})
	}

	t.Run("a high priority job goes to the top under by priority", func(t *testing.T) {
		r, _ := newRepo(t)
		r.SetPlacement(func(context.Context) string { return PlacePriority })
		add(r, "a", 0, 1)
		add(r, "b", 0, 1)
		add(r, "urgent", 2, 1)
		add(r, "c", 0, 1)
		if got, want := names(r), []string{"urgent", "a", "b", "c"}; !slices.Equal(got, want) {
			t.Fatalf("%v, want %v", got, want)
		}
	})

	t.Run("a job of unknown size goes to the bottom under by size and is placed when its NZB arrives", func(t *testing.T) {
		r, _ := newRepo(t)
		r.SetPlacement(func(context.Context) string { return PlaceSize })
		add(r, "big", 0, 900)
		add(r, "mid", 0, 500)
		j, err := r.CreateFetching(ctx, NewJob{Name: "fetched"})
		if err != nil {
			t.Fatal(err)
		}
		if got, want := names(r), []string{"mid", "big", "fetched"}; !slices.Equal(got, want) {
			t.Fatalf("before the fetch %v, want %v", got, want)
		}
		if err := r.CompleteFetch(ctx, j.ID, "", []byte("x"), 100, "h"); err != nil {
			t.Fatal(err)
		}
		if got, want := names(r), []string{"fetched", "mid", "big"}; !slices.Equal(got, want) {
			t.Fatalf("after the fetch %v, want %v", got, want)
		}
	})

	t.Run("positions stay in step with Move", func(t *testing.T) {
		r, _ := newRepo(t)
		r.SetPlacement(func(context.Context) string { return PlaceTop })
		var ids []string
		for i := range 4 {
			ids = append(ids, add(r, fmt.Sprint("j", i), 0, 1))
		}
		if err := r.Move(ctx, ids[3], 2); err != nil {
			t.Fatal(err)
		}
		if got, want := names(r), []string{"j2", "j1", "j3", "j0"}; !slices.Equal(got, want) {
			t.Fatalf("%v, want %v", got, want)
		}
	})
}
