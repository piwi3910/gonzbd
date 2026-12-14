// Package outbound holds the outbound HTTP proxy setting (GONZBD-154): the
// proxy NZB URL fetches, webhooks and the update check go through. The value
// is kept in memory so a request does not read the database; the API sets it
// when an admin saves the Network and proxy pane.
package outbound

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"

	"github.com/piwi3910/gonzbd/internal/nntp"
)

// MaskedPassword is what the API shows in place of a stored proxy password,
// and what a client sends back to keep it.
const MaskedPassword = "********"

// Parse checks a proxy address: http, https, socks5 or socks5h with a host
// and no path. An empty string means no proxy and returns nil.
func Parse(raw string) (*url.URL, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	u, err := url.Parse(raw)
	if err != nil {
		return nil, errors.New("not a valid address")
	}
	switch u.Scheme {
	case "http", "https", "socks5", "socks5h":
	default:
		return nil, errors.New("use an http://, https:// or socks5:// address, for example http://proxy.lan:3128")
	}
	if u.Hostname() == "" {
		return nil, errors.New("the address has no host")
	}
	if (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" {
		return nil, errors.New("the address must be scheme://[user:password@]host:port without a path")
	}
	u.Path = ""
	return u, nil
}

// Masked returns raw with the password replaced by MaskedPassword.
func Masked(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.User == nil {
		return raw
	}
	if _, ok := u.User.Password(); !ok {
		return raw
	}
	u.User = url.UserPassword(u.User.Username(), MaskedPassword)
	return strings.Replace(u.String(), url.QueryEscape(MaskedPassword), MaskedPassword, 1)
}

// KeepPassword fills the password of raw from stored when raw carries the
// masked one, so a client that saves the form back does not lose it.
func KeepPassword(raw, stored string) string {
	u, err := url.Parse(raw)
	if err != nil || u.User == nil {
		return raw
	}
	if p, _ := u.User.Password(); p != MaskedPassword {
		return raw
	}
	old, err := url.Parse(stored)
	if err != nil || old.User == nil {
		return raw
	}
	op, _ := old.User.Password()
	u.User = url.UserPassword(u.User.Username(), op)
	return u.String()
}

// NewsProxy is the SOCKS5 proxy news server connections use unless a server
// has its own (GONZBD-183). It is separate from Proxy, which carries web
// requests. The zero value means none.
type NewsProxy struct{ v atomic.Pointer[string] }

// Set replaces the proxy; "" removes it. It must be a socks5:// address.
func (p *NewsProxy) Set(raw string) error {
	raw = strings.TrimSpace(raw)
	if _, err := nntp.ParseProxy(raw); err != nil {
		return err
	}
	p.v.Store(&raw)
	return nil
}

// Get returns the address, with its password, or "".
func (p *NewsProxy) Get() string {
	if p == nil {
		return ""
	}
	if s := p.v.Load(); s != nil {
		return *s
	}
	return ""
}

// Proxy is the current outbound proxy. The zero value means none.
type Proxy struct{ u atomic.Pointer[url.URL] }

// Set replaces the proxy; "" removes it.
func (p *Proxy) Set(raw string) error {
	u, err := Parse(raw)
	if err != nil {
		return err
	}
	p.u.Store(u)
	return nil
}

// URL returns the proxy, or nil.
func (p *Proxy) URL() *url.URL {
	if p == nil {
		return nil
	}
	return p.u.Load()
}

// Func is an http.Transport.Proxy: the configured proxy for every request.
// When none is configured it falls back to fallback (nil means a direct
// connection).
func (p *Proxy) Func(fallback func(*http.Request) (*url.URL, error)) func(*http.Request) (*url.URL, error) {
	return func(r *http.Request) (*url.URL, error) {
		if u := p.URL(); u != nil {
			return u, nil
		}
		if fallback != nil {
			return fallback(r)
		}
		return nil, nil
	}
}
