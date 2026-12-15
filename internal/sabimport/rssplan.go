package sabimport

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/internal/intake"
	"github.com/piwi3910/gonzbd/internal/lazyre"
	"github.com/piwi3910/gonzbd/internal/rss"
)

// AreaFeed marks the items of an RSS feed in the mapping table.
const AreaFeed = "rss"

// FeedPlan is one SABnzbd RSS feed address as it would be imported (GONZBD-190).
// A feed section with several addresses gives one plan per address.
type FeedPlan struct {
	Key  string `json:"key"` // the section name, with #2, #3 for further addresses; the id used in choices
	Name string `json:"name"`
	// URL is the address with every query value redacted: it usually carries
	// an indexer key and is never returned.
	URL             string     `json:"url"`
	IntervalMinutes int        `json:"interval_minutes"`
	Category        string     `json:"category"`
	Priority        *int       `json:"priority"`
	Enabled         bool       `json:"enabled"`
	Rules           []rss.Rule `json:"rules"`
	// NotImported lists, one line each, what of the feed or its filters has
	// no counterpart, with the reason.
	NotImported []string `json:"not_imported"`
	Selected    bool     `json:"selected"`
	// Status is ItemNew, or ItemDuplicate when a feed with this address is here.
	Status       string `json:"status"`
	ExistingName string `json:"existing_name,omitempty"`

	url string // the real address; never serialized
}

// maskFeedURL keeps the host and path of a feed address and redacts every
// query value and the user info.
func maskFeedURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return intake.RedactText(raw)
	}
	u.User, u.Fragment, u.RawFragment = nil, "", ""
	parts := strings.Split(u.RawQuery, "&")
	for i, p := range parts {
		if k, _, ok := strings.Cut(p, "="); ok {
			parts[i] = k + "=" + intake.Redacted
		}
	}
	u.RawQuery = strings.Join(parts, "&")
	return u.String()
}

// listOf reads a comma separated value; empty items are kept when keepEmpty is
// set, since the position of a filter's fields matters.
func listOf(v Value, keepEmpty bool) []string {
	var raw []string
	if v.IsList {
		raw = v.List
	} else {
		raw = strings.Split(v.Str, ",")
	}
	var out []string
	for _, s := range raw {
		if s = strings.TrimSpace(s); s != "" || keepEmpty {
			out = append(out, s)
		}
	}
	return out
}

var (
	ageRe    = lazyre.New(`(?i)^\s*(<=|>=|=<|=>|[<>])?\s*(\d+)\s*(mo|[ywdhms])?\s*$`)
	sizeRe   = lazyre.New(`(?i)^\s*(\d+(?:\.\d+)?)\s*([kmgtp])?b?\s*$`)
	filterRe = lazyre.New(`^filter(\d+)$`)
)

// sabPattern turns a SABnzbd filter text into a gonzbd pattern. SABnzbd
// searches a wildcard text anywhere in the title, gonzbd matches it against the
// whole title, so the wildcard gets a * at both ends.
func sabPattern(text string) string {
	t := strings.TrimSpace(text)
	if len(t) >= 3 && strings.EqualFold(t[:3], "re:") {
		return rss.RegexPrefix + strings.TrimSpace(t[3:])
	}
	if !strings.HasPrefix(t, "*") {
		t = "*" + t
	}
	if !strings.HasSuffix(t, "*") {
		t += "*"
	}
	return t
}

func sabSize(text string) (int64, bool) {
	m := sizeRe.FindStringSubmatch(text)
	if m == nil {
		return 0, false
	}
	n, err := strconv.ParseFloat(m[1], 64)
	if err != nil {
		return 0, false
	}
	pow := strings.Index("kmgtp", strings.ToLower(m[2])) + 1
	if m[2] == "" {
		pow = 0
	}
	for range pow {
		n *= 1024
	}
	return int64(n), true
}

