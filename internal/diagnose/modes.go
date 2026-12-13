package diagnose

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/gf16"
	"github.com/piwi3910/gonzbd/internal/par2"
	"github.com/piwi3910/gonzbd/internal/storage"
)

// Benchmark modes. Each reports its own figures.
//
// What each costs a running download:
//
//   - full: the network probe, the decode probe and the storage probe, one
//     after the other. It fetches up to half of MaxBytes (96 MiB by default)
//     over the configured connections, uses every core for the multi-core
//     decode window and writes up to 64 MiB to the incomplete directory.
//   - provider: the network probe alone. The same bandwidth and connections as
//     in the full run; no extra CPU and no disk.
//   - disk: the storage probe alone. At most 64 MiB written and synced in the
//     incomplete directory, then deleted; no network, little CPU.
//   - repair: no network. It writes a synthetic set of RepairBytes (1 GiB by
//     default) plus recovery data into a temporary directory under the
//     incomplete directory, damages 1 percent of its slices and repairs it
//     with half of the cores. It needs about 2.5 times RepairBytes free and
//     removes everything when it ends.
const (
	ModeFull     = "full"
	ModeProvider = "provider"
	ModeDisk     = "disk"
	ModeRepair   = "repair"
)

// ErrBadMode is returned for a mode that does not exist.
var ErrBadMode = errors.New("diagnose: unknown benchmark mode")

// ValidMode reports whether m is one of the modes.
func ValidMode(m string) bool {
	switch m {
	case ModeFull, ModeProvider, ModeDisk, ModeRepair:
		return true
	}
	return false
}

// defaultRepairBytes is the size of the synthetic repair set.
const defaultRepairBytes = 1 << 30

const (
	repairSlice  = 1 << 20 // slice size of the synthetic set
	repairFiles  = 4
	repairDamage = 1 // percent of slices damaged
)

// RepairMeasurement is the par2 repair of a synthetic set.
type RepairMeasurement struct {
	DataBytes    int64   `json:"data_bytes"`    // protected data
	BadSlices    int     `json:"bad_slices"`    // slices that were damaged
	Threads      int     `json:"threads"`       // goroutines the repair used
	Kernel       string  `json:"kernel"`        // GF(2^16) kernel
	VerifySec    float64 `json:"verify_sec"`    // finding the damage
	RepairSec    float64 `json:"repair_sec"`    // rebuilding it
	BytesPerSec  float64 `json:"bytes_per_sec"` // protected data per second of verify plus repair
	SetupSeconds float64 `json:"setup_sec"`     // building the set, not part of the figure
}

// cmpErr is the failure of a single-mode run: a cancelled context, or the
// reason the probe could not measure.
func cmpErr(ctx context.Context, reason string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return errors.New(reason)
}

func (r *Runner) runProvider(ctx context.Context, ids []string, from string) (Result, error) {
	o := r.o
	began := time.Now()
	var m Measurements
	fail := func(reason string) (Result, error) {
		m.Seconds = time.Since(began).Seconds()
		return Result{Measurements: m, Evidence: []Evidence{}}, cmpErr(ctx, reason)
	}
	if len(ids) == 0 && o.Articles != nil {
		var err error
		if ids, from, err = o.Articles(ctx); err != nil {
			return fail("no articles to fetch (" + err.Error() + ").")
		}
	}
	if len(ids) == 0 {
		return fail("there are no articles to fetch; submit a job or give an NZB.")
	}
	var srvs []dl.Server
	if o.Servers != nil {
		srvs = primaries(o.Servers())
	}
	if len(srvs) == 0 {
		return fail("no enabled server is available to probe.")
	}
	net, _, reason := r.probeNetwork(ctx, srvs, ids, from, o.Duration*45/100)
	m.Network = net
	if reason != "" {
		return fail(reason)
	}
	m.Seconds = time.Since(began).Seconds()
	return Result{Measurements: m, Evidence: []Evidence{}}, ctx.Err()
}

func (r *Runner) runDisk(ctx context.Context) (Result, error) {
	began := time.Now()
	sto, reason := r.probeStorage(ctx, r.o.Duration*30/100)
	m := Measurements{Storage: sto, Seconds: time.Since(began).Seconds()}
	if reason != "" {
		return Result{Measurements: m, Evidence: []Evidence{}}, cmpErr(ctx, reason)
	}
	return Result{Measurements: m, Evidence: []Evidence{}}, ctx.Err()
}

