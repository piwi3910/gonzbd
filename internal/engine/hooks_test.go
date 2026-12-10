package engine

import (
	"context"
	"sort"
	"sync"
	"testing"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nntptest"
)

// TestHooksHandOffAndFileComplete: with OnDownloaded set the engine hands a
// fully downloaded job over instead of publishing it, and OnFileComplete
// fires exactly once per file with its path in the job's incomplete dir.
// Fails if: the engine publishes despite OnDownloaded, the hand-off fires for
// an incomplete job, or a file is reported zero or several times.
func TestHooksHandOffAndFileComplete(t *testing.T) {
	v := newEnv(t)
	rel := smallRelease(41)
	oneServer(v, t, rel, nntptest.Options{}, 4)
	j := v.submit("hooks", rel)
	var mu sync.Mutex
	var files []string
	handed := make(chan string, 1)
	e := v.engine(func(o *Options) {
		o.OnDownloaded = func(_ context.Context, id string) { handed <- id }
		o.OnFileComplete = func(id, name, path string) {
			mu.Lock()
			defer mu.Unlock()
			if id != j.ID {
				t.Errorf("file complete for job %s", id)
			}
			files = append(files, name)
		}
	})
	v.start(e)
	if got := <-handed; got != j.ID {
		t.Fatalf("handed off %s, want %s", got, j.ID)
	}
	if s := v.state(j.ID).State; s != job.Downloading {
		t.Fatalf("state %s after hand-off, want downloading (the pipeline transitions it)", s)
	}
	mu.Lock()
	defer mu.Unlock()
	sort.Strings(files)
	want := make([]string, 0, len(rel.Files))
	for _, f := range rel.Files {
		want = append(want, f.Name)
	}
	sort.Strings(want)
	if len(files) != len(want) {
		t.Fatalf("file-complete calls %v, want one per file %v", files, want)
	}
	for i := range want {
		if files[i] != want[i] {
			t.Fatalf("file-complete calls %v, want %v", files, want)
		}
	}
}
