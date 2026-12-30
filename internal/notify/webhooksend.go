package notify

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/piwi3910/gonzo/internal/netdns"
	"github.com/piwi3910/gonzo/internal/redact"
	"github.com/piwi3910/gonzo/internal/tlsverify"
)

// DeliveryIDHeader carries a random id of one call, the same for its retries.
const DeliveryIDHeader = "X-Gonzo-Delivery"

// NewWebhookClient returns the HTTP client for webhook calls. Gonzo is
// self-hosted and users call services on their LAN, so private addresses are
// allowed. What is limited: at most MaxRedirects redirects, only to http or
// https, a timeout, and no custom headers (which may hold secrets) forwarded
// to another host.
func NewWebhookClient() *http.Client { return NewWebhookClientVia(nil) }

// NewWebhookClientVia is NewWebhookClient with an outbound proxy
// (GONZBD-154): proxy, when it returns a URL, is used for the call, else the
// proxy of the environment applies as before.
func NewWebhookClientVia(proxy func(*http.Request) (*url.URL, error)) *http.Client {
	rt := webhookTransport(proxy, WebhookTLS)
	return &http.Client{
		Transport: rt,
		Timeout:   15 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) > MaxRedirects {
				return fmt.Errorf("stopped after %d redirects", MaxRedirects)
			}
			if req.URL.Scheme != "http" && req.URL.Scheme != "https" {
				return errors.New("redirected to a URL that is not http or https")
			}
			if req.URL.Host != via[0].URL.Host {
				keep := http.Header{}
				for _, h := range []string{"User-Agent", "Content-Type"} {
					if v := req.Header.Get(h); v != "" {
						keep.Set(h, v)
					}
				}
				req.Header = keep //nolint:gosec // only User-Agent and Content-Type survive a change of host
			}
			return nil
		},
	}
}

// WebhookResult is the outcome of one call.
type WebhookResult struct {
	Code     int
	Body     string // truncated, scrubbed of secrets
	Err      string // scrubbed
	Duration time.Duration
	// Retry says whether another try could help: a network error, a 5xx
	// answer, 408 or 429. Other answers will not change by repeating.
	Retry bool
	// What the call was, for the log: no secret in any of them.
	Method  string
	Target  string // host and path
	Request string // body preview
	Signed  bool
}

// OK reports whether the endpoint answered 2xx.
func (r WebhookResult) OK() bool { return r.Err == "" }

// SendWebhook calls w once with m. secrets holds the values of the secrets
// its headers refer to. The result carries no secret.
func (s *Sender) SendWebhook(ctx context.Context, w Webhook, secrets map[string]string, m Message, job *JobInfo, deliveryID string) WebhookResult {
	start := time.Now()
	scrub := append([]string{w.SigningSecret}, urlParts(w.URL, true)...)
	for _, v := range secrets {
		scrub = append(scrub, v)
	}
	headers := map[string]string{}
	for name, v := range w.Headers {
		v = secretRef.ReplaceAllStringFunc(v, func(ref string) string {
			sub := secretRef.FindStringSubmatch(ref)
			return secrets[sub[1]+sub[2]]
		})
		headers[name] = v
		if len(v) >= 6 {
			scrub = append(scrub, v) // the whole value may be the secret, or hold one
		}
	}
	payload := RenderPayload(w, m, job)
	method := w.Method
	if method == "" {
		method = http.MethodPost
	}
	about := WebhookResult{Method: method, Target: SafeTarget(w.URL, scrub), Signed: w.SigningSecret != ""}
	if method != http.MethodGet {
		about.Request = SafePreview(payload, scrub)
	}
	fail := func(err error, retry bool) WebhookResult {
		r := about
		r.Err, r.Duration, r.Retry = cleanText(err.Error(), scrub), time.Since(start), retry
		return r
	}
	target, body := w.URL, io.Reader(bytes.NewReader(payload))
	if method == http.MethodGet {
		// A GET has no body: the payload's fields travel as query parameters.
		var err error
		if target, err = withQuery(w.URL, payload); err != nil {
			return fail(errors.New("the URL is not valid"), false)
		}
		body = nil
	}
	req, err := http.NewRequestWithContext(ctx, method, target, body)
	if err != nil {
		return fail(errors.New("the URL is not valid"), false)
	}
	if method != http.MethodGet {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("User-Agent", "gonzo")
	for name, v := range headers {
		req.Header.Set(name, v)
	}
	req.Header.Set("X-Gonzo-Event", m.Type)
	if deliveryID != "" {
		req.Header.Set(DeliveryIDHeader, deliveryID)
	}
	if w.SigningSecret != "" {
		req.Header.Set(SignatureHeader, Sign(w.SigningSecret, payload))
	}
	client := s.Webhooks
	if client == nil {
		client = NewWebhookClient()
	}
	resp, err := client.Do(req.WithContext(tlsverify.WithTarget(req.Context(), tlsverify.Webhooks, req.URL.Hostname())))
	if err != nil {
		// net/http errors name the URL, which can hold a token; cleanText scrubs it.
		return fail(err, ctx.Err() == nil)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, MaxResponseBody*2))
	res := about
	res.Code, res.Body, res.Duration = resp.StatusCode, cleanBody(string(raw), scrub), time.Since(start)
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		res.Err = "the endpoint answered " + resp.Status
		res.Retry = resp.StatusCode >= 500 || resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == http.StatusRequestTimeout
	}
	return res
}