// sabAgeHours reads a G filter: a maximum age as whole hours. min is true for a
// minimum age (>), which gonzbd has no test for.
func sabAgeHours(text string) (hours int, minimum, ok bool) {
	m := ageRe.FindStringSubmatch(text)
	if m == nil {
		return 0, false, false
	}
	n, err := strconv.Atoi(m[2])
	if err != nil || n <= 0 {
		return 0, false, false
	}
	per := map[string]float64{"y": 8760, "mo": 720, "w": 168, "d": 24, "h": 1, "m": 1.0 / 60, "s": 1.0 / 3600}
	unit := strings.ToLower(m[3])
	if unit == "" {
		unit = "d"
	}
	h := int(float64(n)*per[unit] + 0.999999)
	return max(h, 1), strings.HasPrefix(m[1], ">"), true
}

func isDefault(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "*", "default":
		return true
	}
	return false
}

// sabPP reports whether s sets a post-processing level (0 to 3).
func sabPP(s string) (int, bool) {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	return n, err == nil && n >= 0 && n <= 3
}

func isNoScript(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "none", "default", "*":
		return true
	}
	return false
}

// feeds maps the [rss] section.
func (b *builder) feeds(sec, misc *Section) {
	if sec == nil {
		return
	}
	interval := 60
	if v, ok := misc.Get("rss_rate"); ok {
		interval = min(max(intOr(strings.TrimSpace(v), 60), rss.MinInterval), rss.MaxInterval)
	}
	for _, c := range sec.Children {
		b.feed(c, interval)
	}
}

func (b *builder) feed(c *Section, interval int) {
	get := func(k string) string { v, _ := c.Get(k); return strings.TrimSpace(v) }
	var notes []string
	note := func(setting, reason string) {
		notes = append(notes, setting+": "+reason)
		b.item(AreaFeed, c.Name, setting, StatusUnsupported, "", "", reason)
	}
	fp := FeedPlan{Name: c.Name, IntervalMinutes: interval, Enabled: boolOr(get("enable"), false), Rules: []rss.Rule{}, NotImported: []string{}}

	if v, ok := c.Values["cat"]; ok && !isDefault(v.Str) {
		fp.Category = strings.TrimSpace(v.Str)
	} else if ok && strings.TrimSpace(v.Str) == "*" {
		b.item(AreaFeed, c.Name, "cat", StatusChanged, "*", "no category", "* means every category in SABnzbd; here the job gets the category its name matches, or none")
	}
	if pp := get("pp"); !isDefault(pp) {
		if n, ok := sabPP(pp); ok {
			note("pp", fmt.Sprintf("post-processing level %d is not set per feed; set it on the category", n))
		}
	}
	if s := get("script"); !isNoScript(s) {
		b.item(AreaScript, c.Name, "script", StatusUnsupported, s, "", "scripts are never imported or run; use 3rd-party integrations instead")
		notes = append(notes, "script: never imported or run")
	}
	switch p := strings.TrimSpace(get("priority")); {
	case isDefault(p) || p == "-100":
	default:
		n, err := strconv.Atoi(p)
		if err != nil || n < -1 || n > 2 {
			note("priority", fmt.Sprintf("priority %q has no feed-level equivalent (a feed cannot add paused jobs)", p))
		} else {
			fp.Priority = &n
		}
	}

	// The filters, in order. Disabled and untranslatable ones are listed.
	type filter struct {
		n   int
		key string
	}
	var keys []filter
	for _, k := range c.Keys {
		if m := filterRe.FindStringSubmatch(k); m != nil {
			n, _ := strconv.Atoi(m[1])
			keys = append(keys, filter{n, k})
		}
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i].n < keys[j].n })
	for _, f := range keys {
		b.filter(&fp, f.key, listOf(c.Values[f.key], true), note)
	}
	if len(keys) == 0 {
		b.item(AreaFeed, c.Name, "filters", StatusChanged, "", "no rules", "the feed has no filters; here a feed without rules adds nothing, add an accept rule")
	}
	for i := range fp.Rules {
		fp.Rules[i].Position = i
	}
	fp.NotImported = notes

	uris := listOf(c.Values["uri"], false)
	if len(uris) == 0 {
		b.item(AreaFeed, c.Name, "uri", StatusUnsupported, "", "", "the feed has no address")
		return
	}
	for i, u := range uris {
		p := fp
		p.Rules = append([]rss.Rule(nil), fp.Rules...)
		p.NotImported = append([]string{}, fp.NotImported...)
		p.Key = c.Name
		if i > 0 {
			p.Key = fmt.Sprintf("%s#%d", c.Name, i+1)
			p.Name = fmt.Sprintf("%s (%d)", c.Name, i+1)
		}
		p.url, p.URL = u, maskFeedURL(u)
		if err := rss.CheckURL(u); err != nil {
			b.item(AreaFeed, p.Key, "uri", StatusUnsupported, p.URL, "", err.Error())
			continue
		}
		b.item(AreaFeed, p.Key, "uri", StatusSupported, p.URL, "RSS feed", "")
		p.Status, p.Selected = ItemNew, true
		if name, ok := b.cur.FeedURLs[u]; ok {
			p.Status, p.Selected, p.ExistingName = ItemDuplicate, false, name
		}
		b.p.Feeds = append(b.p.Feeds, p)
	}
}

