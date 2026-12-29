package stages

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/piwi3910/gonzo/internal/archive"
	"github.com/piwi3910/gonzo/internal/categories"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/postproc"
	"github.com/piwi3910/gonzo/internal/storage"
)

// Finalize assembles the job's output, records where it will appear and
// publishes it. Pass it as postproc.Options.Finalize.
//
// Output tree:
//   - extraction ran (the job has an _unpacked directory): everything in
//     _unpacked, plus the job's other files that are neither archive volumes
//     nor PAR2 files (nfo, sfv, samples);
//   - otherwise: every file except PAR2 files.
//
// With CleanupArchives false, archives and PAR2 files are published as well,
// next to the rest. The tree is built in a staging directory inside the job
// directory out of hard links (a copy where linking fails), so the job's
// files stay untouched until publication succeeded; only then are the job
// directory, with its archives and PAR2 files, and the download checkpoints
// removed. A failure at any point leaves every file in place for a re-run.
func (s *Set) Finalize(ctx context.Context, j job.Job) error {
	s.dropHint(j.ID)
	src, err := s.jobDir(j.ID)
	if err != nil {
		return err
	}
	if fi, err := os.Stat(src); err != nil || !fi.IsDir() {
		// A run that published the output and then could not record the
		// completion (the database was busy) comes back here: the job
		// directory is gone because the output exists, so all that is left
		// is for the pipeline to complete the job.
		if out, oerr := s.o.Jobs.OutputPath(ctx, j.ID); oerr == nil && out != "" {
			if _, serr := os.Stat(out); serr == nil {
				s.log.Info("output was already published", "job", j.ID, "output", out)
				return nil
			}
		}
		return fmt.Errorf("the job's downloaded files are gone (%s)", src)
	}
	stage := filepath.Join(src, StagingDir)
	if err := os.RemoveAll(stage); err != nil {
		return err
	}
	if err := os.MkdirAll(stage, 0o755); err != nil { //nolint:gosec // output must be readable by other tools
		return err
	}
	n, err := s.assemble(src, stage, j.PostProcess >= categories.PPUnpackDelete)
	if err != nil {
		return err
	}
	if n == 0 {
		return job.WithReason(job.Reason{Code: job.ReasonNothingToPublish}, errors.New("there is nothing to publish: the job has no files other than PAR2 files"))
	}
	s.cleanOutput(ctx, j, stage)
	if s.o.BeforePublish != nil {
		// The postprocess.before_publish hook (GONZBD-197): plugins see the job and may
		// change or fail it, and list and remove files of the staged tree (GONZBD-200).
		cur, err := s.o.BeforePublish(ctx, j, stage)
		if err != nil {
			return withUnlessFull(job.ReasonPluginRefused, err)
		}
		j = cur
		left := 0
		if err := walkFiles(stage, func(string, string) error { left++; return nil }); err != nil {
			return err
		}
		if left == 0 {
			return postproc.Permanent(job.WithReason(job.Reason{Code: job.ReasonPluginEmptied}, errors.New("a plugin removed every file of the output, so there is nothing to publish")))
		}
		n = left
	}
	// The category's destination, below the complete dir. It was validated at
	// submission; it is checked again because it comes out of the database.
	destParent, err := categoryDest(s.o.Folders.Complete(), j.OutputDir)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(destParent, 0o755); err != nil { //nolint:gosec // output must be readable by other tools
		return err
	}

	opts := s.o.Publish
	seam := opts.BeforeCommit
	opts.BeforeCommit = func(dest string) error {
		if err := s.o.Store.TxGroup(ctx, func(tx *sql.Tx) error {
			ctx := context.WithoutCancel(ctx) // runs on the store's writer: a cancelled statement would roll the whole batch back
			_, err := tx.ExecContext(ctx, `UPDATE jobs SET output_path = ? WHERE id = ?`, dest, j.ID)
			return err
		}); err != nil {
			return err
		}
		if seam != nil {
			return seam(dest)
		}
		return nil
	}
	dest := ""
	// A sorter that takes the job decides where its files go (GONZBD-191); a job that
	// is sorted keeps no early output folder, the sorter names the place.
	d, sorted, err := s.publishSorted(ctx, j, stage, destParent, s.o.Publish)
	if err != nil {
		return withUnlessFull(job.ReasonSorterFailed, err)
	}
	if sorted {
		dest = d
		if x, ok := s.o.Early.(interface{ Discard(id string) }); ok {
			x.Discard(j.ID)
		}
	}
	if dest == "" && s.o.Early != nil {
		// A job that linked finished files into its output folder while it
		// downloaded (GONZBD-188) keeps that folder: it is completed in place,
		// so the links stay and nothing is renamed over them.
		d, ok, err := s.o.Early.Complete(ctx, j, stage, opts)
		if err != nil {
			return err
		}
		if ok {
			dest = d
		}
	}
	if dest == "" {
		clean, _ := job.SplitNamePassword(j.Name)
		d, err := storage.Publish(ctx, stage, destParent, storage.SafeName(clean, j.ID), opts)
		if err != nil {
			return err
		}
		dest = d
	}
	s.log.Info("output published", "job", j.ID, "output", dest, "files", n)

	// Published: from here on nothing the job needs for a retry is left to lose.
	if err := s.deleteCheckpoints(ctx, j.ID); err != nil {
		s.log.Warn("deleting checkpoints", "job", j.ID, "err", err)
	}
	if s.keeps(ctx, j) {
		// A torrent that seeds keeps its folder: the files in it are what the torrent's hashes
		// describe, and the output is another name for them (or a copy). Only what this stage made
		// there goes; the files themselves are removed when the seeding ends.
		s.dropWorkDirs(src)
		if err := s.o.Seeding.Begin(ctx, j, src, j.Bytes); err != nil {
			s.log.Error("starting to seed", "job", j.ID, "err", err)
		}
		return nil
	}
	for _, root := range s.o.Folders.IncompleteRoots() {
		if err := storage.RemoveJobDir(root, j.ID); err != nil {
			s.log.Warn("removing published job data", "job", j.ID, "err", err)
		}
	}
	return nil
}

