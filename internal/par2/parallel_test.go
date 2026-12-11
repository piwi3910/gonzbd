package par2

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/piwi3910/gonzbd/internal/gf16"
)

// TestParallelRepair fails if splitting the recovery computation across
// workers changes a single output byte: every damage pattern is repaired with
// one thread and with several, with and without a memory limit that forces
// several chunks per slice, and each result must equal the original files.
func TestParallelRepair(t *testing.T) {
	const ss = 64 << 10
	cases := []struct {
		name   string
		sizes  []int
		blocks int
		damage func(t *testing.T, c *corpus)
	}{
		{
			name:   "missing slices across files",
			sizes:  []int{5*ss + 100, 3 * ss, 7*ss + 3000, ss},
			blocks: 12,
			damage: func(t *testing.T, c *corpus) {
				mutate(t, filepath.Join(c.dir, "fileA.bin"), func(b []byte) []byte { clear(b[ss : 2*ss]); return b })
				mutate(t, filepath.Join(c.dir, "fileC.bin"), flip(4*ss+17))
				mutate(t, filepath.Join(c.dir, "fileC.bin"), flip(6*ss+5))
				mutate(t, filepath.Join(c.dir, "fileB.bin"), flip(1))
			},
		},
		{
			name:   "last partial slice",
			sizes:  []int{4*ss + 777, 2*ss + 1234},
			blocks: 4,
			damage: func(t *testing.T, c *corpus) {
				mutate(t, filepath.Join(c.dir, "fileA.bin"), flip(4*ss+300))
				mutate(t, filepath.Join(c.dir, "fileB.bin"), func(b []byte) []byte { return b[:2*ss+10] })
			},
		},
		{
			name:   "many recovery blocks, deleted and truncated files",
			sizes:  []int{9*ss + 1, 8 * ss, 6*ss + 4096, 5 * ss},
			blocks: 40,
			damage: func(t *testing.T, c *corpus) {
				must(t, os.Remove(filepath.Join(c.dir, "fileB.bin")))
				mutate(t, filepath.Join(c.dir, "fileA.bin"), func(b []byte) []byte { return b[:3*ss] })
				mutate(t, filepath.Join(c.dir, "fileD.bin"), flip(2*ss+9))
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			base := makeCorpus(t, 7, tc.sizes...)
			pars := base.create(t, CreateOptions{SliceSize: ss, RecoveryBlocks: tc.blocks, Volumes: 3})
			tc.damage(t, base)
			for _, limit := range []int64{0, 24 * ss} {
				var want map[string][]byte
				for _, threads := range []int{1, 2, 3, 8} {
					c := cloneCorpus(t, base)
					set, err := ParseFiles(clonePars(pars, c.dir)...)
					must(t, err)
					rep, err := Verify(set, c.dir)
					must(t, err)
					if rep.BadBlocks() == 0 {
						t.Fatal("setup: no damage detected")
					}
					must(t, Repair(set, c.dir, rep, gf16.Best(), RepairOptions{Threads: threads, MemoryLimit: limit}))
					assertRestored(t, c)
					got := map[string][]byte{}
					for n := range c.data {
						got[n], err = os.ReadFile(filepath.Join(c.dir, n)) //nolint:gosec // test
						must(t, err)
					}
					if want == nil {
						want = got
						continue
					}
					for n, b := range want {
						if !bytes.Equal(b, got[n]) {
							t.Fatalf("limit=%d threads=%d: %s differs from the single-threaded result", limit, threads, n)
						}
					}
				}
			}
		})
	}
}

// cloneCorpus copies the (damaged) directory of c into a fresh one; the
// returned corpus keeps the original data so assertRestored can compare.
func cloneCorpus(t *testing.T, c *corpus) *corpus {
	t.Helper()
	dst := t.TempDir()
	ents, err := os.ReadDir(c.dir)
	must(t, err)
	for _, e := range ents {
		b, err := os.ReadFile(filepath.Join(c.dir, e.Name())) //nolint:gosec // test
		must(t, err)
		must(t, os.WriteFile(filepath.Join(dst, e.Name()), b, 0o600)) //nolint:gosec // test
	}
	return &corpus{dir: dst, names: c.names, data: c.data}
}

func clonePars(pars []string, to string) []string {
	out := make([]string, len(pars))
	for i, p := range pars {
		out[i] = filepath.Join(to, filepath.Base(p))
	}
	return out
}
