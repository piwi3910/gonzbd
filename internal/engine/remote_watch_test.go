package engine

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/remotedl"
)

// watchEnv is a watched folder on an FTP server and what polls it.
type watchEnv struct {
	v     *env
	f     *fakeRemote
	src   remotedl.Source
	srcs  *remotedl.Sources
	jobs  []string // the item of each job the watcher added
	watch *remotedl.Watcher
}

func (w *watchEnv) newWatcher() *remotedl.Watcher {
	return remotedl.NewWatcher(remotedl.WatcherOptions{
		Store: w.v.st, Sources: w.srcs,
		Submit: func(ctx context.Context, it remotedl.WatchItem) error {
			w.jobs = append(w.jobs, it.Item)
			_, err := w.v.repo.SubmitBatch(ctx, []job.NewJob{{
				Name: it.Item, Category: it.Category, Kind: job.KindRemote,
				Remote: &job.RemoteSource{SourceID: it.Source.ID, Path: it.Path, DeleteRemote: it.DeleteRemote, Item: it.Item},
			}})
			return err
		},
	})
}

func newWatchEnv(t *testing.T, del bool) *watchEnv {
	t.Helper()
	v := newEnv(t)
	f := newFakeRemote(t, "ftp")
	w := &watchEnv{v: v, f: f, srcs: remotedl.NewSources(v.st)}
	w.src = f.src
	w.src.Watch = remotedl.Watch{Enabled: true, Path: "incoming", Category: "tv", IntervalSeconds: 10, DeleteRemote: del}
	if err := w.srcs.Save(context.Background(), &w.src); err != nil {
		t.Fatal(err)
	}
	w.watch = w.newWatcher()
	return w
}

