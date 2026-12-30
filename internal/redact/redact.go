// Package redact removes credentials from text that is about to be logged,
// stored in a diagnostic or shown to a user: URL user info and secret query
// parameters, "key=value" secrets in free text, bearer tokens, and slog
// attributes whose key names a secret.
//
// It is the one place that decides what looks secret, so the JSON log
// handler (NewHandler), the request log and the diagnostics share one list.
// Redaction is best effort pattern matching, not a guarantee: callers still
// must not log secrets on purpose.
package redact

import (
	"fmt"
	"log/slog"
	"net/url"
	"regexp"
	"strings"

	"github.com/piwi3910/gonzo/internal/lazyre"
)

// Mask replaces a secret value.
const Mask = "REDACTED"

// secretWords are fragments of a key name that make its value a secret. A key
// matches when its lower-cased form contains one of them (so "Api-Key",
// "ma_password" and "x-session-token" all match).
var secretWords = []string{
	"password", "passwd", "passphrase", "secret", "token", "apikey", "api_key", "api-key",
	"nzbkey", "nzb_key", "authorization", "cookie", "csrf", "credential", "privatekey", "private_key",
	"rsskey", "passkey", "signature",
}

// exactKeys match only as a whole key (they are too short or too common to
// match as fragments).
var exactKeys = map[string]bool{
	"pass": true, "pw": true, "key": true, "auth": true, "sig": true,
	"session": true, "sid": true,
}

// SensitiveKey reports whether a field, header or parameter name holds a
// secret.
func SensitiveKey(name string) bool {
	k := strings.ToLower(strings.TrimSpace(name))
	if k == "" {
		return false
	}
	if exactKeys[k] {
		return true
	}
	for _, w := range secretWords {
		if strings.Contains(k, w) {
			return true
		}
	}
	return false
}

// queryKeys are the query parameters whose values are credentials. It is
// wider than SensitiveKey because indexers use terse names in NZB links ("r"
// is a newznab API key) that must not become secrets everywhere.
var queryKeys = map[string]bool{
	"apikey": true, "api_key": true, "nzbkey": true, "key": true, "token": true,
	"access_token": true, "password": true, "pass": true, "ma_password": true,
	"secret": true, "r": true, "i": true, "rsskey": true, "passkey": true,
	"auth": true, "sig": true, "signature": true,
}

// IsSensitive reports whether name (a query parameter, form field or log
// attribute key) carries a credential.
func IsSensitive(name string) bool { return sensitiveParam(name) }

func sensitiveParam(name string) bool {
	k := strings.ToLower(name)
	return queryKeys[k] || SensitiveKey(k)
}

// Query masks the values of secret parameters in a raw query string,
// preserving order and every other pair.
func Query(raw string) string {
	if raw == "" {
		return ""
	}
	parts := strings.Split(raw, "&")
	for i, p := range parts {
		key, val, hasValue := strings.Cut(p, "=")
		name := key
		if k, err := url.QueryUnescape(key); err == nil {
			name = k
		}
		if !hasValue {
			continue
		}
		if sensitiveParam(name) {
			parts[i] = key + "=" + Mask
			continue
		}
		// A value may itself be a URL carrying credentials (the SABnzbd
		// addurl "name" parameter): scrub it and keep the rest.
		if dec, err := url.QueryUnescape(val); err == nil {
			if clean := String(dec); clean != dec {
				parts[i] = key + "=" + url.QueryEscape(clean)
			}
		}
	}
	return strings.Join(parts, "&")
}

// URL returns raw without credentials: the user info and the values of
// secret query parameters, and no fragment. Text that does not parse as an
// absolute URL goes through String.
func URL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return String(raw)
	}
	if u.User != nil {
		u.User = url.User(Mask)
	}
	u.RawQuery = Query(u.RawQuery)
	u.Fragment, u.RawFragment = "", ""
	return u.String()
}

var (
	queryInText = func() *regexp.Regexp {
		names := make([]string, 0, len(queryKeys))
		for k := range queryKeys {
			names = append(names, regexp.QuoteMeta(k))
		}
		return regexp.MustCompile(`(?i)([?&;](?:` + strings.Join(names, "|") + `)=)[^&\s"'<>]*`)
	}()
	// userinfoInText matches "scheme://user:password@".
	userinfoInText = lazyre.New(`(?i)([a-z][a-z0-9+.-]*://)[^/\s@]+@`)
	// pairInText matches secret-looking "name=value" and "name: value"
	// pairs, the value being one token (or a quoted string).
	pairInText = lazyre.New(`(?i)\b([a-z0-9_.-]*(?:password|passwd|passphrase|secret|token|api[_-]?key|nzb[_-]?key|authorization|credential)[a-z0-9_.-]*\s*[=:]\s*)(?:(?:bearer|basic)\s+)?("[^"]*"|'[^']*'|[^\s,;&"'<>]+)`)
	// bearerInText matches an Authorization header value.
	bearerInText = lazyre.New(`(?i)\b(bearer|basic)\s+[a-z0-9._~+/=-]{8,}`)
)

// pemKeyInText matches a PEM private key block, such as the account key of the certificate
// authority or the key of a certificate (GONZBD-350); an unterminated block runs to the end.
var pemKeyInText = regexp.MustCompile(`(?s)-----BEGIN [A-Z ]*PRIVATE KEY-----.*?(?:-----END [A-Z ]*PRIVATE KEY-----|$)`)

// String removes credentials from free text that may quote URLs, headers or
// configuration, such as an error message.
func String(s string) string {
	if s == "" {
		return s
	}
	if strings.Contains(s, "PRIVATE KEY-----") {
		s = pemKeyInText.ReplaceAllString(s, Mask)
	}
	s = queryInText.ReplaceAllString(s, "${1}"+Mask)
	s = userinfoInText.ReplaceAllString(s, "${1}"+Mask+"@")
	s = pairInText.ReplaceAllString(s, "${1}"+Mask)
	return bearerInText.ReplaceAllString(s, "${1} "+Mask)
}

// ReplaceAttr is a slog.HandlerOptions.ReplaceAttr that masks attributes
// whose key names a secret and scrubs credentials out of string, error and
// stringer values. The built-in time, level and source keys are untouched.
func ReplaceAttr(groups []string, a slog.Attr) slog.Attr {
	if len(groups) == 0 {
		switch a.Key {
		case slog.TimeKey, slog.LevelKey, slog.SourceKey:
			return a
		}
	}
	a.Value = a.Value.Resolve()
	if a.Value.Kind() == slog.KindGroup {
		return a // members are visited by the handler with the group on the path
	}
	if SensitiveKey(a.Key) {
		if a.Value.String() == "" {
			return a
		}
		return slog.String(a.Key, Mask)
	}
	switch a.Value.Kind() {
	case slog.KindString:
		if s := a.Value.String(); s != "" {
			a.Value = slog.StringValue(String(s))
		}
	case slog.KindAny:
		switch v := a.Value.Any().(type) {
		case error:
			a.Value = slog.StringValue(String(v.Error()))
		case *url.URL:
			if v != nil {
				a.Value = slog.StringValue(URL(v.String()))
			}
		case fmt.Stringer:
			a.Value = slog.StringValue(String(v.String()))
		}
	default:
	}
	return a
}
