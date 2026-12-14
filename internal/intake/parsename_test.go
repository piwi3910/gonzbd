package intake

import (
	"reflect"
	"testing"
)

// TestSorterParse: ParseName reads episodes, air dates and movies out of job names, and agrees
// with ParseRelease (the smart duplicate parser) on what is a release at all.
func TestSorterParse(t *testing.T) {
	cases := []struct {
		name string
		want Parsed
	}{
		{"Some.Show.S02E05.The.Reckoning.1080p.WEB-DL.x264-GRP", Parsed{Kind: KindTV, Title: "Some Show", Season: 2, Episodes: []int{5}, EpisodeTitle: "The Reckoning", Resolution: "1080p"}},
		{"Some.Show.2019.S01E01.720p.HDTV.x264-GRP", Parsed{Kind: KindTV, Title: "Some Show", Year: 2019, Season: 1, Episodes: []int{1}, Resolution: "720p"}},
		{"Some Show 1x07 HDTV", Parsed{Kind: KindTV, Title: "Some Show", Season: 1, Episodes: []int{7}}},
		{"Some.Show.S01E01E02.720p", Parsed{Kind: KindTV, Title: "Some Show", Season: 1, Episodes: []int{1, 2}, SeasonPack: true, Resolution: "720p"}},
		{"Some.Show.S01E01-E03.720p", Parsed{Kind: KindTV, Title: "Some Show", Season: 1, Episodes: []int{1, 2, 3}, SeasonPack: true, Resolution: "720p"}},
		{"Some.Show.S03.COMPLETE.1080p.BluRay", Parsed{Kind: KindTV, Title: "Some Show", Season: 3, SeasonPack: true, Resolution: "1080p"}},
		{"Some.Show.Season.4.720p", Parsed{Kind: KindTV, Title: "Some Show", Season: 4, SeasonPack: true, Resolution: "720p"}},
		{"Late.Night.Show.2021.03.07.Some.Guest.720p.HDTV", Parsed{Kind: KindDate, Title: "Late Night Show", Year: 2021, Month: 3, Day: 7, EpisodeTitle: "Some Guest", Resolution: "720p"}},
		{"Late.Night.Show.2021-03-07.720p", Parsed{Kind: KindDate, Title: "Late Night Show", Year: 2021, Month: 3, Day: 7, Resolution: "720p"}},
		{"Late.Night.Show.07.03.2021.720p", Parsed{Kind: KindDate, Title: "Late Night Show", Year: 2021, Month: 3, Day: 7, Resolution: "720p"}},
		{"The.Lord.of.the.Rings.2001.EXTENDED.2160p.UHD.BluRay.x265", Parsed{Kind: KindMovie, Title: "The Lord of the Rings", Year: 2001, Resolution: "2160p"}},
		{"Some Movie (2020) [1080p]", Parsed{Kind: KindMovie, Title: "Some Movie", Year: 2020, Resolution: "1080p"}},
		{"2012.2009.1080p.BluRay", Parsed{Kind: KindMovie, Title: "2012", Year: 2009, Resolution: "1080p"}},
		{"Some.Movie.PROPER.1080p.WEB-DL", Parsed{Kind: KindMovie, Title: "Some Movie", Resolution: "1080p", Proper: true}},
		{"Some.Show.S01E02.REPACK.720p.HDTV", Parsed{Kind: KindTV, Title: "Some Show", Season: 1, Episodes: []int{2}, Resolution: "720p", Proper: true}},
		{"Some.Show.S01E02.720p{{secret}}", Parsed{Kind: KindTV, Title: "Some Show", Season: 1, Episodes: []int{2}, Resolution: "720p"}},
		{"Some.Show.S01E02.720p.nzb", Parsed{Kind: KindTV, Title: "Some Show", Season: 1, Episodes: []int{2}, Resolution: "720p"}},
		{"Setup.exe", Parsed{Kind: KindUnknown}},
		{"My Holiday Photos", Parsed{Kind: KindUnknown}},
		{"S01E01", Parsed{Kind: KindUnknown}},
	}
	for _, c := range cases {
		got := ParseName(c.name)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("ParseName(%q)\n got %+v\nwant %+v", c.name, got, c.want)
		}
	}
	// Both parsers call the same names an episode, a dated episode or a movie.
	for _, name := range []string{"Some.Show.S02E05.1080p", "Some Show 1x07", "Late.Show.2021.03.07", "Some.Movie.2020.1080p", "Setup.exe", "2012.2009.1080p"} {
		kind := ParseName(name).Kind
		key := ParseRelease(name).Key
		if (key == "") != (kind == KindUnknown) {
			t.Errorf("%q: ParseName says %s, ParseRelease key %q", name, kind, key)
		}
	}
	if got := EpisodesIn("Some.Show.S02E03-E04.mkv"); !reflect.DeepEqual(got, []int{3, 4}) {
		t.Errorf("EpisodesIn = %v", got)
	}
	if got := EpisodesIn("S01E09.mkv"); !reflect.DeepEqual(got, []int{9}) {
		t.Errorf("EpisodesIn without a title = %v", got)
	}
	if got := EpisodesIn("movie.mkv"); got != nil {
		t.Errorf("EpisodesIn = %v", got)
	}
}
