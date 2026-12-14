package nzb

import "testing"

// TestNewestDate: the newest date among the files, whichever quote the
// attribute uses, and 0 when no file has a usable date.
// Fails if: the oldest file wins, <files> or a longer attribute name is read
// as the date, or a document without dates reports one.
func TestNewestDate(t *testing.T) {
	cases := []struct {
		name string
		doc  string
		want int64
	}{
		{"newest of several", `<nzb><file poster="a" date="1700000100" subject="x"><segments/></file>
<file date='1700000900' subject="y"/><file subject="z" date="1700000500"></file></nzb>`, 1700000900},
		{"no dates", `<nzb><file poster="a" subject="x"></file></nzb>`, 0},
		{"another attribute ending in date", `<nzb><file lastdate="1800000000" subject="x"></file></nzb>`, 0},
		{"files element is not a file", `<nzb><files date="1800000000"/><file date="5"></file></nzb>`, 5},
		{"not a number", `<nzb><file date="soon"></file></nzb>`, 0},
		{"empty", ``, 0},
	}
	for _, tc := range cases {
		if got := NewestDate([]byte(tc.doc)); got != tc.want {
			t.Errorf("%s: NewestDate = %d, want %d", tc.name, got, tc.want)
		}
	}
}
