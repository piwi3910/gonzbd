package intake

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Directories inside the watched folder where finished files are moved. They
// are never scanned.
const (
	ProcessedDir = ".processed"
	FailedDir    = ".failed"
)

// DefaultWatchInterval is how often the watched folder is scanned.
const DefaultWatchInterval = 5 * time.Second

// Submitter is what the watcher needs from the intake service.
type Submitter interface {
	Submit(ctx context.Context, sub Submission) ([]string, error)
}

// WatchOptions configure a Watcher.
type WatchOptions struct {
	Dir      string // the watched folder
	Submit   Submitter
	Interval time.Duration // default DefaultWatchInterval
	// MaxBytes caps one file; larger files are moved to .failed. Default 64 MiB.
	MaxBytes int64
	Logger   *slog.Logger
	// NoSubfolderCategory submits the files of sub-folders without a
	// category too (the folder name is then not read as one).
	NoSubfolderCategory bool
	// KeepFiles leaves every file where it is: nothing is moved to .processed or
	// .failed, and a rejected file is reported in Failures instead. It is how
	// "Import NZB folder" reads a folder that is not the watched one.
	KeepFiles bool
	// OnRefused, when set, is called when an archive of NZBs was taken but some
	// of its NZBs were refused as duplicates (GONZBD-186): the file and what
	// was refused. The archive is then moved to .processed with a
	// <name>.refused.txt beside it, or to .failed when nothing was taken.
	OnRefused func(file string, taken int, refused []Refusal)
	// NZBOnly takes only NZB files (also zipped or compressed), as the
	// watched folder did before GONZBD-291. "Import NZB folder" sets it.
	NZBOnly bool
	// OnRejected, when set, is called when a file was moved to .failed (or,
	// with KeepFiles, rejected) and when a link file was taken only in part:
	// the file and why. It is what puts the reason in the activity log.
	OnRejected func(file, reason string)
	// OnScan, when set, is called after every scan of Run with how many
	// files it submitted and how many it rejected.
	OnScan func(added, failed int)
}

// Watcher turns files dropped into a folder into jobs.
//
// A file directly in the folder is submitted without a category; a file in a
// sub-folder <dir>/<category>/ is submitted in that category. After a
// submission the file is moved to <dir>/.processed/; a file that could not
// be submitted (not an NZB, a duplicate, too large) is moved to
// <dir>/.failed/ with a <name>.reason.txt beside it. Files are never deleted.
//
// The folder is polled. A file is picked up only when its size and
// modification time were identical in two consecutive scans, so a file that
// is still being copied in is left alone.
type Watcher struct {
	o   WatchOptions
	log *slog.Logger

	seen map[string]fileSig // candidates waiting to become stable
	done map[string]fileSig // handled files that could not be moved aside

	// scanMu serialises scans (the timer's and a manual one); added and
	// failed count what the running scan submitted and rejected.
	scanMu        sync.Mutex
	added, failed int

	failures []ImportFailure // rejected files of a KeepFiles watcher
}

type fileSig struct {
	size  int64
	mtime time.Time
	scans int
}

