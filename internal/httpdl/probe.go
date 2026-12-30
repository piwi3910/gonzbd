package httpdl

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/piwi3910/gonzo/internal/redact"
)

// Errors of Probe. ErrBusy and ErrAddress are for the caller to tell apart; a refused or failed request
// is the error of the HTTP client (the address guard's refusal wraps outbound.ErrBlocked).
var (
	// ErrBusy means every connection the per-host limit allows to the host is in use.
	ErrBusy = errors.New("httpdl: every connection to the host is in use")
	// ErrAddress means the address is not one a download accepts.
	ErrAddress = errors.New("httpdl: the address is not accepted")
)

// StatusError is a status the server answered that is not a success.
type StatusError struct{ Status int }

func (e *StatusError) Error() string { return fmt.Sprintf("the server answered %d", e.Status) }

// ProbeResult is what a timed fetch measured.
type ProbeResult struct {
	// URL is the address without credentials or secret query values.
	URL         string
	Bytes       int64
	FirstByteMs int64
	Seconds     float64
	// Capped says the fetch ended on its byte or time limit before the file ended.
	Capped bool
}

// Probe fetches raw for at most maxBytes and limit and throws the bytes away: a speed test of a web
// address. It goes through the client of the downloads, so it follows the same rules: only http and
// https, the outbound proxy, the address policy (a private address is refused unless web downloads may
// reach one), the credentials saved for the host and the checks on a redirect. It takes one of the
// connections the per-host limit allows to the host and never waits for one: when jobs hold them all it
// returns ErrBusy. Nothing is written, and the bytes are not counted in the statistics.
func (d *Downloader) Probe(ctx context.Context, raw string, maxBytes int64, limit time.Duration) (ProbeResult, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return ProbeResult{}, fmt.Errorf("%w: it cannot be parsed", ErrAddress)
	}
	if err := checkScheme(u); err != nil {
		return ProbeResult{}, fmt.Errorf("%w: %w", ErrAddress, err)
	}
	res := ProbeResult{URL: redact.URL(u.String())}
	sem := d.hostSem(strings.ToLower(u.Host))
	if !sem.tryAcquire() {
		return res, ErrBusy
	}
	defer sem.release()

	var site Site
	if d.sites != nil {
		if s, ok := d.sites.Lookup(ctx, strings.ToLower(u.Host)); ok {
			site = s
		}
	}
	names := make([]string, 0, len(site.Headers))
	for k := range site.Headers {
		names = append(names, k)
	}
	tctx, cancel := context.WithTimeout(context.WithValue(ctx, siteKey{}, &siteHeaders{host: u.Host, names: names}), limit)
	defer cancel()
	req, err := http.NewRequestWithContext(tctx, http.MethodGet, u.String(), http.NoBody)
	if err != nil {
		return res, fmt.Errorf("%w: it cannot be used", ErrAddress)
	}
	req.Header.Set("User-Agent", "gonzo-speedtest")
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Accept-Encoding", "identity")
	applySite(req, site)
	start := time.Now()
	resp, err := d.client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return res, ctx.Err()
		}
		return res, unwrapURLError(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return res, &StatusError{Status: resp.StatusCode}
	}
	res.FirstByteMs = time.Since(start).Milliseconds()
	first := time.Now()
	n, err := io.Copy(io.Discard, io.LimitReader(resp.Body, maxBytes))
	res.Bytes, res.Seconds = n, time.Since(first).Seconds()
	if n >= maxBytes || (err != nil && tctx.Err() != nil && ctx.Err() == nil) {
		res.Capped, err = true, nil
	}
	if err != nil {
		if ctx.Err() != nil {
			return res, ctx.Err()
		}
		return res, unwrapURLError(err)
	}
	return res, nil
}
