package notify

import (
	"context"
	"net"
	"strconv"
	"time"
)

// Trace is what one delivery did, for the notification log. Every text in it
// is scrubbed of the channel's secrets.
type Trace struct {
	Method   string // the HTTP method, or SMTP
	Target   string // host and path, without query or tokens
	Request  string // body preview
	Code     int
	Response string
	Signed   bool
	Duration time.Duration

	secrets []string
}

type traceKey struct{}

func traceFrom(ctx context.Context) *Trace {
	t, _ := ctx.Value(traceKey{}).(*Trace)
	return t
}

// note records a finished HTTP call.
func (t *Trace) note(method, rawURL string, body []byte, signed bool) {
	if t == nil {
		return
	}
	t.Method, t.Target, t.Signed = method, SafeTarget(rawURL, t.secrets), signed
	if len(body) > 0 {
		t.Request = SafePreview(body, t.secrets)
	}
}

func (t *Trace) answer(code int, body []byte) {
	if t == nil {
		return
	}
	t.Code = code
	t.Response = cleanBody(string(body), t.secrets)
}

// SendTraced is Send that also reports what the delivery did, even when it
// failed.
func (s *Sender) SendTraced(ctx context.Context, c Channel, m Message) (Trace, error) {
	tr := &Trace{secrets: expandSecrets(c.secretValues())}
	start := time.Now()
	err := s.Send(context.WithValue(ctx, traceKey{}, tr), c, m)
	tr.Duration = time.Since(start)
	return *tr, err
}

// smtpTarget is the log target of an SMTP delivery.
func smtpTarget(host string, port int) string { return net.JoinHostPort(host, strconv.Itoa(port)) }
