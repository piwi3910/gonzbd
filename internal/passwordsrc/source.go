// Package passwordsrc keeps the archive password list subscriptions
// (GONZBD-235): sources an admin chooses, an HTTPS address or a file in the
// config folder, each fetched on an interval into a stored copy that is tried
// after the hand-kept list when an archive is encrypted.
//
// A failed or refused refresh never replaces the copy. The copies, the
// source addresses and the header of a source are secrets: they are redacted
// from logs, diagnostics, the MCP server and every API answer, and sealed in
// encrypted backups.
package passwordsrc

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/piwi3910/gonzbd/internal/settings"
)

// Bounds of a source.
const (
	// MaxBytes is the largest list a source may answer with.
	MaxBytes = 1 << 20
	// MaxEntries is the most passwords one list may hold.
	MaxEntries = 10000
	// MaxSources is the most sources there can be.
	MaxSources = 20
	// MaskedHeader is what the API shows in place of a stored header value,
	// and what a client sends back to keep it.
	MaskedHeader = "********"
)

// Kinds of a source.
const (
	KindURL  = "url"
	KindFile = "file"
)

// Refresh intervals.
const (
	IntervalHourly = "hourly"
	Interval6h     = "6h"
	IntervalDaily  = "daily"
	IntervalWeekly = "weekly"
)

// Intervals lists the refresh intervals, shortest first.
var Intervals = []string{IntervalHourly, Interval6h, IntervalDaily, IntervalWeekly}

// Every returns how long an interval is; a day for one that is not known.
func Every(interval string) time.Duration {
	switch interval {
	case IntervalHourly:
		return time.Hour
	case Interval6h:
		return 6 * time.Hour
	case IntervalWeekly:
		return 7 * 24 * time.Hour
	}
	return 24 * time.Hour
}

// Source is one subscription.
type Source struct {
	ID   string
	Name string
	Kind string
	// URL is the address of a url source: a secret, the query string often
	// carries a token.
	URL string
	// Path is the file of a file source, relative to the config folder or
	// absolute inside it.
	Path string
	// HeaderName and HeaderValue are an optional request header (a token); the
	// value is a secret.
	HeaderName, HeaderValue string
	Interval                string
	Enabled                 bool
	Position                int
	// Passwords is the last good copy, in the order the source gave it; only
	// the repository reads it when asked to.
	Passwords []string
	// Count is how many passwords the copy holds.
	Count       int
	FetchedAt   time.Time // the last good copy
	AttemptedAt time.Time // the last try
	LastError   string
	ErrorDay    string // the UTC day the failure was last put in the activity log
	CreatedAt   time.Time
}

// FieldError is a setting an admin must fix.
type FieldError struct{ Field, Detail string }

func (e *FieldError) Error() string { return e.Field + ": " + e.Detail }

var (
	// ErrNotFound means there is no such source.
	ErrNotFound = errors.New("passwordsrc: not found")
	// ErrTooMany means MaxSources is reached.
	ErrTooMany = fmt.Errorf("passwordsrc: too many sources (the limit is %d)", MaxSources)
)

// Validate checks the fields an admin sets. A file path is checked as far as
// it can be without the file: see Service.CheckPath.
func (s Source) Validate() *FieldError {
	switch {
	case strings.TrimSpace(s.Name) == "" || utf8.RuneCountInString(s.Name) > 100:
		return &FieldError{"name", "give the source a name of up to 100 characters"}
	case !slices.Contains(Intervals, s.Interval):
		return &FieldError{"interval", "use hourly, 6h, daily or weekly"}
	case len(s.HeaderValue) > 2000:
		return &FieldError{"header_value", "the header value is too long"}
	}
	switch s.Kind {
	case KindURL:
		if err := checkURL(s.URL); err != nil {
			return &FieldError{"url", err.Error()}
		}
		if (s.HeaderName == "") != (s.HeaderValue == "") {
			return &FieldError{"header_name", "give both the header name and its value, or neither"}
		}
		if s.HeaderName != "" {
			if err := checkHeaderName(s.HeaderName); err != nil {
				return &FieldError{"header_name", err.Error()}
			}
			if strings.ContainsAny(s.HeaderValue, "\r\n\x00") {
				return &FieldError{"header_value", "the header value holds a line break"}
			}
		}
	case KindFile:
		if strings.TrimSpace(s.Path) == "" {
			return &FieldError{"path", "give the file, relative to the config folder or an absolute path inside it"}
		}
		if s.HeaderName != "" || s.HeaderValue != "" {
			return &FieldError{"header_name", "a file source has no header"}
		}
	default:
		return &FieldError{"kind", "use url or file"}
	}
	return nil
}

