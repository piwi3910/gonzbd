package remote

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"github.com/piwi3910/gonzo/internal/netdns"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// A minimal S3 client: PutObject, GetObject, DeleteObject and ListObjectsV2,
// signed with Signature Version 4. It talks to AWS, MinIO, Backblaze B2,
// Wasabi, Cloudflare R2 and the like, and goes through the outbound proxy.
// GONZBD-213 chose a few hundred lines over a full SDK: no new module, no
// SDK-sized dependency tree, and the proxy and TLS handling stay ours.

// maxS3Single is the largest object one PUT can carry (5 GiB).
const maxS3Single = 5 << 30

type s3Backend struct {
	cl        *http.Client
	endpoint  *url.URL // scheme and host of the service
	bucket    string
	region    string
	pathStyle bool
	prefix    string // "" or "dir/sub/"
	access    string
	secret    string
	timeout   time.Duration
	now       func() time.Time
}

func parseEndpoint(raw string) (*url.URL, error) {
	raw = strings.TrimSpace(raw)
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, errors.New("enter the endpoint as a host name, for example s3.us-west-004.backblazeb2.com, or an http(s) address")
	}
	if p := strings.Trim(u.Path, "/"); p != "" {
		return nil, errors.New("the endpoint has no path; the bucket and prefix have their own fields")
	}
	return &url.URL{Scheme: u.Scheme, Host: u.Host}, nil
}

func newHTTPClient(c Config, env Env) *http.Client {
	proxy := env.Proxy
	if proxy == nil {
		proxy = http.ProxyFromEnvironment
	}
	tc, _ := tlsConfig("", c, env)
	return &http.Client{Transport: &http.Transport{
		Proxy:                 proxy,
		DialContext:           netdns.Dial(&net.Dialer{Timeout: env.timeout()}),
		TLSClientConfig:       tc,
		TLSHandshakeTimeout:   env.timeout(),
		ResponseHeaderTimeout: 2 * env.timeout(),
		MaxIdleConns:          2,
		IdleConnTimeout:       30 * time.Second,
		ForceAttemptHTTP2:     true,
	}}
}

func openS3(c Config, s Secrets, env Env) (Backend, error) {
	region := c.Region
	if region == "" {
		region = "us-east-1"
	}
	var ep *url.URL
	if c.Endpoint != "" {
		var err error
		if ep, err = parseEndpoint(c.Endpoint); err != nil {
			return nil, bad("endpoint", err.Error())
		}
	} else {
		ep = &url.URL{Scheme: "https", Host: "s3." + region + ".amazonaws.com"}
	}
	prefix := strings.Trim(c.Path, "/")
	if prefix != "" {
		prefix += "/"
	}
	return &s3Backend{
		cl: newHTTPClient(c, env), endpoint: ep, bucket: c.Bucket, region: region, pathStyle: c.PathStyle,
		prefix: prefix, access: c.AccessKey, secret: s.SecretKey, timeout: env.timeout(), now: time.Now,
	}, nil
}

// newRequest builds a signed request for key ("" addresses the bucket).
func (b *s3Backend) newRequest(ctx context.Context, method, key string, query map[string][]string, body io.Reader, size int64, payloadHash string) (*http.Request, error) {
	return b.newRequestH(ctx, method, key, query, body, size, payloadHash, nil)
}

// newRequestH is newRequest with extra headers, which are signed with the rest.
func (b *s3Backend) newRequestH(ctx context.Context, method, key string, query map[string][]string, body io.Reader, size int64, payloadHash string, hdr map[string]string) (*http.Request, error) {
	u := *b.endpoint
	var p string
	if b.pathStyle {
		p = "/" + b.bucket
	} else {
		u.Host = b.bucket + "." + u.Host
	}
	if key != "" {
		p += "/" + key
	}
	if p == "" {
		p = "/"
	}
	u.Path, _ = url.PathUnescape(s3Escape(p, true))
	u.RawPath = s3Escape(p, true)
	u.RawQuery = canonicalQuery(query)
	req, err := http.NewRequestWithContext(ctx, method, u.String(), body)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.ContentLength = size
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	signV4(req, payloadHash, b.access, b.secret, b.region, b.now())
	return req, nil
}

const emptyHash = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"

func (b *s3Backend) do(req *http.Request) (*http.Response, error) {
	resp, err := b.cl.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 300 {
		defer func() { _ = resp.Body.Close() }()
		return nil, s3Error(resp)
	}
	return resp, nil
}

