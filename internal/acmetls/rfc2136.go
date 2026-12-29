package acmetls

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/miekg/dns"
)

// RFC2136Config is what an RFC 2136 dynamic update needs.
type RFC2136Config struct {
	// Server is the name server that takes updates, host or host:port (default port 53).
	Server string
	// Zone is the zone to update, such as example.com.
	Zone string
	// KeyName, Algorithm ("hmac-sha256", "hmac-sha384", "hmac-sha512") and Secret (base64) are the TSIG key.
	KeyName, Algorithm, Secret string
}

// RFC2136 edits a zone with signed dynamic updates (RFC 2136, TSIG per RFC 8945) over TCP.
type RFC2136 struct {
	c  RFC2136Config
	sc scrubber
}

// NewRFC2136 returns the provider.
func NewRFC2136(c RFC2136Config) *RFC2136 { return &RFC2136{c: c, sc: scrubber{c.Secret}} }

// Name implements DNSProvider.
func (*RFC2136) Name() string { return ProviderRFC2136 }

func (r *RFC2136) tsigAlgorithm() string {
	switch r.c.Algorithm {
	case "hmac-sha384":
		return dns.HmacSHA384
	case "hmac-sha512":
		return dns.HmacSHA512
	}
	return dns.HmacSHA256
}

func (r *RFC2136) server() string {
	if _, _, err := net.SplitHostPort(r.c.Server); err == nil {
		return r.c.Server
	}
	return net.JoinHostPort(strings.Trim(r.c.Server, "[]"), "53")
}

func (r *RFC2136) txt(fqdn, value string) *dns.TXT {
	return &dns.TXT{
		Hdr: dns.RR_Header{Name: dns.Fqdn(fqdn), Rrtype: dns.TypeTXT, Class: dns.ClassINET, Ttl: 60},
		Txt: []string{value},
	}
}

func (r *RFC2136) update(ctx context.Context, op string, build func(m *dns.Msg)) error {
	m := new(dns.Msg)
	m.SetUpdate(dns.Fqdn(r.c.Zone))
	build(m)
	keyName := dns.Fqdn(r.c.KeyName)
	m.SetTsig(keyName, r.tsigAlgorithm(), 300, time.Now().Unix())
	cl := &dns.Client{Net: "tcp", Timeout: 20 * time.Second, TsigSecret: map[string]string{keyName: r.c.Secret}}
	resp, _, err := cl.ExchangeContext(ctx, m, r.server())
	if err != nil {
		return r.sc.perr(ProviderRFC2136, op, "", err)
	}
	if resp.Rcode != dns.RcodeSuccess {
		return r.sc.perr(ProviderRFC2136, op, dns.RcodeToString[resp.Rcode], fmt.Errorf("the server refused the update"))
	}
	return nil
}

// AddTXT implements DNSProvider. The handle is the record's text, which RemoveTXT sends back.
func (r *RFC2136) AddTXT(ctx context.Context, fqdn, value string) (string, error) {
	err := r.update(ctx, "add", func(m *dns.Msg) { m.Insert([]dns.RR{r.txt(fqdn, value)}) })
	return value, err
}

// RemoveTXT implements DNSProvider: it deletes exactly the record that was added.
func (r *RFC2136) RemoveTXT(ctx context.Context, fqdn, value, _ string) error {
	return r.update(ctx, "remove", func(m *dns.Msg) { m.Remove([]dns.RR{r.txt(fqdn, value)}) })
}