// checkURL accepts an https address with a host. The query string may carry a
// token and is kept; user info is refused (use the header).
func checkURL(raw string) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return errors.New("enter the full address of the list, starting with https://")
	}
	if u.Scheme != "https" {
		return errors.New("only https addresses are fetched, so a token is not sent in the clear")
	}
	if u.User != nil {
		return errors.New("put a token in the header field, not in the address")
	}
	return nil
}

func checkHeaderName(n string) error {
	if len(n) > 100 {
		return errors.New("the header name is too long")
	}
	for _, r := range n {
		ok := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("!#$%&'*+-.^_`|~", r)
		if !ok {
			return errors.New("a header name holds letters, digits and - only")
		}
	}
	switch strings.ToLower(n) {
	case "host", "content-length", "transfer-encoding", "connection", "user-agent":
		return errors.New("this header is set by gonzbd")
	}
	return nil
}

// SafeURL returns raw without user info and without its query string, which
// is replaced by a mark when there was one: the form that is safe to log,
// keep in an error and show.
func SafeURL(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return "(an address)"
	}
	u.User, u.Fragment, u.RawFragment = nil, "", ""
	if u.RawQuery != "" {
		u.RawQuery = "REDACTED"
	}
	return u.String()
}

// ---- parsing ----

// ParseError says why an answer is refused.
type ParseError struct{ Reason string }

func (e *ParseError) Error() string { return e.Reason }

// Parse reads a password list: plain text, one password per line; lines whose
// first character after spaces is # and blank lines are ignored. A password
// keeps its spaces; only the line break goes. Duplicates are dropped. A body
// that is not text, is larger than MaxBytes, has a line longer than the
// password limit, holds more than MaxEntries passwords or none at all is
// refused with the reason.
func Parse(body []byte) ([]string, error) {
	if len(body) > MaxBytes {
		return nil, &ParseError{fmt.Sprintf("the list is larger than %d KiB", MaxBytes>>10)}
	}
	body = bytes.TrimPrefix(body, []byte("\xef\xbb\xbf")) // a UTF-8 byte order mark
	if !utf8.Valid(body) || slices.Contains(body, 0) {
		return nil, &ParseError{"the answer is not plain text (binary data or not UTF-8)"}
	}
	if t := http.DetectContentType(body); !strings.HasPrefix(t, "text/plain") {
		return nil, &ParseError{"the answer is not plain text (it looks like " + strings.SplitN(t, ";", 2)[0] + ")"}
	}
	out := []string{}
	seen := map[string]bool{}
	for line := range strings.SplitSeq(string(body), "\n") {
		line = strings.TrimRight(line, "\r")
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if len(line) > settings.MaxPasswordLen {
			return nil, &ParseError{fmt.Sprintf("a line is longer than %d characters, so this is not a password list", settings.MaxPasswordLen)}
		}
		if seen[line] {
			continue
		}
		seen[line] = true
		out = append(out, line)
		if len(out) > MaxEntries {
			return nil, &ParseError{fmt.Sprintf("the list has more than %d passwords", MaxEntries)}
		}
	}
	if len(out) == 0 {
		return nil, &ParseError{"the list holds no passwords (only comments and blank lines)"}
	}
	return out, nil
}

// insideConfig reports whether abs is below dir, as written (symbolic links
// are resolved when the file is opened) and gives the path relative to dir.
func insideConfig(dir, abs string) (string, bool) {
	rel, err := filepath.Rel(filepath.Clean(dir), filepath.Clean(abs))
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", false
	}
	return rel, true
}
