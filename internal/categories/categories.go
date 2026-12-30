// Package categories stores job categories: a destination, a default
// priority and post-processing options assigned on submission (GONZBD-70).
// The SABnzbd API lists them, the config import writes them, and intake
// applies them to new jobs.
package categories

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/piwi3910/gonzo/internal/store"
)

// Post-processing levels, as SABnzbd numbers them.
const (
	PPNone         = 0 // download only
	PPRepair       = 1 // + verify/repair
	PPUnpack       = 2 // + extract
	PPUnpackDelete = 3 // + delete archives after publication (default)
)

// Default is the implicit category of a job submitted without one. It always
// exists and cannot be deleted.
const Default = "*"

// Category is one category.
type Category struct {
	Name        string `json:"name"`
	Dir         string `json:"dir"`          // destination; "" = the complete dir
	Priority    int    `json:"priority"`     // default job priority
	PostProcess int    `json:"post_process"` // PP* level
	// Order is the position in the display and precedence order, from 1. It
	// is set by Reorder; Put keeps it.
	Order int `json:"order"`
	// SpeedCap limits the category's running jobs together, in bytes per
	// second; 0 is no cap. The global limit still applies.
	SpeedCap int64 `json:"speed_cap"`
	// DirectUnpack overrides the global direct unpack default for the
	// category's jobs; nil follows it.
	DirectUnpack *bool `json:"direct_unpack"`
	// Deobfuscate overrides the global switch for renaming obfuscated files
	// (GONZBD-175) for the category's jobs; nil follows it.
	Deobfuscate *bool `json:"deobfuscate"`
	// RemoveSamples overrides the global switch for removing sample and
	// proof files (GONZBD-177) for the category's jobs; nil follows it.
	RemoveSamples *bool `json:"remove_samples"`
	// HardLink overrides the global switch for hard-linking verified files
	// into the complete folder while the job downloads (GONZBD-188) for the
	// category's jobs; nil follows it.
	HardLink *bool `json:"hardlink"`
	// MatchPatterns are names (whole words; "*" matches any run of
	// characters) that file a job without a category here.
	MatchPatterns []string `json:"match_patterns"`
	// Aliases are other names for the category (GONZBD-187), as NZBGet's
	// Category.Aliases: indexer and API-client category names, case-insensitive,
	// with "*" for any run of characters and "?" for one character, that a
	// submission or an NZB's category meta may carry instead of Name. See Resolve.
	Aliases []string `json:"aliases"`
	// StartBeforeLower starts the category's jobs before those of categories
	// further down the order, within one job priority.
	StartBeforeLower bool `json:"start_before_lower"`
	// EncryptedAction is what happens to the category's jobs whose archive is
	// encrypted and no password opens: "continue", "pause" or "fail"; empty
	// follows the global default (GONZBD-176).
	EncryptedAction string `json:"encrypted_action"`
	// DuplicateAction is what happens to the category's jobs that duplicate
	// another job: "allow", "pause", "fail", "backup" or "refuse"; empty follows
	// the global default (GONZBD-181).
	DuplicateAction string `json:"duplicate_action"`
	// DebridAccount is the debrid account (GONZBD-227) the category's torrents and magnet links go
	// to instead of being refused: an account id, "" to follow the default category's choice, or
	// DebridNone to send them nowhere. On the default category "" is the same as DebridNone.
	DebridAccount string `json:"debrid_account"`
	// TorboxUsenet is how the category's NZBs use TorBox's Usenet downloader (GONZBD-296): "off", "fallback"
	// (TorBox takes over when the job fails with articles missing on every own server, or when no own
	// server is set up) or "always". "" follows the default category's choice; on the default category
	// "" is the same as "off". TorboxAccount is the TorBox debrid account that fetches them; "" takes
	// the category's own TorBox debrid account, else the first TorBox account.
	TorboxUsenet  string `json:"torbox_usenet"`
	TorboxAccount string `json:"torbox_account"`
	// DebridRoutes and DebridUnknownRoutes (GONZBD-293) say what happens to a torrent of the category
	// that goes to a debrid account, as an ordered list of routes tried in turn: "debrid_cached" (the
	// service has it cached), "torrent" (Gonzo's own BitTorrent client), "debrid_uncached" (the service
	// does not have it; it fetches it itself) and "refuse"; a list that is used up refuses. Empty
	// DebridRoutes follows the default category, whose empty list is debrid_cached, debrid_uncached.
	// DebridUnknownRoutes is the list for a torrent the check cannot place (the service has no cache
	// check, the check failed, no info hash); empty treats it as not cached.
	DebridRoutes        []string `json:"debrid_routes"`
	DebridUnknownRoutes []string `json:"debrid_unknown_routes"`
	// DebridAccounts is the group of accounts (GONZBD-295) in priority order: a new job goes to the
	// first healthy account with a free slot, and a job whose account fails before its transfer
	// starts moves to the next one. A single account is a group of one. DebridAccount always holds
	// the first member (or "" and DebridNone as before) so that older clients keep reading it; when
	// both are set, the group wins. See NormalizeDebrid.
	DebridAccounts []string `json:"debrid_accounts"`
	// SeedRatio and SeedMinutes override, for the category's torrents (GONZBD-229), the global limits
	// of their seeding: the ratio (uploaded / size) and the minutes after the publish at which a
	// finished torrent stops seeding and its seeding copy is removed. nil follows the global
	// setting; 0 is no limit of that kind.
	SeedRatio   *float64 `json:"seed_ratio"`
	SeedMinutes *int     `json:"seed_minutes"`
	// CrossRetryOff switches the cross-protocol retry (GONZBD-318) off for the category's jobs, whatever
	// the general setting says. False follows the setting.
	CrossRetryOff bool `json:"cross_retry_off"`
}