// cleanText scrubs an error text: secret values and URLs are removed.
func cleanText(text string, secrets []string) string {
	for _, s := range secrets {
		if s != "" {
			text = strings.ReplaceAll(text, s, "[redacted]")
		}
	}
	text = redact.String(text)
	if len(text) > 300 {
		text = text[:300]
	}
	return text
}

// cleanBody makes a response body fit for the log: valid UTF-8, secret values
// removed, sensitive parameters redacted, at most MaxResponseBody bytes.
func cleanBody(body string, secrets []string) string {
	body = strings.ToValidUTF8(body, "�")
	for _, s := range secrets {
		if s != "" {
			body = strings.ReplaceAll(body, s, "[redacted]")
		}
	}
	body = redact.String(body)
	if len(body) > MaxResponseBody {
		cut := MaxResponseBody
		for cut > 0 && !utf8.RuneStart(body[cut]) {
			cut--
		}
		body = body[:cut] + "…"
	}
	return body
}

// WebhookTLS is the switch of GONZBD-345 for webhook calls: while the webhooks class is off, a call to
// a webhook's own host accepts any certificate. Nil, the default, verifies everything. It is read when a
// client is built; the app sets it before that.
var WebhookTLS *tlsverify.Policy

// webhookTransport is viaTransport with the per-class switch: a request goes to the unverified twin only
// when SendWebhook named the webhook's host and the class is off.
func webhookTransport(proxy func(*http.Request) (*url.URL, error), policy *tlsverify.Policy) http.RoundTripper {
	rt := viaTransport(proxy)
	if policy == nil {
		return rt
	}
	tr, ok := rt.(*http.Transport)
	if !ok {
		return rt
	}
	un := tr.Clone()
	un.TLSClientConfig = tlsverify.UnverifiedConfig(tr.TLSClientConfig)
	return &tlsverify.Router{Verified: rt, Unverified: un, Policy: policy}
}

// newDeliveryID returns a random id for one call.
func newDeliveryID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// viaTransport is the transport of a call that goes through the outbound
// proxy when it returns a URL, else through the proxy of the environment. The
// proxy is asked per request, so a change in Settings applies at once. Its
// sockets get the DSCP value of the API class (see SetDialControl).
func viaTransport(proxy func(*http.Request) (*url.URL, error)) http.RoundTripper {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.DialContext = netdns.Dial(&net.Dialer{
		Timeout: 30 * time.Second, KeepAlive: 30 * time.Second,
		Control: func(network, address string, c syscall.RawConn) error {
			if f := dialControl.Load(); f != nil {
				return (*f)(network, address, c)
			}
			return nil
		},
	})
	if proxy == nil {
		return tr
	}
	tr.Proxy = func(r *http.Request) (*url.URL, error) {
		if u, err := proxy(r); err != nil || u != nil {
			return u, err
		}
		return http.ProxyFromEnvironment(r)
	}
	return tr
}

var dialControl atomic.Pointer[func(network, address string, c syscall.RawConn) error]

// SetDialControl sets the Control hook of the sockets webhook and integration
// calls open, for DSCP marking (GONZBD-258). It is read at each dial, so a
// change applies to new connections; nil removes it.
func SetDialControl(fn func(network, address string, c syscall.RawConn) error) {
	if fn == nil {
		dialControl.Store(nil)
		return
	}
	dialControl.Store(&fn)
}

// CleanText scrubs an error text for a log: secret values and URLs are removed.
func CleanText(text string, secrets []string) string { return cleanText(text, secrets) }

// CleanBody makes a response body fit for a log: valid UTF-8, secret values
// removed, sensitive parameters redacted, at most MaxResponseBody bytes.
func CleanBody(body string, secrets []string) string { return cleanBody(body, secrets) }

// URLSecrets lists the parts of a URL that may be a secret (path segments and
// query values), to scrub from logs.
func URLSecrets(raw string) []string { return urlParts(raw, true) }

// NewDeliveryID returns a random id for one call, the same for its retries.
func NewDeliveryID() string { return newDeliveryID() }