// NewWatcher returns a Watcher.
func NewWatcher(o WatchOptions) *Watcher {
	if o.Interval <= 0 {
		o.Interval = DefaultWatchInterval
	}
	if o.MaxBytes <= 0 {
		o.MaxBytes = defaultMaxNZB
	}
	if o.Logger == nil {
		o.Logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	return &Watcher{o: o, log: o.Logger, seen: map[string]fileSig{}, done: map[string]fileSig{}}
}

// Run scans the folder every Interval until ctx ends.
func (w *Watcher) Run(ctx context.Context) error {
	t := time.NewTicker(w.o.Interval)
	defer t.Stop()
	for {
		if added, failed, err := w.ScanCounted(ctx); err != nil && ctx.Err() == nil {
			w.log.Warn("scanning the watched folder", "dir", w.o.Dir, "err", err)
		} else if w.o.OnScan != nil && err == nil {
			w.o.OnScan(added, failed)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		}
	}
}

// watchKindOf says which kind of file the watched folder takes name for, wkNone
// for a file it leaves alone.
func watchKindOf(name string) watchKind {
	if strings.HasPrefix(name, ".") || strings.HasSuffix(name, "~") {
		return wkNone
	}
	switch strings.ToLower(filepath.Ext(name)) {
	case ".nzb", ".gz", ".bz2", ".zip", ".7z", ".rar":
		return wkNZB
	case ".torrent":
		return wkTorrent
	case ".magnet":
		return wkMagnet
	case ".metalink", ".meta4":
		return wkMetalink
	case ".url":
		return wkShortcut
	case ".txt":
		return wkLinkList
	}
	return wkNone
}

// takes reports whether this watcher takes the file called name.
func (w *Watcher) takes(name string) bool {
	k := watchKindOf(name)
	return k == wkNZB || (k != wkNone && !w.o.NZBOnly)
}

type candidate struct{ path, category string }

// ScanCounted is Scan that also reports how many files it submitted and how
// many it rejected. Scans of one Watcher run one at a time.
func (w *Watcher) ScanCounted(ctx context.Context) (added, failed int, err error) {
	w.scanMu.Lock()
	defer w.scanMu.Unlock()
	w.added, w.failed = 0, 0
	err = w.Scan(ctx)
	return w.added, w.failed, err
}

// ScanStable runs two scans gap apart while holding the scan lock, so a file
// that was stable across them is submitted by this call and not by the
// periodic loop in between; it reports what both passes submitted.
func (w *Watcher) ScanStable(ctx context.Context, gap time.Duration) (added, failed int, err error) {
	w.scanMu.Lock()
	defer w.scanMu.Unlock()
	for i := range 2 {
		if i > 0 {
			select {
			case <-time.After(gap):
			case <-ctx.Done():
				return added, failed, ctx.Err()
			}
		}
		w.added, w.failed = 0, 0
		if err := w.Scan(ctx); err != nil {
			return added, failed, err
		}
		added += w.added
		failed += w.failed
	}
	return added, failed, nil
}

func (w *Watcher) list() ([]candidate, error) {
	var out []candidate
	entries, err := os.ReadDir(w.o.Dir)
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		switch {
		case e.Type().IsRegular() && w.takes(e.Name()):
			out = append(out, candidate{filepath.Join(w.o.Dir, e.Name()), ""})
		case e.IsDir() && !strings.HasPrefix(e.Name(), ".") && len(e.Name()) <= 100:
			sub, err := os.ReadDir(filepath.Join(w.o.Dir, e.Name()))
			if err != nil {
				w.log.Warn("reading a watched sub-folder", "dir", e.Name(), "err", err)
				continue
			}
			for _, f := range sub {
				if f.Type().IsRegular() && w.takes(f.Name()) {
					cat := e.Name()
					if w.o.NoSubfolderCategory {
						cat = ""
					}
					out = append(out, candidate{filepath.Join(w.o.Dir, e.Name(), f.Name()), cat})
				}
			}
		}
	}
	return out, nil
}

// Scan runs one scan: it submits every file that has been stable for two
// scans and moves it aside.
func (w *Watcher) Scan(ctx context.Context) error {
	cands, err := w.list()
	if err != nil {
		return err
	}
	live := make(map[string]bool, len(cands))
	for _, c := range cands {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		live[c.path] = true
		fi, err := os.Stat(c.path)
		if err != nil {
			delete(w.seen, c.path)
			continue
		}
		cur := fileSig{size: fi.Size(), mtime: fi.ModTime(), scans: 1}
		if d, ok := w.done[c.path]; ok && d.size == cur.size && d.mtime.Equal(cur.mtime) {
			continue // submitted already; moving it aside failed
		}
		prev, ok := w.seen[c.path]
		if ok && prev.size == cur.size && prev.mtime.Equal(cur.mtime) {
			cur.scans = prev.scans + 1
		}
		w.seen[c.path] = cur
		if cur.scans < 2 || cur.size == 0 {
			continue
		}
		delete(w.seen, c.path)
		w.handle(ctx, c, cur)
	}
	for p := range w.seen {
		if !live[p] {
			delete(w.seen, p)
		}
	}
	for p := range w.done {
		if !live[p] {
			delete(w.done, p)
		}
	}
	return nil
}

