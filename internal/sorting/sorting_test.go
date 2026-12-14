package sorting

import (
	"reflect"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/intake"
	"github.com/piwi3910/gonzbd/internal/storage"
)

// path renders a format for a job name the way the preview shows it.
func pv(format, name string) string {
	p, _ := PreviewPath(format, "", NewName(name))
	return p
}

// TestSorterFormat covers the tokens of SABnzbd's sorters and the first-match rule.
func TestSorterFormat(t *testing.T) {
	const tv = "Some.Show.2019.S02E05.The.Reckoning.1080p.WEB-DL.x264-GRP"
	cases := []struct{ format, name, want string }{
		{"%sn/Season %s/%sn - S%0sE%0e.%ext", "Some.Show.S02E05.720p.HDTV.x264-GRP", "Some Show/Season 2/Some Show - S02E05.ext"},
		{"%sn/Season %s/%sn - S%0sE%0e - %en.%ext", tv, "Some Show/Season 2/Some Show - S02E05 - The Reckoning.ext"},
		{"%s.n.S%0sE%0e.%r.%ext", tv, "Some.Show.S02E05.1080p.ext"},
		{"%s_n_%y", tv, "Some_Show_2019/"},
		{"%sn (%y)/%sn (%y).%ext", "The.Lord.of.the.Rings.2001.1080p.BluRay", "The Lord of the Rings (2001)/The Lord of the Rings (2001).ext"},
		{"%title (%y)", "the.lord.of.the.rings.2001.1080p", "the lord of the rings (2001)/"},
		{"%.title.%y.%ext", "The.Matrix.1999.720p", "The.Matrix.1999.ext"},
		{"%_title", "The.Matrix.1999.720p", "The_Matrix/"},
		{"{%sn}/%sn", "Some.Show.S01E01", "some show/Some Show/"},
		{"%sn/%0s/%0e/%e", "Some.Show.S01E07", "Some Show/01/07/7/"},
		{"%decade/%0decade/%y", "Old.Film.1987.DVDRip", "80/1980/1987/"},
		{"%sn/%y/%0m-%0d - %m.%d/%en.%ext", "Late.Show.2021.03.07.Some.Guest.720p.HDTV", "Late Show/2021/03-07 - 3.7/Some Guest.ext"},
		{"%sn - S%0sE%0e.%ext", "Show.S01E02E03.720p", "Show - S01E02-03.ext"},
		{"%dn/%fn.%ext", "My.Release-GRP", "My.Release-GRP/original filename.ext"},
		{"%sn/%fn", "Show.S01E01", "Show/original filename.ext"},
		{"%sn/%desc.%ext", "Late.Show.2021.03.07.Some.Guest.720p", "Late Show/Some Guest.ext"},
		{"%sn/%desc.%ext", "Show.S01E01.Pilot.720p", "Show/"},
	}
	for _, c := range cases {
		if got := pv(c.format, c.name); got != c.want {
			t.Errorf("%q on %q = %q, want %q", c.format, c.name, got, c.want)
		}
	}
}

// TestSorterFormat_staysInsideTheCategoryFolder: whatever the format or the name say, the
// result is a path of plain elements below the category's folder.
func TestSorterFormat_staysInsideTheCategoryFolder(t *testing.T) {
	for _, format := range []string{"../../etc/%sn", "/abs/%sn", `..\..\%sn`, "%sn/../../x", "./%sn/./", "//%sn//", "%dn"} {
		for _, name := range []string{"Some.Show.S01E01", "../../evil.S01E01", "a:b*c?d.S01E01", "x/../../y"} {
			r := Render(format, NewName(name))
			for _, e := range append(append([]string(nil), r.Dir...), r.FileSet) {
				if e == ".." || e == "." || strings.ContainsAny(e, `/\:*?"<>|`) {
					t.Errorf("format %q name %q: element %q escapes or is not a name", format, name, e)
				}
			}
		}
	}
	if err := (&Sorter{Name: "x", Format: "/abs/%sn"}).Validate(); err == nil {
		t.Error("an absolute format was accepted")
	}
}

