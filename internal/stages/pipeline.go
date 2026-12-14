package stages

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync"

	"github.com/piwi3910/gonzbd/internal/categories"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/par2"
	"github.com/piwi3910/gonzbd/internal/par2state"
	"github.com/piwi3910/gonzbd/internal/postproc"
	"github.com/piwi3910/gonzbd/internal/storage"
	"github.com/piwi3910/gonzbd/internal/store"
	"github.com/piwi3910/gonzbd/internal/worker"
)

// Options configure the post-processing stages.
type Options struct {
	Jobs       *job.Repo
	Store      *store.Store
	Par2       *par2state.Repo // inline PAR2 results of the engine; nil means none recorded
	Supervisor *worker.Supervisor

	IncompleteDir, CompleteDir string
	// Folders, when set, is the live storage settings (GONZBD-153) and wins
	// over IncompleteDir and CompleteDir: a job keeps the folder its files are
	// in, output is published into the folder as it is when publishing starts.
	Folders *storage.Folders

	// MaxExtractDepth is how many levels of archives inside extracted
	// archives are extracted as well.
	MaxExtractDepth int
	// CleanupArchives leaves archives and PAR2 files out of the published
	// output once extraction succeeded; when false they are published next
	// to the extracted files. Nothing is deleted before publication succeeded.
	CleanupArchives bool
	// DirectUnpacked reports files a direct-unpack run already extracted into
	// <job dir>/_unpacked (paths relative to it). When ok, the first
	// extraction level is skipped. Nil means no direct unpack.
	DirectUnpacked func(jobID string) (files []string, ok bool)
	// OnProgress receives how far the running stage of job j is, 0..1, while
	// a verify, repair or extract worker runs. It is called at most a few
	// times a second per task, from the goroutine reading the worker, and
	// must be cheap. Nil reports nothing.
	OnProgress func(j job.Job, stage string, fraction float64)
	// Prefs says which optional clean-up steps run for job j: restoring
	// obfuscated file names and removing sample files. Nil switches both off.
	Prefs func(ctx context.Context, j job.Job) Prefs
	// Publish carries the test seams of storage.Publish.
	Publish storage.PublishOptions
	Logger  *slog.Logger
}

// Prefs are the optional clean-up steps of one job.
type Prefs struct {
	// Deobfuscate renames files whose names look obfuscated (GONZBD-175).
	Deobfuscate bool
	// SkipExt are extensions (lower case, with the dot) the rename of the
	// largest media file to the job name leaves alone.
	SkipExt []string
	// RemoveSamples deletes sample and proof files from the output (GONZBD-177).
	RemoveSamples bool
}

func (s *Set) prefs(ctx context.Context, j job.Job) Prefs {
	if s.o.Prefs == nil || j.PostProcess < categories.PPRepair {
		return Prefs{}
	}
	return s.o.Prefs(ctx, j)
}

// Set is the verify, repair, extract and finalize stages of one pipeline.
type Set struct {
	o   Options
	log *slog.Logger

	mu      sync.Mutex
	reports map[string]*par2.Report // verify results waiting for the repair stage
}

