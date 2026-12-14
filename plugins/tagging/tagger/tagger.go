// Package tagger is the service behind the first-party "Job tags" gonzbd plugin: a
// small HTTP server a remote plugin talks to. gonzbd posts each job.added event to it,
// signed like a webhook; the service reads the rules from the plugin's settings form
// (which gonzbd sends with the event), decides which tags the job gets and answers with
// them. gonzbd stores the answer in the plugin's storage, where the plugin's panel in
// the job's details reads it.
package tagger

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// A rule is one entry of the "rules" list of the settings:
//
//	tag: condition; condition; ...
//
// A job gets the tag when every condition holds. Conditions:
//
//	name~REGEX      the job's name matches the regular expression (Go syntax), ignoring case
//	category=NAME   the job's category is NAME, ignoring case (category= is the default category)
//	size>5GB        the job is larger than this
//	size<500MB      the job is smaller than this
//
// A size is a number and B, KB, MB or GB (1 KB is 1024 bytes). A condition cannot hold
// a semicolon: write \x3b in a regular expression.
type Rule struct {
	Tag   string
	Conds []Cond
}

// Cond is one condition of a rule.
type Cond struct {
	kind string // "name", "category", "larger", "smaller"
	re   *regexp.Regexp
	text string
	size int64
}

// Job is what a rule looks at.
type Job struct {
	Name     string
	Category string
	Bytes    int64
}

var tagPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9 _.+-]{0,30}$`)

// ParseRule reads one rule.
func ParseRule(s string) (Rule, error) {
	tag, rest, ok := strings.Cut(s, ":")
	tag = strings.TrimSpace(tag)
	if !ok || !tagPattern.MatchString(tag) {
		return Rule{}, errors.New("a rule starts with a tag (letters, digits, spaces and _ . + -, at most 31 characters) and a colon")
	}
	r := Rule{Tag: tag}
	for part := range strings.SplitSeq(rest, ";") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		c, err := parseCond(part)
		if err != nil {
			return Rule{}, fmt.Errorf("%q: %w", part, err)
		}
		r.Conds = append(r.Conds, c)
	}
	if len(r.Conds) == 0 {
		return Rule{}, errors.New("a rule needs at least one condition")
	}
	return r, nil
}

func parseCond(s string) (Cond, error) {
	switch {
	case strings.HasPrefix(s, "name~"):
		re, err := regexp.Compile("(?i)" + s[len("name~"):])
		if err != nil {
			return Cond{}, fmt.Errorf("not a regular expression: %w", err)
		}
		return Cond{kind: "name", re: re}, nil
	case strings.HasPrefix(s, "category="):
		return Cond{kind: "category", text: strings.ToLower(strings.TrimSpace(s[len("category="):]))}, nil
	case strings.HasPrefix(s, "size>"), strings.HasPrefix(s, "size<"):
		n, err := parseSize(s[len("size>"):])
		if err != nil {
			return Cond{}, err
		}
		kind := "larger"
		if s[4] == '<' {
			kind = "smaller"
		}
		return Cond{kind: kind, size: n}, nil
	}
	return Cond{}, errors.New("a condition is name~REGEX, category=NAME, size>SIZE or size<SIZE")
}

func parseSize(s string) (int64, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	mult := int64(1)
	for _, u := range []struct {
		suffix string
		mult   int64
	}{{"gb", 1 << 30}, {"mb", 1 << 20}, {"kb", 1 << 10}, {"b", 1}} {
		if strings.HasSuffix(s, u.suffix) {
			mult, s = u.mult, strings.TrimSuffix(s, u.suffix)
			break
		}
	}
	f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil || f < 0 || f > 1<<40 {
		return 0, errors.New("a size is a number and B, KB, MB or GB")
	}
	return int64(f * float64(mult)), nil
}

func (c Cond) holds(j Job) bool {
	switch c.kind {
	case "name":
		return c.re.MatchString(j.Name)
	case "category":
		return strings.ToLower(j.Category) == c.text
	case "larger":
		return j.Bytes > c.size
	default:
		return j.Bytes < c.size
	}
}

// Matches reports whether the job gets the rule's tag.
func (r Rule) Matches(j Job) bool {
	for _, c := range r.Conds {
		if !c.holds(j) {
			return false
		}
	}
	return true
}

// Tags returns the tags the rules give the job, each once, in the order of the rules, at
// most max. A rule that cannot be read is skipped and returned in bad, with the reason.
func Tags(rules []string, j Job, max int) (tags, bad []string) {
	for _, s := range rules {
		r, err := ParseRule(s)
		if err != nil {
			bad = append(bad, fmt.Sprintf("%q: %v", s, err))
			continue
		}
		if len(tags) < max && r.Matches(j) && !slices.Contains(tags, r.Tag) {
			tags = append(tags, r.Tag)
		}
	}
	return tags, bad
}

// event is the part of gonzbd's event the service reads.
type event struct {
	Type string `json:"type"`
	Job  *struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		Category string `json:"category"`
		Bytes    int64  `json:"bytes"`
	} `json:"job"`
	Settings map[string]any `json:"settings"`
}

// DefaultMaxTags is the most tags one job gets when the settings do not say.
const DefaultMaxTags = 8

// Handler is the service: an http.Handler that checks the signature of each event with
// the plugin's signing secret and answers a job.added event with the job's tags.
type Handler struct {
	Secret string
	// Log receives what the service wants to say (nil: nothing).
	Log func(format string, args ...any)
}

// Verify checks the X-Gonzbd-Signature header: "sha256=" and the hex HMAC-SHA256 of the
// raw body with the signing secret.
func Verify(secret string, body []byte, header string) bool {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return hmac.Equal([]byte("sha256="+hex.EncodeToString(mac.Sum(nil))), []byte(header))
}

func (h Handler) logf(format string, args ...any) {
	if h.Log != nil {
		h.Log(format, args...)
	}
}

func (h Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "events are posted", http.StatusMethodNotAllowed)
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil || h.Secret == "" || !Verify(h.Secret, body, r.Header.Get("X-Gonzbd-Signature")) {
		http.Error(w, "bad signature", http.StatusUnauthorized)
		return
	}
	var ev event
	if err := json.Unmarshal(body, &ev); err != nil {
		http.Error(w, "bad event", http.StatusBadRequest)
		return
	}
	if ev.Type != "job.added" || ev.Job == nil || ev.Job.ID == "" {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	var rules []string
	if arr, ok := ev.Settings["rules"].([]any); ok {
		for _, v := range arr {
			if s, ok := v.(string); ok {
				rules = append(rules, s)
			}
		}
	}
	limit := DefaultMaxTags
	if n, ok := ev.Settings["max_tags"].(float64); ok && n >= 1 && n <= 20 {
		limit = int(n)
	}
	tags, bad := Tags(rules, Job{Name: ev.Job.Name, Category: ev.Job.Category, Bytes: ev.Job.Bytes}, limit)
	for _, b := range bad {
		h.logf("rule ignored: %s", b)
	}
	if len(tags) == 0 {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	value, _ := json.Marshal(tags)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"store": map[string]string{"tags." + ev.Job.ID: string(value)}})
}
