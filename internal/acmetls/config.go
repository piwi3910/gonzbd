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
	"encoding/base64"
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

	// Challenge is how the names are proved: "http-01" (the default) or "dns-01" (GONZBD-351), which
	// needs no inbound port and is the only way to a wildcard name.
	Challenge string `json:"challenge"`
	// DNSProvider is who edits the DNS zone for dns-01: "cloudflare" or "rfc2136".
	DNSProvider string `json:"dns_provider"`
	// DNSZone is the zone the challenge records go into, such as example.com. Cloudflare finds the
	// zone itself when it is empty; RFC 2136 needs it.
	DNSZone string `json:"dns_zone"`
	// DNSServer is the name server that takes RFC 2136 updates, host or host:port (default port 53).
	DNSServer string `json:"dns_server"`
	// DNSKeyName and DNSKeyAlgorithm name the TSIG key of an RFC 2136 update; the algorithm is
	// "hmac-sha256" (the default), "hmac-sha384" or "hmac-sha512".
	DNSKeyName      string `json:"dns_key_name"`
	DNSKeyAlgorithm string `json:"dns_key_algorithm"`
	// DNSSecret is the provider credential: the Cloudflare API token, or the base64 TSIG secret. It is
	// a secret: it is stored apart from this JSON (settings.KeyACMEDNSSecret, blanked in a backup's
	// database and kept in its encrypted entry), and the API never returns it.
	DNSSecret string `json:"-"`
}

// Challenge types and DNS providers a Config names.
const (
	ProviderCloudflare = "cloudflare"
	ProviderRFC2136    = "rfc2136"
)

// DNS01 reports whether the names are proved through DNS.
func (c Config) DNS01() bool { return c.Challenge == ChallengeDNS01 }

// FieldError is a rejected setting; Field names the JSON field.
type FieldError struct {
	Field string
	// Code is a stable machine code for the refusal; the client words it in the user's language.
	Code   string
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
	c.Challenge = strings.ToLower(strings.TrimSpace(c.Challenge))
	if c.Challenge == "" {
		c.Challenge = ChallengeHTTP01
	}
	c.DNSProvider = strings.ToLower(strings.TrimSpace(c.DNSProvider))
	c.DNSZone = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(c.DNSZone)), ".")
	c.DNSServer = strings.TrimSpace(c.DNSServer)
	c.DNSKeyName = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(c.DNSKeyName)), ".")
	c.DNSKeyAlgorithm = strings.ToLower(strings.TrimSpace(c.DNSKeyAlgorithm))
	if c.DNSProvider == ProviderRFC2136 && c.DNSKeyAlgorithm == "" {
		c.DNSKeyAlgorithm = "hmac-sha256"
	}
	c.DNSSecret = strings.TrimSpace(c.DNSSecret)
	return c
}

// Validate checks a normalized setting. Turning it on needs the terms accepted and at least one name.
func (c Config) Validate() *FieldError {
	if c.Enabled && !c.AcceptTerms {
		return &FieldError{"accept_terms", "terms_not_accepted", "terms of service not accepted", "accept the certificate authority's terms before turning HTTPS on"}
	}
	if err := c.validateChallenge(); err != nil {
		return err
	}
	if c.Enabled && len(c.Domains) == 0 {
		return &FieldError{"domains", "no_domain", "no domain", "name at least one domain for the certificate"}
	}
	if len(c.Domains) > MaxDomains {
		return &FieldError{"domains", "too_many_domains", "too many domains", "a certificate holds at most " + strconv.Itoa(MaxDomains) + " names"}
	}
	for _, d := range c.Domains {
		if err := checkDomain(d, c.DNS01()); err != nil {
			return &FieldError{"domains", "invalid_domain", "invalid domain", err.Error()}
		}
	}
	if c.Email != "" {
		a, err := mail.ParseAddress(c.Email)
		if err != nil || a.Address != c.Email {
			return &FieldError{"email", "invalid_email", "invalid email address", "use a plain address such as admin@example.com"}
		}
	}
	if err := checkDirectory(c.Directory); err != nil {
		return &FieldError{"directory", "invalid_directory", "invalid directory", err.Error()}
	}
	if err := checkListen(c.HTTPSListen); err != nil {
		return &FieldError{"https_listen", "invalid_address", "invalid address", err.Error()}
	}
	if c.ChallengeListen != "" && !c.DNS01() {
		if err := checkListen(c.ChallengeListen); err != nil {
			return &FieldError{"challenge_listen", "invalid_address", "invalid address", err.Error()}
		}
		if c.ChallengeListen == c.HTTPSListen {
			return &FieldError{"challenge_listen", "invalid_address", "invalid address", "the challenge listener needs an address of its own"}
		}
	}
	return nil
}

