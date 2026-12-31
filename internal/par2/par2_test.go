package par2

import (
	"bytes"
	"crypto/md5" //nolint:gosec // test of MD5-based format
	"errors"
	"hash/crc32"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

const testSlice = 1024

func randBytes(r *rand.Rand, n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(r.Uint32() & 0xff)
	}
	return b
}

type corpus struct {
	dir   string
	names []string
	data  map[string][]byte
}

// makeCorpus writes files with the given sizes into a fresh directory.
func makeCorpus(t testing.TB, seed uint64, sizes ...int) *corpus {
	t.Helper()
	c := &corpus{dir: t.TempDir(), data: map[string][]byte{}}
	r := rand.New(rand.NewPCG(seed, seed^0x9e3779b9)) //nolint:gosec // deterministic test data
	for i, n := range sizes {
		name := "file" + string(rune('A'+i)) + ".bin"
		b := randBytes(r, n)
		if err := os.WriteFile(filepath.Join(c.dir, name), b, 0o600); err != nil {
			t.Fatal(err)
		}
		c.names = append(c.names, name)
		c.data[name] = b
	}
	return c
}

func (c *corpus) paths() []string {
	var p []string
	for _, n := range c.names {
		p = append(p, filepath.Join(c.dir, n))
	}
	return p
}

func (c *corpus) create(t testing.TB, o CreateOptions) []string {
	t.Helper()
	o.Files = c.paths()
	o.OutDir = c.dir
	o.BaseName = "set"
	if err := Create(o, ReferenceGF16); err != nil {
		t.Fatal(err)
	}
	p, err := ListPar2Files(c.dir)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func mutate(t testing.TB, path string, f func([]byte) []byte) {
	t.Helper()
	b, err := os.ReadFile(path) //nolint:gosec // test
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, f(b), 0o600); err != nil {
		t.Fatal(err)
	}
}

func flip(off int) func([]byte) []byte {
	return func(b []byte) []byte { b[off] ^= 0x5a; return b }
}

// TestParseRoundTrip fails if the creator and parser disagree on packet layout, IDs, checksums or recovery locations.
func TestParseRoundTrip(t *testing.T) {
	c := makeCorpus(t, 1, 5000, 3000, 20000, 100, 0)
	pars := c.create(t, CreateOptions{SliceSize: testSlice, RecoveryBlocks: 6, FirstExponent: 0, Volumes: 2})
	if len(pars) != 3 {
		t.Fatalf("want index + 2 volumes, got %v", pars)
	}
	set, err := ParseFiles(pars...)
	if err != nil {
		t.Fatal(err)
	}
	if err := set.Validate(); err != nil {
		t.Fatal(err)
	}
	if set.SliceSize != testSlice || set.Creator != CreatorName || len(set.RecoveryIDs) != 5 {
		t.Fatalf("bad set: %+v", set)
	}
	if got := set.Exponents(); !reflect.DeepEqual(got, []uint32{0, 1, 2, 3, 4, 5}) {
		t.Fatalf("exponents %v", got)
	}
	for _, f := range set.RecoveryFiles() {
		data := c.data[f.Name]
		if f.Length != int64(len(data)) || f.MD5 != md5.Sum(data) { //nolint:gosec // test
			t.Fatalf("file %s mismatch", f.Name)
		}
		if len(f.Slices) != (len(data)+testSlice-1)/testSlice {
			t.Fatalf("file %s has %d slices", f.Name, len(f.Slices))
		}
		for i, s := range f.Slices {
			blk := make([]byte, testSlice)
			copy(blk, data[min(i*testSlice, len(data)):min((i+1)*testSlice, len(data))])
			if s.MD5 != md5.Sum(blk) || s.CRC32 != crc32.ChecksumIEEE(blk) { //nolint:gosec // test
				t.Fatalf("file %s slice %d checksum mismatch", f.Name, i)
			}
		}
	}

	// Stream parse with garbage, a corrupted copy and duplicates in between.
	idx, _ := os.ReadFile(pars[0])
	bad := append([]byte(nil), idx...)
	bad[len(bad)/2] ^= 0xff
	var stream bytes.Buffer
	stream.WriteString("garbage garbage PAR2")
	stream.Write(bad)
	stream.Write(idx)
	stream.Write(idx)
	s2, err := Parse(&stream)
	if err != nil {
		t.Fatal(err)
	}
	if len(s2.Files) != 5 || s2.Validate() != nil || s2.ID != set.ID {
		t.Fatalf("stream parse lost data: %d files", len(s2.Files))
	}
	if _, err := Parse(bytes.NewReader([]byte("nothing here"))); !errors.Is(err, ErrNoMain) {
		t.Fatalf("want ErrNoMain, got %v", err)
	}
}

