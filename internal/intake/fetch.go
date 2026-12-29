package intake

import (
	"bufio"
	"bytes"
	"compress/bzip2"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"syscall"
	"time"

	"github.com/piwi3910/gonzo/internal/dscp"
	"github.com/piwi3910/gonzo/internal/httpdl"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/netdns"
	"github.com/piwi3910/gonzo/internal/nzb"
	"github.com/piwi3910/gonzo/internal/tlsverify"
)

type httpClient struct{ *http.Client }

const maxRedirects = 5

// blockedAddr reports whether ip is an address a URL fetch must not reach
// unless private targets are allowed: loopback, private (RFC 1918, ULA),
// link-local (including the cloud metadata address), carrier-grade NAT,
// unspecified and multicast addresses.
func blockedAddr(ip netip.Addr) bool {
	ip = ip.Unmap()
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
		ip.IsInterfaceLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified() {
		return true
	}
	if ip.Is4() {
		b := ip.As4()
		// 100.64.0.0/10 shared address space, 0.0.0.0/8 "this network".
		return (b[0] == 100 && b[1]&0xc0 == 64) || b[0] == 0
	}
	return false
}

// newHTTPClient builds the client of URL fetches. The address policy is
// enforced in the dialer's Control hook, which sees the IP actually being
// connected to, so it holds for every redirect and cannot be bypassed by a
// DNS answer that changes between a check and the connection.
func newHTTPClient(s *Service) *httpClient {
	d := &net.Dialer{
		Timeout: 15 * time.Second,
		ControlContext: func(ctx context.Context, network, address string, rc syscall.RawConn) error {
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				return err
			}
			ip, err := netip.ParseAddr(host)
			if err != nil {
				return err
			}
			if !s.viaProxy() && blockedAddr(ip) && !s.allowPrivate() && !trustedDial(ctx) {
				// With a proxy the dial goes to the proxy the admin chose; the target was checked in checkProxyTarget.
				return fmt.Errorf("connections to private, loopback and link-local addresses are blocked (%s); enable url_fetch_allow_private to allow them", ip.Unmap())
			}
			// DSCP marking (GONZBD-258): the socket Gonzo opens, which is the proxy's when there is one.
			return s.o.Marker.Control(trafficClass(ctx))(network, address, rc)
		},
	}
	tr := &http.Transport{
		// Without a configured proxy nothing connects on our behalf, so the
		// dialer sees every address. With one, the target is checked in proxyFor.
		Proxy:                 s.proxyFor,
		DialContext:           netdns.Dial(d),
		TLSClientConfig:       s.o.TLSConfig,
		TLSHandshakeTimeout:   15 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
		DisableKeepAlives:     true,
	}
	var rt http.RoundTripper = tr
	if s.o.TLSPolicy != nil {
		un := tr.Clone()
		un.TLSClientConfig = tlsverify.UnverifiedConfig(s.o.TLSConfig)
		rt = &tlsverify.Router{Verified: tr, Unverified: un, Policy: s.o.TLSPolicy}
	}
	return &httpClient{&http.Client{
		Transport: rt,
		Timeout:   s.o.FetchTimeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= maxRedirects {
				return fmt.Errorf("stopped after %d redirects", maxRedirects)
			}
			if strings.EqualFold(req.URL.Scheme, "magnet") {
				return &magnetRedirect{magnet: req.URL.String()}
			}
			if err := checkScheme(req.URL); err != nil {
				return err
			}
			trustFrom(req.Context()).enter(req.URL) // a redirect to another host is not trusted
			return nil
		},
	}}
}

// proxyFor is the transport's Proxy function: the outbound proxy for a
// request whose target passes the address policy, nil without a proxy.
func (s *Service) proxyFor(req *http.Request) (*url.URL, error) {
	if s.o.Proxy == nil {
		return nil, nil
	}
	pu, err := s.o.Proxy(req)
	if err != nil || pu == nil {
		return nil, err
	}
	if err := s.checkProxyTarget(req); err != nil {
		return nil, err
	}
	return pu, nil
}

// viaProxy reports whether fetches currently go through a proxy.
func (s *Service) viaProxy() bool {
	if s.o.Proxy == nil {
		return false
	}
	u, err := s.o.Proxy(&http.Request{URL: &url.URL{Scheme: "http", Host: "target.invalid"}})
	return err == nil && u != nil
}

