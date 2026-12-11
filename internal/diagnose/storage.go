package diagnose

import (
	"context"
	"fmt"
	"math/rand/v2"
	"os"
	"time"
)

// Storage creates the temporary file the storage probe writes. It is an
// injection point so a test can model slow storage.
type Storage interface {
	Create(dir string) (StorageFile, error)
}

// StorageFile is a temporary file owned by the probe.
type StorageFile interface {
	Write(p []byte) (int, error)
	Sync() error
	Close() error
	// Remove deletes the file; it is called exactly once, last.
	Remove() error
}

type osStorage struct{}

func (osStorage) Create(dir string) (StorageFile, error) {
	f, err := os.CreateTemp(dir, ".gonzbd-diagnose-*")
	if err != nil {
		return nil, err
	}
	return osFile{f}, nil
}

type osFile struct{ *os.File }

func (f osFile) Remove() error { return os.Remove(f.Name()) }

// syncEvery is how many blocks are written between syncs, which approximates
// the engine's bounded checkpoint interval rather than a sync per block.
const syncEvery = 8

// probeStorage writes sequential blocks to a temporary file in the incomplete
// dir, syncing periodically, until the time or byte bound. The file is always
// removed.
func (r *Runner) probeStorage(ctx context.Context, dur time.Duration) (*StorageMeasurement, string) {
	o := r.o
	sm := &StorageMeasurement{Dir: o.Dir}
	if o.Dir == "" {
		return sm, "no incomplete directory is configured to test."
	}
	f, err := o.Storage.Create(o.Dir)
	if err != nil {
		return sm, "cannot create a temporary file in the incomplete directory: " + err.Error()
	}
	defer func() { _ = f.Remove() }()
	defer func() { _ = f.Close() }()

	block := make([]byte, o.StorageBlock)
	rng := rand.New(rand.NewPCG(3, 5)) //nolint:gosec // incompressible filler, not security
	for i := range block {
		block[i] = byte(rng.Uint32()) //nolint:gosec // low byte of random data
	}
	budget := min(o.MaxBytes/2, 64<<20)
	pctx, cancel := context.WithTimeout(ctx, dur)
	defer cancel()
	var log eventLog
	var syncs []time.Duration
	start := time.Now()
	var written int64
	var werr error
	for i := 1; pctx.Err() == nil && written < budget; i++ {
		if _, werr = f.Write(block); werr != nil {
			break
		}
		written += int64(len(block))
		if i%syncEvery == 0 {
			t0 := time.Now()
			if werr = f.Sync(); werr != nil {
				break
			}
			syncs = append(syncs, time.Since(t0))
		}
		log.add(time.Now(), int64(len(block)))
	}
	if werr == nil {
		t0 := time.Now()
		if werr = f.Sync(); werr == nil {
			syncs = append(syncs, time.Since(t0))
			log.add(time.Now(), 0)
		}
	}
	end := time.Now()
	sm.Bytes = written
	if werr != nil {
		return sm, "the storage probe failed while writing: " + werr.Error()
	}
	sm.SyncP50Ms, sm.SyncP95Ms = ms(percentile(syncs, 0.5)), ms(percentile(syncs, 0.95))
	capped := written >= budget
	var bins int
	if capped {
		bins = min(max(o.MinSamples*2, 10), log.len()-1)
	} else {
		bins = binsFor(end.Sub(start), o.SampleInterval)
	}
	if log.len() < o.MinArticles || bins < o.MinSamples {
		return sm, fmt.Sprintf("the storage probe produced too few samples (%d writes in %s; at least %d writes and %d sample windows are needed).",
			log.len(), end.Sub(start).Round(time.Millisecond), o.MinArticles, o.MinSamples)
	}
	sm.BytesPerSec = estimate(log.rates(start, end, bins))
	return sm, ""
}
