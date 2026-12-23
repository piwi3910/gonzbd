package remotetest

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"golang.org/x/net/webdav"
)

// DAVServer is a WebDAV server over a real directory, mounted under /dav, for user gonzbd with
// password dav-pass. It records the Range header of every GET.
type DAVServer struct {
	*httptest.Server
	mu     sync.Mutex
	ranges []string
}

// Ranges lists the Range header of each GET the server answered ("" for none).
func (d *DAVServer) Ranges() []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]string(nil), d.ranges...)
}

// StartDAV starts the server, over TLS when tls is set; it is closed when the test ends.
func StartDAV(t *testing.T, root string, tls bool) *DAVServer {
	t.Helper()
	d := &DAVServer{}
	h := &webdav.Handler{Prefix: "/dav", FileSystem: webdav.Dir(root), LockSystem: webdav.NewMemLS()}
	wrap := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if u, p, ok := r.BasicAuth(); !ok || u != "gonzbd" || p != "dav-pass" {
			w.Header().Set("WWW-Authenticate", `Basic realm="dav"`)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.Method == http.MethodGet && !strings.HasSuffix(r.URL.Path, "/") {
			d.mu.Lock()
			d.ranges = append(d.ranges, r.Header.Get("Range"))
			d.mu.Unlock()
		}
		h.ServeHTTP(w, r)
	})
	if tls {
		d.Server = httptest.NewTLSServer(wrap)
	} else {
		d.Server = httptest.NewServer(wrap)
	}
	t.Cleanup(d.Close)
	return d
}
