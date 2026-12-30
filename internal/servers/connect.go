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

	"github.com/piwi3910/gonzo/internal/netdns"
	"github.com/piwi3910/gonzo/internal/nntp"
)

// Connection test stages.
const (
	StageDNS = "dns"
	StageTCP = "tcp"
	// StageProxy is a failure reaching the server through its SOCKS5 proxy.
	StageProxy = "proxy"
	StageTLS   = "tls"
	StageAuth  = "auth"
	StageOK    = "ok"
)

const testTimeout = 10 * time.Second

// TestResult is the outcome of a connection test. Message is plain language
// for the user; Detail carries the underlying error text.
type TestResult struct {
	OK      bool   `json:"ok"`
	Stage   string `json:"stage"`
	Message string `json:"message"`
	Detail  string `json:"detail,omitempty"`
	// LatencyMs is how long connecting and signing in took.
	LatencyMs int64 `json:"latency_ms,omitempty"`
	// TLSVersion ("TLS 1.3") and CertExpires (the server certificate's
	// notAfter) are set once the TLS handshake succeeded, even when a later
	// stage such as signing in failed.
	TLSVersion  string     `json:"tls_version,omitempty"`
	CertExpires *time.Time `json:"cert_expires,omitempty"`
	// RetentionDays is always null for now: NNTP servers do not report their
	// retention, and probing it needs the message id of a known old article.
	// The field is reserved so clients need not change when a probe exists.
	RetentionDays *int `json:"retention_days"`
	// IPVersion echoes the server's setting ("auto", "ipv4", "ipv6").
	IPVersion string `json:"ip_version"`
	// AddressFamily is "IPv4" or "IPv6": the family the connection used, ""
	// when it could not be told (through a proxy that did not say). Address
	// is the server address when known.
	AddressFamily string `json:"address_family,omitempty"`
	Address       string `json:"address,omitempty"`
	// Proxy is the SOCKS5 proxy used, without credentials, "" for a direct connection.
	Proxy string `json:"proxy"`
	// Pipelining is what sending several requests at once on one connection
	// gave: set when the server's pipeline depth is above 1 and the sign-in
	// worked.
	Pipelining *PipeliningTest `json:"pipelining,omitempty"`
	// Endpoints is the result for every endpoint of the server, in order of
	// preference, when it was tested through TestEndpoints. The fields above
	// are the first (primary) endpoint's.
	Endpoints []EndpointTestResult `json:"endpoints,omitempty"`
}

// PipeliningTest is the outcome of the pipelining check of "Test connection".
type PipeliningTest struct {
	Supported bool `json:"supported"`
	// Configured is the depth set; DepthUsed the depth Gonzo would use on
	// this address after the check (1 when pipelining is not supported).
	Configured int    `json:"configured"`
	DepthUsed  int    `json:"depth_used"`
	Detail     string `json:"detail"`
	Summary    string `json:"summary"`
}

// EndpointTestResult is the outcome of testing one endpoint of a server.
type EndpointTestResult struct {
	ID    string `json:"id,omitempty"`
	Label string `json:"label"`
	Host  string `json:"host"`
	Port  int    `json:"port"`
	TLS   bool   `json:"tls"`
	TestResult
}

// TestEndpoints tests every endpoint of s, one after the other (a provider
// with a tight connection limit sees one test connection at a time), and
// returns the first endpoint's result with all of them in Endpoints: latency,
// TLS and sign-in per endpoint.
func TestEndpoints(ctx context.Context, s Server) TestResult {
	eps := s.Endpoints
	if len(eps) == 0 {
		eps = []Endpoint{{Host: s.Host, Port: s.Port, TLS: s.TLS}}
	}
	out := make([]EndpointTestResult, 0, len(eps))
	for _, e := range eps {
		es := s
		es.Host, es.Port, es.TLS = e.Host, e.Port, e.TLS
		out = append(out, EndpointTestResult{ID: e.ID, Label: e.Label, Host: e.Host, Port: e.Port, TLS: e.TLS, TestResult: Test(ctx, es)})
	}
	res := out[0].TestResult
	res.Endpoints = out
	return res
}

// testRootCAs overrides the system roots in tests that serve a self-signed
// certificate.
var testRootCAs *x509.CertPool

