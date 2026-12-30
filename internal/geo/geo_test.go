package geo

import (
	"context"
	"errors"
	"go/parser"
	"go/token"
	"net"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestGeoLookup(t *testing.T) {
	db := fixture(t)
	if !db.Available() || db.Built().IsZero() {
		t.Fatalf("Available=%v Built=%v", db.Available(), db.Built())
	}
	cases := []struct{ ip, want string }{
		{"8.8.8.8", "US"},
		{"1.2.3.4", "AU"},
		{"2001:4860:4860::8888", "CA"},
		{"2a00:1450::1", "IE"},    // upper-cased
		{"::ffff:8.8.8.8", "US"},  // IPv4-mapped IPv6 is an IPv4 address
		{"9.9.9.9", Unknown},      // only listed as ::ffff:9.9.9.0/120, which is not IPv4 space
		{"8.8.9.9", Unknown},      // no entry
		{"2606:4700::1", Unknown}, // no entry
		{"10.1.2.3", Unknown},     // private, even though the file lists it
		{"127.0.0.1", Unknown},    // loopback
		{"::1", Unknown},          // loopback v6
		{"169.254.1.1", Unknown},  // link-local
		{"fe80::1%eth0", Unknown}, // link-local v6 with a zone
		{"fc00::1", Unknown},      // unique local
		{"224.0.0.1", Unknown},    // multicast
		{"0.0.0.0", Unknown},      // unspecified
	}
	for _, c := range cases {
		if got := db.Lookup(netip.MustParseAddr(c.ip)); got != c.want {
			t.Errorf("Lookup(%s) = %q, want %q", c.ip, got, c.want)
		}
	}
	if got := db.Lookup(netip.Addr{}); got != Unknown {
		t.Errorf("invalid address = %q", got)
	}
}

// A lookup, and the whole package, must not reach the network: the data is a
// file in the image, never fetched.
func TestGeoLookupNoNetwork(t *testing.T) {
	fail := func(string) error { t.Error("the network was used"); return errors.New("no network") }
	oldT, oldR := http.DefaultTransport, net.DefaultResolver
	http.DefaultTransport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return nil, fail(r.URL.String())
	})
	net.DefaultResolver = &net.Resolver{PreferGo: true, Dial: func(context.Context, string, string) (net.Conn, error) {
		return nil, fail("resolver")
	}}
	t.Cleanup(func() { http.DefaultTransport, net.DefaultResolver = oldT, oldR })

	db := fixture(t)
	for i := 0; i < 100; i++ {
		if db.Lookup(netip.MustParseAddr("8.8.8.8")) != "US" {
			t.Fatal("lookup failed")
		}
	}

	// And by construction: the package imports nothing that dials.
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		af, err := parser.ParseFile(token.NewFileSet(), f, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, im := range af.Imports {
			p, _ := strconv.Unquote(im.Path.Value)
			if p == "net" || strings.HasPrefix(p, "net/http") || p == "crypto/tls" {
				t.Errorf("%s imports %s", f, p)
			}
		}
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// A binary or image without the file starts normally: Open reports it, and
// the nil DB the caller keeps answers every lookup with Unknown.
func TestGeoMissingFileDegrades(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "nope.mmdb"))
	if !errors.Is(err, ErrMissing) || db != nil {
		t.Fatalf("Open = %v, %v", db, err)
	}
	if db.Available() || db.Built().IsZero() == false || db.Lookup(netip.MustParseAddr("8.8.8.8")) != Unknown || db.Close() != nil {
		t.Error("a nil DB must be an unavailable lookup")
	}
	// A file that is not a database, or not a country database, is an error too, not a panic.
	junk := filepath.Join(t.TempDir(), "junk.mmdb")
	if err := os.WriteFile(junk, []byte("not a database"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(junk); err == nil || errors.Is(err, ErrMissing) {
		t.Errorf("junk file: %v", err)
	}
	if _, err := Open(writeFixture(t, "GeoLite2-ASN", map[string]string{"8.8.8.0/24": "US"})); err == nil {
		t.Error("a database of another type must be refused")
	}
}
