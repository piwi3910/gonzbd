package categories

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/piwi3910/gonzbd/internal/store"
)

func open(t *testing.T) *Repo {
	t.Helper()
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return NewRepo(st)
}

// TestRepo fails if categories do not persist, names are not matched
// case-insensitively, invalid input is stored, or Default can be deleted.
func TestRepo(t *testing.T) {
	ctx := context.Background()
	r := open(t)
	if cs, err := r.List(ctx); err != nil || len(cs) != 1 || cs[0].Name != Default {
		t.Fatalf("fresh list %v %v", cs, err)
	}
	tv := Category{Name: "TV", Dir: "tv", Priority: 1, PostProcess: PPUnpackDelete}
	if err := r.Put(ctx, tv); err != nil {
		t.Fatal(err)
	}
	if err := r.Put(ctx, Category{Name: "movies", PostProcess: PPUnpack}); err != nil {
		t.Fatal(err)
	}
	got, err := r.Get(ctx, "tv")
	if err != nil || got.Name != tv.Name || got.Dir != tv.Dir || got.Priority != tv.Priority || got.PostProcess != tv.PostProcess || got.Order != 1 {
		t.Fatalf("get tv: %+v %v", got, err)
	}
	tv.Dir = "series"
	if err := r.Put(ctx, tv); err != nil {
		t.Fatal(err)
	}
	if cs, _ := r.List(ctx); len(cs) != 3 || cs[1].Dir != "series" || cs[2].Name != "movies" {
		t.Fatalf("list %+v", cs)
	}
	for _, bad := range []Category{{Name: ""}, {Name: " x"}, {Name: "a/b"}, {Name: "x", Priority: 5}, {Name: "x", PostProcess: 9}} {
		if err := r.Put(ctx, bad); !errors.Is(err, ErrInvalid) {
			t.Errorf("Put(%+v) = %v, want ErrInvalid", bad, err)
		}
	}
	if err := r.Delete(ctx, Default); !errors.Is(err, ErrInvalid) {
		t.Fatalf("delete default: %v", err)
	}
	if err := r.Delete(ctx, "MOVIES"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Get(ctx, "movies"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("get deleted: %v", err)
	}
	if err := r.Put(ctx, Category{Name: Default, PostProcess: PPRepair}); err != nil {
		t.Fatal(err)
	}
	if d, _ := r.Get(ctx, ""); d.PostProcess != PPRepair {
		t.Fatalf("default not updated: %+v", d)
	}
}
