package notify

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/smtp"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/piwi3910/gonzo/internal/netdns"
	"github.com/piwi3910/gonzo/internal/redact"
)

// Message is what a channel delivers.
type Message struct {
	Type       string    `json:"event"`
	At         time.Time `json:"at"`
	Level      string    `json:"level"`
	Source     string    `json:"source"`
	Title      string    `json:"title"`
	Detail     string    `json:"detail,omitempty"`
	TargetType string    `json:"target_type,omitempty"`
	TargetID   string    `json:"target_id,omitempty"`
	// Hold is why a job.held event's job is held (see HoldReasons); empty for a summary of several.
	Hold string `json:"hold,omitempty"`
	// Code and Params say what happened, for the events that carry no sentence (see Coded): Title
	// and Detail are empty and the web app and Texted word them. Absent for every other event.
	Code   string         `json:"code,omitempty"`
	Params map[string]any `json:"params,omitempty"`
}

// SignatureHeader carries the hex HMAC-SHA256 of a webhook body, prefixed
// "sha256=", when the channel has a secret.
const SignatureHeader = "X-Gonzo-Signature"

// Sender delivers messages. The zero value is not usable; use NewSender.
type Sender struct {
	// HTTP performs the ntfy, webhook and Apprise requests.
	HTTP *http.Client
	// Webhooks performs the outgoing webhook calls (see NewWebhookClient);
	// nil makes one per call.
	Webhooks *http.Client
	// TLS, when set, is the configuration for SMTP over TLS (tests trust a
	// self-signed certificate this way).
	TLS *tls.Config
	// Timeout bounds one SMTP exchange.
	Timeout time.Duration
	// PublicURL is the address users reach Gonzo at, for links to jobs;
	// empty sends messages without links.
	PublicURL string
	// Base overrides a provider's API base by kind (tests).
	Base map[string]string
}

// NewSender returns a Sender with sane timeouts.
func NewSender() *Sender { return NewSenderVia(nil) }

// NewSenderVia is NewSender whose webhook, ntfy and Apprise calls go through
// the outbound proxy (GONZBD-154, GONZBD-162); see NewWebhookClientVia.
func NewSenderVia(proxy func(*http.Request) (*url.URL, error)) *Sender {
	return &Sender{HTTP: &http.Client{Timeout: 15 * time.Second, Transport: viaTransport(proxy)}, Webhooks: NewWebhookClientVia(proxy), Timeout: 30 * time.Second}
}

// Send delivers m on c once. Errors are safe to log and show: they carry no
// secrets.
func (s *Sender) Send(ctx context.Context, c Channel, m Message) error {
	if c.Kind != KindWebhook {
		m = Texted(m) // a webhook gets the code and params as they are; every other channel needs words
	}
	var err error
	switch c.Kind {
	case KindNtfy:
		err = s.ntfy(ctx, c.Config, m)
	case KindWebhook:
		err = s.webhook(ctx, c.Config, m)
	case KindApprise:
		err = s.apprise(ctx, c.Config, m)
	case KindEmail:
		err = s.email(ctx, c.Config, m)
	default:
		if p, ok := providerOf(c.Kind); ok {
			err = s.sendProvider(ctx, p, c, m)
		} else {
			err = fmt.Errorf("unknown channel kind %q", c.Kind)
		}
	}
	if err != nil {
		return errors.New(clean(err.Error(), c))
	}
	return nil
}

// clean scrubs an error text: URLs and secrets in it are removed.
func clean(text string, c Channel) string {
	for _, secret := range expandSecrets(c.secretValues()) {
		if secret != "" {
			text = strings.ReplaceAll(text, secret, "[redacted]")
		}
	}
	text = redact.String(text)
	if len(text) > 300 {
		text = text[:300]
	}
	return text
}

func (s *Sender) post(ctx context.Context, url string, body []byte, header map[string]string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "gonzo")
	for k, v := range header {
		req.Header.Set(k, v)
	}
	tr := traceFrom(ctx)
	_, signed := header[SignatureHeader]
	tr.note(http.MethodPost, url, body, signed)
	resp, err := s.HTTP.Do(req)
	if err != nil {
		// net/http errors name the URL; Send scrubs them.
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	answer, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	tr.answer(resp.StatusCode, answer)
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("the endpoint answered %s", resp.Status)
	}
	return nil
}

func (s *Sender) ntfy(ctx context.Context, c Config, m Message) error {
	prio := 3
	switch m.Level {
	case "error":
		prio = 4
	case "warn":
		prio = 3
	}
	body, _ := json.Marshal(map[string]any{
		"topic": c.Topic, "title": m.Title, "message": firstNonEmpty(m.Detail, m.Title), "priority": prio,
		"tags": []string{levelTag(m.Level)},
	})
	h := map[string]string{}
	if c.Token != "" {
		h["Authorization"] = "Bearer " + c.Token
	}
	return s.post(ctx, c.URL, body, h)
}