// TestSorterFormat_firstMatchWins: the first enabled sorter whose category and type fit takes
// the job; a later one that would fit too is not used.
func TestSorterFormat_firstMatchWins(t *testing.T) {
	list := []Sorter{
		{ID: "off", Name: "off", Enabled: false, Format: "%sn"},
		{ID: "movies", Name: "movies", Enabled: true, Categories: []string{"movies"}, Format: "%sn (%y)"},
		{ID: "tvdate", Name: "tvdate", Enabled: true, Categories: []string{"TV"}, Types: []string{"date"}, Format: "%sn/%y"},
		{ID: "tv", Name: "tv", Enabled: true, Categories: []string{"tv"}, Types: []string{"tv"}, Format: "%sn/Season %s"},
		{ID: "any", Name: "any", Enabled: true, Format: "other/%sn"},
		{ID: "late", Name: "late", Enabled: true, Format: "never"},
	}
	pick := func(name, cat string) string {
		n := NewName(name)
		if s := Select(list, Job{Name: name, Category: cat}, n); s != nil {
			return s.ID
		}
		return ""
	}
	for _, c := range []struct{ name, cat, want string }{
		{"Show.S01E01.720p", "TV", "tv"},
		{"Show.S01E01.720p", "tv", "tv"},
		{"Late.Show.2021.03.07.720p", "tv", "tvdate"},
		{"Some.Film.2020.1080p", "movies", "movies"},
		{"Some.Film.2020.1080p", "", "any"},
		{"Show.S01E01.720p", "music", "any"},
		{"Setup.exe", "software", "any"},
	} {
		if got := pick(c.name, c.cat); got != c.want {
			t.Errorf("%q in %q: sorter %q, want %q", c.name, c.cat, got, c.want)
		}
	}
	if got := Select(nil, Job{Name: "Show.S01E01"}, NewName("Show.S01E01")); got != nil {
		t.Errorf("no sorters selected %v: sorting is off by default", got.ID)
	}
}

// TestSorterFormat_minSizeAndMultipart covers the file level: what is renamed and what is
// only moved.
func TestSorterFormat_minSizeAndMultipart(t *testing.T) {
	n := NewName("Some.Movie.2020.1080p")
	r := Render("%sn (%y)/%sn (%y).%ext", n)
	if !r.RenameFiles || r.FileSet != "Some Movie (2020)" || !reflect.DeepEqual(r.Dir, []string{"Some Movie (2020)"}) {
		t.Fatalf("rendered %+v", r)
	}
	files := []File{{"movie.mkv", 3 << 30}, {"movie.srt", 50 << 10}, {"info.nfo", 1 << 10}, {"Sample/sample.mkv", 20 << 20}, {"extras/other.mkv", 40 << 20}}
	got := r.Plan(files, PlanOptions{MinSize: 50 << 20, IsSample: func(rel string) bool { return strings.HasPrefix(rel, "Sample/") }})
	want := map[string]string{
		"movie.mkv":         "Some Movie (2020).mkv",
		"movie.srt":         "Some Movie (2020).srt",
		"info.nfo":          "Some Movie (2020).nfo",
		"Sample/sample.mkv": "sample.mkv", // same extension as the renamed file: kept
		"extras/other.mkv":  "other.mkv",
	}
	for _, m := range got {
		if want[m.From] != m.To {
			t.Errorf("%s -> %s, want %s", m.From, m.To, want[m.From])
		}
	}
	// A disc tree keeps its names.
	for _, m := range r.Plan([]File{{"VIDEO_TS/VTS_01_1.VOB", 1 << 30}, {"VIDEO_TS/VIDEO_TS.IFO", 1 << 10}}, PlanOptions{}) {
		if m.From != m.To {
			t.Errorf("disc file %s renamed to %s", m.From, m.To)
		}
	}
	// Nothing big enough: moved as it is.
	for _, m := range r.Plan([]File{{"a.mkv", 10}, {"b.txt", 5}}, PlanOptions{MinSize: 50 << 20}) {
		if m.From != m.To {
			t.Errorf("small file %s renamed to %s", m.From, m.To)
		}
	}
	// Parts of one title are named by the label.
	parts := Render("%sn (%y).%ext", n).Plan(
		[]File{{"Some Movie cd1.avi", 700 << 20}, {"Some Movie cd2.avi", 700 << 20}, {"Some Movie.nfo", 100}},
		PlanOptions{MinSize: 50 << 20, Label: " - CD%1"})
	if parts[0].To != "Some Movie (2020) - CD1.avi" || parts[1].To != "Some Movie (2020) - CD2.avi" || parts[2].To != "Some Movie (2020).nfo" {
		t.Errorf("multi-part plan %+v", parts)
	}
	// With no label the parts are not told apart: the largest file is the one renamed.
	if one := Render("%sn (%y).%ext", n).Plan([]File{{"cd1.avi", 5 << 20}, {"cd2.avi", 9 << 20}}, PlanOptions{}); one[1].To != "Some Movie (2020).avi" {
		t.Errorf("largest plan %+v", one)
	}
}

