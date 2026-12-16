package stages

import (
	"context"
	"crypto/md5" //nolint:gosec // PAR2 identifies files by MD5; this is not a security use
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/piwi3910/gonzbd/internal/gf16"
	"github.com/piwi3910/gonzbd/internal/par2"
	"github.com/piwi3910/gonzbd/internal/worker"
)

// RepairTask is the payload of a repair worker task: verify the PAR2 set found
// in Dir and, unless VerifyOnly, repair it in place.
type RepairTask struct {
	Dir        string       `json:"dir"`
	VerifyOnly bool         `json:"verify_only,omitempty"`
	Report     *par2.Report `json:"report,omitempty"` // a VerifyOnly result to repair from, skipping a second read
	// Hint is what the download's inline verification decided per slice: the
	// verify then reads only the slices it could not decide (par2.VerifyHint).
	Hint *par2.InlineReport `json:"hint,omitempty"`
}

// RepairOutcome is what a repair worker reports back.
type RepairOutcome struct {
	Complete  bool              `json:"complete"`              // every file intact (possibly under another name)
	Bad       int               `json:"bad"`                   // damaged plus missing blocks
	Available int               `json:"available"`             // recovery blocks the set holds
	Total     int               `json:"total"`                 // input blocks in the set
	Renames   map[string]string `json:"renames,omitempty"`     // on-disk name -> original name
	Repaired  bool              `json:"repaired,omitempty"`    // the worker rebuilt files
	Report    *par2.Report      `json:"report,omitempty"`      // set for VerifyOnly
	Reason    string            `json:"reason,omitempty"`      // "not_enough_recovery", "bad_par2" or ""
	GF16      string            `json:"gf16_kernel,omitempty"` // kernel used for the repair
}

func init() { worker.Register("repair", repairHandler) }

// The repair working buffers hold one chunk of every block to rebuild, so they grow with the
// damage. repairMemory bounds them (a 512 MiB release with 4% damaged blocks needs about 20
// MiB at once; the old 256 MiB bound never bit and that is what the worker held). A smaller
// chunk means more passes over the intact data, each pass costing the same reads in smaller
// pieces: measured 3% slower at 128 KiB chunks, 13% at 64 KiB, so repairMinChunk keeps the
// chunk from shrinking below 128 KiB however many blocks are damaged, and the limit grows
// with them instead.
const (
	repairMemory   = 16 << 20
	repairMinChunk = 128 << 10
)

// repairLimit is the working memory limit for rebuilding bad blocks.
func repairLimit(bad int) int64 {
	return max(repairMemory, int64(bad+3)*repairMinChunk)
}

func repairHandler(ctx context.Context, raw json.RawMessage, emit worker.Emitter) (any, error) {
	var t RepairTask
	if err := json.Unmarshal(raw, &t); err != nil {
		return nil, fmt.Errorf("repair: bad task: %w", err)
	}
	if t.Dir == "" {
		return nil, errors.New("repair: task needs a directory")
	}
	t0 := time.Now()
	set, err := par2.ParseDir(t.Dir)
	if err != nil {
		return RepairOutcome{Reason: "bad_par2"}, fmt.Errorf("the PAR2 files cannot be used: %w", err)
	}
	emit.Log(fmt.Sprintf("parsed the PAR2 files: %d ms", time.Since(t0).Milliseconds()))
	out := RepairOutcome{Available: len(set.Recovery), Total: set.BlockCount()}
	rep := t.Report
	if rep == nil {
		if t.Hint != nil {
			emit.Log(fmt.Sprintf("completing the inline verification of %d blocks in %d files", out.Total, len(set.RecoveryFiles())))
		} else {
			emit.Log(fmt.Sprintf("verifying %d blocks in %d files", out.Total, len(set.RecoveryFiles())))
		}
		// A repair that has to verify first spends the first half of its
		// progress on it; a verify-only task has the whole range.
		hi := int64(ProgressUnits)
		if !t.VerifyOnly {
			hi /= 2
		}
		t0 = time.Now()
		if rep, err = par2.VerifyHint(set, t.Dir, t.Hint, scaled(emit, 0, hi)); err != nil {
			return out, fmt.Errorf("verification failed: %w", err)
		}
		emit.Log(fmt.Sprintf("verified: %d ms", time.Since(t0).Milliseconds()))
	}
	out.Complete, out.Bad, out.Renames = rep.Complete, rep.BadBlocks(), rep.Renames
	emit.Log(fmt.Sprintf("%d blocks good, %d damaged, %d missing, %d recovery blocks available, %d renamed files",
		rep.Good, rep.Damaged, rep.Missing, out.Available, len(rep.Renames)))
	if t.VerifyOnly {
		out.Report = rep
		return out, nil
	}
	if rep.Complete && len(rep.Renames) == 0 {
		return out, nil
	}
	if !par2.Recoverable(out.Bad, out.Available) {
		out.Reason = "not_enough_recovery"
		return out, notEnough(out.Bad, out.Available)
	}
	k := gf16.Best()
	out.GF16 = k.Name()
	lo := int64(0)
	if t.Report == nil {
		lo = ProgressUnits / 2
	}
	if err := par2.Repair(set, t.Dir, rep, k, par2.RepairOptions{
		MemoryLimit: repairLimit(out.Bad), Progress: scaled(emit, lo, ProgressUnits),
		Phase: func(name string, d time.Duration) { emit.Log(fmt.Sprintf("repair %s: %d ms", name, d.Milliseconds())) },
	}); err != nil {
		if errors.Is(err, par2.ErrNotEnoughRecovery) {
			out.Reason = "not_enough_recovery"
			return out, notEnough(out.Bad, out.Available)
		}
		return out, fmt.Errorf("repair failed: %w", err)
	}
	out.Repaired = out.Bad > 0
	emit.Progress(ProgressUnits, ProgressUnits, fmt.Sprintf("repaired %d blocks", out.Bad))
	return out, nil
}

