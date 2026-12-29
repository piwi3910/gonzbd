package plugins

import (
	"context"
	"errors"
	"fmt"
	"github.com/piwi3910/gonzo/internal/netdns"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/piwi3910/gonzo/internal/outbound"
)

// HTTP bounds of the plugin host call.
const (
	MaxFetchBody     = 1 << 20
	MaxFetchReqBody  = 256 << 10
	MaxFetchTimeout  = 10 * time.Second
	maxFetchRedirect = 3
	maxFetchHeaders  = 20
)

// validKVKey reports whether k can be a key: 1 to MaxKVKeyBytes bytes of text without control characters.
func validKVKey(k string) bool {
	return k != "" && len(k) <= MaxKVKeyBytes && utf8.ValidString(k) && !strings.ContainsFunc(k, func(r rune) bool { return r < ' ' || r == 0x7f })
}

// opKV runs the key-value operations.
func (h *Host) opKV(ctx context.Context, op string, args []byte) (any, error) {
	var a struct {
		Key    string  `json:"key"`
		Value  *string `json:"value"`
		Prefix string  `json:"prefix"`
	}
	if err := decodeArgs(args, &a); err != nil {
		return nil, err
	}
	id := h.p.manifest.ID
	if op == "kv.list" {
		if len(a.Prefix) > MaxKVKeyBytes {
			return nil, herr(CodeBadRequest, "prefix is too long")
		}
		keys, err := h.m.repo.kvList(ctx, id, a.Prefix)
		return map[string]any{"keys": keys}, err
	}
	if !validKVKey(a.Key) {
		return nil, herr(CodeBadRequest, "key must be 1 to %d characters without control characters", MaxKVKeyBytes)
	}
	switch op {
	case "kv.get":
		v, found, err := h.m.repo.kvGet(ctx, id, a.Key)
		if err != nil {
			return nil, err
		}
		if !found {
			return map[string]any{"found": false, "value": nil}, nil
		}
		return map[string]any{"found": true, "value": v}, nil
	case "kv.set":
		if a.Value == nil {
			return nil, herr(CodeBadRequest, "value is required")
		}
		if len(*a.Value) > MaxKVValueBytes || !utf8.ValidString(*a.Value) {
			return nil, herr(CodeLimit, "a value is text of at most %d bytes", MaxKVValueBytes)
		}
		if err := h.m.repo.kvSet(ctx, id, a.Key, *a.Value); err != nil {
			return nil, err
		}
		return map[string]bool{"stored": true}, nil
	default: // kv.delete
		gone, err := h.m.repo.kvDelete(ctx, id, a.Key)
		return map[string]bool{"deleted": gone}, err
	}
}

