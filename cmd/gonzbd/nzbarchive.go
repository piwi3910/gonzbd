package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/piwi3910/gonzbd/internal/archive"
	"github.com/piwi3910/gonzbd/internal/stages"
	"github.com/piwi3910/gonzbd/internal/worker"
)

// extractArchiveWithWorker extracts an uploaded archive of NZBs in an extract
// worker (GONZBD-186), so the main process never parses untrusted archive
// data. The failure reasons of the worker come back as the archive package's
// errors.
func (a *app) extractNZBArchive(ctx context.Context, path, dest string, maxBytes int64, maxFiles int) ([]string, []archive.Rejection, error) {
	sup := a.sup
	if sup == nil {
		return nil, nil, errors.New("the extract worker is not running")
	}
	res, err := sup.Run(ctx, worker.Task{
		Kind:    "extract",
		Payload: stages.ExtractTask{Archive: path, Dest: dest, MaxBytes: maxBytes, MaxFiles: maxFiles, RefuseAbsolute: true},
	})
	if err != nil {
		return nil, nil, err
	}
	var out stages.ExtractOutcome
	if len(res.Outcome) > 0 {
		_ = json.Unmarshal(res.Outcome, &out)
	}
	if res.OK {
		return out.Files, out.Rejected, nil
	}
	switch out.Reason {
	case "password_required":
		return nil, nil, archive.ErrPasswordRequired
	case "wrong_password":
		return nil, nil, archive.ErrWrongPassword
	case "limit":
		return nil, nil, fmt.Errorf("%w: at most %d files and %d bytes", archive.ErrLimit, maxFiles, maxBytes)
	case "unsupported":
		return nil, nil, fmt.Errorf("%w: the archive uses an unsupported feature", archive.ErrUnsupported)
	case "corrupt":
		return nil, nil, archive.ErrCorrupt
	}
	return nil, nil, errors.New("the extract worker failed")
}