// ValidRoutes reports whether list is a list of route steps that can be stored.
func ValidRoutes(list []string) bool {
	if len(list) > 8 {
		return false
	}
	for _, st := range list {
		switch st {
		case "debrid_cached", "torrent", "debrid_uncached", "refuse":
		default:
			return false
		}
	}
	return true
}

// DebridNone is the value of Category.DebridAccount that sends torrents to no debrid account.
const DebridNone = "none"

// maxDebridGroup bounds the accounts of one group.
const maxDebridGroup = 20

// NormalizeDebrid makes DebridAccount and DebridAccounts agree: a group names DebridAccount as its
// first member, and a single account is a group of one. Blank members and repeats are dropped; with
// no group the single value stays ("" follows the default, DebridNone sends nowhere).
func (c Category) NormalizeDebrid() Category {
	seen := map[string]bool{}
	group := make([]string, 0, len(c.DebridAccounts)+1)
	for _, id := range c.DebridAccounts {
		id = strings.TrimSpace(id)
		if id == "" || id == DebridNone || seen[id] {
			continue
		}
		seen[id] = true
		group = append(group, id)
	}
	if len(group) == 0 && c.DebridAccount != "" && c.DebridAccount != DebridNone {
		group = append(group, c.DebridAccount)
	}
	if len(group) > 0 {
		c.DebridAccount = group[0]
	}
	c.DebridAccounts = group
	return c
}

// ValidDuplicateAction reports whether a is a duplicate action a category or
// the global default can carry: "refuse" is the classic behaviour, a clear
// error for an exact copy and nothing for a similar release.
func ValidDuplicateAction(a string) bool {
	switch a {
	case "refuse", "allow", "pause", "fail", "backup":
		return true
	}
	return false
}

var (
	// ErrNotFound means no category has that name.
	ErrNotFound = errors.New("categories: not found")
	// ErrExists means a category with that name (case-insensitive) exists.
	ErrExists = errors.New("categories: already exists")
	// ErrInvalid means the category's fields are not acceptable.
	ErrInvalid = errors.New("categories: invalid")
)

// Repo reads and writes categories.
type Repo struct{ st *store.Store }

// NewRepo returns a Repo on st.
func NewRepo(st *store.Store) *Repo { return &Repo{st: st} }

// maxPatterns bounds the match names of one category.
const maxPatterns = 50

// maxAliases bounds the aliases of one category.
const maxAliases = 50

