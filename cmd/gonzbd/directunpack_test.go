package main

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/piwi3910/gonzbd/internal/categories"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/settings"
	"github.com/piwi3910/gonzbd/internal/store"
)

// TestPerJobDirectUnpack: GONZBD-158. Whether a job unpacks while it
// downloads is decided by the job's own setting first, then its category's,
// then the post-processing default; this is the function the engine's start
// hook asks, and a job read back from the database carries its override.
// Fails if a job's override loses against its category or the default, a
// cleared override (null) stops following the category, or the flag does not
// survive the round trip through the store.
func TestPerJobDirectUnpack(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	cats, sets, jobs := categories.NewRepo(st), settings.New(st), job.NewRepo(st)
	on, off := true, false
	for _, c := range []categories.Category{
		{Name: "always", Dir: "a", PostProcess: 3, DirectUnpack: &on},
		{Name: "never", Dir: "n", PostProcess: 3, DirectUnpack: &off},
		{Name: "plain", Dir: "p", PostProcess: 3},
	} {
		if err := cats.Put(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	mk := func(category string) job.Job {
		t.Helper()
		j, err := jobs.Create(ctx, job.NewJob{Name: "n-" + category, Category: category, Bytes: 1, NZB: []byte("<nzb/>")})
		if err != nil {
			t.Fatal(err)
		}
		return j
	}
	reload := func(j job.Job) job.Job {
		t.Helper()
		got, err := jobs.Get(ctx, j.ID)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	want := func(j job.Job, configDefault, expect bool, why string) {
		t.Helper()
		if got := directUnpackFor(ctx, cats, sets, configDefault, reload(j)); got != expect {
			t.Fatalf("%s: direct unpack = %v, want %v", why, got, expect)
		}
	}

	plain, always, never := mk("plain"), mk("always"), mk("never")
	// No override: the category, else the default.
	want(plain, true, true, "default on")
	want(plain, false, false, "default off")
	want(always, false, true, "category on beats default off")
	want(never, true, false, "category off beats default on")

	// An override beats both.
	if err := jobs.Update(ctx, plain.ID, job.Update{DirectUnpack: &off}); err != nil {
		t.Fatal(err)
	}
	if err := jobs.Update(ctx, never.ID, job.Update{DirectUnpack: &on}); err != nil {
		t.Fatal(err)
	}
	if err := jobs.Update(ctx, always.ID, job.Update{DirectUnpack: &off}); err != nil {
		t.Fatal(err)
	}
	if got := reload(plain); got.DirectUnpack == nil || *got.DirectUnpack {
		t.Fatalf("stored override: %v", got.DirectUnpack)
	}
	want(plain, true, false, "job off beats default on")
	want(never, false, true, "job on beats category off")
	want(always, true, false, "job off beats category on")

	// Cleared: the category and the default decide again.
	for _, j := range []job.Job{plain, never, always} {
		if err := jobs.Update(ctx, j.ID, job.Update{ClearDirectUnpack: true}); err != nil {
			t.Fatal(err)
		}
	}
	if got := reload(plain); got.DirectUnpack != nil {
		t.Fatalf("cleared override: %v", *got.DirectUnpack)
	}
	want(plain, true, true, "cleared, default on")
	want(never, true, false, "cleared, category off")
	want(always, false, true, "cleared, category on")
}
