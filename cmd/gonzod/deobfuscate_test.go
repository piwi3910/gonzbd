package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/stages"
)

// TestDeobfuscateAndSamplesInPipeline runs an obfuscated release without PAR2
// through the real stages: the extension comes back in the verify stage, the
// main file is named after the job and the sample is dropped at publication,
// and both are in the job's stage logs (GONZBD-175, GONZBD-177).
func TestDeobfuscateAndSamplesInPipeline(t *testing.T) {
	t.Parallel() // its own store and supervisor: nothing shared with another test
	const hash = "b082fa0beaa644d3aa01045d5b8d0b36"
	mkv := append([]byte("\x1a\x45\xdf\xa3"), make([]byte, 200000)...)
	run := func(t *testing.T, p stages.Prefs) (*ppEnv, job.Job) {
		e := newPPEnv(t, func(o *stages.Options) {
			o.Prefs = func(context.Context, job.Job) stages.Prefs { return p }
		})
		j := e.addJob("Great.Movie.2020.1080p-GRP", "", nil, map[string][]byte{
			hash:                    mkv,
			"Sample/sample-" + hash: append([]byte("\x1a\x45\xdf\xa3"), make([]byte, 100)...),
			"movie.nfo":             []byte("info"),
		})
		// The sample is a download of its own: give it the extension a
		// release would, so only the removal decides its fate.
		if err := os.Rename(filepath.Join(e.jobDir(j.ID), "Sample", "sample-"+hash), filepath.Join(e.jobDir(j.ID), "Sample", "sample.mkv")); err != nil {
			t.Fatal(err)
		}
		return e, e.process(j)
	}

	t.Run("on", func(t *testing.T) {
		e, j := run(t, stages.Prefs{Deobfuscate: true, RemoveSamples: true})
		if j.State != job.Completed {
			t.Fatalf("state %s", j.State)
		}
		got := tree(t, e.output())
		if _, ok := got["Great.Movie.2020.1080p-GRP.mkv"]; !ok || len(got) != 2 {
			t.Fatalf("output %v", got)
		}
		if l := e.stageLog(j.ID, "verify"); !strings.Contains(l, "extension from the file signature") {
			t.Fatalf("verify log:\n%s", l)
		}
		l := e.stageLog(j.ID, "finalize")
		for _, want := range []string{"Great.Movie.2020.1080p-GRP.mkv", "removed sample file"} {
			if !strings.Contains(l, want) {
				t.Fatalf("finalize log lacks %q:\n%s", want, l)
			}
		}
	})
	t.Run("off", func(t *testing.T) {
		e, j := run(t, stages.Prefs{})
		if j.State != job.Completed {
			t.Fatalf("state %s", j.State)
		}
		got := tree(t, e.output())
		if _, ok := got[hash]; !ok || len(got) != 3 {
			t.Fatalf("output %v", got)
		}
		if e.attempts(j.ID, "verify") != 0 {
			t.Fatal("the verify stage ran with the switch off")
		}
	})
}
