package par2

import (
	"bytes"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// TestVerifyHintMatchesVerify: the report built from an inline hint is the
// report a full Verify gives, for damaged slices, lost parts, parts that
// straddle a slice boundary (which the download cannot decide), truncated
// files and a hint that no longer fits the files, and a repair from it
// restores byte-identical files.
// Fails if: a bad slice is called good, a good one bad (extra rebuild work),
// an undecided slice is left undecided, or a repair from the hint differs.
func TestVerifyHintMatchesVerify(t *testing.T) {
	for seed := uint64(1); seed <= 12; seed++ {
		c := makeCorpus(t, seed, 9*testSlice+333, 4*testSlice, 700, 3*testSlice+1)
		pars := c.create(t, CreateOptions{SliceSize: testSlice, RecoveryBlocks: 14})
		set, err := ParseFiles(pars...)
		if err != nil {
			t.Fatal(err)
		}
		r := rand.New(rand.NewPCG(seed, 7)) //nolint:gosec // deterministic test data
		in := NewInline(set)
		for _, name := range c.names {
			orig := c.data[name]
			got := append([]byte(nil), orig...)
			type part struct{ off, n int }
			var parts []part
			for off := 0; off < len(orig); {
				n := min(200+r.IntN(2*testSlice), len(orig)-off) // parts straddle slices
				parts = append(parts, part{off, n})
				off += n
			}
			for _, p := range parts {
				switch r.IntN(7) {
				case 0: // lost: zero-filled on disk, never fed
					clear(got[p.off : p.off+p.n])
					continue
				case 1: // damaged
					got[p.off+p.n/2] ^= 0x44
				}
				piece := append([]byte(nil), got[p.off:p.off+p.n]...)
				if r.IntN(2) == 0 {
					if err := in.FeedByName(name, int64(p.off), piece); err != nil {
						t.Fatal(err)
					}
				} else {
					// only whole-slice-contained pieces can be fed as CRCs
					end := min(p.off+p.n, (p.off/testSlice+1)*testSlice)
					if err := in.FeedCRCByName(name, int64(p.off), int64(end-p.off), crc32Of(piece[:end-p.off])); err != nil {
						t.Fatal(err)
					}
				}
			}
			if err := os.WriteFile(filepath.Join(c.dir, name), got, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		hint := in.Result()
		if hint.Incomplete == 0 {
			t.Fatalf("seed %d: the test data leaves no slice undecided", seed)
		}
		want, err := Verify(set, c.dir)
		if err != nil {
			t.Fatal(err)
		}
		got, err := VerifyHint(set, c.dir, &hint, nil)
		if err != nil {
			t.Fatal(err)
		}
		for i := range want.Files {
			w, g := want.Files[i], got.Files[i]
			if !reflect.DeepEqual(w.Slices, g.Slices) || w.Intact != g.Intact || w.Found != g.Found {
				// The inline CRC is the verdict of a good slice, so a hint-good slice the
				// MD5 would reject is the only legitimate difference; there is none here.
				t.Fatalf("seed %d file %s: Verify %v intact=%v, VerifyHint %v intact=%v", seed, w.Name, w.Slices, w.Intact, g.Slices, g.Intact)
			}
		}
		if want.Good != got.Good || want.BadBlocks() != got.BadBlocks() || want.Complete != got.Complete {
			t.Fatalf("seed %d: totals differ: %+v vs %+v", seed, want, got)
		}
		if got.BadBlocks() <= 14 { // the recovery data can repair it
			if err := Repair(set, c.dir, got, ReferenceGF16, RepairOptions{}); err != nil {
				t.Fatalf("seed %d: repair from the hint: %v", seed, err)
			}
			assertRestored(t, c)
		}
	}
}

// TestVerifyHintFallsBack: a hint that does not fit, or a file that is absent
// under its expected name, makes VerifyHint do what Verify does (it finds a
// renamed file), and a nil hint is Verify.
// Fails if: a renamed file is reported missing, or a mismatched hint is trusted.
func TestVerifyHintFallsBack(t *testing.T) {
	c := makeCorpus(t, 5, 5*testSlice, 3*testSlice+9)
	pars := c.create(t, CreateOptions{SliceSize: testSlice, RecoveryBlocks: 4})
	set, err := ParseFiles(pars...)
	if err != nil {
		t.Fatal(err)
	}
	in := NewInline(set)
	for _, name := range c.names {
		if err := in.FeedByName(name, 0, c.data[name]); err != nil {
			t.Fatal(err)
		}
	}
	hint := in.Result()
	if !hint.Complete {
		t.Fatal("setup: every slice should be good")
	}
	rep, err := VerifyHint(set, c.dir, &hint, nil)
	if err != nil || !rep.Complete || rep.Good != 8+1 {
		t.Fatalf("complete hint: %v %+v", err, rep)
	}
	must(t, os.Rename(filepath.Join(c.dir, c.names[0]), filepath.Join(c.dir, "xx0123456789abcdef")))
	rep, err = VerifyHint(set, c.dir, &hint, nil)
	if err != nil || !rep.Complete || len(rep.Renames) != 1 {
		t.Fatalf("renamed file: %v %+v", err, rep)
	}
	short := hint
	short.Files = hint.Files[:1]
	rep, err = VerifyHint(set, c.dir, &short, nil)
	if err != nil || !rep.Complete || len(rep.Renames) != 1 {
		t.Fatalf("hint for fewer files: %v %+v", err, rep)
	}
	rep, err = VerifyHint(set, c.dir, nil, nil)
	if err != nil || !rep.Complete {
		t.Fatalf("nil hint: %v %+v", err, rep)
	}
}

// brokenGF16 multiplies wrongly, so a repair that uses it rebuilds garbage.
type brokenGF16 struct{}

func (brokenGF16) MulAdd(dst, src []byte, c uint16) {
	ReferenceGF16.MulAdd(dst, src, c^1)
}

// TestRepairMendsDamagedFilesInPlace: a damaged file under its own name is
// repaired by writing only its rebuilt slices (same inode, good slices not
// rewritten), no temporary file is left, the result is byte-identical, and a
// rebuilt slice that does not match the set's checksums fails the repair.
// Fails if: the file is replaced instead of mended, the good bytes change, a
// temporary file stays, or a wrong rebuild is accepted.
func TestRepairMendsDamagedFilesInPlace(t *testing.T) {
	build := func() (*corpus, *Set) {
		c := makeCorpus(t, 9, 12*testSlice+77, 5*testSlice)
		pars := c.create(t, CreateOptions{SliceSize: testSlice, RecoveryBlocks: 6})
		set, err := ParseFiles(pars...)
		if err != nil {
			t.Fatal(err)
		}
		mutate(t, filepath.Join(c.dir, "fileA.bin"), func(b []byte) []byte {
			b[2*testSlice+5] ^= 0x31
			b[9*testSlice+9] ^= 0x77
			return b
		})
		mutate(t, filepath.Join(c.dir, "fileB.bin"), func(b []byte) []byte { return b[:3*testSlice+10] }) // truncated: slice 3 partly, 4 gone
		return c, set
	}

	c, set := build()
	before, err := os.Stat(filepath.Join(c.dir, "fileA.bin"))
	if err != nil {
		t.Fatal(err)
	}
	rep, err := Verify(set, c.dir)
	if err != nil || rep.BadBlocks() != 4 {
		t.Fatalf("setup: %v bad=%d", err, rep.BadBlocks())
	}
	if err := Repair(set, c.dir, rep, ReferenceGF16, RepairOptions{MemoryLimit: 4 * 1024}); err != nil {
		t.Fatal(err)
	}
	assertRestored(t, c)
	after, err := os.Stat(filepath.Join(c.dir, "fileA.bin"))
	if err != nil || !os.SameFile(before, after) {
		t.Fatalf("fileA.bin was replaced, not mended in place (%v)", err)
	}
	ents, _ := os.ReadDir(c.dir)
	for _, e := range ents {
		if filepath.Ext(e.Name()) == ".tmp" {
			t.Fatalf("temporary file %s left behind", e.Name())
		}
	}
	if again, err := Verify(set, c.dir); err != nil || !again.Complete {
		t.Fatalf("after repair: %v %+v", err, again)
	}

	c, set = build()
	rep, err = Verify(set, c.dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := Repair(set, c.dir, rep, brokenGF16{}, RepairOptions{}); err == nil {
		t.Fatal("a wrongly rebuilt slice was accepted")
	}
}

// TestParseFilesDropsDeterministically: when the files of a set together keep
// more metadata than the limit, the files after those that fit are left out, in
// path order, however the concurrent scans finish.
// Fails if: the packets that are dropped differ between parses.
func TestParseFilesDropsDeterministically(t *testing.T) {
	c := makeCorpus(t, 3, 9*testSlice, 4*testSlice)
	pars := c.create(t, CreateOptions{SliceSize: testSlice, RecoveryBlocks: 12, Volumes: 4})
	full, err := ParseFiles(pars...)
	if err != nil {
		t.Fatal(err)
	}
	old := maxRetained
	defer func() { maxRetained = old }()
	maxRetained = 64 * 14 // the recovery packets of about two volumes
	var first []uint32
	for i := range 20 {
		set, err := ParseFiles(pars...)
		if err != nil {
			t.Skipf("limit left no usable set: %v", err)
		}
		exps := set.Exponents()
		if i == 0 {
			first = exps
			if len(exps) >= len(full.Exponents()) {
				t.Fatalf("limit did not drop anything: %d of %d", len(exps), len(full.Exponents()))
			}
			continue
		}
		if !reflect.DeepEqual(exps, first) {
			t.Fatalf("parse %d kept %v, first kept %v", i, exps, first)
		}
	}
}

// mendSet builds a set of two files with fileA damaged in slices 2 and 5.
func mendSet(t *testing.T) (*corpus, *Set) {
	t.Helper()
	c := makeCorpus(t, 11, 8*testSlice+20, 4*testSlice)
	pars := c.create(t, CreateOptions{SliceSize: testSlice, RecoveryBlocks: 6})
	set, err := ParseFiles(pars...)
	if err != nil {
		t.Fatal(err)
	}
	mutate(t, filepath.Join(c.dir, "fileA.bin"), func(b []byte) []byte { b[2*testSlice+1] ^= 1; b[5*testSlice+1] ^= 1; return b })
	return c, set
}

// TestRepairNeverWritesThroughLinks: a damaged file that has another name (a
// hard link in a published folder) or is a symbolic link is rebuilt in a
// temporary file and renamed over, so the other name keeps the bytes it had.
// Fails if: the bytes behind the other link change.
func TestRepairNeverWritesThroughLinks(t *testing.T) {
	for _, kind := range []string{"hardlink", "symlink"} {
		t.Run(kind, func(t *testing.T) {
			c, set := mendSet(t)
			other := filepath.Join(t.TempDir(), "other")
			victim := filepath.Join(c.dir, "fileA.bin")
			rep, err := Verify(set, c.dir)
			if err != nil || rep.BadBlocks() != 2 {
				t.Fatalf("setup: %v %+v", err, rep)
			}
			if kind == "hardlink" {
				must(t, os.Link(victim, other))
			} else { // the file is swapped for a link to another file after the check
				b, _ := os.ReadFile(victim) //nolint:gosec // test
				must(t, os.WriteFile(other, b, 0o600))
				must(t, os.Remove(victim))
				must(t, os.Symlink(other, victim))
			}
			before, _ := os.ReadFile(other) //nolint:gosec // test
			must(t, Repair(set, c.dir, rep, ReferenceGF16, RepairOptions{}))
			assertRestored(t, c)
			after, _ := os.ReadFile(other) //nolint:gosec // test
			if !bytes.Equal(before, after) {
				t.Fatal("the file behind the other link was written to")
			}
		})
	}
}

// TestRepairKeepsSlicesThatCheckGood: when the report calls a slice bad that
// in fact matches its checksums, the file is not written in place, so a report
// about other bytes cannot overwrite good data.
// Fails if: the file is mended in place (same inode) in spite of that.
func TestRepairKeepsSlicesThatCheckGood(t *testing.T) {
	c, set := mendSet(t)
	victim := filepath.Join(c.dir, "fileA.bin")
	before, _ := os.Stat(victim)
	rep, err := Verify(set, c.dir)
	if err != nil {
		t.Fatal(err)
	}
	fileReport(rep, "fileA.bin").Slices[1] = SliceDamaged // slice 1 is intact
	must(t, Repair(set, c.dir, rep, ReferenceGF16, RepairOptions{}))
	assertRestored(t, c)
	after, _ := os.Stat(victim)
	if os.SameFile(before, after) {
		t.Fatal("a file with a slice that checks good was mended in place")
	}
}

// TestRepairChecksFileWhenOnlyLengthIsFixed: a file the report calls intact in
// every slice but whose length is wrong is truncated and then checked by its
// MD5, so a report that does not match the bytes fails the repair.
// Fails if: such a file is accepted without the check.
func TestRepairChecksFileWhenOnlyLengthIsFixed(t *testing.T) {
	c, set := mendSet(t)
	mutate(t, filepath.Join(c.dir, "fileA.bin"), func(b []byte) []byte { return append(b, 1, 2, 3) })
	rep, err := Verify(set, c.dir)
	if err != nil {
		t.Fatal(err)
	}
	fr := fileReport(rep, "fileA.bin")
	for i := range fr.Slices {
		fr.Slices[i] = SliceGood // a forged report: slices 2 and 5 are damaged
	}
	fr.Intact = false
	if err := Repair(set, c.dir, rep, ReferenceGF16, RepairOptions{}); err == nil {
		t.Fatal("a file whose length was put right but whose bytes are wrong was accepted")
	}
}

// TestVerifyHintRefusesOtherSets: a report is used only for the set, slice
// size, file name, length and on-disk file it is about; anything else makes
// VerifyHint check the files itself and so report the damage.
// Fails if: a report that claims every slice good is trusted for a file it is
// not about.
func TestVerifyHintRefusesOtherSets(t *testing.T) {
	c, set := mendSet(t)
	in := NewInline(set)
	for _, n := range c.names {
		must(t, in.FeedByName(n, 0, c.data[n])) // the clean data: every slice good
	}
	good := in.Result()
	rep, err := VerifyHint(set, c.dir, &good, nil)
	if err != nil || rep.Good != 13 {
		t.Fatalf("a report about this set is trusted: %v %+v", err, rep)
	}
	for name, mod := range map[string]func(r *InlineReport){
		"set id":     func(r *InlineReport) { r.SetID[0] ^= 1 },
		"slice size": func(r *InlineReport) { r.SliceSize *= 2 },
		"length":     func(r *InlineReport) { r.Files[0].Length++ },
		"disk name":  func(r *InlineReport) { r.Files[0].Disk = "other.bin" },
		"disk size":  func(r *InlineReport) { r.Files[0].Size = 7 },
	} {
		h := good
		h.Files = append([]InlineFileReport(nil), good.Files...)
		mod(&h)
		rep, err := VerifyHint(set, c.dir, &h, nil)
		if err != nil || rep.BadBlocks() != 2 {
			t.Fatalf("%s: the damage was not found: %v %+v", name, err, rep)
		}
	}
}

func fileReport(r *Report, name string) *FileReport {
	for i := range r.Files {
		if r.Files[i].Name == name {
			return &r.Files[i]
		}
	}
	panic("no such file " + name)
}
