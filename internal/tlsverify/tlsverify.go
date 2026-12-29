// Package tlsverify is the switch that turns certificate verification off for selected outbound
// calls (GONZBD-345). It is deliberately narrow:
//
//   - three classes exist and no more: indexers, webhooks and remote sources. Debrid APIs, the update
//     check, plugin installs and backup destinations carry credentials or code and have no class, so
//     no setting can reach them: their clients are built without a Router and this package is not
//     imported there (TestVerifyTLSNeverOffForCredentialClasses guards it);
//   - a class that is off applies to one target at a time: a request names the host it was meant for
//     (WithTarget) and only a request to that host skips verification, so a redirect to another host
//     verifies again;
//   - verification stays on by default, and a failure while it is on carries a code and the
//     certificate's SHA-256 fingerprint, so the user can see what the server presented.
//
// The unverified transport still sets up TLS and encrypts; it only accepts any certificate. Redaction of
// credentials in logs does not depend on whether a call was verified (see the tests).
package tlsverify

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"sync/atomic"
)

// Class names a group of outbound calls whose verification can be switched off.
type Class string

// The classes. There is no class for debrid, the update check, plugin installs or backup destinations.
const (
	Indexers Class = "indexers"
	Webhooks Class = "webhooks"
	Remote   Class = "remote"
)

// Classes lists every class in a fixed order.
var Classes = []Class{Indexers, Webhooks, Remote}

// Valid reports whether c is a class.
func (c Class) Valid() bool {
	for _, k := range Classes {
		if k == c {
			return true
		}
	}
	return false
}

// Setting is the stored state: true means verify (the default), false means skip, per class.
type Setting map[Class]bool

// Default verifies everything.
func Default() Setting {
	s := Setting{}
	for _, c := range Classes {
		s[c] = true
	}
	return s
}

// Normalize fills the classes a Setting leaves out with true.
func (s Setting) Normalize() Setting {
	out := Default()
	for c, v := range s {
		if c.Valid() {
			out[c] = v
		}
	}
	return out
}

// Off lists the classes whose verification is off, in the fixed order.
func (s Setting) Off() []Class {
	var off []Class
	for _, c := range Classes {
		if v, ok := s[c]; ok && !v {
			off = append(off, c)
		}
	}
	return off
}

// Policy is the live setting; it is read on every call, so a change applies at once. A nil Policy
// verifies everything.
type Policy struct {
	off [3]atomic.Bool
}

func index(c Class) int {
	for i, k := range Classes {
		if k == c {
			return i
		}
	}
	return -1
}

// Set replaces the state with s (classes it leaves out verify).
func (p *Policy) Set(s Setting) {
	if p == nil {
		return
	}
	s = s.Normalize()
	for i, c := range Classes {
		p.off[i].Store(!s[c])
	}
}

// Off reports whether verification is switched off for c.
func (p *Policy) Off(c Class) bool {
	if p == nil {
		return false
	}
	i := index(c)
	return i >= 0 && p.off[i].Load()
}

// Setting returns the current state.
func (p *Policy) Setting() Setting {
	s := Default()
	for _, c := range Classes {
		s[c] = !p.Off(c)
	}
	return s
}

// ---- failure with a code ----

// CodeUntrusted is the code of a certificate that could not be verified.
const CodeUntrusted = "tls_untrusted"

// Error is a failed certificate verification: Fingerprint is the SHA-256 of the certificate the server
// presented (hex), so a client can show it and the user can pin or accept it knowingly.
type Error struct {
	Code        string
	Fingerprint string
	Err         error
}

func (e *Error) Error() string { return e.Err.Error() }
func (e *Error) Unwrap() error { return e.Err }

// Params are the values a client puts in the text of the code.
func (e *Error) Params() map[string]any { return map[string]any{"fingerprint": e.Fingerprint} }

// Fingerprint is the SHA-256 of a certificate as lower-case hex.
func Fingerprint(c *x509.Certificate) string {
	sum := sha256.Sum256(c.Raw)
	return hex.EncodeToString(sum[:])
}

// Wrap turns an x509 verification failure into an *Error with the certificate's fingerprint; any other
// error is returned as it is.
func Wrap(err error) error {
	if err == nil {
		return nil
	}
	var te *Error
	if errors.As(err, &te) {
		return err
	}
	var cert *x509.Certificate
	var ua x509.UnknownAuthorityError
	var hn x509.HostnameError
	var ci x509.CertificateInvalidError
	var ver *tls.CertificateVerificationError
	switch {
	case errors.As(err, &ua):
		cert = ua.Cert
	case errors.As(err, &hn):
		cert = hn.Certificate
	case errors.As(err, &ci):
		cert = ci.Cert
	case errors.As(err, &ver) && len(ver.UnverifiedCertificates) > 0:
		cert = ver.UnverifiedCertificates[0]
	}
	if cert == nil {
		return err
	}
	return &Error{Code: CodeUntrusted, Fingerprint: Fingerprint(cert), Err: err}
}

// ---- the router ----

type targetKey struct{}

type target struct {
	class Class
	host  string
}

// WithTarget marks the calls made with ctx as meant for host, of class. Only a request to that host
// can skip verification, and only while the class is off.
func WithTarget(ctx context.Context, c Class, host string) context.Context {
	return context.WithValue(ctx, targetKey{}, target{c, strings.ToLower(host)})
}

// Router is an http.RoundTripper over two transports. A request goes to Unverified only when its
// context names a class that is off and the request's host is the named host; everything else, redirects
// to other hosts included, goes to Verified. A verification failure of Verified carries its code.
type Router struct {
	Verified   http.RoundTripper
	Unverified http.RoundTripper
	Policy     *Policy
}

// UnverifiedConfig is the TLS configuration of the Unverified transport: any certificate is accepted.
func UnverifiedConfig(base *tls.Config) *tls.Config {
	c := &tls.Config{MinVersion: tls.VersionTLS12}
	if base != nil {
		c = base.Clone()
	}
	c.InsecureSkipVerify = true //nolint:gosec // the explicit, audited, per-class setting of GONZBD-345
	return c
}

// RoundTrip implements http.RoundTripper.
func (r *Router) RoundTrip(req *http.Request) (*http.Response, error) {
	rt := r.Verified
	if t, ok := req.Context().Value(targetKey{}).(target); ok && r.Unverified != nil &&
		r.Policy.Off(t.class) && strings.EqualFold(req.URL.Hostname(), t.host) && req.URL.Scheme == "https" {
		rt = r.Unverified
	}
	resp, err := rt.RoundTrip(req)
	if err != nil {
		return nil, Wrap(err)
	}
	return resp, nil
}
