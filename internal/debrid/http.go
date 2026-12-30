package debrid

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/piwi3910/gonzo/internal/netdns"
	"github.com/piwi3910/gonzo/internal/outbound"
)

const (
	maxBody      = 8 << 20
	maxRedirects = 5
)

// NewHTTPClient returns the HTTP client of every service call: through the outbound proxy and its
// address policy, with a redirect policy that never leaves the host of the request (the token goes
// to the service's own host only).
func NewHTTPClient(g outbound.Guard, tlsConf *tls.Config) *http.Client {
	d := &net.Dialer{
		Timeout: 15 * time.Second,
		ControlContext: func(ctx context.Context, network, address string, rc syscall.RawConn) error {
			return g.Control(ctx, network, address, rc)
		},
	}
	tr := &http.Transport{
		Proxy:                 g.ProxyFor,
		DialContext:           netdns.Dial(d),
		TLSClientConfig:       tlsConf,
		TLSHandshakeTimeout:   15 * time.Second,
		ResponseHeaderTimeout: 60 * time.Second,
		IdleConnTimeout:       60 * time.Second,
		MaxIdleConnsPerHost:   4,
	}
	return &http.Client{
		Transport: tr,
		Timeout:   2 * time.Minute,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= maxRedirects {
				return errors.New("too many redirects")
			}
			if !strings.EqualFold(req.URL.Host, via[0].URL.Host) {
				return errors.New("the service redirected to another host; the token is not sent there")
			}
			return nil
		},
	}
}

// base is what the four clients share: the HTTP client, the service's address and the token.
type base struct {
	svc   Service
	c     *http.Client
	url   string // no trailing slash
	token string
}

type reqOpts struct {
	query  url.Values
	form   url.Values // an application/x-www-form-urlencoded body
	body   []byte     // a raw or multipart body
	ctype  string
	header map[string]string
	json   any // a JSON body
}

// do sends a request and returns the status and body. A transport error is returned without the
// request address (a TorBox download address carries the token in its query).
func (b *base) do(ctx context.Context, method, path string, o reqOpts) (int, []byte, http.Header, error) {
	u := b.url + path
	if len(o.query) > 0 {
		u += "?" + o.query.Encode()
	}
	var body io.Reader
	ctype := o.ctype
	switch {
	case o.form != nil:
		body, ctype = strings.NewReader(o.form.Encode()), "application/x-www-form-urlencoded"
	case o.json != nil:
		raw, err := json.Marshal(o.json)
		if err != nil {
			return 0, nil, nil, err
		}
		body, ctype = bytes.NewReader(raw), "application/json"
	case o.body != nil:
		body = bytes.NewReader(o.body)
	}
	req, err := http.NewRequestWithContext(ctx, method, u, body)
	if err != nil {
		return 0, nil, nil, fmt.Errorf("%s: cannot build the request", b.svc.Label())
	}
	req.Header.Set("Authorization", "Bearer "+b.token)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "gonzo")
	if ctype != "" {
		req.Header.Set("Content-Type", ctype)
	}
	for k, v := range o.header {
		req.Header.Set(k, v)
	}
	resp, err := b.c.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return 0, nil, nil, ctx.Err()
		}
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err // the URL may carry the token
		}
		return 0, nil, nil, &APIError{Service: b.svc, Message: "cannot reach the service: " + err.Error(), Temporary: true}
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	if err != nil {
		return 0, nil, nil, &APIError{Service: b.svc, Message: "reading the answer: " + err.Error(), Temporary: true}
	}
	return resp.StatusCode, raw, resp.Header, nil
}

// httpError makes the error of an unwelcome HTTP status; code and msg come from the body when the
// service gave them.
func (b *base) httpError(status int, h http.Header, code, msg string) *APIError {
	e := &APIError{Service: b.svc, Status: status, Code: code, Message: msg}
	if e.Message == "" {
		e.Message = "the service answered " + http.StatusText(status)
	}
	switch {
	case status == http.StatusTooManyRequests:
		e.Temporary = true
		e.RetryAfter = retryAfter(h)
		e.Message = "rate limit reached"
	case status >= 500 || status == http.StatusRequestTimeout:
		e.Temporary = true
		e.RetryAfter = retryAfter(h)
	}
	return e
}

func retryAfter(h http.Header) time.Duration {
	if s, err := strconv.Atoi(strings.TrimSpace(h.Get("Retry-After"))); err == nil && s > 0 {
		return min(time.Duration(s)*time.Second, 5*time.Minute)
	}
	return 0
}

// multipart builds a multipart body of text fields and one file.
func multipartBody(fields map[string]string, fileField, fileName string, file []byte) ([]byte, string) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for k, v := range fields {
		_ = w.WriteField(k, v)
	}
	if fileField != "" {
		fw, _ := w.CreateFormFile(fileField, fileName)
		_, _ = fw.Write(file)
	}
	_ = w.Close()
	return buf.Bytes(), w.FormDataContentType()
}

// decode reads body into v; an answer that is not JSON is an error that says what came back.
func (b *base) decode(status int, raw []byte, v any) error {
	if err := json.Unmarshal(raw, v); err != nil {
		return &APIError{Service: b.svc, Status: status, Message: "the answer is not JSON", Temporary: status >= 500}
	}
	return nil
}

func fileName(p string) string {
	p = strings.ReplaceAll(p, "\\", "/")
	if i := strings.LastIndex(p, "/"); i >= 0 {
		p = p[i+1:]
	}
	return p
}

func torrentName(in Input) string {
	if in.Name != "" {
		return in.Name + ".torrent"
	}
	return "upload.torrent"
}