func (w *Watcher) handle(ctx context.Context, c candidate, sig fileSig) {
	name := filepath.Base(c.path)
	raw, err := readCapped(c.path, w.o.MaxBytes)
	if err == nil && watchKindOf(name) != wkNZB {
		w.handleOther(ctx, c, sig, raw)
		return
	}
	if err == nil {
		var ids []string
		var refused []Refusal
		if rep, ok := w.o.Submit.(interface {
			SubmitReport(context.Context, []Submission) (BatchResult, error)
		}); ok {
			var res BatchResult
			res, err = rep.SubmitReport(ctx, []Submission{{NZB: raw, Filename: name, Category: c.category}})
			for _, j := range res.Jobs {
				if j.ID != "" {
					ids = append(ids, j.ID)
				}
			}
			refused = res.Refused
			if err == nil && len(ids) == 0 && len(refused) > 0 {
				err = errors.New("every NZB of the archive was refused: " + refusalList(refused))
			}
		} else {
			ids, err = w.o.Submit.Submit(ctx, Submission{NZB: raw, Filename: name, Category: c.category})
		}
		if err == nil {
			w.added++
			w.log.Info("watched file submitted", "file", name, "category", c.category, "jobs", ids)
			if len(refused) > 0 {
				w.log.Warn("watched archive: NZBs refused as duplicates", "file", name, "refused", len(refused), "taken", len(ids))
				if w.o.OnRefused != nil {
					w.o.OnRefused(name, len(ids), refused)
				}
			}
			if w.o.KeepFiles {
				w.done[c.path] = sig
				return
			}
			note := ""
			if len(refused) > 0 {
				note = refusalList(refused)
			}
			if merr := moveAsideNote(w.o.Dir, ProcessedDir, c.path, "", note); merr != nil {
				// Remember it, or the next scan would submit it again.
				w.done[c.path] = sig
				w.log.Error("moving a submitted file aside", "file", c.path, "err", merr)
			}
			return
		}
	}
	if ctx.Err() != nil || errors.Is(err, ErrShuttingDown) {
		return // shutting down: leave the file for the next start
	}
	reason := err.Error()
	var dup *ErrDuplicate
	if errors.As(err, &dup) {
		reason = "duplicate of job " + dup.ExistingID + " (" + dup.ExistingName + ")"
	}
	w.reject(c, sig, reason)
}

// reject records a file that could not be taken: it is moved to .failed with
// the reason beside it (or, with KeepFiles, listed in the failures).
func (w *Watcher) reject(c candidate, sig fileSig, reason string) {
	name := filepath.Base(c.path)
	w.failed++
	w.log.Warn("watched file rejected", "file", name, "reason", reason)
	if w.o.OnRejected != nil {
		w.o.OnRejected(name, reason)
	}
	if w.o.KeepFiles {
		w.done[c.path] = sig
		if len(w.failures) < maxImportFailures {
			w.failures = append(w.failures, ImportFailure{File: name, Reason: reason})
		}
		return
	}
	if merr := moveAside(w.o.Dir, FailedDir, c.path, reason); merr != nil {
		w.done[c.path] = sig
		w.log.Error("moving a rejected file aside", "file", c.path, "err", merr)
	}
}

func readCapped(path string, max int64) ([]byte, error) {
	f, err := os.Open(path) //nolint:gosec // a file of the operator's watched folder
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	b, err := io.ReadAll(io.LimitReader(f, max+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > max {
		return nil, fmt.Errorf("the file is larger than the %d byte limit", max)
	}
	return b, nil
}

// moveAside renames path into root/<dir>/, choosing a free name, and writes
// reason next to it when it is not empty.
func moveAside(root, dir, path, reason string) error {
	return moveAsideNote(root, dir, path, reason, "")
}

// refusalList says which NZBs of an archive were refused and why, one line each.
func refusalList(refused []Refusal) string {
	var sb strings.Builder
	for i, r := range refused {
		if i > 0 {
			sb.WriteString("; ")
		}
		sb.WriteString(r.Filename + ": " + r.Reason)
	}
	return sb.String()
}

// moveAsideNote is moveAside that also writes note to <name>.refused.txt.
func moveAsideNote(root, dir, path, reason, note string) error {
	dest := filepath.Join(root, dir)
	if err := os.MkdirAll(dest, 0o750); err != nil {
		return err
	}
	base := filepath.Base(path)
	target := filepath.Join(dest, base)
	for i := 2; ; i++ {
		if _, err := os.Lstat(target); os.IsNotExist(err) {
			break
		}
		target = filepath.Join(dest, base+"."+strconv.Itoa(i))
	}
	if err := os.Rename(path, target); err != nil {
		return err
	}
	if note != "" {
		if err := os.WriteFile(target+".refused.txt", []byte(strings.ReplaceAll(note, "; ", "\n")+"\n"), 0o600); err != nil {
			return err
		}
	}
	if reason != "" {
		if err := os.WriteFile(target+".reason.txt", []byte(reason+"\n"), 0o600); err != nil {
			return err
		}
	}
	return nil
}
