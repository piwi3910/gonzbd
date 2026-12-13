package api

import (
	"context"
	"os"
	"path/filepath"

	"github.com/piwi3910/gonzbd/internal/job"
)

// maxKeptEntries bounds how many directory entries one history row inspects.
const maxKeptEntries = 2000

// keptDTO is what a failed job left in its incomplete folder: the files a
// retry reuses (GONZBD-158).
type keptDTO struct {
	Dir   string `json:"dir"`
	Files int    `json:"files"`
	Bytes int64  `json:"bytes"`
	// Truncated says the folder holds more entries than were counted.
	Truncated bool `json:"truncated,omitempty"`
}

// keptFiles inspects the incomplete folder of a failed job; nil when the job
// has none or it is empty. It reads one directory, never follows links and
// stops after maxKeptEntries entries.
func (a *API) keptFiles(j job.Job) *keptDTO {
	if j.State != job.Failed {
		return nil
	}
	dir := ""
	if inc := a.storageDir("incomplete"); inc != "" {
		dir = filepath.Join(inc, j.ID)
	}
	if a.folders != nil {
		if p, err := a.folders.JobDir(j.ID); err == nil {
			dir = p
		}
	}
	if dir == "" {
		return nil
	}
	f, err := os.Open(dir) //nolint:gosec // dir is the job's own folder below the incomplete root
	if err != nil {
		return nil
	}
	defer func() { _ = f.Close() }()
	ents, err := f.ReadDir(maxKeptEntries + 1)
	if err != nil || len(ents) == 0 {
		return nil
	}
	k := &keptDTO{Dir: dir}
	if len(ents) > maxKeptEntries {
		k.Truncated, ents = true, ents[:maxKeptEntries]
	}
	for _, e := range ents {
		if !e.Type().IsRegular() {
			continue
		}
		if info, err := e.Info(); err == nil {
			k.Files++
			k.Bytes += info.Size()
		}
	}
	if k.Files == 0 {
		return nil
	}
	return k
}

// fillKept adds the kept files to the failed rows of a history page.
func (a *API) fillKept(_ context.Context, js []job.Job, rows []historyJobDTO) {
	for i, j := range js {
		if j.State == job.Failed {
			rows[i].Kept = a.keptFiles(j)
		}
	}
}