// New returns the stages. Pass Stages() and Finalize to postproc.Options.
func New(o Options) *Set {
	l := o.Logger
	if l == nil {
		l = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	if o.Folders == nil {
		o.Folders = storage.NewFolders(storage.Settings{IncompleteDir: o.IncompleteDir, CompleteDir: o.CompleteDir})
	}
	return &Set{o: o, log: l, reports: map[string]*par2.Report{}}
}

// Stages returns the stages in execution order.
func (s *Set) Stages() []postproc.Stage {
	return []postproc.Stage{verifyStage{s}, repairStage{s}, extractStage{s}}
}

func (s *Set) jobDir(id string) (string, error) { return s.o.Folders.JobDir(id) }

func (s *Set) takeReport(id string, drop bool) *par2.Report {
	s.mu.Lock()
	defer s.mu.Unlock()
	r := s.reports[id]
	if drop {
		delete(s.reports, id)
	}
	return r
}

func hasPar2(dir string) bool {
	files, err := par2.ListPar2Files(dir)
	return err == nil && len(files) > 0
}

// runWorker runs one worker task and returns the result and the typed outcome.
func runWorker[T any](ctx context.Context, sup *worker.Supervisor, t worker.Task) (worker.Result, T, error) {
	var out T
	res, err := sup.Run(ctx, t)
	if err != nil {
		return res, out, err
	}
	if len(res.Outcome) > 0 {
		_ = json.Unmarshal(res.Outcome, &out)
	}
	return res, out, nil
}

// progressFn returns the OnProgress hook of a worker task of stage for job j,
// mapping the worker's done/total to a fraction; share and base place it in
// the stage's range (base + share*fraction). Nil when nothing listens.
func (s *Set) progressFn(j job.Job, stage string, base, share float64) func(worker.Progress) {
	if s.o.OnProgress == nil {
		return nil
	}
	return func(p worker.Progress) {
		if p.Total > 0 {
			s.o.OnProgress(j, stage, base+share*min(float64(p.Done)/float64(p.Total), 1))
		}
	}
}

// ---- verify ----

type verifyStage struct{ s *Set }

func (verifyStage) Name() string     { return "verify" }
func (verifyStage) State() job.State { return job.Verifying }

func (v verifyStage) Needed(ctx context.Context, j job.Job) (bool, error) {
	if j.PostProcess < categories.PPRepair {
		return false, nil // the job's category asked for download only
	}
	dir, err := v.s.jobDir(j.ID)
	if err != nil {
		return false, err
	}
	if hasPar2(dir) {
		return true, nil
	}
	// Without PAR2 data the stage only restores obfuscated names, when
	// there are any.
	return v.s.prefs(ctx, j).Deobfuscate && NeedsDeobfuscation(dir), nil
}

func (v verifyStage) Run(ctx context.Context, j job.Job) (postproc.StageResult, error) {
	s := v.s
	dir, err := s.jobDir(j.ID)
	if err != nil {
		return postproc.StageResult{}, err
	}
	if !hasPar2(dir) {
		return s.deobfuscate(ctx, j, dir)
	}
	if s.o.Par2 != nil {
		if st, err := s.o.Par2.Load(ctx, j.ID); err == nil && st.Healthy() {
			// Inline verification proved every block good while downloading:
			// no file is read again and no worker starts.
			var log bytes.Buffer
			fmt.Fprintf(&log, "verified inline: all %d blocks matched during download, no repair needed\n", st.TotalBlocks)
			n, rerr := RestoreNames(dir)
			switch {
			case rerr != nil:
				fmt.Fprintf(&log, "restoring original names: %v\n", rerr)
			case n > 0:
				fmt.Fprintf(&log, "restored %d original file names from the PAR2 metadata\n", n)
			}
			return postproc.StageResult{Log: log.Bytes()}, nil
		}
	}
	res, out, err := runWorker[RepairOutcome](ctx, s.o.Supervisor, worker.Task{
		Kind: "repair", Dir: dir, Payload: RepairTask{Dir: dir, VerifyOnly: true},
		OnProgress: s.progressFn(j, "verify", 0, 1),
	})
	sr := postproc.StageResult{Outcome: res.Outcome, ExitCode: res.ExitCode, Log: res.Log}
	if sr.Outcome != nil {
		// The report is large and only the repair stage needs it.
		sr.Outcome, _ = json.Marshal(RepairOutcome{Complete: out.Complete, Bad: out.Bad, Available: out.Available, Total: out.Total, Renames: out.Renames})
	}
	if err != nil {
		return sr, err
	}
	if !res.OK {
		if out.Reason == "bad_par2" {
			return sr, postproc.Permanent(errors.New(res.Err))
		}
		return sr, errors.New(res.Err)
	}
	s.mu.Lock()
	s.reports[j.ID] = out.Report
	s.mu.Unlock()
	return sr, nil
}

// ---- repair ----

type repairStage struct{ s *Set }

func (repairStage) Name() string     { return "repair" }
func (repairStage) State() job.State { return job.Repairing }

func (r repairStage) Needed(ctx context.Context, j job.Job) (bool, error) {
	if j.PostProcess < categories.PPRepair {
		return false, nil
	}
	s := r.s
	dir, err := s.jobDir(j.ID)
	if err != nil {
		return false, err
	}
	if !hasPar2(dir) {
		return false, nil
	}
	if s.o.Par2 != nil {
		if st, err := s.o.Par2.Load(ctx, j.ID); err == nil && st.Healthy() {
			return false, nil
		}
	}
	if rep := s.takeReport(j.ID, false); rep != nil {
		return !rep.Complete || len(rep.Renames) > 0, nil
	}
	return true, nil // no verify result (restart): the worker verifies itself
}

func (r repairStage) Run(ctx context.Context, j job.Job) (postproc.StageResult, error) {
	s := r.s
	dir, err := s.jobDir(j.ID)
	if err != nil {
		return postproc.StageResult{}, err
	}
	res, out, err := runWorker[RepairOutcome](ctx, s.o.Supervisor, worker.Task{
		Kind: "repair", Dir: dir, Payload: RepairTask{Dir: dir, Report: s.takeReport(j.ID, false)},
		OnProgress: s.progressFn(j, "repair", 0, 1),
	})
	sr := postproc.StageResult{Outcome: res.Outcome, ExitCode: res.ExitCode, Log: res.Log}
	if err != nil {
		return sr, err
	}
	if !res.OK {
		why := errors.New(res.Err)
		if out.Reason != "" {
			// Nothing a retry changes: more recovery data or a new PAR2 set is needed.
			return sr, postproc.Permanent(why)
		}
		return sr, why
	}
	s.takeReport(j.ID, true)
	return sr, nil
}

// ---- extract ----

type extractStage struct{ s *Set }

func (extractStage) Name() string     { return "extract" }
func (extractStage) State() job.State { return job.Extracting }

func (e extractStage) Needed(_ context.Context, j job.Job) (bool, error) {
	if j.PostProcess < categories.PPUnpack {
		return false, nil // the job's category stops before extraction
	}
	dir, err := e.s.jobDir(j.ID)
	if err != nil {
		return false, err
	}
	if e.s.o.DirectUnpacked != nil {
		if _, ok := e.s.o.DirectUnpacked(j.ID); ok {
			return true, nil
		}
	}
	f, err := Discover(dir, true)
	return len(f.First)+len(f.Orphans) > 0, err
}

func (e extractStage) Run(ctx context.Context, j job.Job) (postproc.StageResult, error) {
	s := e.s
	dir, err := s.jobDir(j.ID)
	if err != nil {
		return postproc.StageResult{}, err
	}
	password, source := s.jobPassword(ctx, j)
	var log bytes.Buffer
	sr := postproc.StageResult{}
	finish := func(err error) (postproc.StageResult, error) {
		sr.Log = redact(log.Bytes(), password)
		return sr, err
	}
	fmt.Fprintf(&log, "password source: %s\n", source)

	unpacked := filepath.Join(dir, UnpackedDir)
	direct := false
	if s.o.DirectUnpacked != nil {
		var files []string
		if files, direct = s.o.DirectUnpacked(j.ID); direct {
			fmt.Fprintf(&log, "direct unpack already extracted %d files; skipping the first extraction level\n", len(files))
		}
	}
	if !direct {
		if err := os.RemoveAll(unpacked); err != nil { // a previous attempt's partial output
			return finish(err)
		}
	}

	extracted := 0
	// The first level of archives is the bulk of the work: it spans the
	// progress up to 100%, weighted by the volumes' sizes. Archives inside
	// archives hold at what has been reached.
	var prog extractProgress
	for depth := 0; depth <= s.o.MaxExtractDepth; depth++ {
		root, skip := dir, true
		if depth > 0 {
			root, skip = unpacked, false
		}
		if _, err := os.Stat(root); err != nil {
			break
		}
		found, err := Discover(root, skip)
		if err != nil {
			return finish(err)
		}
		if depth == 0 && direct {
			found = Found{}
		}
		if len(found.Orphans) > 0 {
			return finish(postproc.Permanent(fmt.Errorf("the first volume of the archive is missing (found %s without it)", filepath.Base(found.Orphans[0]))))
		}
		if len(found.First) == 0 {
			break
		}
		if depth == 0 {
			prog.total = 0
			for _, first := range found.First {
				prog.total += volumesSize(first)
			}
		}
		for _, first := range found.First {
			n, err := s.extractOne(ctx, j, &prog, depth == 0, dir, first, unpacked, password, &log, &sr)
			if err != nil {
				return finish(err)
			}
			extracted += n
			if depth > 0 {
				// A nested archive is derived data of this job; leave only its content.
				for _, v := range Volumes(first) {
					_ = os.Remove(v)
				}
			}
		}
	}
	if extracted == 0 && !direct {
		return finish(postproc.Permanent(errors.New("the archives contain no files")))
	}
	fmt.Fprintf(&log, "extracted %d files\n", extracted)
	return finish(nil)
}

// extractOne extracts one archive set into unpacked and returns the number of
// files. Failures are explained in plain words and, apart from a worker that
// died, are permanent: the same archive fails the same way again.
func (s *Set) extractOne(ctx context.Context, j job.Job, prog *extractProgress, top bool, jobDir, first, unpacked, password string, log *bytes.Buffer, sr *postproc.StageResult) (int, error) {
	name := filepath.Base(first)
	size := volumesSize(first)
	est := storage.EstimateExtractionFactor(size, -1, s.o.Folders.ReserveFactor())
	res, out, err := runWorker[ExtractOutcome](ctx, s.o.Supervisor, worker.Task{
		Kind: "extract", Dir: jobDir, EstimatedBytes: est.Bytes,
		Payload:    ExtractTask{Archive: first, Dest: unpacked, Password: password, Size: size},
		OnProgress: prog.hook(s, j, top, size),
	})
	if err == nil && res.OK && top {
		prog.done += size
	}
	fmt.Fprintf(log, "== extract %s\n", name)
	log.Write(redact(res.Log, password))
	sr.Outcome, sr.ExitCode = res.Outcome, res.ExitCode
	if err != nil {
		return 0, err
	}
	if res.OK {
		for _, r := range out.Rejected {
			fmt.Fprintf(log, "refused entry %q: %s\n", r.Name, r.Reason)
		}
		return len(out.Files), nil
	}
	return 0, extractFailure(name, out.Reason, string(redact([]byte(res.Err), password)))
}

func extractFailure(name, reason, detail string) error {
	switch reason {
	case "password_required":
		return postproc.Permanent(job.WithCode(job.CodePasswordRequired, fmt.Errorf("the archive needs a password (%s)", name)))
	case "wrong_password":
		return postproc.Permanent(job.WithCode(job.CodePasswordRequired, fmt.Errorf("the archive password is wrong (%s)", name)))
	case "missing_volume":
		return postproc.Permanent(fmt.Errorf("a volume of the archive is missing (%s): %s", name, detail))
	case "corrupt":
		return postproc.Permanent(fmt.Errorf("the archive is damaged (%s): %s", name, detail))
	case "unsupported":
		return postproc.Permanent(fmt.Errorf("the archive cannot be extracted (%s): %s", name, detail))
	}
	return fmt.Errorf("extracting %s: %s", name, detail)
}
