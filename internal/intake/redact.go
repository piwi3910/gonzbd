package intake

import (
	"net/url"
	"regexp"
	"strings"

	"github.com/piwi3910/gonzbd/internal/lazyre"
)

// Redacted replaces a secret in logs, errors and job records.
const Redacted = "REDACTED"

// sensitiveParams are query parameters whose values are credentials. It
// extends the request-log list of internal/httpserver with the names
// indexers use in NZB links (r is the newznab API key of a download link).
var sensitiveParams = map[string]bool{
	"apikey": true, "api_key": true, "nzbkey": true, "key": true, "token": true,
	"access_token": true, "password": true, "pass": true, "ma_password": true,
	"secret": true, "r": true, "i": true, "rsskey": true, "passkey": true,
	"auth": true, "sig": true, "signature": true,
}

var secretInText = func() *regexp.Regexp {
	names := make([]string, 0, len(sensitiveParams))
	for k := range sensitiveParams {
		names = append(names, regexp.QuoteMeta(k))
	}
	return regexp.MustCompile(`(?i)([?&;](?:` + strings.Join(names, "|") + `)=)[^&\s"'<>]*`)
}()

// userinfoInText matches "scheme://user:password@" credentials in text.
var userinfoInText = lazyre.New(`(?i)([a-z][a-z0-9+.-]*://)[^/\s@]+@`)

// RedactURL returns raw with every credential removed: the user info and the
// values of sensitive query parameters. The result is safe to log and store.
func RedactURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return RedactText(raw)
	}
	if u.User != nil {
		u.User = url.User(Redacted)
	}
	if u.RawQuery != "" {
		parts := strings.Split(u.RawQuery, "&")
		for i, p := range parts {
			key, _, hasValue := strings.Cut(p, "=")
			if k, err := url.QueryUnescape(key); err == nil {
				key = k
			}
			if hasValue && sensitiveParams[strings.ToLower(key)] {
				parts[i] = key + "=" + Redacted
			}
		}
		u.RawQuery = strings.Join(parts, "&")
	}
	u.Fragment, u.RawFragment = "", ""
	return u.String()
}

// RedactText removes credentials from free text that may quote URLs, such as
// an error message.
func RedactText(s string) string {
	s = secretInText.ReplaceAllString(s, "${1}"+Redacted)
	return userinfoInText.ReplaceAllString(s, "${1}"+Redacted+"@")
}
