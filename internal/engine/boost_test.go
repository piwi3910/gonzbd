package engine

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/nntptest"
	"github.com/piwi3910/gonzbd/internal/stream"
)

// streamRig is a job downloading one media file slowly, over one connection,
// and a stream service reading it.
type streamRig struct {
	v     *env
	eng   *Engine
	id    string
	data  []byte
	srv   *httptest.Server
	total int
}

const (
	rigArticles = 150
	rigArticle  = 20_000
)

func newStreamRig(t *testing.T) *streamRig {
	t.Helper()
	v := newEnv(t)
	rel := nntptest.GenerateRelease(7, nntptest.ReleaseSpec{
		Name: "show", ArticleSize: rigArticle,
		Files: []nntptest.FileSpec{{Name: "show.mkv", Size: rigArticle * rigArticles}},
	})
	s := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Latency: 20 * time.Millisecond})
	v.servers.set(dl.Server{ID: "a", Name: "a", Slots: 1, Fetcher: newConnFetcher(t, s.Addr(), 1)})
	j := v.submit("show", rel)
	eng := v.engine(nil)
	svc := stream.New(stream.Options{
		Live: eng, Jobs: v.repo, Store: v.st, Wait: 10 * time.Second,
		JobDir: func(id string) (string, error) { return eng.jobDir(id), nil },
	})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		svc.Serve(w, r, j.ID, r.URL.Query().Get("name"))
	}))
	t.Cleanup(srv.Close)
	rig := &streamRig{v: v, eng: eng, id: j.ID, data: rel.Files[0].Data, srv: srv, total: rigArticles}
	v.start(eng)
	deadline := time.Now().Add(5 * time.Second)
	for eng.runOf(j.ID) == nil {
		if time.Now().After(deadline) {
			t.Fatal("the job never started")
		}
		time.Sleep(5 * time.Millisecond)
	}
	return rig
}

func (g *streamRig) get(ctx context.Context, name, rng string) (*http.Response, error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, g.srv.URL+"/?name="+url.QueryEscape(name), nil)
	if rng != "" {
		req.Header.Set("Range", rng)
	}
	return http.DefaultClient.Do(req)
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

// TestStreamRangePriority: GONZBD-205. A range in the middle of a file that is
// still downloading is answered with exactly those bytes long before the rest
// has arrived, a bad range is refused with 416, names that leave the job are
// refused, and a reader that goes away drops its boost.
// Fails if: the articles of the range are not fetched first, a byte that is not written
// is sent, a bad range or a traversal is served, or a disconnect leaves the boost behind.
func TestStreamRangePriority(t *testing.T) {
	t.Run("middle", func(t *testing.T) {
		g := newStreamRig(t)
		from, to := int64(rigArticle*90+123), int64(rigArticle*93+456)
		start := time.Now()
		resp, err := g.get(context.Background(), "show.mkv", "bytes="+itoa(from)+"-"+itoa(to))
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		body, err := io.ReadAll(resp.Body)
		took := time.Since(start)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusPartialContent {
			t.Fatalf("status %d, want 206", resp.StatusCode)
		}
		if got, want := resp.Header.Get("Content-Range"), "bytes "+itoa(from)+"-"+itoa(to)+"/"+itoa(int64(len(g.data))); got != want {
			t.Errorf("Content-Range %q, want %q", got, want)
		}
		if resp.Header.Get("Accept-Ranges") != "bytes" || resp.Header.Get("Content-Type") != "video/x-matroska" {
			t.Errorf("headers %v", resp.Header)
		}
		if !bytes.Equal(body, g.data[from:to+1]) {
			t.Fatalf("the %d bytes of the range differ from the file", len(body))
		}
		r := g.eng.runOf(g.id)
		if r == nil {
			t.Fatalf("the job ended before the range was answered (%v)", took)
		}
		r.mu.Lock()
		done := r.nDone
		r.mu.Unlock()
		if done >= g.total-10 {
			t.Errorf("%d of %d articles were fetched when the range arrived: it was not fetched first", done, g.total)
		}
		if took > 2500*time.Millisecond {
			t.Errorf("the range took %v: a plain run of %d articles takes about %v", took, g.total, time.Duration(g.total)*20*time.Millisecond)
		}
		t.Logf("range of %d bytes after %v with %d of %d articles done", len(body), took, done, g.total)
	})
	t.Run("bad range", func(t *testing.T) {
		g := newStreamRig(t)
		for _, rng := range []string{"bytes=99999999-", "bytes=5-2", "bytes=abc", "bytes=-0"} {
			resp, err := g.get(context.Background(), "show.mkv", rng)
			if err != nil {
				t.Fatal(err)
			}
			_ = resp.Body.Close()
			if resp.StatusCode != http.StatusRequestedRangeNotSatisfiable {
				t.Errorf("%s: status %d, want 416", rng, resp.StatusCode)
			}
			if got := resp.Header.Get("Content-Range"); got != "bytes */"+itoa(int64(len(g.data))) {
				t.Errorf("%s: Content-Range %q", rng, got)
			}
		}
	})
	t.Run("traversal", func(t *testing.T) {
		g := newStreamRig(t)
		for name, want := range map[string]int{
			"../show.mkv": 400, "/etc/passwd.mkv": 400, "a/../../x.mkv": 400, "..": 400, "": 400,
			"show.txt": 415, "nosuch.mkv": 404,
		} {
			resp, err := g.get(context.Background(), name, "")
			if err != nil {
				t.Fatal(err)
			}
			_ = resp.Body.Close()
			if resp.StatusCode != want {
				t.Errorf("%q: status %d, want %d", name, resp.StatusCode, want)
			}
		}
	})
	t.Run("disconnect", func(t *testing.T) {
		g := newStreamRig(t)
		ctx, cancel := context.WithCancel(context.Background())
		resp, err := g.get(ctx, "show.mkv", "bytes="+itoa(rigArticle*100)+"-")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.ReadFull(resp.Body, make([]byte, 1000)); err != nil {
			t.Fatal(err)
		}
		r := g.eng.runOf(g.id)
		if b, _ := r.boostCount(); b == 0 {
			t.Fatal("a reader is streaming but nothing is boosted")
		}
		cancel()
		_ = resp.Body.Close()
		deadline := time.Now().Add(3 * time.Second)
		for {
			b, h := r.boostCount()
			if b == 0 && h == 0 {
				break
			}
			if time.Now().After(deadline) {
				t.Fatalf("after the client went away %d boosts and %d hot articles remain", b, h)
			}
			time.Sleep(10 * time.Millisecond)
		}
	})
}
