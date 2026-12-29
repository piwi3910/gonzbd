package httpdl

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"syscall"
	"time"

	"github.com/piwi3910/gonzo/internal/dscp"
	"github.com/piwi3910/gonzo/internal/netdns"
	"github.com/piwi3910/gonzo/internal/outbound"
)

const maxRedirects = 10

// ClientOptions configure the HTTP client of the downloader.
type ClientOptions struct {
	// Guard is the outbound proxy and the address policy; every request goes through it.
	Guard outbound.Guard
	// TLSConfig customises certificate verification (tests add a root CA); nil uses the system
	// roots. Verification is always on.
	TLSConfig *tls.Config
	// Marker marks the sockets with their DSCP value; nil marks nothing.
	Marker *dscp.Marker
	// Sites supplies the credentials of a host; nil sends none.
	Sites *Sites
}

type siteKey struct{}

// siteHeaders is what a request carries for its first host: the names of the headers a site set, so
// a redirect to another host can drop them.
type siteHeaders struct {
	host  string
	names []string
}

// newClient builds the client. It follows redirects (at most maxRedirects, http and https only),
// sends a host's own credentials to that host only, and has no overall timeout: a download takes as
// long as it takes, and a stall is caught by the reader (see stallReader).
func newClient(o ClientOptions) *http.Client {
	d := &net.Dialer{
		Timeout: 15 * time.Second,
		ControlContext: func(ctx context.Context, network, address string, rc syscall.RawConn) error {
			if err := o.Guard.Control(ctx, network, address, rc); err != nil {
				return err
			}
			if o.Marker != nil {
				return o.Marker.Control(dscp.Download)(network, address, rc)
			}
			return nil
		},
	}
	tr := &http.Transport{
		Proxy:                 o.Guard.ProxyFor,
		DialContext:           netdns.Dial(d),
		TLSClientConfig:       o.TLSConfig,
		TLSHandshakeTimeout:   15 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
		MaxIdleConnsPerHost:   16,
		IdleConnTimeout:       60 * time.Second,
		// A file is not worth compressing: a range of a gzip stream cannot be resumed, and the
		// size the server states is the size of the file.
		DisableCompression: true,
		ForceAttemptHTTP2:  false,
	}
	return &http.Client{
		Transport: tr,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= maxRedirects {
				return fmt.Errorf("stopped after %d redirects", maxRedirects)
			}
			if err := checkScheme(req.URL); err != nil {
				return err
			}
			if sh, _ := req.Context().Value(siteKey{}).(*siteHeaders); sh != nil && !strings.EqualFold(req.URL.Host, sh.host) {
				// Credentials belong to the host they were set for. Cookie and Authorization are also
				// dropped by net/http on a change of domain; the custom headers are dropped here.
				for _, n := range sh.names {
					req.Header.Del(n)
				}
				req.Header.Del("Cookie")
				req.Header.Del("Authorization")
				if o.Sites != nil {
					if s, ok := o.Sites.Lookup(req.Context(), req.URL.Host); ok {
						applySite(req, s)
					}
				}
			}
			return nil
		},
	}
}

// checkScheme accepts only http and https addresses with a host.
func checkScheme(u *url.URL) error {
	switch strings.ToLower(u.Scheme) {
	case "http", "https":
	case "":
		return errors.New("the address has no scheme; only http and https addresses are downloaded")
	default:
		return fmt.Errorf("unsupported address scheme %q: only http and https addresses are downloaded", u.Scheme)
	}
	if u.Hostname() == "" {
		return errors.New("the address has no host")
	}
	return nil
}

// applySite sets the headers and the cookie of s on req.
func applySite(req *http.Request, s Site) {
	for k, v := range s.Headers {
		req.Header.Set(k, v)
	}
	if s.Cookie != "" {
		req.Header.Set("Cookie", s.Cookie)
	}
}

// unwrapURLError drops the *url.Error wrapper, whose text repeats the full request URL, secrets
// included.
func unwrapURLError(err error) error {
	var ue *url.Error
	if errors.As(err, &ue) {
		return ue.Err
	}
	return err
}
