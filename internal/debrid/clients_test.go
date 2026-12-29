package debrid_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/piwi3910/gonzo/internal/debrid"
	"github.com/piwi3910/gonzo/internal/debrid/debridtest"
	"github.com/piwi3910/gonzo/internal/job"
)

// Each client adds a magnet, a .torrent file and a hoster link, polls the item through its states,
// turns a file into an address that serves the bytes, and deletes the item.
func TestDebridClients(t *testing.T) {
	for _, svc := range debrid.Services {
		t.Run(string(svc), func(t *testing.T) {
			acc, _ := openAccounts(t)
			fake := debridtest.New(t, svc)
			fake.Files["a.bin"] = []byte("0123456789")
			fake.Files["b.bin"] = []byte("abcdef")
			fake.Hosters["https://hoster.example/f/1"] = "a.bin"
			m := managerFor(t, acc, fake)
			ctx := context.Background()
			cl, err := m.For(debrid.Account{Name: "x", Service: svc, Token: debridtest.Token})
			if err != nil {
				t.Fatal(err)
			}

			for _, in := range []debrid.Input{
				{Kind: job.DebridMagnet, Magnet: "magnet:?xt=urn:btih:abc&tr=http%3A%2F%2Ftracker.example%2Fannounce%3Fpasskey%3DSECRET"},
				{Kind: job.DebridTorrent, Torrent: []byte("d4:infod4:name1:xee"), Name: "x"},
			} {
				add, err := cl.Add(ctx, in)
				if err != nil || add.RemoteID == "" {
					t.Fatalf("add %s: %+v %v", in.Kind, add, err)
				}
				var seen []debrid.State
				var st debrid.Status
				for i := 0; i < 8; i++ {
					if st, err = cl.Status(ctx, add.RemoteID, false); err != nil {
						t.Fatal(err)
					}
					seen = append(seen, st.State)
					if st.State == debrid.StateReady {
						break
					}
				}
				if st.State != debrid.StateReady || len(st.Files) != 2 {
					t.Fatalf("%s: states %v, status %+v", in.Kind, seen, st)
				}
				if seen[0] != debrid.StateQueued {
					t.Errorf("the first poll should be queued: %v", seen)
				}
				sawDownloading := false
				for _, s := range seen {
					sawDownloading = sawDownloading || s == debrid.StateDownloading
				}
				if !sawDownloading {
					t.Errorf("no downloading state: %v", seen)
				}
				for _, f := range st.Files {
					if f.Name == "" || f.Size == 0 {
						t.Errorf("file without name or size: %+v", f)
					}
					addr, err := cl.Resolve(ctx, add.RemoteID, false, f)
					if err != nil {
						t.Fatal(err)
					}
					resp, err := http.Get(addr) //nolint:gosec // the test server
					if err != nil {
						t.Fatal(err)
					}
					body, _ := io.ReadAll(resp.Body)
					_ = resp.Body.Close()
					if string(body) != string(fake.Files[f.Name]) {
						t.Errorf("%s served %q", f.Name, body)
					}
				}
				if err := cl.Delete(ctx, add.RemoteID, false); err != nil {
					t.Fatal(err)
				}
			}
			added, deleted := fake.Snapshot()
			if len(added) != 2 || !strings.HasPrefix(added[0], "magnet:?xt=urn:btih:abc") || !strings.HasPrefix(added[1], "torrent:") {
				t.Errorf("added = %v", added)
			}
			if len(deleted) != 2 {
				t.Errorf("deleted = %v", deleted)
			}

			// A hoster link.
			if svc != debrid.TorBox {
				add, err := cl.Add(ctx, debrid.Input{Kind: job.DebridLink, Link: "https://hoster.example/f/1"})
				if err != nil || len(add.Ready) != 1 || add.Ready[0].Name != "a.bin" || add.Ready[0].Size != 10 {
					t.Fatalf("hoster link: %+v %v", add, err)
				}
				addr, err := cl.Resolve(ctx, "", true, add.Ready[0])
				if err != nil || !strings.Contains(addr, "/dl/a.bin") {
					t.Errorf("resolve: %q %v", addr, err)
				}
				if _, err := cl.Add(ctx, debrid.Input{Kind: job.DebridLink, Link: "https://hoster.example/unknown"}); err == nil {
					t.Error("a link the service cannot handle was accepted")
				}
			}

			if svc == debrid.TorBox { // a hoster link goes through the web downloads and is polled
				add, err := cl.Add(ctx, debrid.Input{Kind: job.DebridLink, Link: "https://hoster.example/f/1"})
				if err != nil || add.RemoteID == "" {
					t.Fatalf("web download: %+v %v", add, err)
				}
				var st debrid.Status
				for i := 0; i < 6 && st.State != debrid.StateReady; i++ {
					if st, err = cl.Status(ctx, add.RemoteID, true); err != nil {
						t.Fatal(err)
					}
				}
				if st.State != debrid.StateReady {
					t.Fatalf("web download status: %+v", st)
				}
				if err := cl.Delete(ctx, add.RemoteID, true); err != nil {
					t.Fatal(err)
				}
			}

			// An item that ends in the service's error state.
			fake.FailItems = true
			add, _ := cl.Add(ctx, debrid.Input{Kind: job.DebridMagnet, Magnet: "magnet:?xt=urn:btih:def"})
			var st debrid.Status
			for i := 0; i < 4 && st.State != debrid.StateFailed; i++ {
				st, err = cl.Status(ctx, add.RemoteID, false)
				if err != nil {
					t.Fatal(err)
				}
			}
			if st.State != debrid.StateFailed || st.Message == "" {
				t.Errorf("failed item: %+v", st)
			}
		})
	}
}

// Each client asks the service's own cache call, as its documentation describes, and tells a cached
// torrent from an uncached one; Real-Debrid and AllDebrid have no cache check and say so.
func TestDebridClientsCached(t *testing.T) {
	const have, miss = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	for _, svc := range debrid.Services {
		t.Run(string(svc), func(t *testing.T) {
			acc, _ := openAccounts(t)
			fake := debridtest.New(t, svc)
			fake.SetCached(have)
			m := managerFor(t, acc, fake)
			ctx := context.Background()
			cl, err := m.For(debrid.Account{Name: "x", Service: svc, Token: debridtest.Token})
			if err != nil {
				t.Fatal(err)
			}
			got, err := cl.Cached(ctx, []string{strings.ToUpper(have), miss, have})
			if !svc.CacheCheck() {
				if !errors.Is(err, debrid.ErrNoCacheCheck) || len(fake.CallList()) != 0 {
					t.Errorf("a service without a check: %v, %d calls", err, len(fake.CallList()))
				}
				return
			}
			if err != nil || len(got) != 2 || got[have] != debrid.CacheCached || got[miss] != debrid.CacheNotCached {
				t.Fatalf("cached: %v %v", got, err)
			}
			if calls := fake.CallList(); len(calls) != 1 {
				t.Errorf("one request for a batch, got %v", calls)
			}
			fake.SetCacheFail(true)
			if _, err := cl.Cached(ctx, []string{have}); err == nil {
				t.Error("a failing cache check is not an error")
			}
			bad, _ := m.For(debrid.Account{Name: "x", Service: svc, Token: "wrong"})
			if _, err := bad.Cached(ctx, []string{have}); !errors.Is(err, debrid.ErrAuth) {
				t.Errorf("a wrong token: %v", err)
			}
		})
	}
}
