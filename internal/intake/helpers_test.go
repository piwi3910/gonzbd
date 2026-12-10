package intake

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/categories"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/store"
)

// logBuf is a goroutine-safe log sink.
type logBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *logBuf) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *logBuf) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

type env struct {
	st       *store.Store
	jobs     *job.Repo
	cats     *categories.Repo
	svc      *Service
	logs     *logBuf
	dir      string
	complete string
}

// newEnv builds a Service on a fresh store. mod adjusts the options.
func newEnv(t *testing.T, mod func(*Options)) *env {
	t.Helper()
	dir := t.TempDir()
	st, err := store.Open(context.Background(), filepath.Join(dir, "db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	e := &env{st: st, jobs: job.NewRepo(st), cats: categories.NewRepo(st), logs: &logBuf{}, dir: dir, complete: filepath.Join(dir, "complete")}
	o := Options{
		Jobs: e.jobs, Categories: e.cats, CompleteDir: e.complete,
		Logger: slog.New(slog.NewTextHandler(e.logs, &slog.HandlerOptions{Level: slog.LevelDebug})),
	}
	if mod != nil {
		mod(&o)
	}
	e.svc = New(o)
	t.Cleanup(e.svc.Wait)
	return e
}

// nzbXML returns an NZB with one file whose segments are the given article
// ids, each of segBytes bytes. The subject names the file.
func nzbXML(file string, segBytes int, ids ...string) []byte {
	var sb strings.Builder
	sb.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<nzb xmlns="http://www.newzbin.com/DTD/2003/nzb">
  <file poster="p@example.com" date="1700000000" subject="[1/1] - &quot;` + file + `&quot; yEnc (1/` + fmt.Sprint(len(ids)) + `)">
    <groups><group>alt.binaries.test</group></groups>
    <segments>`)
	for i, id := range ids {
		fmt.Fprintf(&sb, `<segment bytes="%d" number="%d">%s</segment>`, segBytes, i+1, id)
	}
	sb.WriteString(`</segments>
  </file>
</nzb>`)
	return []byte(sb.String())
}

// waitState polls until the job reaches state, or fails the test.
func waitState(t *testing.T, jobs *job.Repo, id string, want job.State) job.Job {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		j, err := jobs.Get(context.Background(), id)
		if err != nil {
			t.Fatal(err)
		}
		if j.State == want {
			return j
		}
		if time.Now().After(deadline) {
			t.Fatalf("job %s is %s (%s), want %s", id, j.State, j.Explanation, want)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func categoriesTV() categories.Category {
	return categories.Category{Name: "tv", Dir: "TV", Priority: 1, PostProcess: categories.PPUnpackDelete}
}
