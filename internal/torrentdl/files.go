package torrentdl

import (
	"context"
	"errors"
	"slices"

	"github.com/piwi3910/gonzbd/internal/job"
)

// The priorities of the files of a torrent (GONZBD-249). A file is skipped (not downloaded), or has a
// priority of low, normal or high, and the pieces of a file with a higher priority are fetched first. It
// can change while the torrent downloads.
//
// The files that are downloaded are one list, job.TorrentSource.Selected (what a file picker chose, what
// a qBittorrent client sets with priority 0): a skipped file is a file that is not in it. The priorities
// of the others are the second column; they say nothing about a skipped file. libraryPriority (run.go)
// says what each becomes in the library.

// FilePriority is the priority of a file.
type FilePriority string

// The priorities of a file.
const (
	PrioSkip   FilePriority = "skip"
	PrioLow    FilePriority = "low"
	PrioNormal FilePriority = "normal"
	PrioHigh   FilePriority = "high"
)

// Errors of a change of the files.
var (
	ErrFilesUnknown   = errors.New("torrentdl: the files of the torrent are not known yet")
	ErrNoSuchFile     = errors.New("torrentdl: the torrent has no such file")
	ErrNoSuchPriority = errors.New("torrentdl: no such priority")
	ErrAllSkipped     = errors.New("torrentdl: at least one file must be downloaded")
	ErrTooLate        = errors.New("torrentdl: the download is complete")
)

// PriorityOf returns the priority of the file with the index in a job's choice: skip when it is not in the
// selection (nil is every file), else the priority recorded for it, normal by default.
func PriorityOf(selected []int, prios map[int]string, index int) FilePriority {
	if selected != nil && !slices.Contains(selected, index) {
		return PrioSkip
	}
	switch prios[index] {
	case job.FilePrioLow:
		return PrioLow
	case job.FilePrioHigh:
		return PrioHigh
	}
	return PrioNormal
}

// applyFileChanges returns the selection and the priorities that come of the changes. A selection that
// was every file (nil) stays nil while no file is skipped.
func applyFileChanges(files []job.TorrentFileInfo, selected []int, prios map[int]string, changes map[int]FilePriority) ([]int, map[int]string, error) {
	if len(files) == 0 {
		return nil, nil, ErrFilesUnknown
	}
	have := map[int]bool{}
	for _, f := range files {
		have[f.Index] = true
	}
	sel := map[int]bool{}
	for _, f := range files {
		sel[f.Index] = selected == nil || slices.Contains(selected, f.Index)
	}
	out := map[int]string{}
	for i, p := range prios {
		if sel[i] {
			out[i] = p
		}
	}
	for i, p := range changes {
		if !have[i] {
			return nil, nil, ErrNoSuchFile
		}
		switch p {
		case PrioSkip:
			sel[i] = false
			delete(out, i)
		case PrioNormal:
			sel[i] = true
			delete(out, i)
		case PrioLow:
			sel[i], out[i] = true, job.FilePrioLow
		case PrioHigh:
			sel[i], out[i] = true, job.FilePrioHigh
		default:
			return nil, nil, ErrNoSuchPriority
		}
	}
	var list []int
	for _, f := range files {
		if sel[f.Index] {
			list = append(list, f.Index)
		}
	}
	switch {
	case len(list) == 0:
		return nil, nil, ErrAllSkipped
	case selected == nil && len(list) == len(files):
		list = nil
	}
	if len(out) == 0 {
		out = nil
	}
	return list, out, nil
}

// SetFilePriorities changes the priority of files of the torrent job id (the key is the index of the file
// in the torrent). The choice is recorded with the job and, when the torrent is downloading, applied to it
// at once: a skipped file stops counting and being fetched, a file with a higher priority is asked for
// first. Nothing changes when any of the changes is refused.
func (d *Downloader) SetFilePriorities(ctx context.Context, id string, changes map[int]FilePriority) error {
	for _, p := range changes {
		if p != PrioSkip && p != PrioLow && p != PrioNormal && p != PrioHigh {
			return ErrNoSuchPriority
		}
	}
	d.mu.Lock()
	r := d.live[id]
	d.mu.Unlock()
	if r != nil {
		return r.editFiles(ctx, changes)
	}
	src, err := d.o.Jobs.TorrentSource(ctx, id)
	if err != nil {
		return err
	}
	sel, prios, err := applyFileChanges(src.Files, src.Selected, src.Priorities, changes)
	if err != nil {
		return err
	}
	return d.o.Jobs.SetTorrentFiles(ctx, id, sel, prios)
}

// editFiles is SetFilePriorities for a torrent that downloads.
func (r *run) editFiles(ctx context.Context, changes map[int]FilePriority) error {
	r.editMu.Lock()
	defer r.editMu.Unlock()
	if r.closed {
		return ErrTooLate
	}
	src, err := r.d.o.Jobs.TorrentSource(ctx, r.req.JobID)
	if err != nil {
		return err
	}
	sel, prios, err := applyFileChanges(src.Files, src.Selected, src.Priorities, changes)
	if err != nil {
		return err
	}
	if err := r.d.o.Jobs.SetTorrentFiles(ctx, r.req.JobID, sel, prios); err != nil {
		return err
	}
	r.mu.Lock()
	known := r.info != nil
	r.mu.Unlock()
	if !known { // the set-up has not read the choice yet: it will
		return nil
	}
	set := map[int]bool{}
	for _, f := range src.Files {
		set[f.Index] = sel == nil || slices.Contains(sel, f.Index)
	}
	r.setPlan(set, prios)
	r.src.Selected, r.src.Priorities = sel, prios
	if err := r.d.o.Jobs.SetBytes(ctx, r.req.JobID, r.totalBytes()); err != nil && ctx.Err() == nil {
		r.d.log.Warn("torrentdl: recording the size", "job", r.req.JobID, "err", err)
	}
	return nil
}
