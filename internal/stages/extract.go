// Package stages holds the post-processing stage bodies that run inside
// gonzbd worker subprocesses (`gonzbd extract`, `gonzbd repair`). Importing it
// registers the worker handlers; the main process never runs them itself.
package stages

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/piwi3910/gonzbd/internal/archive"
	"github.com/piwi3910/gonzbd/internal/worker"
)

// ExtractTask is the payload of an extract worker task.
type ExtractTask struct {
	Archive  string `json:"archive"`  // first volume of the archive
	Dest     string `json:"dest"`     // empty staging directory owned by the job
	Password string `json:"password"` // never logged
	// Direct marks a direct-unpack task (GONZBD-ADR-4): volumes that have not
	// been downloaded yet are requested from the parent over the worker
	// protocol instead of being looked up on disk.
	Direct bool `json:"direct,omitempty"`
	// Volumes names the volumes of a multi-volume 7z or ZIP set in reading
	// order, the one with the index last. With Direct it makes the worker
	// read the archive while the volumes are still arriving.
	Volumes []string `json:"volumes,omitempty"`
	// Size is the combined size of the archive's volumes in bytes, the total
	// of the progress the worker reports. Zero reports none for a RAR.
	Size int64 `json:"size,omitempty"`
	// MaxBytes and MaxFiles bound what is extracted (zero: no bound); an NZB
	// archive of the intake uses them.
	MaxBytes int64 `json:"max_bytes,omitempty"`
	MaxFiles int   `json:"max_files,omitempty"`
	// RefuseAbsolute rejects entries with an absolute name.
	RefuseAbsolute bool `json:"refuse_absolute,omitempty"`
}

// ExtractOutcome is what an extract worker reports back.
type ExtractOutcome struct {
	Files    []string            `json:"files"`
	Rejected []archive.Rejection `json:"rejected,omitempty"`
	Bytes    int64               `json:"bytes"`
	// Synced are the files the worker fsynced and the stamp of each (paths
	// relative to the task's Dest), so publishing does not fsync them again.
	Synced []archive.Synced `json:"synced,omitempty"`
	// Reason classifies a failure for the main process: "wrong_password",
	// "password_required", "corrupt", "missing_volume", "unsupported" or "".
	Reason string `json:"reason,omitempty"`
}

func init() { worker.Register("extract", extractHandler) }

func extractHandler(ctx context.Context, raw json.RawMessage, emit worker.Emitter) (any, error) {
	var t ExtractTask
	if err := json.Unmarshal(raw, &t); err != nil {
		return nil, fmt.Errorf("extract: bad task: %w", err)
	}
	if t.Archive == "" || t.Dest == "" {
		return nil, errors.New("extract: task needs archive and dest")
	}
	var next func(string) (string, error)
	if t.Direct {
		nd, ok := emit.(worker.Needer)
		if !ok {
			return nil, errors.New("extract: direct unpack needs a worker that can request volumes")
		}
		next = func(name string) (string, error) { return nd.Need(ctx, name) }
	}
	res, err := archive.Extract(ctx, t.Archive, archive.Options{
		Dest:       t.Dest,
		Password:   t.Password,
		NextVolume: next,
		Volumes:    t.Volumes,
		TotalHint:  t.Size,
		MaxBytes:   t.MaxBytes,
		MaxFiles:   t.MaxFiles,

		RefuseAbsolute: t.RefuseAbsolute,
		OnProgress:     func(done, total int64) { emit.Progress(done, total, "") },
		OnEntry: func(ev archive.EntryEvent) {
			if ev.Kind != archive.EventExtracted {
				emit.Log(fmt.Sprintf("%v: %s: %s", ev.Kind, ev.Name, ev.Reason))
			}
		},
	})
	out := ExtractOutcome{Files: res.Files, Rejected: res.Rejected, Bytes: res.Bytes, Reason: reason(err)}
	if err != nil {
		return out, err
	}
	out.Synced = res.Synced
	emit.Progress(res.Bytes, res.Bytes, fmt.Sprintf("extracted %d files", len(res.Files)))
	return out, nil
}

func reason(err error) string {
	switch {
	case err == nil:
		return ""
	case errors.Is(err, archive.ErrWrongPassword):
		return "wrong_password"
	case errors.Is(err, archive.ErrPasswordRequired):
		return "password_required"
	case errors.Is(err, archive.ErrMissingVolume):
		return "missing_volume"
	case errors.Is(err, archive.ErrUnsupported):
		return "unsupported"
	case errors.Is(err, archive.ErrLimit):
		return "limit"
	case errors.Is(err, archive.ErrCorrupt):
		return "corrupt"
	}
	return "error"
}