// filter maps one filterN entry: category, pp, script, type, text, priority, enabled.
func (b *builder) filter(fp *FeedPlan, key string, f []string, note func(setting, reason string)) {
	for len(f) < 7 {
		f = append(f, "")
	}
	cat, pp, script, typ, text, prio, enabled := f[0], f[1], f[2], f[3], f[4], f[5], f[6]
	if enabled == "0" {
		note(key, "the filter is switched off")
		return
	}
	r := rss.Rule{}
	switch typ {
	case "A":
		r.Action, r.Title = rss.ActionAccept, sabPattern(text)
	case "R":
		r.Action, r.Title = rss.ActionReject, sabPattern(text)
	case "M":
		r.Action, r.Title = rss.ActionRequire, sabPattern(text)
	case "C":
		r.Action, r.Category = rss.ActionRequire, sabPattern(text)
	case "<", ">":
		n, ok := sabSize(text)
		if !ok {
			note(key, fmt.Sprintf("the size %q cannot be read", text))
			return
		}
		r.Action = rss.ActionRequire
		if typ == "<" {
			r.SizeMax = n
		} else {
			r.SizeMin = n
		}
	case "G":
		h, minimum, ok := sabAgeHours(text)
		switch {
		case !ok:
			note(key, fmt.Sprintf("the age %q cannot be read", text))
			return
		case minimum:
			note(key, "a minimum age has no counterpart; rules only set a maximum age")
			return
		}
		r.Action, r.MaxAgeHours = rss.ActionRequire, h
	case "F", "S":
		note(key, "season and episode filters (type "+typ+") have no counterpart; use a title pattern such as *S02E*")
		return
	default:
		note(key, fmt.Sprintf("unknown filter type %q", typ))
		return
	}
	if (typ == "A" || typ == "R" || typ == "M" || typ == "C") && (strings.TrimSpace(text) == "" || sabPattern(text) == "**") {
		if typ != "A" { // an empty accept is "accept everything"
			note(key, "the filter has no text")
			return
		}
		r.Title = "*"
	}
	if r.Action == rss.ActionAccept {
		if !isDefault(cat) {
			r.SetCategory = strings.TrimSpace(cat)
		}
		switch p := strings.TrimSpace(prio); {
		case isDefault(p) || p == "-100":
		case p == "-2":
			r.Pause = true
		default:
			n, err := strconv.Atoi(p)
			if err != nil || n < -1 || n > 2 {
				note(key, fmt.Sprintf("priority %q is not imported", p))
			} else {
				r.SetPriority = &n
			}
		}
		if !isDefault(pp) {
			if n, ok := sabPP(pp); ok {
				note(key, fmt.Sprintf("post-processing level %d is not set per rule; set it on the category", n))
			}
		}
		if !isNoScript(script) {
			b.item(AreaScript, fp.Name, key+" script", StatusUnsupported, script, "", "scripts are never imported or run; use 3rd-party integrations instead")
			fp.NotImported = append(fp.NotImported, key+": script never imported or run")
		}
	}
	if ve := r.Validate(); ve != nil {
		note(key, "it cannot be imported: "+ve.Detail)
		return
	}
	fp.Rules = append(fp.Rules, r)
	st := StatusSupported
	reason := ""
	if typ == "<" || typ == ">" {
		st, reason = StatusChanged, "items with no size in the feed do not pass here"
	}
	b.item(AreaFeed, fp.Name, key, st, typ+" "+strings.TrimSpace(text), "rule "+strconv.Itoa(len(fp.Rules)), reason)
}

