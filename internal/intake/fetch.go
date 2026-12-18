package intake

import (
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

	"github.com/piwi3910/gonzbd/internal/dscp"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nzb"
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
			// DSCP marking (GONZBD-258): the socket gonzbd opens, which is the proxy's when there is one.
			return s.o.Marker.Control(trafficClass(ctx))(network, address, rc)
		},
	}
	tr := &http.Transport{
		// Without a configured proxy nothing connects on our behalf, so the
		// dialer sees every address. With one, the target is checked in proxyFor.
		Proxy:                 s.proxyFor,
		DialContext:           d.DialContext,
		TLSClientConfig:       s.o.TLSConfig,
		TLSHandshakeTimeout:   15 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
		DisableKeepAlives:     true,
	}
	return &httpClient{&http.Client{
		Transport: tr,
		Timeout:   s.o.FetchTimeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= maxRedirects {
				return fmt.Errorf("stopped after %d redirects", maxRedirects)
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
	} else if found, err := net.DefaultResolver.LookupNetIP(req.Context(), "ip", host); err == nil {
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
		OutputDir: dir, PostProcess: &pp, Source: RedactURL(raw), ViaAPI: sub.ViaAPI, Client: sub.Client,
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
	body, filename, err = s.download(ctx, u)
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
		reason = "gonzbd stopped while fetching the NZB; submit it again"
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
	body, filename, err := s.download(ctx, u)
	if err != nil {
		return err
	}
	docs, err := nzb.OpenBytes(filename, body)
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

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// download fetches u and returns the body, capped at MaxNZBBytes, and the
// file name the server suggested.
func (s *Service) download(ctx context.Context, u *url.URL) (body []byte, filename string, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), http.NoBody)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("User-Agent", "gonzbd")
	req.Header.Set("Accept", "application/x-nzb, application/xml, */*")
	trustFrom(ctx).enter(u)
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, "", unwrapURLError(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("the server answered %s", resp.Status)
	}
	if resp.ContentLength > s.o.MaxNZBBytes {
		return nil, "", job.WithReason(job.Reason{Code: job.ReasonNZBTooLarge}, fmt.Errorf("the NZB is larger than the %d byte limit", s.o.MaxNZBBytes))
	}
	body, err = io.ReadAll(io.LimitReader(resp.Body, s.o.MaxNZBBytes+1))
	if err != nil {
		return nil, "", unwrapURLError(err)
	}
	if int64(len(body)) > s.o.MaxNZBBytes {
		return nil, "", job.WithReason(job.Reason{Code: job.ReasonNZBTooLarge}, fmt.Errorf("the NZB is larger than the %d byte limit", s.o.MaxNZBBytes))
	}
	if _, params, perr := mime.ParseMediaType(resp.Header.Get("Content-Disposition")); perr == nil {
		filename = params["filename"]
	}
	if filename == "" {
		// The final URL after redirects; its path often ends in the file name.
		filename = resp.Request.URL.Path
	}
	return body, filename, nil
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
