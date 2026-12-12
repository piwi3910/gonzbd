package compare

import (
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/test/compare/results"
)

// TestTmpfsDataRecorded (GONZBD-122): the data-tmpfs setting is part of the
// run record (schema 3) and survives a save and load; the report labels the
// run (storage row, method paragraph with the fsync caveat and the memory
// accounting), leaves out the block-device counters of tmpfs runs but keeps
// them for a run that stayed on a block device (slow-storage), and results
// without the setting render exactly as before.
func TestTmpfsDataRecorded(t *testing.T) {
	mk := func(scenario, client string, n int, tmpfs string) results.Run {
		r := jobRun(scenario, client, n, nil, 8_000_000)
		r.Method.Version = "abc1234"
		r.Limits = results.Limits{CPUs: 4, MemoryMiB: 2048, Storage: "x", DataTmpfs: tmpfs}
		r.Metrics.PeakShmemMiB = 900
		r.Metrics.PeakWorkingSetMiB = 1500
		return r
	}
	var runs, plain []results.Run
	for _, c := range results.Clients {
		runs = append(runs, mk("healthy", c, 1, "12g"), mk("slow-storage", c, 1, ""))
		plain = append(plain, mk("healthy", c, 1, ""))
	}
	if !runs[0].OnTmpfs() || runs[1].OnTmpfs() {
		t.Fatal("OnTmpfs does not follow Limits.DataTmpfs")
	}

	dir := t.TempDir()
	if err := runs[0].Save(dir); err != nil {
		t.Fatal(err)
	}
	loaded, err := results.LoadDir(dir)
	if err != nil || len(loaded) != 1 {
		t.Fatalf("load: %v (%d runs)", err, len(loaded))
	}
	if got := loaded[0]; got.Schema != results.SchemaVersion || got.Limits.DataTmpfs != "12g" || got.Metrics.PeakShmemMiB != 900 {
		t.Fatalf("setting not recorded: schema %d, %+v", got.Schema, got.Limits)
	}

	out := results.Render(runs, "docs/benchmarks/results/x", "")
	for _, want := range []string{"| Data storage | tmpfs of 12g", "**Data on tmpfs.**", "fsync is free on tmpfs", "shmem", "Peak working set MiB (incl. tmpfs)", "Written MB"} {
		if !strings.Contains(out, want) {
			t.Errorf("tmpfs report lacks %q", want)
		}
	}
	// The block-device table appears once (slow-storage), not for healthy.
	if n := strings.Count(out, "| Client | Written MB |"); n != 1 {
		t.Errorf("%d block-device tables, want 1 (slow-storage only)", n)
	}
	old := results.Render(plain, "docs/benchmarks/results/x", "")
	for _, bad := range []string{"Data storage", "Data on tmpfs"} {
		if strings.Contains(old, bad) {
			t.Errorf("report of runs without tmpfs contains %q", bad)
		}
	}
}

// TestTmpfsSizeParsed: the setting accepts an integer with k, m or g and
// rejects anything else, and the shmem column of the meter flows into the run.
func TestTmpfsSizeParsed(t *testing.T) {
	for in, want := range map[string]int{"12g": 12288, "512m": 512, "2G": 2048, "2097152k": 2048} {
		if got, err := tmpfsMiB(in); err != nil || got != want {
			t.Errorf("tmpfsMiB(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
	for _, in := range []string{"", "12", "g", "1.5g", "-1g", "0g", "12gb", "50%"} {
		if _, err := tmpfsMiB(in); err == nil {
			t.Errorf("tmpfsMiB(%q) accepted", in)
		}
	}
	ss := parseMeterLines("100 0 0 0 0 100 0 5000000 0 0 0 0 3145728\n125 0 0 0 0 100 0 5000000 0 0 0 0 1048576\n")
	m, _ := reduce(ss, ss[0].t, ss[1].t, 0.25)
	if m.PeakShmemMiB != 3 {
		t.Errorf("PeakShmemMiB = %v, want 3", m.PeakShmemMiB)
	}
}