// s3Error turns an error response into an error that says why.
func s3Error(resp *http.Response) error {
	var e struct {
		Code    string `xml:"Code"`
		Message string `xml:"Message"`
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 16<<10))
	_ = xml.Unmarshal(body, &e)
	switch {
	case e.Code != "" && e.Message != "":
		return fmt.Errorf("the storage answered %d %s: %s", resp.StatusCode, e.Code, e.Message)
	case e.Code != "":
		return fmt.Errorf("the storage answered %d %s", resp.StatusCode, e.Code)
	}
	return fmt.Errorf("the storage answered %s", resp.Status)
}

func (b *s3Backend) Put(ctx context.Context, name string, r io.ReadSeeker) error {
	if name == "" || strings.ContainsAny(name, `/\`) {
		return fmt.Errorf("%q is not a file name", name)
	}
	size, err := r.Seek(0, io.SeekEnd)
	if err != nil {
		return err
	}
	if size > maxS3Single {
		return errors.New("the backup is larger than 5 GiB, the most one S3 upload request carries")
	}
	if _, err := r.Seek(0, io.SeekStart); err != nil {
		return err
	}
	h := sha256.New()
	if _, err := io.Copy(h, r); err != nil {
		return err
	}
	if _, err := r.Seek(0, io.SeekStart); err != nil {
		return err
	}
	req, err := b.newRequest(ctx, http.MethodPut, b.prefix+name, nil, io.NopCloser(&ctxReader{ctx: ctx, r: r}), size, hex.EncodeToString(h.Sum(nil)))
	if err != nil {
		return err
	}
	resp, err := b.do(req)
	if err != nil {
		return err
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	return resp.Body.Close()
}

type listResult struct {
	CommonPrefixes []struct {
		Prefix string `xml:"Prefix"`
	} `xml:"CommonPrefixes"`
	IsTruncated           bool   `xml:"IsTruncated"`
	NextContinuationToken string `xml:"NextContinuationToken"`
	Contents              []struct {
		Key          string    `xml:"Key"`
		Size         int64     `xml:"Size"`
		LastModified time.Time `xml:"LastModified"`
	} `xml:"Contents"`
}

func (b *s3Backend) List(ctx context.Context) ([]Entry, error) {
	var out []Entry
	token := ""
	for page := 0; page < 1000; page++ {
		q := map[string][]string{"list-type": {"2"}, "delimiter": {"/"}, "prefix": {b.prefix}}
		if token != "" {
			q["continuation-token"] = []string{token}
		}
		req, err := b.newRequest(ctx, http.MethodGet, "", q, nil, 0, emptyHash)
		if err != nil {
			return nil, err
		}
		resp, err := b.do(req)
		if err != nil {
			return nil, err
		}
		var lr listResult
		err = xml.NewDecoder(io.LimitReader(resp.Body, 32<<20)).Decode(&lr)
		_ = resp.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("reading the listing: %w", err)
		}
		for _, o := range lr.Contents {
			n := strings.TrimPrefix(o.Key, b.prefix)
			if n == "" || strings.Contains(n, "/") || strings.HasPrefix(n, ".") {
				continue
			}
			out = append(out, Entry{Name: n, Size: o.Size, ModTime: o.LastModified})
		}
		if !lr.IsTruncated || lr.NextContinuationToken == "" {
			break
		}
		token = lr.NextContinuationToken
	}
	return out, nil
}

func (b *s3Backend) Open(ctx context.Context, name string) (io.ReadCloser, error) {
	if name == "" || strings.ContainsAny(name, `/\`) {
		return nil, fmt.Errorf("%q is not a file name", name)
	}
	req, err := b.newRequest(ctx, http.MethodGet, b.prefix+name, nil, nil, 0, emptyHash)
	if err != nil {
		return nil, err
	}
	resp, err := b.do(req)
	if err != nil {
		return nil, err
	}
	return resp.Body, nil
}

func (b *s3Backend) Remove(ctx context.Context, name string) error {
	if name == "" || strings.ContainsAny(name, `/\`) {
		return fmt.Errorf("%q is not a file name", name)
	}
	req, err := b.newRequest(ctx, http.MethodDelete, b.prefix+name, nil, nil, 0, emptyHash)
	if err != nil {
		return err
	}
	resp, err := b.do(req)
	if err != nil {
		return err
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	return resp.Body.Close()
}

func (b *s3Backend) Close() error {
	b.cl.CloseIdleConnections()
	return nil
}