func validate(c Category) error {
	n := strings.TrimSpace(c.Name)
	if n == "" || n != c.Name || len(n) > 100 || strings.ContainsAny(n, "/\\\x00") {
		return fmt.Errorf("%w: name %q", ErrInvalid, c.Name)
	}
	if c.Priority < -1 || c.Priority > 2 {
		return fmt.Errorf("%w: priority %d", ErrInvalid, c.Priority)
	}
	if c.PostProcess < PPNone || c.PostProcess > PPUnpackDelete {
		return fmt.Errorf("%w: post_process %d", ErrInvalid, c.PostProcess)
	}
	if strings.Contains(c.Dir, "\x00") {
		return fmt.Errorf("%w: dir", ErrInvalid)
	}
	if c.SpeedCap < 0 {
		return fmt.Errorf("%w: speed_cap %d", ErrInvalid, c.SpeedCap)
	}
	switch c.EncryptedAction {
	case "", "continue", "pause", "fail":
	default:
		return fmt.Errorf("%w: encrypted_action %q", ErrInvalid, c.EncryptedAction)
	}
	if c.DuplicateAction != "" && !ValidDuplicateAction(c.DuplicateAction) {
		return fmt.Errorf("%w: duplicate_action %q", ErrInvalid, c.DuplicateAction)
	}
	if len(c.DebridAccount) > 100 || strings.ContainsAny(c.DebridAccount, "\x00\r\n") {
		return fmt.Errorf("%w: debrid_account", ErrInvalid)
	}
	switch c.TorboxUsenet {
	case "", "off", "fallback", "always":
	default:
		return fmt.Errorf("%w: torbox_usenet %q", ErrInvalid, c.TorboxUsenet)
	}
	if len(c.TorboxAccount) > 100 || strings.ContainsAny(c.TorboxAccount, "\x00\r\n") {
		return fmt.Errorf("%w: torbox_account", ErrInvalid)
	}
	if !ValidRoutes(c.DebridRoutes) {
		return fmt.Errorf("%w: debrid_routes (use debrid_cached, torrent, debrid_uncached or refuse, at most 8)", ErrInvalid)
	}
	if !ValidRoutes(c.DebridUnknownRoutes) {
		return fmt.Errorf("%w: debrid_unknown_routes (use debrid_cached, torrent, debrid_uncached or refuse, at most 8)", ErrInvalid)
	}
	if len(c.DebridAccounts) > maxDebridGroup {
		return fmt.Errorf("%w: debrid_accounts: at most %d accounts", ErrInvalid, maxDebridGroup)
	}
	for _, id := range c.DebridAccounts {
		if len(id) > 100 || strings.ContainsAny(id, "\x00\r\n") {
			return fmt.Errorf("%w: debrid_accounts", ErrInvalid)
		}
	}
	if c.SeedRatio != nil && (*c.SeedRatio != *c.SeedRatio || *c.SeedRatio < 0 || *c.SeedRatio > 1000) {
		return fmt.Errorf("%w: seed_ratio", ErrInvalid)
	}
	if c.SeedMinutes != nil && (*c.SeedMinutes < 0 || *c.SeedMinutes > 60*24*365*10) {
		return fmt.Errorf("%w: seed_minutes", ErrInvalid)
	}
	if len(c.MatchPatterns) > maxPatterns {
		return fmt.Errorf("%w: at most %d match names", ErrInvalid, maxPatterns)
	}
	for _, p := range c.MatchPatterns {
		if t := strings.TrimSpace(p); t == "" || len(t) > 100 || strings.ContainsRune(t, 0) {
			return fmt.Errorf("%w: match name %q", ErrInvalid, p)
		}
	}
	if len(c.Aliases) > maxAliases {
		return fmt.Errorf("%w: at most %d aliases", ErrInvalid, maxAliases)
	}
	for _, a := range c.Aliases {
		if t := strings.TrimSpace(a); t == "" || len(t) > 100 || strings.ContainsAny(t, "\x00,") {
			return fmt.Errorf("%w: alias %q", ErrInvalid, a)
		}
	}
	return nil
}

// cleanPatterns trims the patterns and drops duplicates (case-insensitive).
func cleanPatterns(in []string) []string {
	out := []string{}
	seen := map[string]bool{}
	for _, p := range in {
		p = strings.TrimSpace(p)
		if k := strings.ToLower(p); p != "" && !seen[k] {
			seen[k] = true
			out = append(out, p)
		}
	}
	return out
}