// opFetch performs an HTTP request to a declared host.
func (h *Host) opFetch(ctx context.Context, args []byte) (any, error) {
	var a struct {
		URL       string            `json:"url"`
		Method    string            `json:"method"`
		Headers   map[string]string `json:"headers"`
		Body      string            `json:"body"`
		TimeoutMS int               `json:"timeout_ms"`
	}
	if err := decodeArgs(args, &a); err != nil {
		return nil, err
	}
	if h.fetches++; h.fetches > MaxHostFetches {
		return nil, herr(CodeLimit, "more than %d HTTP requests in one invocation", MaxHostFetches)
	}
	if a.Method == "" {
		a.Method = http.MethodGet
	}
	switch a.Method {
	case http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
	default:
		return nil, herr(CodeBadRequest, "method must be GET, HEAD, POST, PUT, PATCH or DELETE")
	}
	if len(a.Body) > MaxFetchReqBody {
		return nil, herr(CodeLimit, "the request body is larger than %d bytes", MaxFetchReqBody)
	}
	if len(a.Headers) > maxFetchHeaders {
		return nil, herr(CodeBadRequest, "at most %d headers", maxFetchHeaders)
	}
	u, err := url.Parse(a.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil {
		return nil, herr(CodeBadRequest, "url must be an http:// or https:// address without credentials")
	}
	if err := h.checkHost(u); err != nil {
		return nil, err
	}
	timeout := MaxFetchTimeout
	if a.TimeoutMS > 0 {
		timeout = min(timeout, time.Duration(a.TimeoutMS)*time.Millisecond)
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	var body io.Reader
	if a.Body != "" {
		body = strings.NewReader(a.Body)
	}
	req, err := http.NewRequestWithContext(ctx, a.Method, u.String(), body)
	if err != nil {
		return nil, herr(CodeBadRequest, "%s", scrub(err.Error()))
	}
	for k, v := range a.Headers {
		switch strings.ToLower(k) {
		case "host", "content-length", "transfer-encoding", "connection", "upgrade", "te", "trailer":
			return nil, herr(CodeBadRequest, "the %s header is set by Gonzo", k)
		}
		if strings.ContainsAny(k, " \r\n:") || strings.ContainsAny(v, "\r\n\x00") || len(v) > 2048 {
			return nil, herr(CodeBadRequest, "invalid header %q", k)
		}
		req.Header.Set(k, v)
	}
	if req.Header.Get("User-Agent") == "" {
		req.Header.Set("User-Agent", "gonzo-plugin/"+h.p.manifest.ID)
	}
	resp, err := h.m.fetchClient(h.p).Do(req)
	if err != nil {
		var he *HostError
		if errors.As(err, &he) {
			return nil, he
		}
		return nil, herr(CodeFailed, "the request failed: %s", scrub(unwrapURLError(err)))
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(io.LimitReader(resp.Body, MaxFetchBody+1))
	if err != nil {
		return nil, herr(CodeFailed, "reading the response failed: %s", scrub(unwrapURLError(err)))
	}
	truncated := len(data) > MaxFetchBody
	if truncated {
		data = data[:MaxFetchBody]
	}
	hdr := map[string]string{}
	for k, v := range resp.Header {
		if len(v) > 0 && !strings.EqualFold(k, "Set-Cookie") {
			hdr[strings.ToLower(k)] = v[0]
		}
	}
	return map[string]any{"status": resp.StatusCode, "headers": hdr, "body": strings.ToValidUTF8(string(data), "�"), "truncated": truncated}, nil
}

func unwrapURLError(err error) string {
	var ue *url.Error
	if errors.As(err, &ue) {
		return ue.Err.Error()
	}
	return err.Error()
}

// checkHost refuses a URL whose host is not on the plugin's allow-list.
func (h *Host) checkHost(u *url.URL) error {
	if !h.p.manifest.Has(CapHTTP) {
		return herr(CodeDenied, "http needs the %q capability, which this plugin did not declare", CapHTTP)
	}
	if matchHost(h.p.manifest.Hosts, u.Host) == "" {
		return herr(CodeHost, "%s is not in the plugin's hosts", u.Host)
	}
	return nil
}

// fetchClient returns the HTTP client of a plugin's host calls. Every
// connection is checked at the dialer, after name resolution: an address that
// is private, loopback or link-local is refused unless the plugin named that
// host or address itself. The outbound proxy of the instance applies; with
// one, the destination is resolved and checked here before the request goes
// to it.
func (m *Manager) fetchClient(p *plugin) *http.Client {
	allow := p.manifest.Hosts
	checkAddr := func(ctx context.Context, hostport string) (netip.Addr, error) {
		return checkTarget(ctx, allow, hostport, lookupHost)
	}
	var proxyFn func(*http.Request) (*url.URL, error)
	if m.o.Proxy != nil {
		proxyFn = m.o.Proxy.Func(nil)
	}
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	tr := &http.Transport{
		Proxy: proxyFn,
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			ip, err := checkAddr(ctx, addr)
			if err != nil {
				return nil, err
			}
			_, port, _ := net.SplitHostPort(addr)
			return netdns.Dial(dialer)(ctx, network, net.JoinHostPort(ip.String(), port))
		},
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: MaxFetchTimeout,
		DisableKeepAlives:     true,
	}
	return &http.Client{
		Transport: &checkedTransport{rt: tr, check: func(r *http.Request) error {
			hp := r.URL.Host
			if r.URL.Port() == "" {
				hp = net.JoinHostPort(r.URL.Hostname(), map[string]string{"http": "80", "https": "443"}[r.URL.Scheme])
			}
			if proxyFn != nil {
				if u, _ := proxyFn(r); u != nil {
					_, err := checkAddr(r.Context(), hp) // the proxy dials; check where it will go
					return err
				}
			}
			if matchHost(allow, hp) == "" && matchHost(allow, r.URL.Hostname()) == "" {
				return herr(CodeHost, "%s is not in the plugin's hosts", r.URL.Host)
			}
			return nil
		}},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) > maxFetchRedirect {
				return fmt.Errorf("stopped after %d redirects", maxFetchRedirect)
			}
			if req.URL.Scheme != "http" && req.URL.Scheme != "https" {
				return errors.New("redirected to a URL that is not http or https")
			}
			if req.URL.Host != via[0].URL.Host { // never carry credentials to another host
				req.Header.Del("Authorization")
				req.Header.Del("Cookie")
			}
			return nil
		},
	}
}

// checkedTransport runs check before every request, redirects included.
type checkedTransport struct {
	rt    http.RoundTripper
	check func(*http.Request) error
}

func (t *checkedTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	if err := t.check(r); err != nil {
		return nil, err
	}
	return t.rt.RoundTrip(r)
}

func lookupHost(ctx context.Context, host string) ([]netip.Addr, error) {
	return net.DefaultResolver.LookupNetIP(ctx, "ip", host)
}

// checkTarget decides whether a connection to hostport (host and port) may be
// made on behalf of a plugin that declared allow, and returns the address to
// dial. The host must match an entry. An address that is private, loopback or
// link-local is reachable only when the matching entry names the host or the
// address itself; a "*.domain" entry never reaches one, so a name under a
// declared domain cannot be pointed at the local network.
func checkTarget(ctx context.Context, allow []string, hostport string, lookup func(context.Context, string) ([]netip.Addr, error)) (netip.Addr, error) {
	host, _, err := net.SplitHostPort(hostport)
	if err != nil {
		return netip.Addr{}, err
	}
	declared := matchHost(allow, hostport)
	if declared == "" {
		return netip.Addr{}, herr(CodeHost, "%s is not in the plugin's hosts", hostport)
	}
	var ips []netip.Addr
	if ip, perr := netip.ParseAddr(host); perr == nil {
		ips = []netip.Addr{ip}
	} else if ips, err = lookup(ctx, host); err != nil {
		return netip.Addr{}, err
	}
	if len(ips) == 0 {
		return netip.Addr{}, errors.New("no address")
	}
	if strings.HasPrefix(declared, "*.") {
		for _, ip := range ips {
			if outbound.Private(ip) {
				return netip.Addr{}, herr(CodeHost, "%s resolves to a private address; list that host by its own name to allow it", host)
			}
		}
	}
	return ips[0], nil
}