// Test checks DNS, TCP, TLS and login for s without saving anything. It
// reports the first stage that fails. It opens one NNTP connection, so it is
// gentle on providers with tight connection limits.
func Test(ctx context.Context, s Server) TestResult {
	ctx, cancel := context.WithTimeout(ctx, testTimeout)
	defer cancel()
	start := time.Now()
	var info tls.ConnectionState
	var haveTLS bool
	var conn nntp.ConnInfo
	r := dial(ctx, s, func(cs tls.ConnectionState) { info, haveTLS = cs, true }, func(ci nntp.ConnInfo) { conn = ci })
	r.IPVersion, r.AddressFamily, r.Address, r.Proxy = s.IPVersion, conn.Family, conn.Remote, conn.Proxy
	if r.IPVersion == "" {
		r.IPVersion = IPAuto
	}
	if r.Proxy == "" && s.EffectiveProxy != "" {
		r.Proxy = proxyLabel(s.EffectiveProxy)
	}
	r.LatencyMs = time.Since(start).Milliseconds()
	if haveTLS {
		r.TLSVersion = tls.VersionName(info.Version)
		if len(info.PeerCertificates) > 0 {
			exp := info.PeerCertificates[0].NotAfter.UTC()
			r.CertExpires = &exp
		}
	}
	return r
}

// proxyLabel is a proxy address without credentials.
func proxyLabel(raw string) string {
	u, err := nntp.ParseProxy(raw)
	if err != nil || u == nil {
		return ""
	}
	port := u.Port()
	if port == "" {
		port = "1080"
	}
	return "socks5://" + net.JoinHostPort(u.Hostname(), port)
}

func dial(ctx context.Context, s Server, onTLS func(tls.ConnectionState), onConn func(nntp.ConnInfo)) TestResult {
	if s.EffectiveProxy == "" {
		// Through a proxy the proxy resolves the name, unless a family was
		// chosen, which nntp.Dial then resolves itself.
		ips, err := lookupIPAddr(ctx, s.Host)
		if err != nil {
			return dnsFailure(s, err)
		}
		if n := s.IPNumber(); n != 0 && !hasFamily(ips, n) {
			return familyFailure(s)
		}
	}
	c, err := nntp.Dial(ctx, nntp.Config{Host: s.Host, Port: s.Port, TLS: s.TLS, Username: s.Username, Password: s.Password,
		RootCAs: testRootCAs, OnTLS: onTLS, IPVersion: s.IPNumber(), Proxy: s.EffectiveProxy, OnConnect: onConn})
	if err != nil {
		return classify(s, err)
	}
	var pipe *PipeliningTest
	if s.PipelineDepth > 1 {
		pr := c.ProbePipelining(ctx, min(s.PipelineDepth, 3))
		pipe = &PipeliningTest{Supported: pr.Supported, Configured: s.PipelineDepth, DepthUsed: 1, Detail: pr.Detail}
		if pr.Supported {
			pipe.DepthUsed = s.PipelineDepth
			pipe.Summary = "Pipelining: supported (depth used: " + strconv.Itoa(pipe.DepthUsed) + ")"
		} else {
			pipe.Summary = "Pipelining: not supported (depth used: 1)"
		}
	}
	_ = c.Close()
	msg := "Connected to " + s.Host + " on port " + strconv.Itoa(s.Port)
	if s.Username != "" {
		msg += " and signed in"
	}
	return TestResult{OK: true, Stage: StageOK, Message: msg, Pipelining: pipe}
}

func hasFamily(ips []net.IPAddr, n int) bool {
	for _, ip := range ips {
		if (ip.IP.To4() != nil) == (n == 4) {
			return true
		}
	}
	return false
}

func familyFailure(s Server) TestResult {
	fam := map[string]string{IPv4: "IPv4", IPv6: "IPv6"}[s.IPVersion]
	return TestResult{Stage: StageDNS, Message: s.Host + " has no " + fam + " address — choose automatic or the other address family", Detail: "no " + fam + " address for " + s.Host}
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
	var pe *nntp.ProxyError
	switch {
	case errors.As(err, &pe):
		return TestResult{Stage: StageProxy, Message: "Could not connect through the SOCKS5 proxy " + pe.Proxy + ": " + pe.Err.Error(), Detail: pe.Error()}
	case errors.As(err, &dns) && s.IPVersion != IPAuto && s.IPVersion != "":
		return familyFailure(s)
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

// lookupIPAddr resolves a news server's name: through the DNS servers the admin chose when there
// are any (GONZBD-343), else the system resolver.
func lookupIPAddr(ctx context.Context, host string) ([]net.IPAddr, error) {
	ips, err := netdns.LookupNetIP(ctx, "ip", host)
	if err != nil {
		return nil, err
	}
	out := make([]net.IPAddr, 0, len(ips))
	for _, ip := range ips {
		out = append(out, net.IPAddr{IP: ip.AsSlice(), Zone: ip.Zone()})
	}
	return out, nil
}
