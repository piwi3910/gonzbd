package sabimport

import (
	"context"
	"testing"

	"github.com/piwi3910/gonzbd/internal/categories"
)

// TestImportRollbackKeepsHardlink: GONZBD-188. A rollback restores the
// categories exactly, including each one's hard link switch (on, off and
// following the default). Fails if the column is left out of the snapshot,
// which resets every category to following the default.
func TestImportRollbackKeepsHardlink(t *testing.T) {
	ctx := context.Background()
	st, dir := openStore(t)
	seed(t, st)
	on, off := true, false
	cr := categories.NewRepo(st)
	for _, c := range []categories.Category{
		{Name: "hl-on", Dir: "a", PostProcess: 3, HardLink: &on},
		{Name: "hl-off", Dir: "b", PostProcess: 3, HardLink: &off},
		{Name: "hl-follow", Dir: "c", PostProcess: 3},
	} {
		if err := cr.Put(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	im := newImporter(t, st, dir, nil)
	read := func() map[string]int {
		rows, err := st.Read().QueryContext(ctx, `SELECT name, hardlink FROM categories`)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = rows.Close() }()
		out := map[string]int{}
		for rows.Next() {
			var n string
			var v int
			if err := rows.Scan(&n, &v); err != nil {
				t.Fatal(err)
			}
			out[n] = v
		}
		return out
	}
	before := read()
	token, _, err := im.Preview(ctx, fixture(t))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := im.Apply(ctx, token, Choices{}); err != nil {
		t.Fatal(err)
	}
	if _, err := im.Rollback(ctx, ""); err != nil {
		t.Fatal(err)
	}
	after := read()
	for _, n := range []string{"hl-on", "hl-off", "hl-follow"} {
		if after[n] != before[n] {
			t.Errorf("%s: hardlink %d after rollback, want %d", n, after[n], before[n])
		}
	}
}
