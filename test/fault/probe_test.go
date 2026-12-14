package fault

import (
	"os"
	"path/filepath"
	"testing"
)

// TestCompleteDirIgnoresTheDiskProbe: the checks of the complete directory skip the file of gonzbd's
// disk write probe, which exists for a moment while the probe runs (the c_crash_after_publish case
// failed on a CI runner when the probe's file was there as the test listed the directory), and
// still fail for anything else. Fails if a probe file counts as output or a leftover, or if a real
// leftover is no longer found.
func TestCompleteDirIgnoresTheDiskProbe(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, probePrefix+"565824547"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	emptyDir(t, dir, "only the probe's file") // does not fail
	es, _ := os.ReadDir(dir)
	if got := withoutProbes(es); len(got) != 0 {
		t.Fatalf("a probe file counted: %v", names(got))
	}
	if err := os.WriteFile(filepath.Join(dir, "Leftover.partial"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	es, _ = os.ReadDir(dir)
	if got := withoutProbes(es); len(got) != 1 || got[0].Name() != "Leftover.partial" {
		t.Fatalf("a real leftover was hidden: %v", names(got))
	}
}
