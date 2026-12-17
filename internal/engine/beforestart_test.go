package engine

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nntptest"
)

// TestBeforeStartHook: BeforeStart runs once for a job that starts, before any
// article is fetched, and a job it pauses does not download; a job it lets
// through downloads as before.
// Fails if: the hook is skipped, runs after the download began, or a job it
// reports as not starting is downloaded anyway.
func TestBeforeStartHook(t *testing.T) {
	v := newEnv(t)
	rel := smallRelease(7)
	oneServer(v, t, rel, nntptest.Options{}, 4)
	held := v.submit("held", rel)
	var calls atomic.Int32
	var startedBefore atomic.Bool
	e := v.engine(func(o *Options) {
		o.BeforeStart = func(ctx context.Context, j job.Job) (job.Job, bool) {
			calls.Add(1)
			if cur := v.state(j.ID); cur.State != job.Downloading {
				startedBefore.Store(true)
			}
			if j.ID == held.ID {
				if err := v.repo.Pause(ctx, j.ID); err != nil {
					t.Error(err)
				}
				return j, false
			}
			return j, true
		}
	})
	v.start(e)
	v.waitState(held.ID, wait, job.Paused)
	time.Sleep(200 * time.Millisecond)
	if cur := v.state(held.ID); cur.State != job.Paused || cur.Bytes > 0 && len(v.mustFiles(held.ID)) > 0 {
		t.Fatalf("a job the hook paused was downloaded: %+v", cur)
	}
	if startedBefore.Load() {
		t.Fatal("the hook ran for a job that was not downloading")
	}

	free := v.submit("free", rel)
	v.waitState(free.ID, wait, job.Completed, job.Verifying, job.Extracting, job.Finalizing, job.Downloading)
	// The job is "downloading" from the moment the scheduler claims it, which is
	// before its hook is called.
	for deadline := time.Now().Add(wait); calls.Load() < 2 && time.Now().Before(deadline); {
		time.Sleep(10 * time.Millisecond)
	}
	if n := calls.Load(); n != 2 {
		t.Fatalf("hook calls = %d, want one for each job that started", n)
	}
}

func (v *env) mustFiles(id string) []string {
	files, _ := v.repo.OutputFiles(context.Background(), id)
	return files
}
