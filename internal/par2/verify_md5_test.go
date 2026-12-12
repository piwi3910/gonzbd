package par2

import (
	"path/filepath"
	"testing"
)

// TestVerifyMD5StaysAuthority fails if a slice whose CRC32 matches is taken as
// good without its PAR2 MD5, or a file whose CRCs all match is reported intact
// without its whole-file MD5.
func TestVerifyMD5StaysAuthority(t *testing.T) {
	c := makeCorpus(t, 7, 5*testSlice, 4*testSlice+10)
	pars := c.create(t, CreateOptions{SliceSize: testSlice, RecoveryBlocks: 4})
	set, err := ParseFiles(pars...)
	if err != nil {
		t.Fatal(err)
	}
	// File A stays pristine but one slice MD5 is wrong while its CRC is right:
	// the whole-file MD5 still proves the file intact.
	// File B is damaged in slice 0 and has a wrong MD5 on slice 2 (CRC right):
	// slice 2 must be reported damaged although its CRC matches.
	for _, f := range set.RecoveryFiles() {
		switch f.Name {
		case "fileA.bin":
			f.Slices[1].MD5[0] ^= 1
		case "fileB.bin":
			f.Slices[2].MD5[0] ^= 1
		}
	}
	mutate(t, filepath.Join(c.dir, "fileB.bin"), flip(3))
	rep, err := Verify(set, c.dir)
	if err != nil {
		t.Fatal(err)
	}
	by := map[string]FileReport{}
	for _, f := range rep.Files {
		by[f.Name] = f
	}
	if f := by["fileA.bin"]; !f.Intact || f.Good != 5 {
		t.Fatalf("A (whole MD5 matches): %+v", f)
	}
	f := by["fileB.bin"]
	if f.Intact || f.Slices[0] != SliceDamaged || f.Slices[1] != SliceGood || f.Slices[2] != SliceDamaged || f.Good != 3 {
		t.Fatalf("B: %+v", f)
	}
}