func encodePatterns(in []string) string {
	b, _ := json.Marshal(cleanPatterns(in))
	return string(b)
}

func decodePatterns(s string) []string {
	var out []string
	if json.Unmarshal([]byte(s), &out) != nil || out == nil {
		return []string{}
	}
	return out
}

// encodeAliases stores aliases the way match names are stored.
func encodeAliases(in []string) string { return encodePatterns(in) }

func directToInt(p *bool) int {
	switch {
	case p == nil:
		return -1
	case *p:
		return 1
	}
	return 0
}

func directFromInt(n int) *bool {
	if n < 0 {
		return nil
	}
	b := n > 0
	return &b
}

// selectCols are the columns scan reads.
const selectCols = `name, dir, priority, post_process, position, speed_cap, direct_unpack, match_patterns, start_before_lower, deobfuscate, remove_samples` +
	`, encrypted_action, duplicate_action, aliases, hardlink, debrid_account, seed_ratio, seed_minutes, torbox_usenet, torbox_account, debrid_routes, debrid_unknown_routes, debrid_accounts, cross_retry_off`

type scanner interface{ Scan(...any) error }

func scan(sc scanner) (Category, error) {
	var c Category
	var du, deob, samples, hl int
	var pat, aliases, group string
	var ratio sql.NullFloat64
	var minutes sql.NullInt64
	var routes, unknownRoutes string
	if err := sc.Scan(&c.Name, &c.Dir, &c.Priority, &c.PostProcess, &c.Order, &c.SpeedCap, &du, &pat, &c.StartBeforeLower, &deob, &samples,
		&c.EncryptedAction, &c.DuplicateAction, &aliases, &hl, &c.DebridAccount, &ratio, &minutes, &c.TorboxUsenet, &c.TorboxAccount, &routes, &unknownRoutes, &group, &c.CrossRetryOff); err != nil {
		return Category{}, err
	}
	c.DebridAccounts = decodePatterns(group)
	c.DirectUnpack, c.MatchPatterns, c.Aliases = directFromInt(du), decodePatterns(pat), decodePatterns(aliases)
	c.Deobfuscate, c.RemoveSamples = directFromInt(deob), directFromInt(samples)
	c.HardLink = directFromInt(hl)
	c.DebridRoutes, c.DebridUnknownRoutes = decodePatterns(routes), decodePatterns(unknownRoutes)
	c = c.NormalizeDebrid()
	if ratio.Valid {
		c.SeedRatio = &ratio.Float64
	}
	if minutes.Valid {
		n := int(minutes.Int64)
		c.SeedMinutes = &n
	}
	return c, nil
}

func now() string { return time.Now().UTC().Format(time.RFC3339Nano) }