// validateChallenge checks the challenge and, for dns-01, the provider settings. A credential that is
// missing is an error only while HTTPS is on, so the form can be filled in step by step.
func (c Config) validateChallenge() *FieldError {
	switch c.Challenge {
	case ChallengeHTTP01:
		return nil
	case ChallengeDNS01:
	default:
		return &FieldError{"challenge", "invalid_challenge", "invalid challenge", "use http-01 or dns-01"}
	}
	switch c.DNSProvider {
	case "":
		if c.Enabled {
			return &FieldError{"dns_provider", "dns_provider_missing", "no DNS provider", "name the DNS provider that holds the zone: cloudflare or rfc2136"}
		}
	case ProviderCloudflare, ProviderRFC2136:
	default:
		return &FieldError{"dns_provider", "invalid_dns_provider", "unknown DNS provider", "use cloudflare or rfc2136"}
	}
	if c.DNSZone != "" {
		if err := checkDomain(c.DNSZone, false); err != nil {
			return &FieldError{"dns_zone", "invalid_dns_zone", "invalid zone", err.Error()}
		}
	}
	if c.DNSProvider == ProviderRFC2136 {
		if c.DNSServer != "" {
			if err := checkDNSServer(c.DNSServer); err != nil {
				return &FieldError{"dns_server", "invalid_dns_server", "invalid DNS server", err.Error()}
			}
		}
		if !slices.Contains(TSIGAlgorithms, c.DNSKeyAlgorithm) {
			return &FieldError{"dns_key_algorithm", "invalid_dns_key_algorithm", "unknown TSIG algorithm", "use " + strings.Join(TSIGAlgorithms, ", ")}
		}
		if c.DNSKeyName != "" {
			if err := checkHostName(c.DNSKeyName); err != nil {
				return &FieldError{"dns_key_name", "invalid_dns_key_name", "invalid key name", err.Error()}
			}
		}
		if c.DNSSecret != "" {
			if b, err := base64.StdEncoding.DecodeString(c.DNSSecret); err != nil || len(b) == 0 {
				return &FieldError{"dns_secret", "invalid_dns_secret", "invalid TSIG secret", "the secret of a TSIG key is base64 text"}
			}
		}
	}
	if !c.Enabled {
		return nil
	}
	missing := func(field, code string) *FieldError {
		return &FieldError{field, code, "missing setting", "the " + c.DNSProvider + " provider needs " + field}
	}
	switch {
	case c.DNSSecret == "":
		return missing("dns_secret", "dns_secret_missing")
	case c.DNSProvider == ProviderRFC2136 && c.DNSServer == "":
		return missing("dns_server", "dns_server_missing")
	case c.DNSProvider == ProviderRFC2136 && c.DNSKeyName == "":
		return missing("dns_key_name", "dns_key_name_missing")
	case c.DNSProvider == ProviderRFC2136 && c.DNSZone == "":
		return missing("dns_zone", "dns_zone_missing")
	}
	return nil
}

// TSIGAlgorithms are the TSIG algorithms an RFC 2136 update may be signed with.
var TSIGAlgorithms = []string{"hmac-sha256", "hmac-sha384", "hmac-sha512"}

func checkHostName(n string) error {
	for _, l := range strings.Split(n, ".") {
		if l == "" || len(l) > 63 {
			return fmt.Errorf("%q is not a valid DNS name", n)
		}
		for _, r := range l {
			if r > 127 || r != '-' && r != '_' && (r < '0' || r > '9') && (r < 'a' || r > 'z') {
				return fmt.Errorf("%q is not a valid DNS name", n)
			}
		}
	}
	return nil
}

func checkDNSServer(s string) error {
	host, port := s, "53"
	if h, p, err := net.SplitHostPort(s); err == nil {
		host, port = h, p
	}
	if host == "" || net.ParseIP(strings.Trim(host, "[]")) == nil && checkHostName(strings.ToLower(host)) != nil {
		return fmt.Errorf("use a host name or an IP address, with an optional port")
	}
	if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
		return fmt.Errorf("the port must be 1 to 65535")
	}
	return nil
}

func checkDomain(d string, wildcard bool) error {
	if strings.HasPrefix(d, "*") {
		if !wildcard {
			return fmt.Errorf("%q: a wildcard needs the DNS challenge", d)
		}
		rest, ok := strings.CutPrefix(d, "*.")
		if !ok || strings.Contains(rest, "*") {
			return fmt.Errorf("%q: a wildcard is *. followed by a name, such as *.example.com", d)
		}
		d = rest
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
	if host != "" && net.ParseIP(host) == nil && checkDomain(strings.ToLower(host), false) != nil && host != "localhost" {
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