// checkProxyTarget applies the address policy to the host a proxied request
// asks for: a literal address, or every address its name resolves to here.
// A name this host cannot resolve is left to the proxy.
func (s *Service) checkProxyTarget(req *http.Request) error {
	if s.allowPrivate() || trustedDial(req.Context()) {
		return nil
	}
	host := req.URL.Hostname()
	var ips []netip.Addr
	if ip, err := netip.ParseAddr(host); err == nil {
		ips = []netip.Addr{ip}
	} else if found, err := netdns.LookupNetIP(req.Context(), "ip", host); err == nil {
		ips = found
	}
	for _, ip := range ips {
		if blockedAddr(ip) {
			return fmt.Errorf("connections to private, loopback and link-local addresses are blocked (%s); enable url_fetch_allow_private to allow them", ip.Unmap())
		}
	}
	return nil
}

func (s *Service) allowPrivate() bool {
	return s.o.AllowPrivate != nil && s.o.AllowPrivate(s.ctx)
}

// checkScheme accepts only http and https URLs with a host.
func checkScheme(u *url.URL) error {
	switch strings.ToLower(u.Scheme) {
	case "http", "https":
	case "":
		return errors.New("the URL has no scheme; only http and https URLs are fetched")
	default:
		return fmt.Errorf("unsupported URL scheme %q: only http and https URLs are fetched", u.Scheme)
	}
	if u.Hostname() == "" {
		return errors.New("the URL has no host")
	}
	return nil
}

// submitURL records a fetching_nzb job for sub.URL and starts fetching it.
// Whatever is wrong with the URL, including an unsupported scheme, becomes
// the job's failure reason: the job exists first, so nothing is lost.
func (s *Service) submitURL(ctx context.Context, sub Submission) (job.Job, error) {
	raw := strings.TrimSpace(sub.URL)
	u, perr := url.Parse(raw)
	if perr != nil {
		u = nil
	}
	category, dir, prio, pp, err := s.options(ctx, sub, nil)
	if err != nil {
		return job.Job{}, err
	}
	n := strings.TrimSpace(sub.Name)
	if n == "" {
		n = urlName(u)
	}
	name, pw := jobName(Submission{Name: n, Password: sub.Password})
	j, err := s.o.Jobs.CreateFetching(ctx, job.NewJob{
		Name: name, Category: category, Password: pw, Priority: prio,
		OutputDir: dir, PostProcess: &pp, Source: RedactURL(raw), ViaAPI: sub.ViaAPI, Client: sub.Client, Origin: sub.Origin,
	})
	if err != nil {
		return job.Job{}, err
	}
	s.log.Info("fetching NZB", "job", j.ID, "url", j.Source)
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		s.runFetch(j, raw, sub, strings.TrimSpace(sub.Name) != "")
	}()
	return j, nil
}

// FetchNZB downloads the NZB at raw for a check before it is added (GONZBD-162):
// the same scheme, address policy, outbound proxy, redirect and size limits as
// a URL submission, but nothing is stored. It returns the body and the file
// name the server suggested. Errors carry no credentials of the URL.
func (s *Service) FetchNZB(ctx context.Context, raw string) (body []byte, filename string, err error) {
	raw = strings.TrimSpace(raw)
	clean := func(err error) error {
		return errors.New(RedactText(strings.ReplaceAll(err.Error(), raw, RedactURL(raw))))
	}
	u, err := url.Parse(raw)
	if err != nil {
		return nil, "", errors.New("the URL cannot be parsed")
	}
	if err := checkScheme(u); err != nil {
		return nil, "", err
	}
	ctx, cancel := context.WithTimeout(ctx, s.o.FetchTimeout)
	defer cancel()
	body, filename, err = s.download(ctx, u, false)
	if err != nil {
		return nil, "", clean(err)
	}
	return body, filename, nil
}

func (s *Service) runFetch(j job.Job, raw string, sub Submission, namedByCaller bool) {
	select {
	case s.sem <- struct{}{}:
		defer func() { <-s.sem }()
	case <-s.ctx.Done():
	}
	err := s.fetchAndQueue(j, raw, sub, namedByCaller)
	if err == nil {
		return
	}
	reason := RedactText(strings.ReplaceAll(err.Error(), raw, j.Source))
	failCode := job.CodeFetchFailed
	why := job.DefaultReason("fetch", failCode, reason)
	var dup *ErrDuplicate
	if r, ok := job.ReasonOf(err, "fetch"); ok {
		why = r.WithDetail(reason)
	} else if errors.As(err, &dup) {
		why = job.NewReason(job.ReasonDuplicate, "original", dup.ExistingName)
	}
	if s.ctx.Err() != nil {
		reason = "Gonzo stopped while fetching the NZB; submit it again"
		why, failCode = job.Reason{Code: job.ReasonInterrupted}, job.CodeInterrupted
	}
	s.log.Warn("fetching NZB failed", "job", j.ID, "url", j.Source, "reason", reason)
	// Record the failure even when shutting down.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(s.ctx), 10*time.Second)
	defer cancel()
	if terr := s.o.Jobs.FailWith(ctx, j.ID, failCode, why, "fetching NZB: "+reason); terr != nil {
		s.log.Error("recording NZB fetch failure", "job", j.ID, "err", terr)
	}
}

