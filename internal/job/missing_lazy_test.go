package job

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/piwi3910/gonzbd/internal/store"
)

// TestRecordMissingCommitsLazily: the per-server missing counts are written
// between the last article and the final flush, so they must not wait for a
// log fsync. Fails if RecordMissing is an ordinary commit.
func TestRecordMissingCommitsLazily(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	r := NewRepo(st)
	j, err := r.Create(ctx, NewJob{Name: "x", NZB: []byte("<nzb/>")})
	if err != nil {
		t.Fatal(err)
	}
	_, l0 := st.Commits()
	if err := r.RecordMissing(ctx, j.ID, 100, map[string]int{"s1": 3}); err != nil {
		t.Fatal(err)
	}
	if _, l1 := st.Commits(); l1 != l0+1 {
		t.Fatalf("%d lazy commits, want 1", l1-l0)
	}
}