// runRepair builds a synthetic PAR2 set, damages it and times the repair. The
// set lives in a temporary directory under Dir and is always removed.
func (r *Runner) runRepair(ctx context.Context) (Result, error) {
	o := r.o
	began := time.Now()
	size := o.RepairBytes
	if size <= 0 {
		size = defaultRepairBytes
	}
	unit := int64(repairFiles * repairSlice)
	size = max(size/unit, 1) * unit
	var m Measurements
	fail := func(reason string) (Result, error) {
		m.Seconds = time.Since(began).Seconds()
		return Result{Measurements: m, Evidence: []Evidence{}}, cmpErr(ctx, reason)
	}
	if o.Dir == "" {
		return fail("no incomplete directory is configured to test.")
	}
	need := size * 5 / 2
	if free, err := storage.FreeSpace(o.Dir); err == nil && int64(free) < need { //nolint:gosec // free space fits int64
		return fail(fmt.Sprintf("the repair case needs about %s free in the incomplete directory.", storage.FormatBytes(uint64(need)))) //nolint:gosec // positive
	}
	work, err := os.MkdirTemp(o.Dir, ".gonzbd-diagnose-par2-")
	if err != nil {
		return fail("cannot create a temporary directory in the incomplete directory: " + err.Error())
	}
	defer func() { _ = os.RemoveAll(work) }()

	rm, err := buildAndRepair(ctx, work, size, max(1, o.Cores/2))
	m.Repair = rm
	if err != nil {
		if ctx.Err() != nil {
			return Result{}, fmt.Errorf("diagnose: cancelled: %w", ctx.Err())
		}
		return fail("the repair case failed: " + err.Error())
	}
	m.Seconds = time.Since(began).Seconds()
	return Result{Measurements: m, Evidence: []Evidence{}}, nil
}

func buildAndRepair(ctx context.Context, dir string, size int64, threads int) (*RepairMeasurement, error) {
	rm := &RepairMeasurement{DataBytes: size, Threads: threads}
	t0 := time.Now()
	gf := gf16.Best()
	rm.Kernel = gf.Name()
	slices := int(size / repairSlice)
	bad := max(1, slices*repairDamage/100)

	var seed [32]byte
	binary.LittleEndian.PutUint64(seed[:], uint64(size)) //nolint:gosec // positive
	rng := rand.NewChaCha8(seed)
	per := int(size / repairFiles)
	chunk := make([]byte, 4<<20)
	var paths []string
	for i := range repairFiles {
		p := filepath.Join(dir, fmt.Sprintf("diag%d.bin", i))
		f, err := os.OpenFile(p, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600) //nolint:gosec // under our own temp dir
		if err != nil {
			return rm, err
		}
		for left := per; left > 0; {
			n := min(left, len(chunk))
			_, _ = rng.Read(chunk[:n])
			if _, err := f.Write(chunk[:n]); err != nil {
				_ = f.Close()
				return rm, err
			}
			left -= n
		}
		if err := f.Close(); err != nil {
			return rm, err
		}
		paths = append(paths, p)
	}
	if err := ctx.Err(); err != nil {
		return rm, err
	}
	if err := par2.Create(par2.CreateOptions{
		Files: paths, SliceSize: repairSlice, RecoveryBlocks: bad + max(2, bad/4), Volumes: 2,
		OutDir: dir, BaseName: "diag",
	}, gf); err != nil {
		return rm, err
	}
	// Damage whole slices with noise, spread over the files.
	drng := rand.New(rand.NewPCG(11, 13)) //nolint:gosec // deterministic damage, not security
	perFile := per / repairSlice
	noise := make([]byte, repairSlice)
	for _, s := range drng.Perm(slices)[:bad] {
		_, _ = rng.Read(noise)
		f, err := os.OpenFile(paths[s/perFile], os.O_WRONLY, 0) //nolint:gosec // our own temp file
		if err != nil {
			return rm, err
		}
		_, werr := f.WriteAt(noise, int64(s%perFile)*repairSlice)
		if cerr := f.Close(); werr == nil {
			werr = cerr
		}
		if werr != nil {
			return rm, werr
		}
	}
	rm.BadSlices = bad
	rm.SetupSeconds = time.Since(t0).Seconds()
	if err := ctx.Err(); err != nil {
		return rm, err
	}

	t1 := time.Now()
	set, err := par2.ParseDir(dir)
	if err != nil {
		return rm, err
	}
	rep, err := par2.Verify(set, dir)
	if err != nil {
		return rm, err
	}
	rm.VerifySec = time.Since(t1).Seconds()
	if rep.BadBlocks() == 0 {
		return rm, errors.New("the damage was not detected")
	}
	t2 := time.Now()
	if err := par2.Repair(set, dir, rep, gf, par2.RepairOptions{Threads: min(threads, runtime.GOMAXPROCS(0))}); err != nil {
		return rm, err
	}
	rm.RepairSec = time.Since(t2).Seconds()
	if total := rm.VerifySec + rm.RepairSec; total > 0 {
		rm.BytesPerSec = float64(size) / total
	}
	again, err := par2.Verify(set, dir)
	if err != nil || again.BadBlocks() != 0 || !again.Complete {
		return rm, errors.New("the set was still damaged after the repair")
	}
	return rm, nil
}
