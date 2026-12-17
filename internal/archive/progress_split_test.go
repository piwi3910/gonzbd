package archive

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// TestRARProgressFollowsVolumes checks that the progress of a RAR set follows
// the volumes UnRAR has moved past, also for an entry that spans volumes. It
// fails if a split entry is credited with the packed size of its first part
// only: a long single-file extract (an ISO in a RAR set) then reported nothing
// until the file ended, because every later volume went uncounted.
func TestRARProgressFollowsVolumes(t *testing.T) {
	sets := map[string][]string{
		"rar5": {"rar5-multivolume.part1.rar", "rar5-multivolume.part2.rar", "rar5-multivolume.part3.rar"},
		"rar4": {"rar4-multivolume.rar", "rar4-multivolume.r00", "rar4-multivolume.r01"},
	}
	for name, vols := range sets {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			copyVolumes(t, dir, vols...)
			var total, firstTwo int64
			for i, v := range vols {
				fi, err := os.Stat(filepath.Join(dir, v))
				if err != nil {
					t.Fatal(err)
				}
				total += fi.Size()
				if i < 2 {
					firstTwo += fi.Size()
				}
			}
			var cur, atLarge int64
			_, err := Extract(context.Background(), filepath.Join(dir, vols[0]), Options{
				Dest:      t.TempDir(),
				TotalHint: total,
				OnProgress: func(done, tot int64) {
					if tot != total {
						t.Errorf("total = %d, want %d", tot, total)
					}
					if done < cur {
						t.Errorf("progress went back: %d after %d", done, cur)
					}
					cur = done
				},
				OnEntry: func(ev EntryEvent) {
					// docs/deep/c.bin starts in the second volume and ends in the third.
					if ev.Kind == EventExtracted && ev.Path == "docs/deep/c.bin" {
						atLarge = cur
					}
				},
			})
			if err != nil {
				t.Fatal(err)
			}
			if atLarge < firstTwo {
				t.Errorf("progress when the entry spanning volumes ended = %d, want at least the first two volumes (%d of %d)", atLarge, firstTwo, total)
			}
			if cur > total {
				t.Errorf("progress %d is over the total %d", cur, total)
			}
		})
	}
}
