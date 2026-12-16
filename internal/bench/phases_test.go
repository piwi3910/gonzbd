package bench

import (
	"strings"
	"testing"
	"time"
)

// TestHumanShowsPhases fails if the report stops splitting the wall time into
// downloading and publishing, or drops the durable time and the engine's
// write and checkpoint totals that tell a disk-bound run from a network-bound one.
func TestHumanShowsPhases(t *testing.T) {
	r := Result{
		Wall: 10 * time.Second, DownloadWall: 9 * time.Second, SyncWall: 2 * time.Second,
		WriteCount: 100, WriteSeconds: 1, CheckpointCount: 4, CheckpointSec: 6,
	}
	out := Human(r)
	for _, want := range []string{"downloading 9s, finalize and publish 1s", "durable         12s", "100 file writes", "4 checkpoints, 6.00s"} {
		if !strings.Contains(out, want) {
			t.Errorf("report lacks %q:\n%s", want, out)
		}
	}
}
