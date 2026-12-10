package engine

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/piwi3910/gonzbd/internal/job"
)

// safeName reduces s to one path element that is safe to create under
// CompleteDir; fallback is used when nothing usable remains.
func safeName(s, fallback string) string {
	s = strings.Map(func(r rune) rune {
		switch {
		case r < 0x20 || r == 0x7f, r == '/', r == '\\', r == ':', r == '*', r == '?', r == '"', r == '<', r == '>', r == '|':
			return '_'
		}
		return r
	}, s)
	s = strings.Trim(strings.TrimSpace(s), ".")
	s = strings.TrimSpace(s)
	if len(s) > 200 {
		s = strings.ToValidUTF8(s[:200], "")
	}
	if s == "" {
		return fallback
	}
	return s
}

// freePath returns dir/name, or dir/name (2), (3)... if that exists.
func freePath(dir, name string) (string, error) {
	for i := 1; ; i++ {
		p := filepath.Join(dir, name)
		if i > 1 {
			p = filepath.Join(dir, fmt.Sprintf("%s (%d)", name, i))
		}
		if _, err := os.Lstat(p); errors.Is(err, os.ErrNotExist) {
			return p, nil
		} else if err != nil {
			return "", err
		}
		if i > 10000 {
			return "", errors.New("no free output name")
		}
	}
}

// publish moves a downloaded job into CompleteDir (M1: no post-processing).
// The destination is recorded before the rename, so startup reconciliation
// can tell a finished rename from one that never ran. The rename must stay
// on one filesystem; across filesystems it fails and the job fails with that
// explanation, leaving its data in IncompleteDir (staged publishing is M2).
func (e *Engine) publish(ctx context.Context, j job.Job) error {
	if err := e.o.Jobs.Transition(ctx, j.ID, job.Finalizing, ""); err != nil {
		return err
	}
	if err := os.MkdirAll(e.o.CompleteDir, 0o755); err != nil { //nolint:gosec // output must be readable by other tools
		return err
	}
	dest, err := freePath(e.o.CompleteDir, safeName(j.Name, j.ID))
	if err != nil {
		return err
	}
	err = e.o.Store.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE jobs SET output_path = ? WHERE id = ?`, dest, j.ID)
		return err
	})
	if err != nil {
		return err
	}
	if err := os.Rename(filepath.Join(e.o.IncompleteDir, j.ID), dest); err != nil {
		return err
	}
	if err := e.deleteCheckpoints(ctx, j.ID); err != nil {
		e.log.Warn("engine: deleting checkpoints", "job", j.ID, "err", err)
	}
	return e.o.Jobs.Transition(ctx, j.ID, job.Completed, "")
}
