package engine

import (
	"context"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nntptest"
)

type verifiedLog struct {
	mu   sync.Mutex
	seen map[string]string // path base -> name in the output
}

func (l *verifiedLog) add(_ job.Job, path, name string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.seen == nil {
		l.seen = map[string]string{}
	}
	i := strings.LastIndexByte(path, '/')
	l.seen[path[i+1:]] = name
}

func (l *verifiedLog) names() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	var out []string
	for k, v := range l.seen {
		out = append(out, k+"="+v)
	}
	sort.Strings(out)
	return out
}

// TestFileVerifiedHook: GONZBD-188. OnFileVerified reports a data file only
// when it is complete and verified: with PAR2 data every slice of the file
// matched the set (reported under the set's name), without it every article
// matched its size and CRC. A file whose slices do not match, and the PAR2
// files themselves, are never reported.
// Fails if a damaged file, an index or a recovery volume is reported, or a
// healthy file is not.
func TestFileVerifiedHook(t *testing.T) {
	t.Run("par2 healthy", func(t *testing.T) {
		v := newEnv(t)
		pr := newP2Release(t, 71, threeFiles, []int{2, 4}, 30_000, nil, nil)
		serversFor(v, t, pr.rel, nntptest.Options{}, 4, nil)
		j := v.submit("healthy", pr.rel)
		var log verifiedLog
		pe := newP2Env(t, v, func(o *Options) { o.OnFileVerified = log.add })
		v.start(pe.e)
		pe.wait(t, j.ID)
		want := []string{"a.bin=a.bin", "b.bin=b.bin", "c.bin=c.bin"}
		if got := log.names(); strings.Join(got, ",") != strings.Join(want, ",") {
			t.Fatalf("verified %v, want %v", got, want)
		}
	})
	t.Run("par2 damaged file", func(t *testing.T) {
		v := newEnv(t)
		pr := newP2Release(t, 73, threeFiles, []int{2, 4}, 30_000, func(name string, d []byte) {
			if name == "b.bin" {
				flip(d, 100_000)
			}
		}, nil)
		serversFor(v, t, pr.rel, nntptest.Options{}, 4, nil)
		j := v.submit("damaged", pr.rel)
		var log verifiedLog
		pe := newP2Env(t, v, func(o *Options) { o.OnFileVerified = log.add })
		v.start(pe.e)
		pe.wait(t, j.ID)
		want := []string{"a.bin=a.bin", "c.bin=c.bin"}
		if got := log.names(); strings.Join(got, ",") != strings.Join(want, ",") {
			t.Fatalf("verified %v, want %v (the damaged file must not be reported)", got, want)
		}
	})
	t.Run("par2 obfuscated names", func(t *testing.T) {
		v := newEnv(t)
		pr := newP2Release(t, 74, threeFiles, []int{2}, 30_000, nil, func(n string) string { return "x" + n + ".dat" })
		serversFor(v, t, pr.rel, nntptest.Options{}, 4, nil)
		j := v.submit("obfuscated", pr.rel)
		var log verifiedLog
		pe := newP2Env(t, v, func(o *Options) { o.OnFileVerified = log.add })
		v.start(pe.e)
		pe.wait(t, j.ID)
		want := []string{"xa.bin.dat=a.bin", "xb.bin.dat=b.bin", "xc.bin.dat=c.bin"}
		if got := log.names(); strings.Join(got, ",") != strings.Join(want, ",") {
			t.Fatalf("verified %v, want %v (the set's names)", got, want)
		}
	})
	t.Run("no par2", func(t *testing.T) {
		v := newEnv(t)
		rel := smallRelease(41)
		oneServer(v, t, rel, nntptest.Options{}, 4)
		j := v.submit("plain", rel)
		var log verifiedLog
		handed := make(chan string, 1)
		e := v.engine(func(o *Options) {
			o.OnFileVerified = log.add
			o.OnDownloaded = func(_ context.Context, id string) { handed <- id }
		})
		v.start(e)
		<-handed
		var want []string
		for _, f := range rel.Files {
			want = append(want, f.Name+"="+f.Name)
		}
		sort.Strings(want)
		if got := log.names(); strings.Join(got, ",") != strings.Join(want, ",") {
			t.Fatalf("verified %v, want %v", got, want)
		}
		_ = j
	})
}

// TestReleaseMemoryAtHandoff: when the only running download ends, the engine
// gives the download's memory back as the job is handed to post-processing,
// and not again within releaseMemoryEvery.
func TestReleaseMemoryAtHandoff(t *testing.T) {
	v := newEnv(t)
	rel := smallRelease(43)
	oneServer(v, t, rel, nntptest.Options{}, 4)
	v.submit("release", rel)
	released := make(chan struct{}, 4)
	handed := make(chan string, 1)
	e := v.engine(func(o *Options) {
		o.ReleaseMemory = func() { released <- struct{}{} }
		o.OnDownloaded = func(_ context.Context, id string) { handed <- id }
	})
	v.start(e)
	<-handed
	select {
	case <-released:
	case <-time.After(5 * time.Second):
		t.Fatal("no release when the last download ended")
	}
	e.releaseIdleMemory() // within releaseMemoryEvery of the last one
	select {
	case <-released:
		t.Fatal("a second release inside the interval")
	case <-time.After(200 * time.Millisecond):
	}
}