// TestGF16AndCRC fails if the field tables are not a generator of GF(2^16) or crc32Combine/pad differ from hash/crc32.
func TestGF16AndCRC(t *testing.T) {
	gfInit()
	for i := 0; i < gfOrder; i++ {
		if int(gfLog[gfExp[i]]) != i {
			t.Fatalf("exp/log mismatch at %d", i)
		}
	}
	if gfMul(0x1234, gfInv(0x1234)) != 1 || gfPow(2, 16) != gfPoly&0xffff {
		t.Fatal("field arithmetic wrong")
	}
	if inputConstant(0) != 2 || inputConstant(1) != 4 || inputConstant(2) != 16 || len(inputConst) != MaxInputSlices {
		t.Fatalf("input constants wrong: %d %d %d n=%d", inputConstant(0), inputConstant(1), inputConstant(2), len(inputConst))
	}
	r := rand.New(rand.NewPCG(7, 7)) //nolint:gosec // deterministic test data
	a, b := randBytes(r, 777), randBytes(r, 1313)
	if got, want := crc32Combine(crc32Of(a), crc32Of(b), int64(len(b))), crc32Of(append(append([]byte{}, a...), b...)); got != want {
		t.Fatalf("combine %x want %x", got, want)
	}
	z := make([]byte, 5000)
	if got, want := crc32PadZeros(crc32Of(a), 5000), crc32Of(append(append([]byte{}, a...), z...)); got != want {
		t.Fatalf("pad %x want %x", got, want)
	}
	dst := make([]byte, 8)
	ReferenceGF16.MulAdd(dst, []byte{1, 0, 2, 0, 0, 0x80, 0xff, 0xff}, 3)
	if dst[0] != 3 || dst[2] != 6 {
		t.Fatalf("MulAdd %v", dst)
	}
}

// TestVerifyDetectsDamageAndRenames fails if Verify misclassifies damaged/missing blocks or cannot find an obfuscated file by its hashes.
func TestVerifyDetectsDamageAndRenames(t *testing.T) {
	c := makeCorpus(t, 2, 5000, 3000, 3*testSlice, 20000, 100)
	pars := c.create(t, CreateOptions{SliceSize: testSlice, RecoveryBlocks: 8})
	set, err := ParseFiles(pars...)
	if err != nil {
		t.Fatal(err)
	}
	rep, err := Verify(set, c.dir)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Complete || rep.BadBlocks() != 0 || len(rep.Renames) != 0 {
		t.Fatalf("pristine set not complete: %+v", rep)
	}

	d := c.dir
	mutate(t, filepath.Join(d, "fileA.bin"), flip(2*testSlice+5))                                 // slice 2 of 5
	mutate(t, filepath.Join(d, "fileB.bin"), func(b []byte) []byte { return b[:2*testSlice+52] }) // slice 2 truncated
	if err := os.Remove(filepath.Join(d, "fileC.bin")); err != nil {                              // 3 missing
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(d, "fileD.bin"), filepath.Join(d, "a1b2c3d4")); err != nil { // renamed, intact
		t.Fatal(err)
	}
	mutate(t, filepath.Join(d, "fileE.bin"), flip(10)) // 100 bytes, damaged

	rep, err = Verify(set, d)
	if err != nil {
		t.Fatal(err)
	}
	by := map[string]FileReport{}
	for _, f := range rep.Files {
		by[f.Name] = f
	}
	if f := by["fileA.bin"]; f.Damaged != 1 || f.Slices[2] != SliceDamaged || f.Good != 4 {
		t.Fatalf("A: %+v", f)
	}
	if f := by["fileB.bin"]; f.Damaged != 1 || f.Slices[2] != SliceDamaged || f.Good != 2 {
		t.Fatalf("B: %+v", f)
	}
	if f := by["fileC.bin"]; f.Found || f.Missing != 3 {
		t.Fatalf("C: %+v", f)
	}
	if f := by["fileD.bin"]; !f.Intact || !f.Renamed || f.Path != filepath.Join(d, "a1b2c3d4") {
		t.Fatalf("D: %+v", f)
	}
	if f := by["fileE.bin"]; f.Damaged != 1 {
		t.Fatalf("E: %+v", f)
	}
	if rep.Renames["a1b2c3d4"] != "fileD.bin" || len(rep.Renames) != 1 {
		t.Fatalf("renames %v", rep.Renames)
	}
	if rep.Damaged != 3 || rep.Missing != 3 || rep.BadBlocks() != 6 || rep.Complete {
		t.Fatalf("totals: damaged=%d missing=%d complete=%v", rep.Damaged, rep.Missing, rep.Complete)
	}
	if !Recoverable(rep.BadBlocks(), len(set.Recovery)) {
		t.Fatal("6 bad blocks with 8 recovery blocks must be recoverable")
	}
}

