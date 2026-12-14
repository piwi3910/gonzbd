package rss

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Rule actions.
const (
	ActionAccept  = "accept"
	ActionReject  = "reject"
	ActionRequire = "require"
)

// Outcomes of running the rules over an item.
const (
	DecisionAccept = "accept"
	DecisionReject = "reject"
	DecisionIgnore = "ignore"
)

// RegexPrefix starts a title or category pattern that is a regular
// expression; anything else is a wildcard pattern.
const RegexPrefix = "re:"

const (
	maxPattern  = 500
	maxRules    = 200
	maxRuleName = 100
)

// Rule is one line of a feed's rules. The tests it holds (title, category,
// size, age) must all hold for it to match an item; a test left empty holds.
type Rule struct {
	ID       string `json:"id"`
	FeedID   string `json:"feed_id"`
	Position int    `json:"position"`
	Name     string `json:"name,omitempty"`
	Action   string `json:"action"`
	// Title and Category are wildcard patterns (* and ?) that must match the
	// whole value, or "re:" and a regular expression that must match part of
	// it. Both ignore case. Category is tested against every category of the
	// item.
	Title    string `json:"title,omitempty"`
	Category string `json:"category,omitempty"`
	// SizeMin and SizeMax are bytes; 0 sets no bound. An item whose feed gives
	// no size does not pass a size test.
	SizeMin int64 `json:"size_min,omitempty"`
	SizeMax int64 `json:"size_max,omitempty"`
	// MaxAgeHours is the oldest an item may be; 0 sets no bound. An item whose
	// feed gives no date does not pass it.
	MaxAgeHours int `json:"max_age_hours,omitempty"`

	// What an accepting rule sets on the job.
	SetCategory string `json:"set_category,omitempty"`
	SetPriority *int   `json:"set_priority,omitempty"`
	Pause       bool   `json:"pause,omitempty"`
}

// Validate checks a rule as it is saved.
func (r Rule) Validate() *FieldError {
	switch r.Action {
	case ActionAccept, ActionReject, ActionRequire:
	default:
		return &FieldError{"action", "the action is accept, reject or require"}
	}
	if len(r.Name) > maxRuleName {
		return &FieldError{"name", "the name is too long"}
	}
	for field, p := range map[string]string{"title": r.Title, "category": r.Category} {
		if _, err := compilePattern(p); err != nil {
			return &FieldError{field, err.Error()}
		}
	}
	switch {
	case r.SizeMin < 0 || r.SizeMax < 0:
		return &FieldError{"size_max", "a size cannot be negative"}
	case r.SizeMax > 0 && r.SizeMin > r.SizeMax:
		return &FieldError{"size_max", "the largest size is below the smallest"}
	case r.MaxAgeHours < 0 || r.MaxAgeHours > 24*3650:
		return &FieldError{"max_age_hours", "the age is out of range"}
	}
	if r.Action != ActionAccept && (r.SetCategory != "" || r.SetPriority != nil || r.Pause) {
		return &FieldError{"action", "only an accept rule sets a category, a priority or a pause"}
	}
	if r.SetPriority != nil && (*r.SetPriority < -1 || *r.SetPriority > 2) {
		return &FieldError{"set_priority", "the priority is -1 to 2"}
	}
	if len(r.SetCategory) > 100 {
		return &FieldError{"set_category", "the category name is too long"}
	}
	return nil
}

// FieldError is a validation failure naming the field it is about.
type FieldError struct{ Field, Detail string }

func (e *FieldError) Error() string { return e.Field + ": " + e.Detail }

