package engine

import (
	"context"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nntptest"
)

func names(files []LayoutFile) []string {
	out := make([]string, len(files))
	for i, f := range files {
		out[i] = f.Name
	}
	return out
}

// TestArchiveLastFirstOrder: the last volume of each multi-volume 7z or ZIP set
// moves to the front, everything else keeps its place. Fails if a 7z, a
// byte-split ZIP or a spanned ZIP keeps its index volume at the back (direct
// unpack would wait for the whole download), or if a RAR set, a single-file
// archive, PAR2 files or a set with a missing volume change order.
func TestArchiveLastFirstOrder(t *testing.T) {
	mk := func(n ...string) []LayoutFile {
		out := make([]LayoutFile, len(n))
		for i, x := range n {
			out[i] = LayoutFile{Name: x}
		}
		return out
	}
	for _, tc := range []struct {
		name string
		in   []string
		want []string
	}{
		{"7z", []string{"a.nfo", "a.7z.001", "a.7z.002", "a.7z.003", "a.par2"}, []string{"a.7z.003", "a.nfo", "a.7z.001", "a.7z.002", "a.par2"}},
		{"zip split", []string{"b.zip.001", "b.zip.002", "b.zip.003"}, []string{"b.zip.003", "b.zip.001", "b.zip.002"}},
		{"zip spanned", []string{"c.z01", "c.z02", "c.zip", "c.nfo"}, []string{"c.zip", "c.z01", "c.z02", "c.nfo"}},
		{"two sets", []string{"a.7z.001", "a.7z.002", "b.z01", "b.zip"}, []string{"a.7z.002", "b.zip", "a.7z.001", "b.z01"}},
		{"rar", []string{"r.part1.rar", "r.part2.rar", "r.part3.rar", "r.par2"}, nil},
		{"old rar", []string{"r.rar", "r.r00", "r.r01"}, nil},
		{"single archives", []string{"a.7z", "b.zip", "c.nfo"}, nil},
		{"7z with a volume missing", []string{"a.7z.001", "a.7z.003"}, nil},
		{"no archive", []string{"movie.mkv", "movie.nfo", "movie.par2"}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := names(archiveLastFirst(mk(tc.in...)))
			want := tc.want
			if want == nil {
				want = tc.in
			}
			if !slices.Equal(got, want) {
				t.Fatalf("order %v, want %v", got, want)
			}
		})
	}
}

// TestArchiveLastFirstDownloads: a job with a 7z set downloads its last volume
// first when ArchiveLastFirst says so, and in NZB order when it does not (the
// job's direct unpack is off) or when the set is a RAR. One connection makes
// the order of completed files the order of the downloads. Fails if the hook is
// not consulted, is applied to a job it declined, or reorders a RAR set.
func TestArchiveLastFirstDownloads(t *testing.T) {
	data := func(c byte) []byte { return []byte(strings.Repeat(string(c), 3000)) }
	for _, tc := range []struct {
		name  string
		files map[string][]byte
		on    bool
		want  []string
	}{
		{"7z on", map[string][]byte{"x.7z.001": data('a'), "x.7z.002": data('b'), "x.7z.003": data('c')}, true, []string{"x.7z.003", "x.7z.001", "x.7z.002"}},
		{"7z off", map[string][]byte{"x.7z.001": data('a'), "x.7z.002": data('b'), "x.7z.003": data('c')}, false, []string{"x.7z.001", "x.7z.002", "x.7z.003"}},
		{"rar on", map[string][]byte{"x.part1.rar": data('a'), "x.part2.rar": data('b'), "x.part3.rar": data('c')}, true, []string{"x.part1.rar", "x.part2.rar", "x.part3.rar"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := newEnv(t)
			rel := nntptest.ReleaseFromFiles("lf-"+tc.name, tc.files)
			oneServer(v, t, rel, nntptest.Options{}, 1)
			j := v.submit("lf", rel)
			var mu sync.Mutex
			var done []string
			e := v.engine(func(o *Options) {
				o.ArchiveLastFirst = func(job.Job) bool { return tc.on }
				o.OnDownloaded = func(context.Context, string) {}
				o.OnFileComplete = func(_, name, _ string) {
					mu.Lock()
					done = append(done, name)
					mu.Unlock()
				}
			})
			v.start(e)
			waitFor(t, wait, "every file complete", func() bool {
				mu.Lock()
				defer mu.Unlock()
				return len(done) == len(tc.files)
			})
			mu.Lock()
			defer mu.Unlock()
			if !slices.Equal(done, tc.want) {
				t.Fatalf("files completed in order %v, want %v (job %s)", done, tc.want, j.ID)
			}
		})
	}
}