func (s *Service) fetchAndQueue(j job.Job, raw string, sub Submission, namedByCaller bool) error {
	ctx, cancel := context.WithTimeout(WithTrustedHosts(s.ctx, sub.TrustHosts...), s.o.FetchTimeout)
	defer cancel()
	u, err := url.Parse(raw)
	if err != nil {
		return errors.New("the URL cannot be parsed")
	}
	if err := checkScheme(u); err != nil {
		return err
	}
	body, filename, err := s.download(ctx, u, sub.Kind == KindAuto)
	var plain *notNZBError
	if errors.As(err, &plain) {
		return s.convertToHTTP(ctx, j, raw, sub)
	}
	if err != nil {
		return err
	}
	docs, err := nzb.OpenBytes(filename, body)
	if err != nil && httpdl.LooksLikeMetalink(body) {
		return job.WithReason(job.Reason{Code: job.ReasonNZBInvalid}, errors.New("the response is a Metalink, not an NZB: add it as a Metalink (a link ending in .meta4 or .metalink, or the file)"))
	}
	if err != nil {
		code := job.ReasonNZBInvalid
		if strings.Contains(err.Error(), "empty input") || strings.Contains(err.Error(), "contains no files") {
			code = job.ReasonNZBEmpty
		}
		return job.WithReason(job.Reason{Code: code}, fmt.Errorf("the response is not a supported NZB: %w", err))
	}
	if len(docs) != 1 {
		return job.WithReason(job.Reason{Code: job.ReasonNZBInvalid}, fmt.Errorf("the response is an archive of %d NZB files; only one NZB per URL is supported", len(docs)))
	}
	hash, total := HashNZB(docs[0]), docs[0].TotalBytes()
	name := ""
	if !namedByCaller && filename != "" {
		name, _ = job.SplitNamePassword(NameFromFilename(filename))
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	var dup *job.Dup
	if !sub.AllowDuplicate {
		var err error
		if dup, err = s.decideDuplicate(ctx, j.Category, hash, firstNonEmpty(name, j.Name), total, j.ID); err != nil {
			return err
		}
	}
	if err := s.o.Jobs.CompleteFetchWith(context.WithoutCancel(ctx), j.ID, name, body, total, hash, sub.StartPaused, dup); err != nil {
		return err
	}
	if s.o.OnStored != nil {
		if stored, gerr := s.o.Jobs.Get(context.WithoutCancel(ctx), j.ID); gerr == nil {
			s.o.OnStored(stored)
		}
	}
	return nil
}

// convertToHTTP makes the job of a URL that turned out not to be an NZB a web file download
// (GONZBD-224): the same job, now of kind http and queued, with the address kept for the downloader.
func (s *Service) convertToHTTP(ctx context.Context, j job.Job, raw string, sub Submission) error {
	sum, err := httpdl.ParseChecksum(sub.Checksum)
	if err != nil {
		return err
	}
	src := job.HTTPSource{URL: raw, Checksum: sum.String()}
	if err := s.o.Jobs.CompleteFetchAsHTTP(context.WithoutCancel(ctx), j.ID, src, sub.StartPaused); err != nil {
		return err
	}
	s.log.Info("the URL is not an NZB, downloading it as a web file", "job", j.ID, "url", j.Source)
	if s.o.OnStored != nil {
		if stored, gerr := s.o.Jobs.Get(context.WithoutCancel(ctx), j.ID); gerr == nil {
			s.o.OnStored(stored)
		}
	}
	return nil
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// notNZBError says the response of a URL submitted with kind auto is not an NZB.
type notNZBError struct{}

func (*notNZBError) Error() string { return "the response is not an NZB" }

// download fetches u and returns the body, capped at MaxNZBBytes, and the
// file name the server suggested. With auto set it returns *notNZBError, before
// reading the body, for a response that is a plain file (see isNZBResponse).
func (s *Service) download(ctx context.Context, u *url.URL, auto bool) (body []byte, filename string, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), http.NoBody)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("User-Agent", "gonzo")
	req.Header.Set("Accept", "application/x-nzb, application/xml, */*")
	trustFrom(ctx).enter(u)
	if s.o.TLSPolicy.Off(tlsverify.Indexers) && s.o.IndexerHost != nil && s.o.IndexerHost(ctx, u.Hostname()) {
		req = req.WithContext(tlsverify.WithTarget(req.Context(), tlsverify.Indexers, u.Hostname()))
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, "", unwrapURLError(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("the server answered %s", resp.Status)
	}
	if _, params, perr := mime.ParseMediaType(resp.Header.Get("Content-Disposition")); perr == nil {
		filename = params["filename"]
	}
	if filename == "" {
		// The final URL after redirects; its path often ends in the file name.
		filename = resp.Request.URL.Path
	}
	var rd io.Reader = resp.Body
	if auto {
		br := bufio.NewReaderSize(resp.Body, 1024)
		head, _ := br.Peek(512)
		if !isNZBResponse(resp.Header.Get("Content-Type"), filename, head) {
			return nil, "", &notNZBError{}
		}
		rd = br
	}
	if resp.ContentLength > s.o.MaxNZBBytes {
		return nil, "", job.WithReason(job.Reason{Code: job.ReasonNZBTooLarge}, fmt.Errorf("the NZB is larger than the %d byte limit", s.o.MaxNZBBytes))
	}
	body, err = io.ReadAll(io.LimitReader(rd, s.o.MaxNZBBytes+1))
	if err != nil {
		return nil, "", unwrapURLError(err)
	}
	if int64(len(body)) > s.o.MaxNZBBytes {
		return nil, "", job.WithReason(job.Reason{Code: job.ReasonNZBTooLarge}, fmt.Errorf("the NZB is larger than the %d byte limit", s.o.MaxNZBBytes))
	}
	return body, filename, nil
}

// isNZBResponse decides, for a URL submitted with kind auto, whether the response is an NZB (or
// something that is meant to be one, such as an indexer's error page: that keeps failing as an NZB,
// as it always did) and not a plain file. It looks at the content type, the file name, and the first
// bytes of the body: an NZB document, also inside a gzip or bzip2 stream.
func isNZBResponse(contentType, name string, head []byte) bool {
	ct := strings.ToLower(contentType)
	if mt, _, err := mime.ParseMediaType(contentType); err == nil {
		ct = mt
	}
	switch {
	case strings.Contains(ct, "nzb"):
		return true
	case ct == "text/html" || ct == "application/json" || ct == "text/plain" && len(head) < 64:
		return true // an error page of an indexer
	}
	lower := strings.ToLower(name)
	if strings.HasSuffix(lower, ".nzb") || strings.Contains(lower, ".nzb.") {
		return true
	}
	return startsLikeXML(head) || startsLikeXML(inflatePrefix(head))
}

func startsLikeXML(b []byte) bool {
	b = bytes.TrimLeft(bytes.TrimPrefix(b, []byte("\xef\xbb\xbf")), " \t\r\n")
	return bytes.HasPrefix(b, []byte("<?xml")) || bytes.HasPrefix(b, []byte("<nzb")) || bytes.HasPrefix(b, []byte("<!DOCTYPE nzb"))
}

// inflatePrefix returns the first bytes of a gzip or bzip2 stream given its start, nil for any other
// data.
func inflatePrefix(head []byte) []byte {
	var r io.Reader
	switch {
	case len(head) > 2 && head[0] == 0x1f && head[1] == 0x8b:
		zr, err := gzip.NewReader(bytes.NewReader(head))
		if err != nil {
			return nil
		}
		r = zr
	case bytes.HasPrefix(head, []byte("BZh")):
		r = bzip2.NewReader(bytes.NewReader(head))
	default:
		return nil
	}
	out := make([]byte, 256)
	n, _ := io.ReadFull(r, out)
	return out[:n]
}

// unwrapURLError drops the *url.Error wrapper, whose text repeats the full
// request URL, secrets included.
func unwrapURLError(err error) error {
	var ue *url.Error
	if errors.As(err, &ue) {
		return ue.Err
	}
	return err
}

type apiTrafficKey struct{}

// withAPITraffic marks a request as an indexer or feed call, so its socket
// gets the DSCP value of that class instead of the download one.
func withAPITraffic(ctx context.Context) context.Context {
	return context.WithValue(ctx, apiTrafficKey{}, true)
}

func trafficClass(ctx context.Context) dscp.Class {
	if ctx.Value(apiTrafficKey{}) != nil {
		return dscp.API
	}
	return dscp.Download
}
