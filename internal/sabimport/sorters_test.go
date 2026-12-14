package sabimport

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/sorting"
)

// The keys of a sorter section are the ones of sabnzbd/config.py (ConfigSorter): order,
// min_size, multipart_label, sort_string, sort_cats, sort_type, is_active.
const sorterIni = `__version__ = 19
[misc]
[sorters]
[[Movies]]
order = 1
min_size = 100M
multipart_label = " - CD%1"
sort_string = "%sn (%y)/%sn (%y).%ext"
sort_cats = movies, 4k
sort_type = 3
is_active = 1
[[TV]]
order = 0
min_size = -1
multipart_label = ""
sort_string = "%sn/Season %s/%sn - S%0sE%0e - %en.%ext"
sort_cats = tv
sort_type = 1, 2
is_active = 1
[[Everything]]
order = 2
min_size = 50M
sort_string = "%dn"
sort_cats = *
sort_type = 0, 1
is_active = 0
[[Absolute]]
order = 3
sort_string = "/media/%sn/%fn"
sort_cats = tv
sort_type = 1
is_active = 1
[[Guessit]]
order = 4
sort_string = "%sn/%GI<year>"
sort_cats = tv
sort_type = 1
is_active = 1
[[NoCats]]
order = 5
sort_string = "%sn"
sort_cats =
sort_type = 3
is_active = 1
`

func TestSabImportSorters(t *testing.T) {
	// Fails if a sorter loses a field, the order of the file is not kept, a format that leaves the
	// complete folder or needs SABnzbd's name parser is imported, an imported sorter sorts API jobs,
	// or a rollback leaves a sorter behind.
	ctx := context.Background()
	st, dir := openStore(t)
	repo := sorting.NewRepo(st)
	if _, err := repo.Add(ctx, sorting.Sorter{Name: "tv", Enabled: true, Format: "%sn"}); err != nil { // same name as one of the file, other case
		t.Fatal(err)
	}
	im := newImporter(t, st, dir, nil)
	token, pv, err := im.Preview(ctx, []byte(sorterIni))
	if err != nil {
		t.Fatal(err)
	}
	var keys []string
	by := map[string]SorterPlan{}
	for _, s := range pv.Sorters {
		keys = append(keys, s.Key)
		by[s.Key] = s
	}
	if !reflect.DeepEqual(keys, []string{"TV", "Movies", "Everything", "Absolute", "Guessit", "NoCats"}) {
		t.Fatalf("sorters in the order of the file's order key: %v", keys)
	}
	mv := by["Movies"]
	if mv.Format != "%sn (%y)/%sn (%y).%ext" || mv.MinSize != 100<<20 || mv.MultipartLabel != " - CD%1" || !mv.Enabled ||
		!reflect.DeepEqual(mv.Categories, []string{"movies", "4k"}) || !reflect.DeepEqual(mv.Types, []string{"movie"}) || !mv.Selected || !mv.Importable {
		t.Errorf("Movies = %+v", mv)
	}
	tv := by["TV"]
	if tv.MinSize != 0 || !reflect.DeepEqual(tv.Types, []string{"tv", "date"}) || tv.Status != ItemDuplicate || tv.Selected || tv.ExistingName != "tv" {
		t.Errorf("TV = %+v", tv)
	}
	if ev := by["Everything"]; len(ev.Types) != 0 || ev.Enabled || !reflect.DeepEqual(ev.Categories, []string{"*"}) {
		t.Errorf("Everything = %+v (type 0 means every type)", ev)
	}
	for _, k := range []string{"Absolute", "Guessit"} {
		if p := by[k]; p.Importable || p.Selected || p.Problem == "" {
			t.Errorf("%s = %+v, want refused", k, p)
		}
	}
	if p := by["NoCats"]; p.Enabled || !p.Importable {
		t.Errorf("NoCats = %+v, want imported switched off", p)
	}
	for _, g := range pv.UnsupportedGroups {
		if g.Label == "Sorting rules" && g.Count != 2 {
			t.Errorf("unsupported sorting rules = %d, want the 2 refused", g.Count)
		}
	}

	res, err := im.Apply(ctx, token, Choices{})
	if err != nil {
		t.Fatal(err)
	}
	got, err := repo.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, s := range got {
		names = append(names, s.Name)
		if s.IncludeAPI && s.Name != "tv" {
			t.Errorf("%s sorts jobs added through an API", s.Name)
		}
	}
	if !reflect.DeepEqual(names, []string{"tv", "Movies", "Everything", "NoCats"}) {
		t.Fatalf("stored sorters %v", names)
	}
	if got[1].MinSize != 100<<20 || got[1].Format != mv.Format || got[3].Enabled {
		t.Errorf("stored Movies %+v NoCats %+v", got[1], got[3])
	}
	var created int
	for _, a := range res.Sorters {
		if a.Action == "created" {
			created++
		}
	}
	if created != 3 || strings.Contains(strings.Join(names, ","), "Absolute") {
		t.Errorf("apply report %+v", res.Sorters)
	}

	if _, err := im.Rollback(ctx, res.ImportID); err != nil {
		t.Fatal(err)
	}
	if after, _ := repo.List(ctx); len(after) != 1 || after[0].Name != "tv" {
		t.Errorf("sorters after the rollback: %+v", after)
	}
}
