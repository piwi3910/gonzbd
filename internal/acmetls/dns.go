package acmetls

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/piwi3910/gonzo/internal/redact"
)

// DNS-01 (GONZBD-351): the authority looks for a TXT record at _acme-challenge.<name>. A DNSProvider
// edits one zone; DNS01 is the Solver that uses it. The list of providers is short on purpose
// (Cloudflare and RFC 2136) and there are no command hooks.

// DNSPropagation is how long DNS01 waits after adding a record before it tells the authority to look,
// so the zone's name servers have it. Tests shorten it.
const DNSPropagation = 20 * time.Second

// DNSProvider adds and removes one TXT record. Implementations never put the credential into an error.
type DNSProvider interface {
	// Name is the provider's name in the setting and in error parameters.
	Name() string
	// AddTXT creates a TXT record at fqdn (no trailing dot) holding value, and returns a handle for
	// RemoveTXT. Records of other values at the same name are left alone: a certificate for example.com
	// and *.example.com needs two at once.
	AddTXT(ctx context.Context, fqdn, value string) (handle string, err error)
	// RemoveTXT removes the record AddTXT made. A record that is already gone is not an error.
	RemoveTXT(ctx context.Context, fqdn, value, handle string) error
}

// ProviderError is a failure of a DNS provider, as a code with parameters. Detail is scrubbed of the
// credential before it is built.
type ProviderError struct {
	Provider string
	// Op is "add", "remove", "zone" or "update": what was being done.
	Op string
	// Status is the HTTP status or the DNS response code name, when there is one.
	Status string
	// Detail is the provider's own words, short and without credentials.
	Detail string
	Err    error
}

func (e *ProviderError) Error() string {
	s := e.Provider + " " + e.Op + " failed"
	if e.Status != "" {
		s += " (" + e.Status + ")"
	}
	if e.Detail != "" {
		s += ": " + e.Detail
	}
	return s
}

// Unwrap returns the underlying error, already scrubbed.
func (e *ProviderError) Unwrap() error { return e.Err }

// scrubber removes a credential from text. The credential itself, its base64 and URL forms and what
// redact knows of are replaced.
type scrubber struct{ secret string }

func (s scrubber) text(in string) string {
	if s.secret != "" {
		in = strings.ReplaceAll(in, s.secret, redact.Mask)
	}
	in = redact.String(in)
	if len(in) > 300 {
		in = in[:297] + "..."
	}
	return in
}

// perr builds a ProviderError from err with the credential removed from every text it carries.
func (s scrubber) perr(provider, op, status string, err error) *ProviderError {
	pe := &ProviderError{Provider: provider, Op: op, Status: status}
	if err != nil {
		pe.Detail = s.text(err.Error())
		pe.Err = errors.New(pe.Detail)
	}
	return pe
}

// DNS01 answers DNS-01 challenges through a DNSProvider.
type DNS01 struct {
	p    DNSProvider
	wait time.Duration

	mu      sync.Mutex
	records map[string]string // fqdn|value -> handle
}

// NewDNS01 returns a solver that publishes through p and waits propagation after adding a record.
func NewDNS01(p DNSProvider, propagation time.Duration) *DNS01 {
	return &DNS01{p: p, wait: propagation, records: map[string]string{}}
}

// Type implements Solver.
func (*DNS01) Type() string { return ChallengeDNS01 }

// RecordName is where the authority looks: _acme-challenge.<name>, without a wildcard prefix.
func RecordName(domain string) string {
	return "_acme-challenge." + strings.TrimSuffix(strings.TrimPrefix(strings.ToLower(domain), "*."), ".")
}

// Present implements Solver. It adds the record and waits for it to spread; if the wait is cut short
// the record is removed again.
func (d *DNS01) Present(ctx context.Context, c Challenge) error {
	fqdn := RecordName(c.Domain)
	h, err := d.p.AddTXT(ctx, fqdn, c.Value)
	if err != nil {
		return err
	}
	d.mu.Lock()
	d.records[fqdn+"|"+c.Value] = h
	d.mu.Unlock()
	if d.wait <= 0 {
		return nil
	}
	t := time.NewTimer(d.wait)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		_ = d.CleanUp(context.WithoutCancel(ctx), c)
		return ctx.Err()
	}
}

// CleanUp implements Solver: it removes the record Present made, and only that one.
func (d *DNS01) CleanUp(ctx context.Context, c Challenge) error {
	fqdn := RecordName(c.Domain)
	key := fqdn + "|" + c.Value
	d.mu.Lock()
	h, ok := d.records[key]
	delete(d.records, key)
	d.mu.Unlock()
	if !ok {
		return nil
	}
	cctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	return d.p.RemoveTXT(cctx, fqdn, c.Value, h)
}

// NewDNSSolver builds the solver the setting names. propagation is the wait after adding a record; hc
// carries the Cloudflare calls (nil is a plain client).
func NewDNSSolver(c Config, propagation time.Duration, hc *http.Client) (Solver, error) {
	var p DNSProvider
	switch c.DNSProvider {
	case ProviderCloudflare:
		p = NewCloudflare(c.DNSSecret, c.DNSZone, hc)
	case ProviderRFC2136:
		p = NewRFC2136(RFC2136Config{
			Server: c.DNSServer, Zone: c.DNSZone, KeyName: c.DNSKeyName, Algorithm: c.DNSKeyAlgorithm, Secret: c.DNSSecret,
		})
	default:
		return nil, fmt.Errorf("unknown DNS provider %q", c.DNSProvider)
	}
	return NewDNS01(p, propagation), nil
}
