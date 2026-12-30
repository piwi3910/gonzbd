// Package acmetls gives Gonzo's own web server a certificate from an ACME certificate authority such as
// Let's Encrypt (GONZBD-350). It is off by default: a reverse proxy stays the usual setup
// (docs/reverse-proxy.md), and with the setting off nothing listens on another port and no certificate
// authority is contacted.
//
// The pieces are small on purpose, so the DNS-01 story can plug into the same seam:
//
//   - Config is the stored setting and its validation.
//   - Solver answers one kind of ACME challenge; HTTP01 is the one in this package.
//   - Manager owns the account, the certificate, the renewal window and the backoff. It issues
//     ahead of time, never from a TLS handshake, so a client cannot make it contact the authority.
//   - Store keeps the account key, the certificate and the retry state under the state directory,
//     owner-only. Nothing else on disk is written.
//   - Service starts and stops the HTTPS listener and the optional challenge listener when the
//     setting changes.
package acmetls

import (
	"encoding/json"
	"fmt"
	"net"
	"net/mail"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

// The Let's Encrypt directories; Config.Directory also takes "production" and "staging" as names.
const (
	ProductionURL = "https://acme-v02.api.letsencrypt.org/directory"
	StagingURL    = "https://acme-staging-v02.api.letsencrypt.org/directory"
)

// Directory names accepted besides a URL.
const (
	DirProduction = "production"
	DirStaging    = "staging"
)

// DefaultHTTPSListen is the address HTTPS is served on unless set: the container runs as a normal user,
// which cannot bind port 443 without extra privileges, so the usual mapping is 443 to 8443.
const DefaultHTTPSListen = ":8443"

// MaxDomains bounds the names on one certificate (the authority's own limit is 100).
const MaxDomains = 100

// Config is the ACME setting, stored as JSON under settings.KeyACME.
type Config struct {
	// Enabled turns the whole feature on; it is false until an admin sets it.
	Enabled bool `json:"enabled"`
	// Domains are the host names on the one certificate.
	Domains []string `json:"domains"`
	// Email is where the authority sends expiry notices; optional.
	Email string `json:"email"`
	// Directory is "production", "staging" or the URL of another ACME directory.
	Directory string `json:"directory"`
	// AcceptTerms says the admin accepted the authority's terms of service.
	AcceptTerms bool `json:"accept_terms"`
	// HTTPSListen is the address HTTPS is served on; default ":8443".
	HTTPSListen string `json:"https_listen"`
	// ChallengeListen is an extra address that answers the HTTP-01 challenge, usually ":80" when the
	// process may bind it. Empty answers the challenge on the main listener only, which a mapping of
	// public port 80 to the main port reaches.
	ChallengeListen string `json:"challenge_listen"`
}

// FieldError is a rejected setting; Field names the JSON field.
type FieldError struct {
	Field  string
	Msg    string
	Detail string
}

func (e *FieldError) Error() string { return e.Field + ": " + e.Msg + ": " + e.Detail }

// DirectoryURL returns the URL of the ACME directory the setting names.
func (c Config) DirectoryURL() string {
	switch strings.ToLower(strings.TrimSpace(c.Directory)) {
	case "", DirProduction:
		return ProductionURL
	case DirStaging:
		return StagingURL
	}
	return strings.TrimSpace(c.Directory)
}

// Normalize returns c with names lower-cased, trimmed and deduplicated, and the defaults filled in.
func (c Config) Normalize() Config {
	var out []string
	for _, d := range c.Domains {
		d = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(d)), ".")
		if d != "" && !slices.Contains(out, d) {
			out = append(out, d)
		}
	}
	c.Domains = out
	c.Email = strings.TrimSpace(c.Email)
	c.Directory = strings.TrimSpace(c.Directory)
	if c.Directory == "" {
		c.Directory = DirProduction
	}
	c.HTTPSListen = strings.TrimSpace(c.HTTPSListen)
	if c.HTTPSListen == "" {
		c.HTTPSListen = DefaultHTTPSListen
	}
	c.ChallengeListen = strings.TrimSpace(c.ChallengeListen)
	return c
}