// TestInlineVerifyOutOfOrder fails if inline CRC32 combining mishandles ordering, slice-spanning pieces, overlaps or last-slice padding versus full Verify.
func TestInlineVerifyOutOfOrder(t *testing.T) {
	c := makeCorpus(t, 3, 9*testSlice+333, 4*testSlice, 700, 3*testSlice+1)
	pars := c.create(t, CreateOptions{SliceSize: testSlice, RecoveryBlocks: 4})
	set, err := ParseFiles(pars...)
	if err != nil {
		t.Fatal(err)
	}
	r := rand.New(rand.NewPCG(11, 12)) //nolint:gosec // deterministic test data
	type piece struct {
		name string
		off  int
		data []byte
	}
	var pieces []piece
	damaged := map[string][]byte{}
	for _, name := range c.names {
		orig := c.data[name]
		got := append([]byte(nil), orig...) // what the "downloaded" file looks like on disk
		for off := 0; off < len(orig); {
			n := min(300+r.IntN(900), len(orig)-off) // article sizes that straddle slice boundaries
			p := piece{name, off, append([]byte(nil), orig[off:off+n]...)}
			switch r.IntN(8) {
			case 0: // lost article: nothing fed, zero-filled on disk
				clear(got[off : off+n])
				off += n
				continue
			case 1: // corrupted article
				p.data[n/2] ^= 0x77
				got[off+n/2] ^= 0x77
			}
			pieces = append(pieces, p)
			off += n
		}
		damaged[name] = got
	}
	// Overlapping duplicate feeds, then a random order.
	for i := 0; i < 5; i++ {
		p := pieces[r.IntN(len(pieces))]
		pieces = append(pieces, p)
	}
	r.Shuffle(len(pieces), func(i, j int) { pieces[i], pieces[j] = pieces[j], pieces[i] })

	in := NewInline(set)
	for _, p := range pieces {
		if err := in.FeedByName(p.name, int64(p.off), p.data); err != nil {
			t.Fatal(err)
		}
	}
	if err := in.Feed(FileID{1}, 0, []byte("x")); !errors.Is(err, ErrUnknownFile) {
		t.Fatalf("unknown file: %v", err)
	}
	res := in.Result()

	dir := t.TempDir()
	for name, b := range damaged {
		if err := os.WriteFile(filepath.Join(dir, name), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	rep, err := Verify(set, dir)
	if err != nil {
		t.Fatal(err)
	}
	if rep.BadBlocks() == 0 || rep.Good == 0 {
		t.Fatalf("test data should be partly damaged: %+v", rep)
	}
	for i, fr := range rep.Files {
		for s, st := range fr.Slices {
			ist := res.Files[i].Slices[s]
			if (st == SliceGood) != (ist == SliceGood) {
				t.Fatalf("%s slice %d: verify=%v inline=%v", fr.Name, s, st, ist)
			}
		}
	}
	if res.Good != rep.Good || res.Damaged+res.Incomplete != rep.BadBlocks() || res.Complete {
		t.Fatalf("totals differ: inline %+v verify good=%d bad=%d", res, rep.Good, rep.BadBlocks())
	}
	if res.Damaged == 0 || res.Incomplete == 0 {
		t.Fatalf("expected both damaged and incomplete slices: %+v", res)
	}

	// A clean feed in reverse order, one byte at a time for the first slice, is fully good.
	in = NewInline(set)
	for _, name := range c.names {
		b := c.data[name]
		for off := len(b); off > 0; off -= min(off, 641) {
			lo := off - min(off, 641)
			if err := in.FeedByName(name, int64(lo), b[lo:off]); err != nil {
				t.Fatal(err)
			}
		}
	}
	if res := in.Result(); !res.Complete || res.Good != set.BlockCount() {
		t.Fatalf("clean feed: %+v", res)
	}
}

func damageSet(t *testing.T, c *corpus) {
	t.Helper()
	d := c.dir
	// fileA: renamed AND damaged in slice 3 (offset beyond the 16 KiB hash window).
	mutate(t, filepath.Join(d, "fileA.bin"), flip(3*8192+17))
	must(t, os.Rename(filepath.Join(d, "fileA.bin"), filepath.Join(d, "x7f3a9")))
	must(t, os.Remove(filepath.Join(d, "fileB.bin")))                                   // 3 blocks
	mutate(t, filepath.Join(d, "fileC.bin"), func(b []byte) []byte { return b[:5000] }) // 1 block
	must(t, os.Rename(filepath.Join(d, "fileE.bin"), filepath.Join(d, "obfuscated_e"))) // rename only
}

func must(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// TestRepairRestoresFiles fails if the solver, chunking, padding handling or rename restoration produce anything but byte-identical originals.
func TestRepairRestoresFiles(t *testing.T) {
	c := makeCorpus(t, 4, 30000, 17000, 8192, 9000, 100)
	pars := c.create(t, CreateOptions{SliceSize: 8192, RecoveryBlocks: 8, FirstExponent: 2, Volumes: 3})
	set, err := ParseFiles(pars...)
	if err != nil {
		t.Fatal(err)
	}
	damageSet(t, c)
	rep, err := Verify(set, c.dir)
	if err != nil {
		t.Fatal(err)
	}
	if rep.BadBlocks() != 5 || len(rep.Renames) != 2 {
		t.Fatalf("setup: bad=%d renames=%v", rep.BadBlocks(), rep.Renames)
	}
	// MemoryLimit forces two chunks per slice.
	if err := Repair(set, c.dir, rep, ReferenceGF16, RepairOptions{MemoryLimit: 8 * 4096}); err != nil {
		t.Fatal(err)
	}
	assertRestored(t, c)
	rep, err = Verify(set, c.dir)
	if err != nil || !rep.Complete {
		t.Fatalf("after repair: %v %+v", err, rep)
	}

	// Repairing into a separate directory leaves the damaged sources alone.
	c2 := makeCorpus(t, 4, 30000, 17000, 8192, 9000, 100)
	pars2 := c2.create(t, CreateOptions{SliceSize: 8192, RecoveryBlocks: 8})
	set2, _ := ParseFiles(pars2...)
	damageSet(t, c2)
	rep2, _ := Verify(set2, c2.dir)
	out := filepath.Join(t.TempDir(), "out")
	must(t, Repair(set2, c2.dir, rep2, nil, RepairOptions{OutDir: out}))
	for _, n := range []string{"fileA.bin", "fileB.bin", "fileC.bin", "fileE.bin"} {
		got, err := os.ReadFile(filepath.Join(out, n)) //nolint:gosec // test
		if err != nil || !bytes.Equal(got, c2.data[n]) {
			t.Fatalf("%s not restored in OutDir: %v", n, err)
		}
	}
	if _, err := os.Stat(filepath.Join(c2.dir, "x7f3a9")); err != nil {
		t.Fatal("source file must be kept when OutDir differs")
	}
}

func assertRestored(t *testing.T, c *corpus) {
	t.Helper()
	for n, want := range c.data {
		got, err := os.ReadFile(filepath.Join(c.dir, n)) //nolint:gosec // test
		if err != nil {
			t.Fatalf("%s: %v", n, err)
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("%s differs after repair", n)
		}
	}
	ents, _ := os.ReadDir(c.dir)
	var extra []string
	for _, e := range ents {
		if _, ok := c.data[e.Name()]; !ok && filepath.Ext(e.Name()) != ".par2" {
			extra = append(extra, e.Name())
		}
	}
	if len(extra) != 0 {
		t.Fatalf("leftover files after repair: %v", extra)
	}
}

// TestRepairFailsWhenUnrecoverable fails if Repair tries to proceed (or touches files) with fewer recovery blocks than bad blocks.
func TestRepairFailsWhenUnrecoverable(t *testing.T) {
	c := makeCorpus(t, 5, 5000, 4096, 3000)
	pars := c.create(t, CreateOptions{SliceSize: testSlice, RecoveryBlocks: 2})
	set, err := ParseFiles(pars...)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"fileA.bin", "fileB.bin"} { // 3 blocks damaged
		mutate(t, filepath.Join(c.dir, n), flip(1))
	}
	mutate(t, filepath.Join(c.dir, "fileA.bin"), flip(2*testSlice))
	before := map[string][]byte{}
	for _, n := range c.names {
		b, _ := os.ReadFile(filepath.Join(c.dir, n)) //nolint:gosec // test
		before[n] = b
	}
	rep, err := Verify(set, c.dir)
	if err != nil || rep.BadBlocks() != 3 {
		t.Fatalf("setup: %v bad=%d", err, rep.BadBlocks())
	}
	err = Repair(set, c.dir, rep, ReferenceGF16, RepairOptions{})
	if !errors.Is(err, ErrNotEnoughRecovery) {
		t.Fatalf("want ErrNotEnoughRecovery, got %v", err)
	}
	for n, b := range before {
		got, _ := os.ReadFile(filepath.Join(c.dir, n)) //nolint:gosec // test
		if !bytes.Equal(got, b) {
			t.Fatalf("%s modified by failed repair", n)
		}
	}
	ents, _ := os.ReadDir(c.dir)
	for _, e := range ents {
		if filepath.Ext(e.Name()) == ".tmp" {
			t.Fatalf("temp file left behind: %s", e.Name())
		}
	}
}

// TestRecoverableArithmetic fails if the recoverability rule, volume-name block counting or byte-range to slice mapping is off by one.
func TestRecoverableArithmetic(t *testing.T) {
	for _, tc := range []struct {
		bad, avail int
		want       bool
	}{{0, 0, true}, {3, 3, true}, {4, 3, false}, {1, 0, false}, {-1, 5, false}} {
		if got := Recoverable(tc.bad, tc.avail); got != tc.want {
			t.Errorf("Recoverable(%d,%d)=%v", tc.bad, tc.avail, got)
		}
	}
	if f, n, ok := ParseVolumeName("x.vol07+08.par2"); !ok || f != 7 || n != 8 {
		t.Errorf("ParseVolumeName: %d %d %v", f, n, ok)
	}
	for _, bad := range []string{"x.par2", "x.vol07+00.par2", "x.vol+8.par2", "x.vol1+2.rar"} {
		if _, _, ok := ParseVolumeName(bad); ok {
			t.Errorf("%q should not parse", bad)
		}
	}
	names := []string{"x.par2", "x.vol00+01.par2", "x.vol01+02.par2", "x.vol03+04.par2", "x.vol02+02.par2", "junk.txt"}
	if got := RecoveryBlocksFromNames(names); got != 7 { // exponents 0..6
		t.Errorf("RecoveryBlocksFromNames=%d", got)
	}
	if RecoveryBlocksFromNames([]string{"x.par2"}) != 0 {
		t.Error("index file has no recovery blocks")
	}

	c := makeCorpus(t, 6, 2500, 1024)
	set, err := ParseFiles(c.create(t, CreateOptions{SliceSize: testSlice, RecoveryBlocks: 1})...)
	if err != nil {
		t.Fatal(err)
	}
	a := set.RecoveryFiles()[0].ID
	for _, f := range set.RecoveryFiles() {
		if f.Name == "fileA.bin" {
			a = f.ID
		}
	}
	got := set.SlicesForRanges(a, []ByteRange{{1023, 2}, {1500, 10}, {2499, 100}, {9999, 1}, {0, 0}})
	if !reflect.DeepEqual(got, []int{0, 1, 2}) {
		t.Errorf("SlicesForRanges=%v", got)
	}
	if n := set.BadBlocksForRanges(map[FileID][]ByteRange{a: {{0, 2500}}}); n != 3 {
		t.Errorf("BadBlocksForRanges=%d", n)
	}
}

func cmdRun(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("par2", args...) //nolint:gosec // test with fixed binary
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("par2 %v: %v\n%s", args, err, out)
	}
}

// TestInteropPar2cmdline fails if our created sets are rejected by par2cmdline or we cannot repair its sets; skipped without par2 on PATH.
func TestInteropPar2cmdline(t *testing.T) {
	if _, err := exec.LookPath("par2"); err != nil {
		t.Skip("par2 not installed")
	}
	// Ours -> par2cmdline: verify clean, then repair a damaged file with it.
	c := makeCorpus(t, 8, 30000, 12000, 777)
	c.create(t, CreateOptions{SliceSize: 4096, RecoveryBlocks: 6, Volumes: 2})
	cmdRun(t, c.dir, "v", "-q", "set.par2")
	mutate(t, filepath.Join(c.dir, "fileA.bin"), flip(9000))
	mutate(t, filepath.Join(c.dir, "fileA.bin"), flip(20000))
	must(t, os.Remove(filepath.Join(c.dir, "fileB.bin"))) // 2 + 3 blocks need exponents beyond 0
	cmdRun(t, c.dir, "r", "-q", "set.par2")
	_ = os.Remove(filepath.Join(c.dir, "fileA.bin.1")) // par2cmdline keeps a backup of the damaged file
	assertRestored(t, c)

	// par2cmdline -> ours.
	c = makeCorpus(t, 9, 30000, 12000, 777, 5000)
	cmdRun(t, c.dir, append([]string{"c", "-q", "-s4096", "-c8", "-n2", "ext.par2"}, c.names...)...)
	pars, _ := ListPar2Files(c.dir)
	set, err := ParseFiles(pars...)
	if err != nil {
		t.Fatal(err)
	}
	if err := set.Validate(); err != nil {
		t.Fatal(err)
	}
	if len(set.Recovery) < 8 {
		t.Fatalf("recovery blocks: %d", len(set.Recovery))
	}
	mutate(t, filepath.Join(c.dir, "fileA.bin"), flip(5))
	mutate(t, filepath.Join(c.dir, "fileA.bin"), flip(20000))
	must(t, os.Remove(filepath.Join(c.dir, "fileB.bin")))
	must(t, os.Rename(filepath.Join(c.dir, "fileD.bin"), filepath.Join(c.dir, "zzz")))
	rep, err := Verify(set, c.dir)
	if err != nil {
		t.Fatal(err)
	}
	must(t, Repair(set, c.dir, rep, ReferenceGF16, RepairOptions{}))
	assertRestored(t, c)
}

// TestSolveDependentRows fails if the solver does not skip linearly dependent recovery exponents when selecting rows.
func TestSolveDependentRows(t *testing.T) {
	// Two inputs with equal constants make every pair of rows dependent; the
	// solver must report that clearly rather than return a bogus inverse.
	in := []input{{c: 2, bad: true}, {c: 2, bad: true}}
	if _, _, err := solve(in, []int{0, 1}, []uint32{0, 1, 2}); !errors.Is(err, ErrNotEnoughRecovery) {
		t.Fatalf("want dependent-rows error, got %v", err)
	}
	// Distinct constants: any exponents work and the inverse really inverts.
	in = []input{{c: inputConstant(0)}, {c: inputConstant(5)}, {c: inputConstant(9)}}
	ch, inv, err := solve(in, []int{0, 1, 2}, []uint32{3, 5, 8, 13})
	if err != nil {
		t.Fatal(err)
	}
	for j, e := range ch {
		for m := range in {
			var s uint16
			for r := range in {
				s ^= gfMul(gfPow(in[r].c, e), inv[r][m])
			}
			want := uint16(0)
			if j == m {
				want = 1
			}
			if s != want {
				t.Fatalf("A*inv[%d][%d]=%d want %d", j, m, s, want)
			}
		}
	}
}

// TestChunkSize pins how the memory limit turns into passes: the limit holds, a
// slice is split evenly (no tiny last pass), and a slice that fits is one pass.
func TestChunkSize(t *testing.T) {
	for _, c := range []struct {
		name         string
		ss, limit    int64
		k            int
		want         int64
		wantMemoryOK bool
	}{
		{"fits", 384000, 16 << 20, 10, 384000, true},
		{"two passes, evenly", 384000, 16 << 20, 56, 192000, true},
		{"three passes", 384000, 8 << 20, 56, 128000, true},
		{"floor wins over a tiny limit", 384000, 1 << 10, 56, 4088, false},
		{"slice smaller than a chunk", 4096, 16 << 20, 1000, 4096, true},
	} {
		got := chunkSize(c.ss, c.limit, c.k)
		if got != c.want {
			t.Errorf("%s: chunkSize(%d, %d, %d) = %d, want %d", c.name, c.ss, c.limit, c.k, got, c.want)
		}
		if got%4 != 0 || got > c.ss {
			t.Errorf("%s: chunk %d is not a multiple of 4 or exceeds the slice %d", c.name, got, c.ss)
		}
		if c.wantMemoryOK && got*int64(c.k+3) > c.limit+int64(c.k+3)*4 {
			t.Errorf("%s: %d chunks of %d bytes exceed the limit %d", c.name, c.k+3, got, c.limit)
		}
	}
}

// TestParseVolumeNameStyles: recovery volume names as indexers and tools post
// them. Fails if a range style name ("vol001-003" is first exponent 1, end 3
// exclusive: two blocks, the way the files of one set chain) is not counted, or
// a name without a count is taken for one that has it.
func TestParseVolumeNameStyles(t *testing.T) {
	for _, tc := range []struct {
		name         string
		first, count int
		ok, volume   bool
	}{
		{"x.vol07+08.par2", 7, 8, true, true},
		{"X.VOL07+08.PAR2", 7, 8, true, true},
		{"X.vol000-001.par2", 0, 1, true, true},
		{"X.vol001-003.par2", 1, 2, true, true},
		{"X.vol003-007.par2", 3, 4, true, true},
		{"Movie.2020.1080p.vol003-007.par2", 3, 4, true, true},
		{"X.vol-01.par2", 0, 0, false, true},
		{"X.vol-02.par2", 0, 0, false, true},
		{"x.vol05-05.par2", 0, 0, false, true},
		{"x.vol07-03.par2", 0, 0, false, true},
		{"x.vol07+00.par2", 0, 0, false, true},
		{"x.vol65000-70000.par2", 0, 0, false, true},
		{"x.par2", 0, 0, false, false},
		{"x.vol1+2.rar", 0, 0, false, false},
		{"x.vol.par2", 0, 0, false, false},
	} {
		f, n, ok := ParseVolumeName(tc.name)
		if ok != tc.ok || f != tc.first || n != tc.count {
			t.Errorf("ParseVolumeName(%q) = %d %d %v, want %d %d %v", tc.name, f, n, ok, tc.first, tc.count, tc.ok)
		}
		if got := IsVolumeName(tc.name); got != tc.volume {
			t.Errorf("IsVolumeName(%q) = %v, want %v", tc.name, got, tc.volume)
		}
	}
	// The chained names of one real set add up without overlap.
	names := []string{"X.par2", "X.vol000-001.par2", "X.vol001-003.par2", "X.vol003-007.par2", "X.vol-01.par2"}
	if got := RecoveryBlocksFromNames(names); got != 7 {
		t.Errorf("RecoveryBlocksFromNames = %d, want 7", got)
	}
}
