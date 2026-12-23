package torrentmeta

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"unicode"

	"github.com/piwi3910/gonzbd/internal/redact"
)

// The tracker list of a torrent (GONZBD-249): tiers of announce URLs. A tracker URL of a private
// tracker carries the passkey of the account (in its path or its query), so a URL is a secret: Redact is
// what is shown, logged and put in a diagnostic, and a URL is only ever written, not read back.

// MaxTrackers bounds the trackers of one torrent, all tiers together.
const MaxTrackers = 128

const maxTrackerURL = 2048

// Errors of the tracker list.
var (
	ErrTrackerInvalid   = errors.New("torrentmeta: invalid tracker URL")
	ErrTrackerDuplicate = errors.New("torrentmeta: the torrent already has this tracker")
	ErrTrackerNotFound  = errors.New("torrentmeta: no such tracker")
	ErrTrackerAmbiguous = errors.New("torrentmeta: more than one tracker has this address")
	ErrTrackerLimit     = errors.New("torrentmeta: too many trackers")
)

// Tiers is the announce list: the trackers of a tier are alternatives, the tiers are tried in order.
type Tiers [][]string

// ParseTracker checks a tracker URL and returns it trimmed. Only http, https and udp trackers are
// used (WebTorrent trackers are off), the host is named, and the address holds no control character.
func ParseTracker(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" || len(s) > maxTrackerURL {
		return "", fmt.Errorf("%w: a tracker URL is 1 to %d characters", ErrTrackerInvalid, maxTrackerURL)
	}
	if strings.IndexFunc(s, func(r rune) bool { return unicode.IsControl(r) || unicode.IsSpace(r) }) >= 0 {
		return "", fmt.Errorf("%w: it has spaces or control characters", ErrTrackerInvalid)
	}
	u, err := url.Parse(s)
	if err != nil {
		return "", fmt.Errorf("%w: it is not a URL", ErrTrackerInvalid)
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https", "udp":
	default:
		return "", fmt.Errorf("%w: use an http, https or udp address", ErrTrackerInvalid)
	}
	if u.Hostname() == "" {
		return "", fmt.Errorf("%w: it names no host", ErrTrackerInvalid)
	}
	if p := u.Port(); p != "" && p == "0" {
		return "", fmt.Errorf("%w: port 0", ErrTrackerInvalid)
	}
	return s, nil
}

// secretSegment matches the path segment that is a passkey: a long run of letters, digits, "_" and "-".
var secretSegment = regexp.MustCompile(`^[A-Za-z0-9_-]{16,}$`)

// Redact returns a tracker URL as it may be shown: without its login, with the secret parameters of its
// query and the passkey of its path replaced. The host, scheme and the plain words of the path stay, so
// the tracker is recognisable.
func Redact(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return redact.String(raw)
	}
	if u.User != nil {
		u.User = url.User(redact.Mask)
	}
	u.RawQuery = redactQuery(u.RawQuery)
	u.Fragment, u.RawFragment = "", ""
	segs := strings.Split(u.EscapedPath(), "/")
	for i, s := range segs {
		if secretSegment.MatchString(s) {
			segs[i] = redact.Mask
		}
	}
	u.RawPath = ""
	u.Path = strings.Join(segs, "/")
	return strings.ReplaceAll(u.String(), "%2F", "/")
}

// secretParam matches the names of the query parameters of a tracker that hold a credential.
var secretParam = regexp.MustCompile(`(?i)pass|key|auth|token|sig|secret|login|user|uid`)

// redactQuery masks the value of every parameter that is named like a credential, or looks like one.
func redactQuery(raw string) string {
	if raw == "" {
		return ""
	}
	parts := strings.Split(redact.Query(raw), "&")
	for i, p := range parts {
		k, v, ok := strings.Cut(p, "=")
		if ok && v != redact.Mask && (secretParam.MatchString(k) || secretSegment.MatchString(v)) {
			parts[i] = k + "=" + redact.Mask
		}
	}
	return strings.Join(parts, "&")
}

var urlInText = regexp.MustCompile(`(?i)(?:https?|udp)://[^\s"'<>]+`)

