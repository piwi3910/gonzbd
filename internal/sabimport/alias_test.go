package sabimport

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/categories"
)

// TestImportCategoryAliases: GONZBD-187. SABnzbd has no aliases, but a
// category's newzbin field (its indexer categories, comma separated) is the
// alias-like field: it is previewed as supported, imported as the category's
// aliases, and an empty field ("," in a fresh sabnzbd.ini) imports none.
// Fails if the field is still reported unsupported, the aliases are lost on
// apply, or an unusable entry is imported.
func TestImportCategoryAliases(t *testing.T) {
	ctx := context.Background()
	st, dir := openStore(t)
	im := newImporter(t, st, dir, nil)
	long := strings.Repeat("x", 101)
	ini := "[misc]\ncomplete_dir = " + dir + "/c\n[categories]\n[[tv]]\ndir = tv\nnewzbin = TV > HD, tv*, 5030 ,TV*\n" +
		"[[movies]]\ndir = movies\nnewzbin = ,\n[[misc]]\nnewzbin = " + long + ", ok\n"
	token, pv, err := im.Preview(ctx, []byte(ini))
	if err != nil {
		t.Fatal(err)
	}
	it, ok := itemOf(pv, AreaCategory, "tv", "newzbin")
	if !ok || it.Status != StatusSupported || it.Target != "aliases" {
		t.Errorf("tv newzbin item: %+v", it)
	}
	if it, ok := itemOf(pv, AreaCategory, "misc", "newzbin"); !ok || it.Status != StatusChanged {
		t.Errorf("a too long entry is not reported as dropped: %+v", it)
	}
	if _, ok := itemOf(pv, AreaCategory, "movies", "newzbin"); ok {
		t.Error("an empty newzbin field is listed")
	}
	if _, err := im.Apply(ctx, token, Choices{}); err != nil {
		t.Fatal(err)
	}
	cats, err := categories.NewRepo(st).List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string][]string{}
	for _, c := range cats {
		got[c.Name] = c.Aliases
	}
	if want := []string{"TV > HD", "tv*", "5030"}; !reflect.DeepEqual(got["tv"], want) {
		t.Errorf("tv aliases %q, want %q", got["tv"], want)
	}
	if len(got["movies"]) != 0 || !reflect.DeepEqual(got["misc"], []string{"ok"}) {
		t.Errorf("aliases of movies %q and misc %q", got["movies"], got["misc"])
	}
}