// Validate checks a normalized setting. Turning it on needs the terms accepted and at least one name.
func (c Config) Validate() *FieldError {
	if c.Enabled && !c.AcceptTerms {
		return &FieldError{"accept_terms", "terms of service not accepted", "accept the certificate authority's terms before turning HTTPS on"}
	}
	if c.Enabled && len(c.Domains) == 0 {
		return &FieldError{"domains", "no domain", "name at least one domain for the certificate"}
	}
	if len(c.Domains) > MaxDomains {
		return &FieldError{"domains", "too many domains", "a certificate holds at most " + strconv.Itoa(MaxDomains) + " names"}
	}
	for _, d := range c.Domains {
		if err := checkDomain(d); err != nil {
			return &FieldError{"domains", "invalid domain", err.Error()}
		}
	}
	if c.Email != "" {
		a, err := mail.ParseAddress(c.Email)
		if err != nil || a.Address != c.Email {
			return &FieldError{"email", "invalid email address", "use a plain address such as admin@example.com"}
		}
	}
	if err := checkDirectory(c.Directory); err != nil {
		return &FieldError{"directory", "invalid directory", err.Error()}
	}
	if err := checkListen(c.HTTPSListen); err != nil {
		return &FieldError{"https_listen", "invalid address", err.Error()}
	}
	if c.ChallengeListen != "" {
		if err := checkListen(c.ChallengeListen); err != nil {
			return &FieldError{"challenge_listen", "invalid address", err.Error()}
		}
		if c.ChallengeListen == c.HTTPSListen {
			return &FieldError{"challenge_listen", "invalid address", "the challenge listener needs an address of its own"}
		}
	}
	return nil
}

func checkDomain(d string) error {
	if strings.HasPrefix(d, "*") {
		return fmt.Errorf("%q: a wildcard needs the DNS challenge, which is not available", d)
	}
	if len(d) > 253 || !strings.Contains(d, ".") {
		return fmt.Errorf("%q is not a public host name", d)
	}
	if net.ParseIP(d) != nil {
		return fmt.Errorf("%q is an IP address; use a host name", d)
	}
	for _, l := range strings.Split(d, ".") {
		if l == "" || len(l) > 63 || l[0] == '-' || l[len(l)-1] == '-' {
			return fmt.Errorf("%q is not a valid host name", d)
		}
		for _, r := range l {
			if r > 127 || r != '-' && (r < '0' || r > '9') && (r < 'a' || r > 'z') {
				return fmt.Errorf("%q is not a valid host name; use the punycode form for non-ASCII names", d)
			}
		}
	}
	return nil
}

func checkDirectory(d string) error {
	switch strings.ToLower(d) {
	case DirProduction, DirStaging:
		return nil
	}
	u, err := url.Parse(d)
	if err != nil || u.Host == "" || u.User != nil {
		return fmt.Errorf("use production, staging or the https URL of an ACME directory")
	}
	if u.Scheme == "https" {
		return nil
	}
	if ip := net.ParseIP(u.Hostname()); u.Scheme == "http" && (u.Hostname() == "localhost" || ip != nil && ip.IsLoopback()) {
		return nil // a local test server
	}
	return fmt.Errorf("an ACME directory must use https (http is accepted for localhost only)")
}

func checkListen(addr string) error {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("use host:port or :port")
	}
	if host != "" && net.ParseIP(host) == nil && checkDomain(strings.ToLower(host)) != nil && host != "localhost" {
		return fmt.Errorf("the host part must be empty, an IP address or a host name")
	}
	if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
		return fmt.Errorf("the port must be 1 to 65535")
	}
	return nil
}

// Marshal returns the stored JSON of c.
func Marshal(c Config) string {
	b, _ := json.Marshal(c)
	return string(b)
}

// Unmarshal reads the stored JSON; an empty value is the default (off). The result is normalized.
func Unmarshal(raw string) (Config, error) {
	var c Config
	if strings.TrimSpace(raw) != "" {
		if err := json.Unmarshal([]byte(raw), &c); err != nil {
			return Config{}.Normalize(), err
		}
	}
	return c.Normalize(), nil
}
