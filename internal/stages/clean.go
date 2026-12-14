package stages

import (
	"bytes"
	"context"
	"fmt"

	"github.com/piwi3910/gonzbd/internal/engine"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nzb"
	"github.com/piwi3910/gonzbd/internal/postproc"
	"github.com/piwi3910/gonzbd/internal/storage"
)

// hints reads what the job's NZB says about each file, keyed by the file's
// name in the job directory. A job whose NZB cannot be read has none: the
// rename then goes by the files alone.
func (s *Set) hints(ctx context.Context, id string) map[string]Hint {
	data, err := s.o.Jobs.NZB(ctx, id)
	if err != nil || len(data) == 0 {
		return nil
	}
	docs, err := nzb.Open(id+".nzb", bytes.NewReader(data))
	if err != nil {
		return nil
	}
	out := map[string]Hint{}
	for _, lf := range engine.Layout(docs) {
		out[lf.Name] = Hint{Subject: lf.File.Subject}
	}
	return out
}

// jobName is the name output and files are named after.
func jobName(j job.Job) string {
	clean, _ := job.SplitNamePassword(j.Name)
	return storage.SafeName(clean, "")
}

// deobfuscate is the body of the verify stage for a job without PAR2 data:
// it restores obfuscated names inside the job directory and logs each one.
func (s *Set) deobfuscate(ctx context.Context, j job.Job, dir string) (postproc.StageResult, error) {
	var log bytes.Buffer
	n, err := Deobfuscate(dir, s.hints(ctx, j.ID), jobName(j), &log)
	if err != nil {
		return postproc.StageResult{Log: log.Bytes()}, err
	}
	if n == 0 {
		fmt.Fprintf(&log, "no PAR2 data and no obfuscated file name could be restored\n")
	} else {
		fmt.Fprintf(&log, "restored %d obfuscated file names\n", n)
	}
	return postproc.StageResult{Log: log.Bytes()}, nil
}

// cleanOutput runs the optional clean-up steps on the staged output tree
// (links to the job's files, inside the job directory): naming the largest
// media file after the job and removing sample files. A failure of a step is
// logged and never fails the job. The log goes to the job's finalize log.
func (s *Set) cleanOutput(ctx context.Context, j job.Job, stage string) {
	p := s.prefs(ctx, j)
	if !p.Deobfuscate && !p.RemoveSamples {
		return
	}
	var log bytes.Buffer
	if p.Deobfuscate {
		if _, err := RenameLargestToJobName(stage, jobName(j), p.SkipExt, &log); err != nil {
			fmt.Fprintf(&log, "naming the media file after the job failed: %v\n", err)
		}
	}
	if p.RemoveSamples {
		if _, err := RemoveSamples(stage, &log); err != nil {
			fmt.Fprintf(&log, "removing sample files failed: %v\n", err)
		}
	}
	postproc.WriteLog(ctx, log.Bytes())
}
