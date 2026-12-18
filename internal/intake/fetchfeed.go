package intake

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// FeedRequest asks for an RSS or Atom document (GONZBD-190).
type FeedRequest struct {
	URL string
	// ETag and LastModified are the validators of the previous answer; the
	// server may then answer that nothing changed.
	ETag, LastModified string
	// MaxBytes caps the body; 8 MiB when 0.
	MaxBytes int64
	// Header adds request headers (an indexer's key for a Prowlarr call, an
	// Accept type); they replace the defaults of the same name.
	Header map[string]string
	// TrustHosts are host:port values (see HostPort) whose private addresses
	// this request may reach although url_fetch_allow_private is off; a
	// redirect to another host is not trusted.
	TrustHosts []string
}

// FeedResponse is the answer to a FeedRequest.
type FeedResponse struct {
	Body         []byte
	ETag         string
	LastModified string
	// NotModified is the server's 304: Body is empty and the feed is as it was.
	NotModified bool
}

// StatusError is the answer of a server that did not say 200: its status and
// the start of its body, so a caller can show the server's own message. Its
// text is the one FetchFeed always gave.
type StatusError struct {
	Code   int
	Status string // "400 Bad Request"
	// Body is at most 4 KiB of what the server sent; the caller scrubs it.
	Body []byte
}

func (e *StatusError) Error() string { return "the server answered " + e.Status }

// FetchFeed downloads a feed with the same scheme check, address policy,
// outbound proxy, redirect limit and timeout as a URL submission. Errors carry
// no credentials of the URL.
func (s *Service) FetchFeed(ctx context.Context, fr FeedRequest) (FeedResponse, error) {
	raw := strings.TrimSpace(fr.URL)
	clean := func(err error) error {
		return errors.New(RedactText(strings.ReplaceAll(err.Error(), raw, RedactURL(raw))))
	}
	u, err := url.Parse(raw)
	if err != nil {
		return FeedResponse{}, errors.New("the address cannot be parsed")
	}
	if err := checkScheme(u); err != nil {
		return FeedResponse{}, err
	}
	limit := fr.MaxBytes
	if limit <= 0 {
		limit = 8 << 20
	}
	ctx, cancel := context.WithTimeout(WithTrustedHosts(withAPITraffic(ctx), fr.TrustHosts...), s.o.FetchTimeout)
	defer cancel()
	trustFrom(ctx).enter(u)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), http.NoBody)
	if err != nil {
		return FeedResponse{}, clean(err)
	}
	req.Header.Set("User-Agent", "gonzbd")
	req.Header.Set("Accept", "application/rss+xml, application/atom+xml, application/xml, text/xml, */*")
	for k, v := range fr.Header {
		req.Header.Set(k, v)
	}
	if fr.ETag != "" {
		req.Header.Set("If-None-Match", fr.ETag)
	}
	if fr.LastModified != "" {
		req.Header.Set("If-Modified-Since", fr.LastModified)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return FeedResponse{}, clean(unwrapURLError(err))
	}
	defer func() { _ = resp.Body.Close() }()
	switch {
	case resp.StatusCode == http.StatusNotModified:
		return FeedResponse{ETag: fr.ETag, LastModified: fr.LastModified, NotModified: true}, nil
	case resp.StatusCode != http.StatusOK:
		head, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
		return FeedResponse{}, &StatusError{Code: resp.StatusCode, Status: resp.Status, Body: head}
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return FeedResponse{}, clean(unwrapURLError(err))
	}
	if int64(len(body)) > limit {
		return FeedResponse{}, fmt.Errorf("the feed is larger than the %d byte limit", limit)
	}
	return FeedResponse{Body: body, ETag: resp.Header.Get("ETag"), LastModified: resp.Header.Get("Last-Modified")}, nil
}