func levelTag(level string) string {
	switch level {
	case "error":
		return "x"
	case "warn":
		return "warning"
	case "success":
		return "white_check_mark"
	}
	return "information_source"
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// Sign returns the signature header value for body under secret.
func Sign(secret string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func (s *Sender) webhook(ctx context.Context, c Config, m Message) error {
	body, _ := json.Marshal(m)
	h := map[string]string{"X-Gonzo-Event": m.Type}
	if c.Secret != "" {
		h[SignatureHeader] = Sign(c.Secret, body)
	}
	return s.post(ctx, c.URL, body, h)
}

func (s *Sender) apprise(ctx context.Context, c Config, m Message) error {
	typ := "info"
	switch m.Level {
	case "error":
		typ = "failure"
	case "warn":
		typ = "warning"
	case "success":
		typ = "success"
	}
	p := map[string]string{"title": m.Title, "body": firstNonEmpty(m.Detail, m.Title), "type": typ}
	if c.Tag != "" {
		p["tag"] = c.Tag
	}
	body, _ := json.Marshal(p)
	return s.post(ctx, c.URL, body, nil)
}

// oneLine removes line breaks, so a value cannot add headers to a message.
func oneLine(s string) string {
	return strings.NewReplacer("\r", " ", "\n", " ").Replace(s)
}

func (s *Sender) email(ctx context.Context, c Config, m Message) (err error) {
	addr := net.JoinHostPort(c.Host, strconv.Itoa(c.Port))
	if tr := traceFrom(ctx); tr != nil {
		tr.Method, tr.Target = "SMTP", smtpTarget(c.Host, c.Port)
	}
	deadline := time.Now().Add(s.Timeout)
	d := net.Dialer{Timeout: 15 * time.Second}
	tlsCfg := &tls.Config{ServerName: c.Host, MinVersion: tls.VersionTLS12}
	if s.TLS != nil {
		tlsCfg = s.TLS.Clone()
		tlsCfg.ServerName = c.Host
	}
	conn, err := netdns.Dial(&d)(ctx, "tcp", addr)
	if err != nil {
		return err
	}
	_ = conn.SetDeadline(deadline)
	if c.Security == SecTLS {
		conn = tls.Client(conn, tlsCfg)
	}
	cl, err := smtp.NewClient(conn, c.Host)
	if err != nil {
		_ = conn.Close()
		return err
	}
	defer func() {
		if err != nil {
			_ = cl.Close()
			return
		}
		_ = cl.Quit()
	}()
	if c.Security == SecSTARTTLS {
		if ok, _ := cl.Extension("STARTTLS"); !ok {
			return errors.New("the server does not offer STARTTLS")
		}
		if err = cl.StartTLS(tlsCfg); err != nil {
			return err
		}
	}
	if c.Username != "" {
		if c.Security == SecNone {
			return errors.New("refusing to send the SMTP password without TLS")
		}
		if err = cl.Auth(smtp.PlainAuth("", c.Username, c.Password, c.Host)); err != nil {
			return err
		}
	}
	from := c.From
	if err = cl.Mail(addrOnly(from)); err != nil {
		return err
	}
	to := recipients(c.To)
	for _, r := range to {
		if err = cl.Rcpt(addrOnly(r)); err != nil {
			return err
		}
	}
	w, err := cl.Data()
	if err != nil {
		return err
	}
	if _, err = w.Write(buildMail(from, to, m)); err != nil {
		return err
	}
	return w.Close()
}

// addrOnly strips a display name: "A <a@b>" becomes "a@b".
func addrOnly(a string) string {
	if i := strings.LastIndex(a, "<"); i >= 0 {
		if j := strings.Index(a[i:], ">"); j > 0 {
			return a[i+1 : i+j]
		}
	}
	return strings.TrimSpace(a)
}

func buildMail(from string, to []string, m Message) []byte {
	var b strings.Builder
	b.WriteString("From: " + oneLine(from) + "\r\n")
	b.WriteString("To: " + oneLine(strings.Join(to, ", ")) + "\r\n")
	b.WriteString("Subject: " + mime.QEncoding.Encode("utf-8", "[Gonzo] "+oneLine(m.Title)) + "\r\n")
	b.WriteString("Date: " + m.At.Format(time.RFC1123Z) + "\r\n")
	b.WriteString("MIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Transfer-Encoding: 8bit\r\n\r\n")
	body := firstNonEmpty(m.Detail, m.Title)
	body = strings.ReplaceAll(strings.ReplaceAll(body, "\r\n", "\n"), "\n", "\r\n")
	b.WriteString(body + "\r\n")
	return []byte(b.String())
}