// dropWorkDirs removes what the stages made in the job's folder (the extracted files, the staging
// tree, the links of direct unpack) and nothing else: the downloaded files stay.
func (s *Set) dropWorkDirs(src string) {
	for _, d := range []string{StagingDir, UnpackedDir, LinksDir} {
		if err := os.RemoveAll(filepath.Join(src, d)); err != nil {
			s.log.Warn("removing what post-processing made in the job's folder", "dir", d, "err", err)
		}
	}
}

// assemble links the files to publish into stage and returns how many.
func (s *Set) assemble(src, stage string, cleanup bool) (int, error) {
	unpacked := filepath.Join(src, UnpackedDir)
	extracted := false
	if fi, err := os.Stat(unpacked); err == nil && fi.IsDir() {
		extracted = true
	}
	n := 0
	link := func(from, rel string) error {
		to := filepath.Join(stage, rel)
		if _, err := os.Lstat(to); err == nil {
			s.log.Warn("not publishing a file whose name an extracted file already uses", "file", rel)
			return nil
		}
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil { //nolint:gosec // output must be readable by other tools
			return err
		}
		if err := linkOrCopy(from, to); err != nil {
			return err
		}
		n++
		return nil
	}
	if extracted {
		err := walkFiles(unpacked, func(p, rel string) error {
			if archive.IsTempName(filepath.Base(p)) {
				// Half-written output of an extraction that was killed (or of a
				// worker that outlived its supervisor): never published.
				s.log.Warn("not publishing a temporary file of an interrupted extraction", "file", rel)
				return nil
			}
			return link(p, rel)
		})
		if err != nil {
			return 0, err
		}
	}
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if filepath.Dir(p) == src && (d.Name() == UnpackedDir || d.Name() == StagingDir || d.Name() == LinksDir) {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			s.log.Warn("not publishing a non-regular file", "file", p)
			return nil
		}
		if s.o.CleanupArchives && cleanup && (IsPar2File(d.Name()) || (extracted && (IsArchiveFile(d.Name()) || (isSFXName(d.Name()) && archive.IsRARSFX(p))))) {
			return nil
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		return link(p, rel)
	})
	return n, err
}

// deleteCheckpoints drops the rows of a published job. The commit is lazy: the
// completion that follows is not, and a row that survives a power failure
// before it is removed again by startup reconciliation.
func (s *Set) deleteCheckpoints(ctx context.Context, id string) error {
	return s.o.Store.TxLazy(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `DELETE FROM download_files WHERE job_id = ?`, id)
		return err
	})
}

func walkFiles(root string, fn func(path, rel string) error) error {
	return filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if !d.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		return fn(p, rel)
	})
}

func linkOrCopy(from, to string) error {
	if err := os.Link(from, to); err == nil {
		return nil
	}
	in, err := os.Open(from) //nolint:gosec // a file of the job directory
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	out, err := os.OpenFile(to, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644) //nolint:gosec // output must be readable by other tools
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

// categoryDest returns complete/rel, refusing a rel that is absolute or
// climbs out of complete.
func categoryDest(complete, rel string) (string, error) {
	if rel == "" {
		return complete, nil
	}
	if filepath.IsAbs(rel) || !filepath.IsLocal(rel) {
		return "", fmt.Errorf("the category destination %q is not inside the complete directory", rel)
	}
	return filepath.Join(complete, rel), nil
}

// withUnlessFull tags err with the reason code, with err's text as detail,
// unless err already carries a reason or is a full disk (which names its own).
func withUnlessFull(code job.ReasonCode, err error) error {
	if _, ok := job.ReasonOf(err, "publish"); ok {
		return err
	}
	return job.WithReason(job.NewReason(code).WithDetail(err.Error()), err)
}
