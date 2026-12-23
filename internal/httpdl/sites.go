package httpdl

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/internal/store"
)

// Site is the credentials sent to one host: request headers (an Authorization header, an API key)
// and a cookie. Both are secrets: the API shows them masked, logs and errors never repeat them, and
// the backup carries them only in its sealed secrets entry. Masking is not encryption; the database
// holds them as they are.
type Site struct {
	Host    string            `json:"host"`
	Headers map[string]string `json:"headers"`
	Cookie  string            `json:"cookie"`
}

// Masked is what the API shows in place of a stored secret value, and what a client sends back to
// keep it.
const Masked = "********"

// Sites stores the credentials per site. Only the main process writes.
type Sites struct{ st *store.Store }

// NewSites returns the site store on st.
func NewSites(st *store.Store) *Sites { return &Sites{st: st} }

// ErrBadSite is a site that cannot be stored; its text says why.
var ErrBadSite = errors.New("invalid site")

// forbiddenHeader names the headers a site may not set: the ones the downloader owns.
var forbiddenHeader = map[string]bool{
	"host": true, "range": true, "if-range": true, "content-length": true, "transfer-encoding": true,
	"connection": true, "upgrade": true, "te": true, "trailer": true, "accept-encoding": true, "cookie": true,
}

// NormalizeHost lower-cases a host[:port] and refuses anything else (a scheme, a path, a login).
func NormalizeHost(h string) (string, error) {
	h = strings.ToLower(strings.TrimSpace(h))
	if h == "" || strings.ContainsAny(h, "/\\@ ?#\x00") || strings.Contains(h, "://") || len(h) > 255 {
		return "", fmt.Errorf("%w: a site is a host name such as files.example.org, with a port when it is not the default", ErrBadSite)
	}
	return h, nil
}

func validHeaderName(n string) bool {
	if n == "" || len(n) > 100 {
		return false
	}
	for _, r := range n {
		if r != '-' && (r < '0' || r > '9') && (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') {
			return false
		}
	}
	return true
}

func validValue(v string) bool {
	return len(v) <= 8192 && !strings.ContainsAny(v, "\r\n\x00")
}

// Check validates a site before it is stored.
func (s Site) Check() (Site, error) {
	h, err := NormalizeHost(s.Host)
	if err != nil {
		return Site{}, err
	}
	out := Site{Host: h, Headers: map[string]string{}, Cookie: strings.TrimSpace(s.Cookie)}
	if len(s.Headers) > 20 {
		return Site{}, fmt.Errorf("%w: at most 20 headers", ErrBadSite)
	}
	for k, v := range s.Headers {
		k = strings.TrimSpace(k)
		if !validHeaderName(k) {
			return Site{}, fmt.Errorf("%w: %q is not a valid header name", ErrBadSite, k)
		}
		if forbiddenHeader[strings.ToLower(k)] {
			return Site{}, fmt.Errorf("%w: the %s header is set by gonzbd (use the cookie field for cookies)", ErrBadSite, http.CanonicalHeaderKey(k))
		}
		if !validValue(v) {
			return Site{}, fmt.Errorf("%w: the value of %s has a line break or is too long", ErrBadSite, k)
		}
		out.Headers[http.CanonicalHeaderKey(k)] = v
	}
	if !validValue(out.Cookie) {
		return Site{}, fmt.Errorf("%w: the cookie has a line break or is too long", ErrBadSite)
	}
	return out, nil
}

// List returns every site, by host.
func (r *Sites) List(ctx context.Context) ([]Site, error) {
	rows, err := r.st.Read().QueryContext(ctx, `SELECT host, headers, cookie FROM http_sites ORDER BY host`)
	if err != nil {
		return nil, fmt.Errorf("httpdl: list sites: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []Site{}
	for rows.Next() {
		s, err := scanSite(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

type rowScanner interface{ Scan(...any) error }

func scanSite(row rowScanner) (Site, error) {
	var s Site
	var headers string
	if err := row.Scan(&s.Host, &headers, &s.Cookie); err != nil {
		return Site{}, err
	}
	s.Headers = map[string]string{}
	_ = json.Unmarshal([]byte(headers), &s.Headers)
	if s.Headers == nil {
		s.Headers = map[string]string{}
	}
	return s, nil
}

// Get returns the site of host; ok is false when there is none.
func (r *Sites) Get(ctx context.Context, host string) (Site, bool, error) {
	s, err := scanSite(r.st.Read().QueryRowContext(ctx, `SELECT host, headers, cookie FROM http_sites WHERE host = ?`, strings.ToLower(host)))
	if errors.Is(err, sql.ErrNoRows) {
		return Site{}, false, nil
	}
	if err != nil {
		return Site{}, false, fmt.Errorf("httpdl: read site: %w", err)
	}
	return s, true, nil
}

// Lookup returns the credentials for a request to host (host:port as in the address): the site of
// host:port, else the site of the bare host name.
func (r *Sites) Lookup(ctx context.Context, host string) (Site, bool) {
	if r == nil {
		return Site{}, false
	}
	host = strings.ToLower(host)
	keys := []string{host}
	if i := strings.LastIndex(host, ":"); i > 0 && !strings.HasSuffix(host, "]") {
		keys = append(keys, host[:i])
	}
	for _, k := range keys {
		if s, ok, err := r.Get(ctx, k); err == nil && ok {
			return s, true
		}
	}
	return Site{}, false
}

// Put stores s, replacing the site of its host.
func (r *Sites) Put(ctx context.Context, s Site) error {
	s, err := s.Check()
	if err != nil {
		return err
	}
	hs, _ := json.Marshal(s.Headers)
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx,
			`INSERT INTO http_sites(host, headers, cookie, updated_at) VALUES (?, ?, ?, ?)
			 ON CONFLICT(host) DO UPDATE SET headers = excluded.headers, cookie = excluded.cookie, updated_at = excluded.updated_at`,
			s.Host, string(hs), s.Cookie, time.Now().UTC().Format(time.RFC3339))
		return err
	})
}

// Delete removes the site of host; it reports whether there was one.
func (r *Sites) Delete(ctx context.Context, host string) (bool, error) {
	n := int64(0)
	err := r.st.Tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `DELETE FROM http_sites WHERE host = ?`, strings.ToLower(strings.TrimSpace(host)))
		if err != nil {
			return err
		}
		n, _ = res.RowsAffected()
		return nil
	})
	return n > 0, err
}

// MaskedView is the site as the API shows it: header values and the cookie are replaced by Masked,
// so a client sees which headers exist without reading them.
func (s Site) MaskedView() Site {
	out := Site{Host: s.Host, Headers: make(map[string]string, len(s.Headers))}
	for k := range s.Headers {
		out.Headers[k] = Masked
	}
	if s.Cookie != "" {
		out.Cookie = Masked
	}
	return out
}

// KeepSecrets fills the masked values of s (what a client saves back unchanged) from the stored
// site, so saving the form does not lose a secret.
func (s Site) KeepSecrets(stored Site) Site {
	out := Site{Host: s.Host, Headers: make(map[string]string, len(s.Headers)), Cookie: s.Cookie}
	for k, v := range s.Headers {
		if v == Masked {
			v = stored.Headers[k]
		}
		out.Headers[k] = v
	}
	if s.Cookie == Masked {
		out.Cookie = stored.Cookie
	}
	return out
}

// Hosts lists the hosts of ss, sorted.
func Hosts(ss []Site) []string {
	out := make([]string, len(ss))
	for i, s := range ss {
		out[i] = s.Host
	}
	sort.Strings(out)
	return out
}
