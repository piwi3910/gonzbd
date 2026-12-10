package apikeys

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/piwi3910/gonzbd/internal/store"
)

// TestKeys fails if keys are not generated once and kept, scopes are
// confused, Set accepts junk, or Check grants a scope to a wrong key.
func TestKeys(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	r := NewRepo(st)
	main1, _ := r.Get(ctx, ScopeMain)
	main2, _ := r.Get(ctx, ScopeMain)
	nzb, _ := r.Get(ctx, ScopeNZB)
	if len(main1) != 32 || main1 != main2 || nzb == main1 {
		t.Fatalf("keys %q %q %q", main1, main2, nzb)
	}
	if s, _ := r.Check(ctx, main1); s != ScopeMain {
		t.Fatalf("main key scope %q", s)
	}
	if s, _ := r.Check(ctx, nzb); s != ScopeNZB {
		t.Fatalf("nzb key scope %q", s)
	}
	for _, k := range []string{"", "nope", main1 + "x"} {
		if s, _ := r.Check(ctx, k); s != ScopeNone {
			t.Fatalf("Check(%q) = %q", k, s)
		}
	}
	for _, bad := range []string{"short", "has space in it", "tab\tinside!"} {
		if err := r.Set(ctx, ScopeMain, bad); err == nil {
			t.Fatalf("Set(%q) accepted", bad)
		}
	}
	if err := r.Set(ctx, ScopeNZB, "0123456789abcdef0123456789abcdef"); err != nil {
		t.Fatal(err)
	}
	if s, _ := r.Check(ctx, "0123456789abcdef0123456789abcdef"); s != ScopeNZB {
		t.Fatal("imported key not honoured")
	}
}