// TestSorterFormat_seasonPack names each file of a season after the episode in its own name.
func TestSorterFormat_seasonPack(t *testing.T) {
	n := NewName("Some.Show.S02.1080p.WEB-DL")
	if !n.SeasonPack || n.Season != 2 || len(n.Episodes) != 0 {
		t.Fatalf("parsed %+v", n.Parsed)
	}
	r := Render("%sn/Season %s/%sn - S%0sE%0e.%ext", n)
	if !r.SeasonPack || strings.Join(r.Dir, "/") != "Some Show/Season 2" {
		t.Fatalf("rendered %+v", r)
	}
	files := []File{{"Some.Show.S02E01.mkv", 500 << 20}, {"Some.Show.S02E01.srt", 40 << 10}, {"Some.Show.S02E02.mkv", 500 << 20}, {"Some.Show.S02E03-E04.mkv", 900 << 20}, {"readme.txt", 10}}
	got := map[string]string{}
	for _, m := range r.Plan(files, PlanOptions{MinSize: 50 << 20}) {
		got[m.From] = m.To
	}
	for from, want := range map[string]string{
		"Some.Show.S02E01.mkv":     "Some Show - S02E01.mkv",
		"Some.Show.S02E01.srt":     "Some Show - S02E01.srt",
		"Some.Show.S02E02.mkv":     "Some Show - S02E02.mkv",
		"Some.Show.S02E03-E04.mkv": "Some Show - S02E03-04.mkv",
		"readme.txt":               "readme.txt",
	} {
		if got[from] != want {
			t.Errorf("%s -> %q, want %q", from, got[from], want)
		}
	}
	// A format without an episode token cancels the season pack handling.
	if Render("%sn/Season %s/%sn - Season %s.%ext", n).SeasonPack {
		t.Error("a pack was kept although the file name has no episode token")
	}
}

// TestSorterFormat_collisionsGetANumber: a name that is taken, on disk or by an earlier move,
// gets a number and nothing is overwritten.
func TestSorterFormat_collisionsGetANumber(t *testing.T) {
	moves := []storage.FileMove{{From: "a.mkv", To: "Show - S01E01.mkv"}, {From: "b.mkv", To: "Show - S01E01.mkv"}, {From: "c.nfo", To: "x/c.nfo"}}
	got := Resolve(moves, func(rel string) bool { return rel == "Show - S01E01.mkv" || rel == "Show - S01E01 (2).mkv" })
	want := []string{"Show - S01E01 (3).mkv", "Show - S01E01 (4).mkv", "x/c.nfo"}
	for i, m := range got {
		if m.To != want[i] {
			t.Errorf("move %d: %q, want %q", i, m.To, want[i])
		}
	}
}

func TestSorterFormat_validate(t *testing.T) {
	ok := Sorter{Name: "TV", Format: "%sn/Season %s/%sn - S%0sE%0e.%ext", Types: []string{"tv"}}
	if err := ok.Validate(); err != nil {
		t.Fatalf("valid sorter refused: %v", err)
	}
	for field, s := range map[string]Sorter{
		"name":            {Format: "%sn"},
		"format":          {Name: "x", Format: ""},
		"types":           {Name: "x", Format: "%sn", Types: []string{"anime"}},
		"min_size":        {Name: "x", Format: "%sn", MinSize: -1},
		"multipart_label": {Name: "x", Format: "%sn", MultipartLabel: "a/b"},
	} {
		if err := s.Validate(); err == nil || err.Field != field {
			t.Errorf("%s: got %v", field, err)
		}
	}
}

// TestSorterSkipsAPIJobs: a job another tool added through an API is left alone unless the
// sorter opts in; the next sorter that does opt in still takes it.
func TestSorterSkipsAPIJobs(t *testing.T) {
	list := []Sorter{
		{ID: "gui", Name: "gui", Enabled: true, Format: "%sn/Season %s"},
		{ID: "api", Name: "api", Enabled: true, Format: "api/%sn", IncludeAPI: true},
	}
	n := NewName("Show.S01E01.720p")
	if got := Select(list[:1], Job{Name: "Show.S01E01.720p", ViaAPI: true}, n); got != nil {
		t.Errorf("a job added through an API was sorted by %q without opting in", got.ID)
	}
	if got := Select(list[:1], Job{Name: "Show.S01E01.720p"}, n); got == nil || got.ID != "gui" {
		t.Error("a job added in the GUI was not sorted")
	}
	if got := Select(list, Job{Name: "Show.S01E01.720p", ViaAPI: true}, n); got == nil || got.ID != "api" {
		t.Errorf("the sorter that opted in did not take the API job: %v", got)
	}
	if why := list[0].Applies(Job{Name: "x", ViaAPI: true}, intake.KindTV); why != SkipAPI {
		t.Errorf("reason %q", why)
	}
}
