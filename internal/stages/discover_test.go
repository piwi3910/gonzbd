package stages

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/job"
)

func touch(t *testing.T, root string, names ...string) {
	t.Helper()
	for _, n := range names {
		p := filepath.Join(root, filepath.FromSlash(n))
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func rel(root string, ps []string) string {
	var out []string
	for _, p := range ps {
		r, _ := filepath.Rel(root, p)
		out = append(out, filepath.ToSlash(r))
	}
	return strings.Join(out, ",")
}

// TestDiscoverFirstVolumes: only the first volume of each set is returned, in
// path order; a set without its first volume is reported, not guessed at.
// Fails if: a later volume (.r00, .part02.rar) is returned as a first volume,
// a .rar that has .rNN volumes is skipped, or the order depends on the
// directory listing.
func TestDiscoverFirstVolumes(t *testing.T) {
	root := t.TempDir()
	touch(t, root,
		"b.part01.rar", "b.part02.rar", "b.part10.rar", // part set
		"a.rar", "a.r00", "a.r01", // old-style set
		"c.zip",          // single zip
		"d.r00", "d.r01", // no d.rar: orphan
		"e.part2.rar", // no e.part1.rar: orphan
		"movie.mkv", "x.nfo", "x.par2",
		UnpackedDir+"/inner.rar", StagingDir+"/old.rar", // working directories are skipped
		"sub/f.rar")
	f, err := Discover(root, true)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := rel(root, f.First), "a.rar,b.part01.rar,c.zip,sub/f.rar"; got != want {
		t.Fatalf("first volumes %s, want %s", got, want)
	}
	if got, want := rel(root, f.Orphans), "d.r00,d.r01,e.part2.rar"; got != want {
		t.Fatalf("orphans %s, want %s", got, want)
	}
	nested, err := Discover(filepath.Join(root, UnpackedDir), false)
	if err != nil || rel(filepath.Join(root, UnpackedDir), nested.First) != "inner.rar" {
		t.Fatalf("nested discovery %v %v", nested, err)
	}
}

// TestVolumesCoversTheWholeSet fails if removing an extracted nested archive
// would leave volumes behind or touch another set's files.
func TestVolumesCoversTheWholeSet(t *testing.T) {
	root := t.TempDir()
	touch(t, root, "a.rar", "a.r00", "a.r01", "ab.rar", "b.part1.rar", "b.part2.rar", "c.zip", "c.z01", "notes.txt")
	for first, want := range map[string]string{
		"a.rar":       "a.r00,a.r01,a.rar",
		"b.part1.rar": "b.part1.rar,b.part2.rar",
		"c.zip":       "c.z01,c.zip",
	} {
		if got := rel(root, Volumes(filepath.Join(root, first))); got != want {
			t.Errorf("Volumes(%s) = %s, want %s", first, got, want)
		}
	}
}

// TestChoosePasswordPrecedence fails if the order of the sources changes or
// the "{{password}}" convention is mis-parsed.
func TestChoosePasswordPrecedence(t *testing.T) {
	nzbData := []byte(`<nzb xmlns="http://www.newzbin.com/DTD/2003/nzb"><head><meta type="password">fromMeta</meta></head>` +
		`<file poster="p" date="1" subject="s &quot;a.bin&quot; yEnc (1/1)"><groups><group>g</group></groups>` +
		`<segments><segment bytes="1" number="1">id@x</segment></segments></file></nzb>`)
	for _, tc := range []struct {
		j        job.Job
		nzb      []byte
		pw, from string
	}{
		{job.Job{Password: "x", Name: "n{{y}}"}, nzbData, "x", SourceExplicit},
		{job.Job{Name: "n{{y}}"}, nzbData, "y", SourceName},
		{job.Job{Name: "n"}, nzbData, "fromMeta", SourceMeta},
		{job.Job{Name: "n"}, nil, "", SourceNone},
		{job.Job{Name: "odd{{}}"}, nil, "", SourceNone},
	} {
		if pw, from := ChoosePassword(tc.j, tc.nzb); pw != tc.pw || from != tc.from {
			t.Errorf("ChoosePassword(%+v) = %q, %s; want %q, %s", tc.j, pw, from, tc.pw, tc.from)
		}
	}
	if name, pw := job.SplitNamePassword("My Show S01 {{p@ss word}}"); name != "My Show S01" || pw != "p@ss word" {
		t.Errorf("SplitNamePassword = %q, %q", name, pw)
	}
}

// TestDiscover7zAndTar: .7z, tar, compressed tar and single compressed files
// (.gz, .xz, .bz2, .zst) are archives of their own, a .7z.001 starts a set whose later volumes are not returned, and a
// set without .001 is reported. Fails if a later volume is taken for a first
// one, a tar variant is ignored, or Volumes misses a volume of the set.
func TestDiscover7zAndTar(t *testing.T) {
	root := t.TempDir()
	touch(t, root,
		"a.7z", "b.7z.001", "b.7z.002", "b.7z.003", "c.7z.002", "c.7z.003",
		"d.tar", "e.tar.gz", "f.tgz", "g.tar.xz", "h.txz", "i.tar.bz2", "j.tbz2", "k.tar.zst", "l.tzst", "notes.gz", "notes.xz", "notes.bz2", "notes.zst", "x.nfo")
	f, err := Discover(root, true)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := rel(root, f.First), "a.7z,b.7z.001,d.tar,e.tar.gz,f.tgz,g.tar.xz,h.txz,i.tar.bz2,j.tbz2,k.tar.zst,l.tzst,notes.bz2,notes.gz,notes.xz,notes.zst"; got != want {
		t.Fatalf("first volumes %s, want %s", got, want)
	}
	if got, want := rel(root, f.Orphans), "c.7z.002,c.7z.003"; got != want {
		t.Fatalf("orphans %s, want %s", got, want)
	}
	for first, want := range map[string]string{
		"b.7z.001": "b.7z.001,b.7z.002,b.7z.003",
		"a.7z":     "a.7z",
		"e.tar.gz": "e.tar.gz",
	} {
		if got := rel(root, Volumes(filepath.Join(root, first))); got != want {
			t.Errorf("Volumes(%s) = %s, want %s", first, got, want)
		}
	}
}

// TestDiscoverRARSFX: an .exe with a RAR archive behind its stub is an archive
// of its own (it is only read, never run); an .exe without one is not, and
// neither is a file whose name is not .exe. Fails if either is mistaken.
func TestDiscoverRARSFX(t *testing.T) {
	root := t.TempDir()
	write := func(name string, b []byte) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, name), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	stub := append([]byte("MZ"), make([]byte, 4096)...)
	write("setup.exe", append(append([]byte{}, stub...), []byte("Rar!\x1a\x07\x01\x00rest")...))
	write("plain.exe", stub)
	write("data.bin", append(append([]byte{}, stub...), []byte("Rar!\x1a\x07\x01\x00rest")...))
	f, err := Discover(root, true)
	if err != nil {
		t.Fatal(err)
	}
	if got := rel(root, f.First); got != "setup.exe" {
		t.Fatalf("first volumes %q, want setup.exe", got)
	}
}

// TestDiscoverSplitZIP: a spanned set (.z01, .z02, .zip) and a byte-split set
// (.zip.001, .zip.002) are one archive each, a .zip.002 without its .001 is
// reported, and Volumes lists every part of a set. Fails if a part is taken
// for an archive of its own or a part is missed when the set is cleaned up.
func TestDiscoverSplitZIP(t *testing.T) {
	root := t.TempDir()
	touch(t, root, "a.z01", "a.z02", "a.zip", "b.zip.001", "b.zip.002", "b.zip.003", "c.zip.002")
	f, err := Discover(root, true)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := rel(root, f.First), "a.zip,b.zip.001"; got != want {
		t.Fatalf("first volumes %s, want %s", got, want)
	}
	if got, want := rel(root, f.Orphans), "c.zip.002"; got != want {
		t.Fatalf("orphans %s, want %s", got, want)
	}
	for first, want := range map[string]string{
		"a.zip":     "a.z01,a.z02,a.zip",
		"b.zip.001": "b.zip.001,b.zip.002,b.zip.003",
	} {
		if got := rel(root, Volumes(filepath.Join(root, first))); got != want {
			t.Errorf("Volumes(%s) = %s, want %s", first, got, want)
		}
	}
}
