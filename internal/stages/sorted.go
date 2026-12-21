package stages

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/sorting"
	"github.com/piwi3910/gonzbd/internal/storage"
)

// publishSorted places the staged tree where the sorter that takes job j says (GONZBD-191),
// below destParent, the category's folder. ok is false when no sorter takes the job, and the
// caller publishes the tree as usual.
//
// A sorted folder is shared by the jobs that sort into it, so the files go in one by one and
// none overwrites another (a taken name gets a number). The files the job placed are written
// to jobs.output_files before the first one moves and output_path only when the last one is
// in place, so a crash in between leaves a job that publishes again with the same plan
// instead of a second set of numbered copies.
func (s *Set) publishSorted(ctx context.Context, j job.Job, stage, destParent string, opts storage.PublishOptions) (dest string, ok bool, err error) {
	if s.o.Sorting == nil {
		return "", false, nil
	}
	sel, name, err := s.o.Sorting.For(ctx, sorting.Job{Name: j.Name, Category: j.Category, ViaAPI: j.ViaAPI})
	if err != nil {
		return "", false, fmt.Errorf("reading the sorters: %w", err)
	}
	if sel == nil {
		return "", false, nil
	}
	r := sorting.Render(sel.Format, name)
	if len(r.Dir) == 0 && !r.RenameFiles {
		return "", false, nil
	}
	s.sortMu.Lock()
	defer s.sortMu.Unlock()

	files, err := stageFiles(stage)
	if err != nil {
		return "", false, err
	}
	destDir := filepath.Join(append([]string{destParent}, r.Dir...)...)
	moves, resume, err := s.sortedMoves(ctx, j.ID, stage, destDir, files, r, sel)
	if err != nil {
		return "", false, err
	}
	rec, err := json.Marshal(moves)
	if err != nil {
		return "", false, err
	}
	if err := s.o.Store.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE jobs SET output_files = ? WHERE id = ?`, string(rec), j.ID)
		return err
	}); err != nil {
		return "", false, err
	}
	if err := storage.PublishFiles(ctx, destParent, stage, destDir, moves, opts, resume); err != nil {
		return "", false, err
	}
	if err := s.o.Store.Tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `UPDATE jobs SET output_path = ? WHERE id = ?`, destDir, j.ID); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `DELETE FROM archives_unsynced WHERE job_id = ?`, j.ID)
		return err
	}); err != nil {
		return "", false, err
	}
	s.log.Info("sorted output published", "job", j.ID, "sorter", sel.Name, "output", destDir, "files", len(moves))
	return destDir, true, nil
}

// sortedMoves is the plan for the job: the one recorded by a run that stopped halfway when it
// still fits the tree, else a new one with every name checked against what the folder holds.
func (s *Set) sortedMoves(ctx context.Context, id, stage, destDir string, files []sorting.File, r sorting.Rendered, sel *sorting.Sorter) ([]storage.FileMove, bool, error) {
	var rec string
	if err := s.o.Store.Read().QueryRowContext(ctx, `SELECT output_files FROM jobs WHERE id = ?`, id).Scan(&rec); err != nil {
		return nil, false, err
	}
	var old []storage.FileMove
	if rec != "" && json.Unmarshal([]byte(rec), &old) == nil && len(old) > 0 && fitsTree(old, files) {
		for _, m := range old {
			if _, err := os.Lstat(filepath.Join(destDir, filepath.FromSlash(m.To))); err == nil {
				return old, true, nil
			}
		}
	}
	plan := r.Plan(files, sorting.PlanOptions{MinSize: sel.MinSize, Label: sel.MultipartLabel, IsSample: sampleLike})
	return sorting.Resolve(plan, func(rel string) bool {
		_, err := os.Lstat(filepath.Join(destDir, filepath.FromSlash(rel)))
		return err == nil || !errors.Is(err, fs.ErrNotExist)
	}), false, nil
}

// fitsTree says every file of an earlier plan is still in the staged tree.
func fitsTree(moves []storage.FileMove, files []sorting.File) bool {
	have := make(map[string]bool, len(files))
	for _, f := range files {
		have[f.Rel] = true
	}
	for _, m := range moves {
		if !have[m.From] {
			return false
		}
	}
	return len(moves) == len(files)
}

// stageFiles lists the regular files of the staged tree.
func stageFiles(stage string) ([]sorting.File, error) {
	var out []sorting.File
	err := filepath.WalkDir(stage, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("%w: %s", storage.ErrUnsupportedEntry, p)
		}
		fi, err := d.Info()
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(stage, p)
		if err != nil {
			return err
		}
		out = append(out, sorting.File{Rel: filepath.ToSlash(rel), Size: fi.Size()})
		return nil
	})
	return out, err
}
