package intake

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/anacrolix/torrent/metainfo"

	"github.com/piwi3910/gonzbd/internal/job"
)

// TestTorrentLinkResolve: the download link of an indexer does not end in .torrent and may answer a magnet link
// instead of a file. ResolveTorrentLink returns the file or the magnet link (also when the server redirects to
// one), a page that is no torrent is refused, a private host is reached only when its host:port is trusted, and
// the submission made from the answer is a torrent job whose source shows no passkey.
// Fails if a redirect to a magnet link is an error, a link without the .torrent suffix is refused, the answer of
// an indexer's error page is taken for a torrent, or the trust does not decide the private address.
func TestTorrentLinkResolve(t *testing.T) {
	file := torrentFile(t, "Show.S01", []metainfo.FileInfo{{Length: 100, Path: []string{"a.mkv"}}})
	magnet := "magnet:?xt=urn:btih:" + strings.Repeat("ab", 20) + "&dn=Show.S02&tr=http%3A%2F%2Ftracker.test%2Fa%3Fpasskey%3DSECRETPASS"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/dl/file":
			_, _ = w.Write(file)
		case "/dl/magnet":
			http.Redirect(w, r, magnet, http.StatusFound)
		case "/dl/page":
			_, _ = w.Write([]byte("<html>login</html>"))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	su, _ := url.Parse(srv.URL)
	trust := []string{HostPort(su)}
	env := newEnv(t, func(o *Options) { o.Torrents = true })
	ctx := context.Background()

	tl, err := env.svc.ResolveTorrentLink(ctx, srv.URL+"/dl/file?apikey=KEY&file=Show", trust)
	if err != nil || len(tl.File) == 0 || tl.Magnet != "" {
		t.Fatalf("a file at a link without .torrent: %+v %v", tl, err)
	}
	tl, err = env.svc.ResolveTorrentLink(ctx, srv.URL+"/dl/magnet?apikey=KEY", trust)
	if err != nil || tl.Magnet != magnet || tl.File != nil {
		t.Fatalf("a redirect to a magnet link: %+v %v", tl, err)
	}
	if tl, err = env.svc.ResolveTorrentLink(ctx, magnet, nil); err != nil || tl.Magnet != magnet {
		t.Fatalf("a magnet link: %+v %v", tl, err)
	}
	var ie *InputError
	if _, err = env.svc.ResolveTorrentLink(ctx, srv.URL+"/dl/page", trust); !errors.As(err, &ie) || ie.Title != "not a torrent file" {
		t.Errorf("a page: %v", err)
	}
	if _, err = env.svc.ResolveTorrentLink(ctx, srv.URL+"/dl/file?apikey=KEY", nil); err == nil || strings.Contains(err.Error(), "KEY") {
		t.Errorf("a private host that is not trusted is refused, with no key in the message: %v", err)
	}
	if _, err = env.svc.ResolveTorrentLink(ctx, "ftp://x/y", nil); !errors.As(err, &ie) {
		t.Errorf("a scheme: %v", err)
	}

	// The job: the same torrent from two submissions is one job, the second a duplicate.
	tl, _ = env.svc.ResolveTorrentLink(ctx, srv.URL+"/dl/magnet", trust)
	ids, err := env.svc.Submit(ctx, TorrentSubmission(Submission{Name: "Show.S02.1080p"}, tl))
	if err != nil || len(ids) != 1 {
		t.Fatalf("submit: %v %v", ids, err)
	}
	j, _ := env.jobs.Get(ctx, ids[0])
	if j.Kind != job.KindTorrent || j.Name != "Show.S02.1080p" || strings.Contains(j.Source, "SECRETPASS") {
		t.Errorf("job: %+v", j)
	}
	var dup *ErrDuplicate
	if _, err = env.svc.Submit(ctx, TorrentSubmission(Submission{Name: "again"}, tl)); !errors.As(err, &dup) {
		t.Errorf("the same info hash: %v", err)
	}
	tl, _ = env.svc.ResolveTorrentLink(ctx, srv.URL+"/dl/file", trust)
	if ids, err = env.svc.Submit(ctx, TorrentSubmission(Submission{Name: "Show.S01"}, tl)); err != nil || len(ids) != 1 {
		t.Fatalf("submit a file: %v %v", ids, err)
	}
	if j, _ = env.jobs.Get(ctx, ids[0]); j.Kind != job.KindTorrent || j.Bytes != 100 {
		t.Errorf("job: %+v", j)
	}
}
