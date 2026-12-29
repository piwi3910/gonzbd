package httpdl

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/outbound"
)

// TestSpeedTestHTTPGuards: the http speed test follows the rules of web downloads: http and https only,
// the address policy, a host's saved credentials and the checks on a redirect, the per-host limit and no
// secret in what it reports.
func TestSpeedTestHTTPGuards(t *testing.T) {
	data := payload(300<<10, 7)
	srv := newFileServer(t, data, true)
	ctx := context.Background()
	e := newEnv(t, srv)

	t.Run("fetches a file and counts nothing", func(t *testing.T) {
		d := New(e.opt)
		res, err := d.Probe(ctx, srv.URL+"/file.bin?token=abc", 1<<20, 5*time.Second)
		if err != nil || res.Bytes != int64(len(data)) || res.Capped || strings.Contains(res.URL, "abc") {
			t.Fatalf("got %+v, %v", res, err)
		}
		if d.Bytes() != 0 {
			t.Errorf("the statistics counted %d bytes of a test", d.Bytes())
		}
	})

	t.Run("stops at its byte limit", func(t *testing.T) {
		res, err := New(e.opt).Probe(ctx, srv.URL+"/file.bin", 100<<10, 5*time.Second)
		if err != nil || res.Bytes != 100<<10 || !res.Capped {
			t.Fatalf("got %+v, %v", res, err)
		}
	})

	t.Run("only http and https", func(t *testing.T) {
		for _, raw := range []string{"file:///etc/passwd", "ftp://host/file", "gopher://host/x", "//host/file", "http:///nohost", "host/file"} {
			if _, err := New(e.opt).Probe(ctx, raw, 1<<20, time.Second); !errors.Is(err, ErrAddress) {
				t.Errorf("%q: got %v", raw, err)
			}
		}
	})

	t.Run("a private address is refused unless web downloads may reach one", func(t *testing.T) {
		o := e.opt
		o.Client.Guard = outbound.Guard{AllowPrivate: func(context.Context) bool { return false }}
		if _, err := New(o).Probe(ctx, srv.URL+"/file.bin", 1<<20, 5*time.Second); !errors.Is(err, outbound.ErrBlocked) {
			t.Fatalf("got %v", err)
		}
	})

	t.Run("a redirect to another scheme or a private address is refused", func(t *testing.T) {
		to := ""
		rd := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, to, http.StatusFound) }))
		defer rd.Close()
		to = "ftp://example.org/file"
		if _, err := New(e.opt).Probe(ctx, rd.URL+"/x", 1<<20, 5*time.Second); err == nil || !strings.Contains(err.Error(), "scheme") {
			t.Errorf("ftp redirect: got %v", err)
		}
		to = srv.URL + "/file.bin"
		o := e.opt
		o.Client.Guard = outbound.Guard{AllowPrivate: func(context.Context) bool { return false }}
		if _, err := New(o).Probe(ctx, rd.URL+"/x", 1<<20, 5*time.Second); !errors.Is(err, outbound.ErrBlocked) {
			t.Errorf("private redirect: got %v", err)
		}
	})

	t.Run("the credentials of the host are sent to it only", func(t *testing.T) {
		d := New(e.opt)
		host := strings.TrimPrefix(srv.URL, "http://")
		if err := d.Sites().Put(ctx, Site{Host: host, Headers: map[string]string{"X-Api-Key": "k1"}}); err != nil {
			t.Fatal(err)
		}
		other := newFileServer(t, data, true)
		to := other.URL + "/file.bin"
		rd := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/start" {
				http.Redirect(w, r, to, http.StatusFound)
			}
		}))
		defer rd.Close()
		if _, err := d.Probe(ctx, srv.URL+"/file.bin", 1<<20, 5*time.Second); err != nil {
			t.Fatal(err)
		}
		if got := srv.fileRequests(); len(got) == 0 || got[len(got)-1].custom != "k1" {
			t.Fatalf("the host did not get its credentials: %+v", got)
		}
		if err := d.Sites().Put(ctx, Site{Host: strings.TrimPrefix(rd.URL, "http://"), Headers: map[string]string{"X-Api-Key": "k2"}}); err != nil {
			t.Fatal(err)
		}
		if _, err := d.Probe(ctx, rd.URL+"/start", 1<<20, 5*time.Second); err != nil {
			t.Fatal(err)
		}
		if got := other.fileRequests(); len(got) != 1 || got[0].custom != "" {
			t.Fatalf("the credentials followed a redirect to another host: %+v", got)
		}
	})

	t.Run("a bad status", func(t *testing.T) {
		srv.set(func() { srv.status = http.StatusForbidden })
		defer srv.set(func() { srv.status = 0 })
		var se *StatusError
		if _, err := New(e.opt).Probe(ctx, srv.URL+"/file.bin", 1<<20, 5*time.Second); !errors.As(err, &se) || se.Status != 403 {
			t.Fatalf("got %v", err)
		}
	})

	t.Run("never waits for a connection the jobs hold", func(t *testing.T) {
		o := e.opt
		o.PerHost = func() int { return 1 }
		d := New(o)
		sem := d.hostSem(strings.ToLower(strings.TrimPrefix(srv.URL, "http://")))
		if !sem.tryAcquire() {
			t.Fatal("no slot to take")
		}
		start := time.Now()
		if _, err := d.Probe(ctx, srv.URL+"/file.bin", 1<<20, 5*time.Second); !errors.Is(err, ErrBusy) {
			t.Fatalf("got %v", err)
		}
		if time.Since(start) > time.Second {
			t.Error("the test waited for the slot")
		}
		sem.release()
		if _, err := d.Probe(ctx, srv.URL+"/file.bin", 1<<20, 5*time.Second); err != nil {
			t.Fatalf("after the job let go: %v", err)
		}
		if sem.used != 0 {
			t.Errorf("the test kept %d slots", sem.used)
		}
	})
}
