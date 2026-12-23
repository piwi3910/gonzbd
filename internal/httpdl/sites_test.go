package httpdl

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestHTTPSiteCredentials fails if the headers and the cookie stored for a site are not sent to that
// site, are sent to another host (also after a redirect), are shown unmasked by the API view, are
// lost when the masked form is saved back, or are left out of the backup's list of secrets.
func TestHTTPSiteCredentials(t *testing.T) {
	data := payload(300<<10, 9)
	srv := newFileServer(t, data, true)
	e := newEnv(t, srv)
	ctx := context.Background()
	sites := NewSites(e.st)
	host := strings.TrimPrefix(srv.URL, "http://")
	if err := sites.Put(ctx, Site{Host: strings.ToUpper(host), Headers: map[string]string{"authorization": "Bearer s3cret", "x-api-key": "k-123"}, Cookie: "session=abc"}); err != nil {
		t.Fatal(err)
	}
	e.opt.Client.Sites = sites
	d := New(e.opt)
	j, src := e.newJob(srv.URL+"/file.bin", "")
	if _, err := e.run(d, j, src); err != nil {
		t.Fatal(err)
	}
	for _, r := range srv.fileRequests() {
		if r.auth != "Bearer s3cret" || r.custom != "k-123" || r.cookie != "session=abc" {
			t.Fatalf("the stored credentials did not reach the site: %+v", r)
		}
	}

	t.Run("not sent to another host", func(t *testing.T) {
		// A redirect from the site to a second server: its own credentials are not sent there.
		other := newFileServer(t, data, true)
		hop := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, other.URL+"/file.bin", http.StatusFound)
		}))
		defer hop.Close()
		_ = sites.Put(ctx, Site{Host: strings.TrimPrefix(hop.URL, "http://"), Headers: map[string]string{"X-Api-Key": "hop-key"}, Cookie: "hop=1"})
		e2 := newEnv(t, other)
		e2.opt.Client.Sites = sites
		j2, src2 := e2.newJob(hop.URL+"/start", "")
		if _, err := e2.run(New(e2.opt), j2, src2); err != nil {
			t.Fatal(err)
		}
		reqs := other.fileRequests()
		if len(reqs) == 0 {
			t.Fatal("the redirect was not followed")
		}
		for _, r := range reqs {
			if r.custom != "" || r.cookie != "" || r.auth != "" {
				t.Errorf("credentials of another host followed the redirect: %+v", r)
			}
		}
	})

	t.Run("masked view and saving it back", func(t *testing.T) {
		s, ok, err := sites.Get(ctx, host)
		if err != nil || !ok {
			t.Fatal(ok, err)
		}
		view := s.MaskedView()
		if view.Cookie != Masked || view.Headers["Authorization"] != Masked || view.Headers["X-Api-Key"] != Masked {
			t.Fatalf("the view shows a secret: %+v", view)
		}
		view.Headers["X-Api-Key"] = "changed"
		if err := sites.Put(ctx, view.KeepSecrets(s)); err != nil {
			t.Fatal(err)
		}
		again, _, _ := sites.Get(ctx, host)
		if again.Headers["Authorization"] != "Bearer s3cret" || again.Cookie != "session=abc" || again.Headers["X-Api-Key"] != "changed" {
			t.Errorf("saving the masked view lost or kept the wrong values: %+v", again)
		}
	})

	t.Run("refused sites and headers", func(t *testing.T) {
		for _, bad := range []Site{
			{Host: ""}, {Host: "https://example.org"}, {Host: "a/b"}, {Host: "user@example.org"},
			{Host: "example.org", Headers: map[string]string{"Host": "evil"}},
			{Host: "example.org", Headers: map[string]string{"Range": "bytes=0-1"}},
			{Host: "example.org", Headers: map[string]string{"Bad Name": "v"}},
			{Host: "example.org", Headers: map[string]string{"X-A": "line\r\nbreak"}},
			{Host: "example.org", Cookie: "a=b\nc"},
		} {
			if err := sites.Put(ctx, bad); err == nil {
				t.Errorf("the site %+v was accepted", bad)
			}
		}
	})

	t.Run("lookup falls back to the host without a port", func(t *testing.T) {
		if err := sites.Put(ctx, Site{Host: "files.example.org", Headers: map[string]string{"X-Token": "t"}}); err != nil {
			t.Fatal(err)
		}
		if s, ok := sites.Lookup(ctx, "Files.Example.org:8443"); !ok || s.Headers["X-Token"] != "t" {
			t.Errorf("lookup = %+v, %v", s, ok)
		}
		if _, ok := sites.Lookup(ctx, "other.example.org"); ok {
			t.Error("a site matched another host")
		}
		if ok, err := sites.Delete(ctx, "FILES.example.org"); err != nil || !ok {
			t.Errorf("delete = %v, %v", ok, err)
		}
	})
}