// compilePattern turns a title or category pattern into a matcher; an empty
// pattern gives nil, which matches anything.
func compilePattern(p string) (*regexp.Regexp, error) {
	p = strings.TrimSpace(p)
	if p == "" {
		return nil, nil //nolint:nilnil // nil means no test
	}
	if len(p) > maxPattern {
		return nil, errors.New("the pattern is too long")
	}
	if rest, ok := strings.CutPrefix(p, RegexPrefix); ok {
		re, err := regexp.Compile("(?i)" + rest)
		if err != nil {
			return nil, fmt.Errorf("not a valid regular expression: %w", err)
		}
		return re, nil
	}
	var b strings.Builder
	b.WriteString("(?is)^")
	for _, c := range p {
		switch c {
		case '*':
			b.WriteString(".*")
		case '?':
			b.WriteString(".")
		default:
			b.WriteString(regexp.QuoteMeta(string(c)))
		}
	}
	b.WriteString("$")
	return regexp.Compile(b.String())
}

type compiled struct {
	Rule
	title, category *regexp.Regexp
}

// RuleSet is a feed's rules ready to run.
type RuleSet struct{ rules []compiled }

// Compile validates and prepares rules, which must already be in order.
func Compile(rules []Rule) (*RuleSet, error) {
	if len(rules) > maxRules {
		return nil, errors.New("a feed holds at most 200 rules")
	}
	rs := &RuleSet{rules: make([]compiled, 0, len(rules))}
	for _, r := range rules {
		if ve := r.Validate(); ve != nil {
			return nil, ve
		}
		t, _ := compilePattern(r.Title)
		c, _ := compilePattern(r.Category)
		rs.rules = append(rs.rules, compiled{Rule: r, title: t, category: c})
	}
	return rs, nil
}

// Decision is what the rules make of one item.
type Decision struct {
	// Outcome is DecisionAccept, DecisionReject or DecisionIgnore (no rule
	// accepted or rejected it).
	Outcome string `json:"outcome"`
	// Rule is the 1-based position of the deciding rule, 0 when none decided.
	Rule   int    `json:"rule"`
	RuleID string `json:"rule_id,omitempty"`
	Reason string `json:"reason"`

	SetCategory string `json:"-"`
	SetPriority *int   `json:"-"`
	Pause       bool   `json:"-"`
}

func (c compiled) matches(it Item, now time.Time) bool {
	if c.title != nil && !c.title.MatchString(it.Title) {
		return false
	}
	if c.category != nil {
		ok := false
		for _, cat := range it.Categories {
			if c.category.MatchString(cat) {
				ok = true
				break
			}
		}
		if !ok {
			return false
		}
	}
	if c.SizeMin > 0 || c.SizeMax > 0 {
		if it.Size <= 0 || it.Size < c.SizeMin || (c.SizeMax > 0 && it.Size > c.SizeMax) {
			return false
		}
	}
	if c.MaxAgeHours > 0 {
		if it.Published.IsZero() || now.Sub(it.Published) > time.Duration(c.MaxAgeHours)*time.Hour {
			return false
		}
	}
	return true
}

// Evaluate runs the rules over an item, top to bottom. An accept rule that
// matches takes the item and a reject rule that matches refuses it, and either
// ends the run. A require rule is a gate: an item that does not match it is
// refused, one that does goes on to the next rule. An item no rule decided is
// ignored.
func (rs *RuleSet) Evaluate(it Item, now time.Time) Decision {
	for i, c := range rs.rules {
		m := c.matches(it, now)
		pos := i + 1
		switch c.Action {
		case ActionAccept:
			if m {
				return Decision{Outcome: DecisionAccept, Rule: pos, RuleID: c.ID, Reason: "accepted by rule " + itoa(pos),
					SetCategory: c.SetCategory, SetPriority: c.SetPriority, Pause: c.Pause}
			}
		case ActionReject:
			if m {
				return Decision{Outcome: DecisionReject, Rule: pos, RuleID: c.ID, Reason: "rejected by rule " + itoa(pos)}
			}
		case ActionRequire:
			if !m {
				return Decision{Outcome: DecisionReject, Rule: pos, RuleID: c.ID, Reason: "does not meet required rule " + itoa(pos)}
			}
		}
	}
	return Decision{Outcome: DecisionIgnore, Reason: "no accept rule matches"}
}

func itoa(n int) string { return fmt.Sprint(n) }