// RedactText removes the tracker addresses from a message (an error the library or the network gave): the
// URLs it knows are replaced by their redacted form, any other address as well.
func RedactText(msg string, known ...string) string {
	for _, k := range known {
		if k != "" {
			msg = strings.ReplaceAll(msg, k, Redact(k))
		}
	}
	msg = urlInText.ReplaceAllStringFunc(msg, func(m string) string {
		trail := ""
		for len(m) > 0 && strings.ContainsRune(`.,;:)]`, rune(m[len(m)-1])) {
			trail = m[len(m)-1:] + trail
			m = m[:len(m)-1]
		}
		return Redact(m) + trail
	})
	return redact.String(msg)
}

// Count is the number of trackers in all tiers.
func (t Tiers) Count() int {
	n := 0
	for _, tier := range t {
		n += len(tier)
	}
	return n
}

// Clone returns a copy that shares nothing with t.
func (t Tiers) Clone() Tiers {
	out := make(Tiers, len(t))
	for i, tier := range t {
		out[i] = append([]string(nil), tier...)
	}
	return out
}

// Clean checks every URL of the list, drops empty tiers and duplicates, and returns the result.
func Clean(t Tiers) (Tiers, error) {
	seen := map[string]bool{}
	out := Tiers{}
	for _, tier := range t {
		var keep []string
		for _, raw := range tier {
			s, err := ParseTracker(raw)
			if err != nil {
				return nil, err
			}
			if seen[s] {
				continue
			}
			seen[s] = true
			keep = append(keep, s)
		}
		if len(keep) > 0 {
			out = append(out, keep)
		}
	}
	if out.Count() > MaxTrackers {
		return nil, fmt.Errorf("%w: at most %d", ErrTrackerLimit, MaxTrackers)
	}
	return out, nil
}

// Find returns the place of the tracker that ref names: the URL as it is stored, or the redacted form
// Redact gives of it (what a client was shown). A redacted form two trackers share is ambiguous.
func (t Tiers) Find(ref string) (tier, idx int, err error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return 0, 0, ErrTrackerNotFound
	}
	for i, tr := range t {
		for j, u := range tr {
			if u == ref {
				return i, j, nil
			}
		}
	}
	found := 0
	for i, tr := range t {
		for j, u := range tr {
			if Redact(u) == ref {
				tier, idx = i, j
				found++
			}
		}
	}
	switch found {
	case 0:
		return 0, 0, ErrTrackerNotFound
	case 1:
		return tier, idx, nil
	}
	return 0, 0, ErrTrackerAmbiguous
}

// Add returns the list with the tracker u in tier (0 based); a tier past the last one makes a new tier.
func (t Tiers) Add(u string, tier int) (Tiers, error) {
	s, err := ParseTracker(u)
	if err != nil {
		return nil, err
	}
	for _, tr := range t {
		for _, x := range tr {
			if x == s {
				return nil, ErrTrackerDuplicate
			}
		}
	}
	if t.Count() >= MaxTrackers {
		return nil, fmt.Errorf("%w: at most %d", ErrTrackerLimit, MaxTrackers)
	}
	out := t.Clone()
	if tier < 0 || tier >= len(out) {
		return append(out, []string{s}), nil
	}
	out[tier] = append(out[tier], s)
	return out, nil
}

// Edit returns the list with the tracker ref replaced by u, in the same place.
func (t Tiers) Edit(ref, u string) (Tiers, error) {
	i, j, err := t.Find(ref)
	if err != nil {
		return nil, err
	}
	s, err := ParseTracker(u)
	if err != nil {
		return nil, err
	}
	for a, tr := range t {
		for b, x := range tr {
			if x == s && (a != i || b != j) {
				return nil, ErrTrackerDuplicate
			}
		}
	}
	out := t.Clone()
	out[i][j] = s
	return out, nil
}

// Remove returns the list without the tracker ref; a tier that is left empty goes with it.
func (t Tiers) Remove(ref string) (Tiers, error) {
	i, j, err := t.Find(ref)
	if err != nil {
		return nil, err
	}
	out := t.Clone()
	out[i] = append(out[i][:j], out[i][j+1:]...)
	if len(out[i]) == 0 {
		out = append(out[:i], out[i+1:]...)
	}
	return out, nil
}