// ProgressUnits is the total of the progress a repair worker reports: its
// done count is the share of the task finished, in thousandths.
const ProgressUnits = 1000

// scaled maps a phase's done/total onto [lo, hi] of ProgressUnits.
func scaled(emit worker.Emitter, lo, hi int64) func(done, total int64) {
	return func(done, total int64) {
		if total > 0 {
			emit.Progress(lo+(hi-lo)*done/total, ProgressUnits, "")
		}
	}
}

func notEnough(bad, available int) error {
	return fmt.Errorf("%d blocks are damaged or missing but only %d recovery blocks are available", bad, available)
}

// RestoreNames gives files their original names from the PAR2 metadata when a
// job needs no repair: a file is matched by length and the MD5 of its first
// 16 KiB, which reads 16 KiB per file instead of the whole file. It returns
// the number of files renamed. An ambiguous match is left alone.
func RestoreNames(dir string) (int, error) {
	set, err := par2.ParseDir(dir)
	if err != nil {
		return 0, err
	}
	ents, err := os.ReadDir(dir)
	if err != nil {
		return 0, err
	}
	have := map[string]bool{}
	for _, e := range ents {
		have[e.Name()] = true
	}
	n := 0
	for _, f := range set.RecoveryFiles() {
		if have[f.Name] || f.Name != filepath.Base(f.Name) {
			continue
		}
		var match string
		for _, e := range ents {
			if !e.Type().IsRegular() || claimed(set, e.Name()) {
				continue
			}
			info, err := e.Info()
			if err != nil || info.Size() != f.Length {
				continue
			}
			sum, err := head16k(filepath.Join(dir, e.Name()))
			if err != nil || sum != f.MD5_16k {
				continue
			}
			if match != "" {
				match = ""
				break
			}
			match = e.Name()
		}
		if match == "" {
			continue
		}
		if err := os.Rename(filepath.Join(dir, match), filepath.Join(dir, f.Name)); err != nil {
			return n, err
		}
		have[f.Name] = true
		delete(have, match)
		n++
	}
	return n, nil
}

// claimed reports whether name is the expected name of a set file.
func claimed(set *par2.Set, name string) bool {
	for _, f := range set.Files {
		if f.Name == name {
			return true
		}
	}
	return false
}

func head16k(path string) ([16]byte, error) {
	var sum [16]byte
	f, err := os.Open(path) //nolint:gosec // a file of the job directory
	if err != nil {
		return sum, err
	}
	defer func() { _ = f.Close() }()
	h := md5.New() //nolint:gosec // see import
	if _, err := io.Copy(h, io.LimitReader(f, 16<<10)); err != nil {
		return sum, err
	}
	copy(sum[:], h.Sum(nil))
	return sum, nil
}