// applyFeeds stores the selected feeds with their rules. A feed starts with
// nothing seen and no backlog, so its first fetch only marks what it lists.
func applyFeeds(ctx context.Context, tx *sql.Tx, plans []FeedPlan, sel map[string]bool, res *ApplyResult) ([]string, error) {
	var count int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM rss_feeds`).Scan(&count); err != nil {
		return nil, err
	}
	have := map[string]bool{}
	rows, err := tx.QueryContext(ctx, `SELECT url FROM rss_feeds`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var u string
		if err := rows.Scan(&u); err != nil {
			_ = rows.Close()
			return nil, err
		}
		have[u] = true
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	var ids []string
	for _, p := range plans {
		if !sel[p.Key] {
			res.Feeds = append(res.Feeds, AppliedItem{Name: p.Name, Action: "skipped", Reason: "not selected"})
			continue
		}
		switch {
		case have[p.url]:
			res.Feeds = append(res.Feeds, AppliedItem{Name: p.Name, Action: "skipped", Reason: "a feed with this address is already here"})
			continue
		case count >= rss.MaxFeeds:
			res.Feeds = append(res.Feeds, AppliedItem{Name: p.Name, Action: "skipped", Reason: "a feed list holds at most 50 feeds"})
			continue
		}
		id := rss.NewID()
		var prio any
		if p.Priority != nil {
			prio = *p.Priority
		}
		en := 0
		if p.Enabled {
			en = 1
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO rss_feeds(id, name, url, interval_minutes, category, priority, enabled, take_backlog, position, created_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?, 0, ?, ?)`, id, p.Name, p.url, p.IntervalMinutes, p.Category, prio, en, count, now); err != nil {
			return nil, err
		}
		for i, r := range p.Rules {
			var rp any
			if r.SetPriority != nil {
				rp = *r.SetPriority
			}
			pause := 0
			if r.Pause {
				pause = 1
			}
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO rss_rules(id, feed_id, position, name, action, title, category, size_min, size_max, max_age_hours, set_category, set_priority, pause)
				 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				rss.NewID(), id, i, r.Name, r.Action, r.Title, r.Category, r.SizeMin, r.SizeMax, r.MaxAgeHours, r.SetCategory, rp, pause); err != nil {
				return nil, err
			}
		}
		count++
		have[p.url] = true
		ids = append(ids, id)
		reason := "Its first fetch marks what the feed lists as seen"
		if !p.Enabled {
			reason = "Imported switched off. " + reason
		}
		res.Feeds = append(res.Feeds, AppliedItem{Name: p.Name, Action: "created", Reason: reason})
	}
	return ids, nil
}

// dropFeeds removes feeds an import created, with their rules and memory.
func dropFeeds(ctx context.Context, tx *sql.Tx, ids []string) error {
	for _, id := range ids {
		if _, err := tx.ExecContext(ctx, `DELETE FROM rss_feeds WHERE id = ?`, id); err != nil {
			return err
		}
	}
	return nil
}
