package nzb

import "testing"

// TestWtFnZbSubjects: obfuscated subjects whose quotes are empty name the file
// in the bracket before the part counter, as SABnzbd's subject_name_extractor
// finds it (first non-empty quote, else the first filename-like token).
// Fails if: the name is cut at a bracket or slash of the counter
// ("28] - \"\" yEnc"), or a quoted name stops winning.
func TestWtFnZbSubjects(t *testing.T) {
	const base = "star.trek.prodigy.s02e19.1080p.bluray.x264-broadcast"
	for _, c := range []struct{ subject, want string }{
		{`[PRiVATE]-[WtFnZb]-[` + base + `.r00]-[4/28] - "" yEnc  100000000 (1/140)`, base + ".r00"},
		{`[PRiVATE]-[WtFnZb]-[` + base + `.nfo]-[3/28] - "" yEnc  286 (1/1)`, base + ".nfo"},
		{`[PRiVATE]-[WtFnZb]-[` + base + `.sample.mkv]-[2/28] - "" yEnc  88105891 (1/123)`, base + ".sample.mkv"},
		{`[PRiVATE]-[WtFnZb]-[` + base + `.proof.jpg]-[1/28] - "" yEnc  107449 (1/1)`, base + ".proof.jpg"},
		{`[WtFnZb]-[` + base + `.r01]-[5/28] - "" yEnc  1 (1/2)`, base + ".r01"},
		{`[PRiVATE]-[WtFnZb]-[` + base + `.r02]-[6/28] - &quot;&quot; yEnc  1 (1/2)`, base + ".r02"},
		{`[PRiVATE]-[WtFnZb]-[ignored.r00]-[4/28] - "real.name.rar" yEnc (1/2)`, "real.name.rar"},
		{`"a.rar" yEnc (1/3)`, "a.rar"},
	} {
		if got := filenameFromSubject(c.subject); got != c.want {
			t.Errorf("%q: got %q, want %q", c.subject, got, c.want)
		}
	}
}
