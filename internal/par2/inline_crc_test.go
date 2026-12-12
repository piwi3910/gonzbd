package par2

import (
	"math/rand/v2"
	"testing"
)

// TestInlineFeedCRCMatchesFeed: GONZBD-121. Pieces fed as (offset, length,
// CRC32) give the same slice verdicts as the same pieces fed as bytes, in any
// order, with damaged and missing pieces; pieces that cross a slice boundary or
// overlap recorded bytes are ignored, never mis-attributed.
// Fails if: a CRC-only piece is judged differently from its bytes, or a piece
// that straddles two slices marks one of them good.
func TestInlineFeedCRCMatchesFeed(t *testing.T) {
	c := makeCorpus(t, 3, 9*testSlice+333, 4*testSlice, 700, 3*testSlice+1)
	pars := c.create(t, CreateOptions{SliceSize: testSlice, RecoveryBlocks: 4})
	set, err := ParseFiles(pars...)
	if err != nil {
		t.Fatal(err)
	}
	r := rand.New(rand.NewPCG(21, 22)) //nolint:gosec // deterministic test data
	type piece struct {
		name string
		off  int
		data []byte
	}
	var pieces []piece
	for _, name := range c.names {
		orig := c.data[name]
		for off := 0; off < len(orig); {
			n := min(300+r.IntN(900), len(orig)-off)
			// A piece never crosses a slice boundary here: it is cut where
			// the caller (the engine) cuts chunks.
			n = min(n, testSlice-off%testSlice)
			p := piece{name, off, append([]byte(nil), orig[off:off+n]...)}
			switch r.IntN(8) {
			case 0:
				off += n
				continue // lost
			case 1:
				p.data[n/2] ^= 0x31
			}
			pieces = append(pieces, p)
			off += n
		}
	}
	r.Shuffle(len(pieces), func(i, j int) { pieces[i], pieces[j] = pieces[j], pieces[i] })

	byBytes, byCRC := NewInline(set), NewInline(set)
	for _, p := range pieces {
		if err := byBytes.FeedByName(p.name, int64(p.off), p.data); err != nil {
			t.Fatal(err)
		}
		if err := byCRC.FeedCRCByName(p.name, int64(p.off), int64(len(p.data)), crc32Of(p.data)); err != nil {
			t.Fatal(err)
		}
	}
	a, b := byBytes.Result(), byCRC.Result()
	if a.Good != b.Good || a.Damaged != b.Damaged || a.Incomplete != b.Incomplete {
		t.Fatalf("bytes %+v, crc %+v", a, b)
	}
	if a.Good == 0 || a.Damaged == 0 || a.Incomplete == 0 {
		t.Fatalf("test data should give every verdict: %+v", a)
	}
	for i := range a.Files {
		for s := range a.Files[i].Slices {
			if a.Files[i].Slices[s] != b.Files[i].Slices[s] {
				t.Fatalf("file %d slice %d: bytes %v, crc %v", i, s, a.Files[i].Slices[s], b.Files[i].Slices[s])
			}
		}
	}

	// A straddling piece and an overlapping one change nothing.
	name := c.names[0]
	data := c.data[name]
	in := NewInline(set)
	if err := in.FeedCRCByName(name, testSlice-10, 20, crc32Of(data[testSlice-10:testSlice+10])); err != nil {
		t.Fatal(err)
	}
	if res := in.Result(); res.Good != 0 || res.Damaged != 0 {
		t.Fatalf("a piece across a slice boundary was attributed: %+v", res)
	}
	if err := in.FeedCRCByName(name, 0, testSlice, crc32Of(data[:testSlice])); err != nil {
		t.Fatal(err)
	}
	if err := in.FeedCRCByName(name, 100, 50, 0xdeadbeef); err != nil {
		t.Fatal(err)
	}
	if res := in.Result(); res.Good != 1 {
		t.Fatalf("a whole slice as one piece, then an overlapping bogus one: %+v", res)
	}
	if err := in.FeedCRCByName("nope", 0, 1, 0); err == nil {
		t.Fatal("unknown file accepted")
	}
}