// List returns every category in display order, the Default category first.
func (r *Repo) List(ctx context.Context) ([]Category, error) {
	rows, err := r.st.Read().QueryContext(ctx, `SELECT `+selectCols+` FROM categories ORDER BY position, name COLLATE NOCASE`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := []Category{{Name: Default, PostProcess: PPUnpackDelete, MatchPatterns: []string{}, Aliases: []string{}}}
	for rows.Next() {
		c, err := scan(rows)
		if err != nil {
			return nil, err
		}
		if c.Name == Default {
			out[0] = c
			continue
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// Get returns the category named name (case-insensitive). An empty name or
// Default returns the Default category.
func (r *Repo) Get(ctx context.Context, name string) (Category, error) {
	if name == "" || name == Default {
		cs, err := r.List(ctx)
		if err != nil {
			return Category{}, err
		}
		return cs[0], nil
	}
	c, err := scan(r.st.Read().QueryRowContext(ctx, `SELECT `+selectCols+` FROM categories WHERE name = ? COLLATE NOCASE`, name))
	if errors.Is(err, sql.ErrNoRows) {
		return Category{}, ErrNotFound
	}
	return c, err
}

// Put creates or replaces a category (matched case-insensitively). Setting
// Default changes the default options. The order of an existing category is
// kept (see Reorder); a new one goes last.
func (r *Repo) Put(ctx context.Context, c Category) error {
	c = c.NormalizeDebrid()
	if err := validate(c); err != nil {
		return err
	}
	pat := encodePatterns(c.MatchPatterns)
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `UPDATE categories SET name = ?, dir = ?, priority = ?, post_process = ?, speed_cap = ?, direct_unpack = ?,
match_patterns = ?, start_before_lower = ?, deobfuscate = ?, remove_samples = ?, updated_at = ? WHERE name = ? COLLATE NOCASE`,
			c.Name, c.Dir, c.Priority, c.PostProcess, c.SpeedCap, directToInt(c.DirectUnpack), pat, c.StartBeforeLower,
			directToInt(c.Deobfuscate), directToInt(c.RemoveSamples), now(), c.Name)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n > 0 {
			return setPolicyColumns(ctx, tx, c)
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO categories(name, dir, priority, post_process, speed_cap, direct_unpack, match_patterns, start_before_lower, deobfuscate, remove_samples, position, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, (SELECT COALESCE(MAX(position), 0) + 1 FROM categories), ?, ?)`,
			c.Name, c.Dir, c.Priority, c.PostProcess, c.SpeedCap, directToInt(c.DirectUnpack), pat, c.StartBeforeLower,
			directToInt(c.Deobfuscate), directToInt(c.RemoveSamples), now(), now())
		if err != nil {
			return err
		}
		return setPolicyColumns(ctx, tx, c)
	})
}

func setPolicyColumns(ctx context.Context, tx *sql.Tx, c Category) error {
	_, err := tx.ExecContext(ctx, `UPDATE categories SET encrypted_action = ?, duplicate_action = ?, aliases = ?, hardlink = ?, debrid_account = ?, seed_ratio = ?, seed_minutes = ?, torbox_usenet = ?, torbox_account = ?, debrid_routes = ?, debrid_unknown_routes = ?, debrid_accounts = ?, cross_retry_off = ? WHERE name = ? COLLATE NOCASE`,
		c.EncryptedAction, c.DuplicateAction, encodeAliases(c.Aliases), directToInt(c.HardLink), c.DebridAccount, c.SeedRatio, c.SeedMinutes, c.TorboxUsenet, c.TorboxAccount, encodePatterns(c.DebridRoutes), encodePatterns(c.DebridUnknownRoutes), encodePatterns(c.DebridAccounts), c.CrossRetryOff, c.Name)
	return err
}

// Reorder sets the order of the categories to names, first to last. Every
// name must exist and appear once; categories not named keep their relative
// order after the named ones. The Default category has no place in the
// order and is ignored when named.
func (r *Repo) Reorder(ctx context.Context, names []string) error {
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx, `SELECT name FROM categories ORDER BY position, name COLLATE NOCASE`)
		if err != nil {
			return err
		}
		var all []string
		for rows.Next() {
			var n string
			if err := rows.Scan(&n); err != nil {
				_ = rows.Close()
				return err
			}
			all = append(all, n)
		}
		if err := rows.Close(); err != nil {
			return err
		}
		canon := map[string]string{}
		for _, n := range all {
			canon[strings.ToLower(n)] = n
		}
		var final []string
		seen := map[string]bool{}
		for _, n := range names {
			if n == Default {
				continue
			}
			c, ok := canon[strings.ToLower(n)]
			if !ok {
				return fmt.Errorf("%w: unknown category %q", ErrNotFound, n)
			}
			if seen[c] {
				return fmt.Errorf("%w: %q listed twice", ErrInvalid, n)
			}
			seen[c] = true
			final = append(final, c)
		}
		for _, n := range all {
			if !seen[n] {
				final = append(final, n)
			}
		}
		for i, n := range final {
			if _, err := tx.ExecContext(ctx, `UPDATE categories SET position = ? WHERE name = ?`, i+1, n); err != nil {
				return err
			}
		}
		return nil
	})
}

// Delete removes a category. Deleting Default is refused with ErrInvalid.
// Callers decide what happens to jobs that use it (GONZBD-70.2).
func (r *Repo) Delete(ctx context.Context, name string) error {
	if name == Default || name == "" {
		return fmt.Errorf("%w: the default category cannot be deleted", ErrInvalid)
	}
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `DELETE FROM categories WHERE name = ? COLLATE NOCASE`, name)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrNotFound
		}
		return nil
	})
}
