package servers

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/internal/nntp"
)

// Connection test stages.
const (
	StageDNS  = "dns"
	StageTCP  = "tcp"
	StageTLS  = "tls"
	StageAuth = "auth"
	StageOK   = "ok"
)

const testTimeout = 10 * time.Second

// TestResult is the outcome of a connection test. Message is plain language
// for the user; Detail carries the underlying error text.
type TestResult struct {
	OK      bool   `json:"ok"`
	Stage   string `json:"stage"`
	Message string `json:"message"`
	Detail  string `json:"detail,omitempty"`
}

// Test checks DNS, TCP, TLS and login for s without saving anything. It
// reports the first stage that fails. It opens one NNTP connection, so it is
// gentle on providers with tight connection limits.
func Test(ctx context.Context, s Server) TestResult {
	ctx, cancel := context.WithTimeout(ctx, testTimeout)
	defer cancel()
	if _, err := net.DefaultResolver.LookupIPAddr(ctx, s.Host); err != nil {
		return dnsFailure(s, err)
	}
	c, err := nntp.Dial(ctx, nntp.Config{Host: s.Host, Port: s.Port, TLS: s.TLS, Username: s.Username, Password: s.Password})
	if err != nil {
		return classify(s, err)
	}
	_ = c.Close()
	msg := "Connected to " + s.Host + " on port " + strconv.Itoa(s.Port)
	if s.Username != "" {
		msg += " and signed in"
	}
	return TestResult{OK: true, Stage: StageOK, Message: msg}
}

func dnsFailure(s Server, err error) TestResult {
	return TestResult{Stage: StageDNS, Message: "Could not find the server name " + s.Host + " — check the hostname", Detail: err.Error()}
}

func classify(s Server, err error) TestResult {
	detail := err.Error()
	var dns *net.DNSError
	var certErr *tls.CertificateVerificationError
	var rec tls.RecordHeaderError
	var alert tls.AlertError
	var unk x509.UnknownAuthorityError
	var host x509.HostnameError
	var inv x509.CertificateInvalidError
	switch {
	case errors.As(err, &dns):
		return dnsFailure(s, err)
	case nntp.IsAuthError(err):
		return TestResult{Stage: StageAuth, Message: "The server rejected the username or password", Detail: detail}
	case errors.As(err, &certErr), errors.As(err, &unk), errors.As(err, &host), errors.As(err, &inv):
		return TestResult{Stage: StageTLS, Message: "The server's TLS certificate is not valid for " + s.Host + ": " + detail, Detail: detail}
	case errors.As(err, &rec):
		return TestResult{Stage: StageTLS, Message: "The server did not answer with TLS — try turning TLS off for this port", Detail: detail}
	case errors.As(err, &alert), strings.Contains(detail, "tls:"):
		return TestResult{Stage: StageTLS, Message: "The TLS handshake with " + s.Host + " failed", Detail: detail}
	case errors.Is(err, context.DeadlineExceeded):
		return TestResult{Stage: StageTCP, Message: "The server did not answer within 10 seconds — check the host, port and firewall", Detail: detail}
	}
	var op *net.OpError
	if errors.As(err, &op) && op.Op == "dial" {
		return TestResult{Stage: StageTCP, Message: "Connected to the name but the port refused the connection", Detail: detail}
	}
	var ne *nntp.Error
	if errors.As(err, &ne) {
		return TestResult{Stage: StageAuth, Message: "The server refused the connection: " + ne.Msg, Detail: detail}
	}
	return TestResult{Stage: StageAuth, Message: "The server did not greet us as an NNTP server should", Detail: detail}
}
