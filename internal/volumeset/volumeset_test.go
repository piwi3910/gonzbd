package volumeset

import (
	"reflect"
	"testing"
)

// TestFind: the sets of 7z and ZIP a job's file names make, and the volume
// that holds the index of each. Fails if a layout is misread, the last volume
// is not the last one read, a set with a gap is accepted (the engine would
// reorder a set the extract stage rejects), or a RAR, a PAR2 file or a
// plain file is taken for an archive.
func TestFind(t *testing.T) {
	for _, tc := range []struct {
		name  string
		files []string
		want  []Set
	}{
		{"7z multi", []string{"a.par2", "x.7z.001", "x.7z.003", "x.7z.002"},
			[]Set{{Kind7z, Numbered, []string{"x.7z.001", "x.7z.002", "x.7z.003"}}}},
		{"7z single", []string{"x.7z", "x.nfo"}, []Set{{Kind7z, Single, []string{"x.7z"}}}},
		{"zip byte split", []string{"X.ZIP.001", "X.ZIP.002"}, []Set{{KindZip, Numbered, []string{"X.ZIP.001", "X.ZIP.002"}}}},
		{"zip spanned", []string{"y.zip", "y.z02", "y.z01"}, []Set{{KindZip, Spanned, []string{"y.z01", "y.z02", "y.zip"}}}},
		{"zip single", []string{"y.zip"}, []Set{{KindZip, Single, []string{"y.zip"}}}},
		{"gap", []string{"x.7z.001", "x.7z.003"}, nil},
		{"spanned without the zip", []string{"y.z01", "y.z02"}, nil},
		{"spanned with a gap", []string{"y.z01", "y.z03", "y.zip"}, nil},
		{"rar and par2 only", []string{"r.part1.rar", "r.part2.rar", "r.r00", "r.rar", "r.vol0+1.par2", "c.001"}, nil},
		{"two sets keep the order of their first volume", []string{"b.zip", "a.7z.001", "a.7z.002", "c.7z"},
			[]Set{{KindZip, Single, []string{"b.zip"}}, {Kind7z, Numbered, []string{"a.7z.001", "a.7z.002"}}, {Kind7z, Single, []string{"c.7z"}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := Find(tc.files)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("Find(%v) = %+v, want %+v", tc.files, got, tc.want)
			}
		})
	}
	s := Find([]string{"y.z01", "y.z02", "y.zip"})[0]
	if s.First() != "y.z01" || s.Last() != "y.zip" {
		t.Fatalf("first %q last %q", s.First(), s.Last())
	}
}