func (w *watchEnv) poll(t *testing.T) {
	t.Helper()
	src, err := w.srcs.Get(context.Background(), w.src.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := w.watch.PollOnce(context.Background(), src); err != nil {
		t.Fatal(err)
	}
}

// TestRemoteWatch fails if the watched remote folder does not add a job for each new item (a file, or
// a folder as one job); adds an item that is still being written (its size changed between two polls) or
// one it has added before, also after a restart; deletes a remote copy when the job does not ask for
// it, before the output is published, or for a job that failed; or deletes anything on the server that
// is not a file of that job.
func TestRemoteWatch(t *testing.T) {
	t.Run("adds each stable item once", func(t *testing.T) {
		w := newWatchEnv(t, false)
		w.f.put("incoming/Movie.mkv", remoteData(50_000, 1))
		w.f.put("incoming/Series/ep1.mkv", remoteData(30_000, 2))
		w.f.put("incoming/Series/ep2.mkv", remoteData(20_000, 3))
		w.f.put("incoming/.hidden.part", []byte("temp"))
		w.f.put("incoming/Big.iso.part", []byte("temp"))
		w.f.put("elsewhere/other.mkv", []byte("not watched"))

		w.poll(t)
		if len(w.jobs) != 0 {
			t.Fatalf("items were added after one sighting: %v (an item must be seen unchanged twice)", w.jobs)
		}
		w.poll(t)
		if got := strings.Join(sorted(w.jobs), ","); got != "Movie.mkv,Series" {
			t.Fatalf("added %q, want Movie.mkv and Series (hidden and .part files and other folders are not items)", got)
		}
		w.poll(t)
		w.poll(t)
		if len(w.jobs) != 2 {
			t.Fatalf("an item was added again: %v", w.jobs)
		}
		js, _ := w.v.repo.List(context.Background(), job.ListFilter{})
		if len(js) != 2 || js[0].Category != "tv" || js[0].Kind != job.KindRemote {
			t.Fatalf("jobs = %+v", js)
		}

		// A restart: a new watcher on the same database adds nothing it added before, and takes a new item.
		w.v.reopen()
		w.srcs = remotedl.NewSources(w.v.st)
		w.watch = w.newWatcher()
		w.f.put("incoming/Next.mkv", remoteData(10_000, 4))
		w.poll(t)
		w.poll(t)
		if got := strings.Join(sorted(w.jobs), ","); got != "Movie.mkv,Next.mkv,Series" {
			t.Fatalf("after the restart the added items are %q", got)
		}
	})

	t.Run("an item still being written is not taken", func(t *testing.T) {
		w := newWatchEnv(t, false)
		w.f.put("incoming/Growing.mkv", remoteData(10_000, 1))
		w.poll(t)
		w.f.put("incoming/Growing.mkv", remoteData(20_000, 1)) // the seedbox is still writing it
		w.poll(t)
		w.f.put("incoming/Growing.mkv", remoteData(30_000, 1))
		w.poll(t)
		if len(w.jobs) != 0 {
			t.Fatalf("a growing file was added half-way: %v", w.jobs)
		}
		w.poll(t)
		if len(w.jobs) != 1 {
			t.Fatalf("the file was not added once it stopped growing: %v", w.jobs)
		}
		// A folder counts as growing while any file in it does.
		w.f.put("incoming/Pack/a.bin", remoteData(5_000, 2))
		w.poll(t)
		w.f.put("incoming/Pack/b.bin", remoteData(5_000, 3))
		w.poll(t)
		if len(w.jobs) != 1 {
			t.Fatalf("a folder that gained a file was added: %v", w.jobs)
		}
		w.poll(t)
		if len(w.jobs) != 2 {
			t.Fatalf("the folder was not added once it stopped changing: %v", w.jobs)
		}
	})

	t.Run("deletes the remote copy only after publish, only when switched on, only that job's files", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			del  bool
		}{{"switched on", true}, {"switched off", false}} {
			t.Run(tc.name, func(t *testing.T) {
				w := newWatchEnv(t, tc.del)
				w.f.put("incoming/Show/ep1.mkv", remoteData(40_000, 1))
				w.f.put("incoming/Show/ep2.mkv", remoteData(40_000, 2))
				w.f.put("incoming/Other.mkv", remoteData(40_000, 3))
				w.f.put("keep/unrelated.mkv", remoteData(1_000, 4))
				w.f.put("incoming/.hidden.part", []byte("not an item"))
				w.poll(t)
				w.poll(t)
				js, _ := w.v.repo.List(context.Background(), job.ListFilter{})
				if len(js) != 2 {
					t.Fatalf("%d jobs, want 2", len(js))
				}
				dl, _ := w.v.remoteDownloader(nil)
				cl := remotedl.NewCleaner(remotedl.CleanerOptions{Store: w.v.st, Jobs: w.v.repo, Sources: w.srcs})
				w.v.repo.OnChange(cl.Observe)
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				go cl.Run(ctx)
				// A job that did not finish never deletes anything.
				if err := cl.Clean(ctx, js[0].ID); tc.del && err == nil {
					t.Error("a job that is not completed was cleaned")
				}
				for _, rel := range []string{"incoming/Show/ep1.mkv", "incoming/Show/ep2.mkv", "incoming/Other.mkv"} {
					if !w.f.has(rel) {
						t.Fatalf("%s was deleted before the job was published", rel)
					}
				}
				stop := w.v.start(w.v.engine(func(o *Options) { o.Remote = dl }))
				defer stop()
				for _, j := range js {
					if done := w.v.waitState(j.ID, wait, job.Completed, job.Failed); done.State != job.Completed {
						t.Fatalf("%s: %s: %s", j.Name, done.State, done.Explanation)
					}
				}
				if got, err := os.ReadFile(filepath.Join(w.v.comp, "Other.mkv", "Other.mkv")); err != nil || !bytes.Equal(got, remoteData(40_000, 3)) { //nolint:gosec // test path
					t.Fatalf("the output is not published: %v", err)
				}
				gone := func() bool {
					return !w.f.has("incoming/Show/ep1.mkv") && !w.f.has("incoming/Show/ep2.mkv") && !w.f.has("incoming/Other.mkv")
				}
				deadline := time.Now().Add(wait)
				for tc.del && !gone() && time.Now().Before(deadline) {
					time.Sleep(20 * time.Millisecond)
				}
				if tc.del && !gone() {
					t.Error("the remote copies were not deleted after the jobs were published")
				}
				if !tc.del {
					time.Sleep(300 * time.Millisecond)
					if !w.f.has("incoming/Show/ep1.mkv") || !w.f.has("incoming/Other.mkv") {
						t.Error("the remote copy was deleted although the watch does not ask for it")
					}
				}
				// What is not a file of a job stays: the delete is for the job's own files.
				if !w.f.has("keep/unrelated.mkv") || !w.f.has("incoming/.hidden.part") {
					t.Error("a file that is not one of the jobs' files was deleted")
				}
			})
		}
	})

	t.Run("a failed job deletes nothing", func(t *testing.T) {
		w := newWatchEnv(t, true)
		w.f.put("incoming/Bad/a.bin", remoteData(40_000, 1))
		w.poll(t)
		w.poll(t)
		js, _ := w.v.repo.List(context.Background(), job.ListFilter{})
		var once bool
		dl, _ := w.v.remoteDownloader(func(o *remotedl.Options) {
			o.BeforeVerify = func(dir string) {
				if !once {
					once = true
					_ = os.Truncate(filepath.Join(dir, "a.bin"), 10)
				}
			}
		})
		cl := remotedl.NewCleaner(remotedl.CleanerOptions{Store: w.v.st, Jobs: w.v.repo, Sources: w.srcs})
		w.v.repo.OnChange(cl.Observe)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		go cl.Run(ctx)
		stop := w.v.start(w.v.engine(func(o *Options) { o.Remote = dl }))
		defer stop()
		if done := w.v.waitState(js[0].ID, wait, job.Completed, job.Failed); done.State != job.Failed {
			t.Fatalf("state %s", done.State)
		}
		time.Sleep(300 * time.Millisecond)
		if !w.f.has("incoming/Bad/a.bin") {
			t.Error("a failed job deleted the remote file")
		}
	})
}

func sorted(s []string) []string {
	out := append([]string(nil), s...)
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j] < out[j-1]; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}
