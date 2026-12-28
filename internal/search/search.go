// Package search answers the command palette: GET /api/v1/search ranks queue
// jobs, history, servers, settings panes and actions in one list
// (GONZBD-140). It runs on every keystroke, so it is bounded: the jobs table
// is read through the case-insensitive name index for names that start with
// the query, and through at most Window of the most recent rows per state for
// names that merely contain it. Nothing scans the whole table.
package search

import (
	"context"
	"database/sql"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/piwi3910/gonzo/internal/owner"
)

// Limits.
const (
	// Window is how many of the most recent rows of each state are examined
	// for a name that contains the query without starting with it.
	Window = 700
	// PerKind caps the results of one kind; MaxQuery caps the query length.
	PerKind  = 8
	MaxQuery = 80
	// DefaultLimit and MaxLimit bound the whole list.
	DefaultLimit = 20
	MaxLimit     = 50
)

// Kinds, in the order that breaks a tie in score.
const (
	KindAction  = "action"
	KindJob     = "job"
	KindHistory = "history"
	KindServer  = "server"
	KindSetting = "setting"
)

var kindOrder = map[string]int{KindAction: 0, KindJob: 1, KindHistory: 2, KindServer: 3, KindSetting: 4}

// Result is one hit.
type Result struct {
	Kind  string `json:"kind"`
	ID    string `json:"id"`
	Title string `json:"title"`
	// Hint is the short grey text next to the title: the state of a job, the
	// pane a setting lives in.
	Hint string `json:"hint,omitempty"`
	Icon string `json:"icon,omitempty"`
	// SourceKind is the protocol of a job or history result (nzb, torrent, debrid, http,
	// remote); empty for every other kind.
	SourceKind string `json:"source_kind,omitempty"`
	// Href is the hash route to open ("#/job/<id>"); empty for an action,
	// which the client runs itself by ID.
	Href string `json:"href,omitempty"`
	// Score is the rank, lower is better.
	Score float64 `json:"score"`
}

// ServerRef is what search needs to know of a server.
type ServerRef struct {
	ID, Name string
	Enabled  bool
	Fallback bool
}

// Service searches.
type Service struct {
	DB      *sql.DB
	Servers func() []ServerRef // nil: no server results
}

// Active and finished job states of the jobs table.
var (
	finished = []string{"completed", "failed", "cancelled"}
	active   = []string{"submitted", "fetching_nzb", "queued", "downloading", "verifying", "repairing", "extracting", "finalizing", "paused", "waiting_for_space"}
)

func norm(s string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case '.', '_', '-':
			return ' '
		}
		return r
	}, strings.ToLower(s))
}

func subsequence(hay, needle string) bool {
	i := 0
	for _, ch := range hay {
		if i < len(needle) && rune(needle[i]) == ch {
			i++
		}
	}
	return i == len(needle)
}

// MatchScore ranks text against a query; ok is false when it does not
// match. An exact match is 0, a prefix 1, a word prefix 2, a substring 3, all
// words as prefixes 4 and an in-order subsequence 5.
func MatchScore(text, query string) (float64, bool) {
	h, q := norm(text), strings.TrimSpace(norm(query))
	switch {
	case q == "":
		return 0, true
	case h == q:
		return 0, true
	case strings.HasPrefix(h, q):
		return 1, true
	}
	words := strings.Fields(h)
	for i, w := range words {
		if strings.HasPrefix(w, q) {
			return 2 + float64(i)*0.01, true
		}
	}
	if i := strings.Index(h, q); i >= 0 {
		return 3 + float64(i)*0.001, true
	}
	qw := strings.Fields(q)
	if len(qw) > 1 && allPrefixes(words, qw) {
		return 4, true
	}
	if subsequence(strings.ReplaceAll(h, " ", ""), strings.ReplaceAll(q, " ", "")) {
		return 5, true
	}
	return 0, false
}

func allPrefixes(words, qw []string) bool {
	for _, q := range qw {
		if !slices.ContainsFunc(words, func(w string) bool { return strings.HasPrefix(w, q) }) {
			return false
		}
	}
	return true
}

// best scores an item by its title, and by its keywords with a penalty.
func best(title, keywords, q string) (float64, bool) {
	s, ok := MatchScore(title, q)
	// Keywords match by prefix, word or substring only: an in-order
	// subsequence over a long list of them matches nearly any query.
	if k, kok := MatchScore(keywords, q); kok && k < 5 && (!ok || k+10 < s) {
		s, ok = k+10, true
	}
	return s, ok
}

// Normalize trims and bounds a query. ok is false when nothing is left.
func Normalize(q string) (string, bool) {
	q = strings.TrimSpace(q)
	if utf8.RuneCountInString(q) > MaxQuery {
		q = string([]rune(q)[:MaxQuery])
	}
	// A query of separators only ("_", "..") says nothing.
	return q, strings.TrimSpace(norm(q)) != ""
}

// Query returns up to limit results for q, best first.
func (s *Service) Query(ctx context.Context, q string, limit int) ([]Result, error) {
	q, ok := Normalize(q)
	if !ok {
		return []Result{}, nil
	}
	if limit <= 0 || limit > MaxLimit {
		limit = DefaultLimit
	}
	var all []Result
	// A scoped actor (the user role, GONZBD-241) finds its own jobs and nothing of the
	// settings, the servers or the admin's actions.
	if _, scoped := owner.Scope(ctx); !scoped {
		all = append(all, searchActions(q)...)
		all = append(all, searchSettings(q)...)
		all = append(all, s.searchServers(q)...)
	}
	jobs, err := s.searchJobs(ctx, q)
	if err != nil {
		return nil, err
	}
	all = append(all, jobs...)
	// Stable sort: within a score and kind the order of the source stays
	// (jobs come most recent first).
	slices.SortStableFunc(all, func(a, b Result) int {
		switch {
		case a.Score != b.Score:
			if a.Score < b.Score {
				return -1
			}
			return 1
		case kindOrder[a.Kind] != kindOrder[b.Kind]:
			return kindOrder[a.Kind] - kindOrder[b.Kind]
		}
		return 0
	})
	// Per-kind cap after ranking, then the overall cap.
	count := map[string]int{}
	out := make([]Result, 0, min(limit, len(all)))
	for _, r := range all {
		if count[r.Kind] >= PerKind {
			continue
		}
		count[r.Kind]++
		out = append(out, r)
		if len(out) == limit {
			break
		}
	}
	return out, nil
}

func (s *Service) searchServers(q string) []Result {
	if s.Servers == nil {
		return nil
	}
	var out []Result
	for _, sv := range s.Servers() {
		sc, ok := best(sv.Name, "server provider usenet", q)
		if !ok {
			continue
		}
		hint := "Primary"
		if sv.Fallback {
			hint = "Fallback"
		}
		if !sv.Enabled {
			hint += " · disabled"
		}
		out = append(out, Result{Kind: KindServer, ID: "server:" + sv.ID, Title: sv.Name, Hint: hint, Icon: "server", Href: "#/servers", Score: sc})
	}
	return out
}

// likePattern turns "open  movie" into %open%movie%, escaping wildcards.
func likePattern(q string) string {
	esc := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	parts := strings.Fields(strings.ToLower(q))
	for i, p := range parts {
		parts[i] = esc.Replace(p)
	}
	return "%" + strings.Join(parts, "%") + "%"
}

// prefixRange is the half-open range [lo, hi) of names that start with p
// under the NOCASE collation (ASCII folding), or ok false when p cannot be
// bounded.
func prefixRange(p string) (lo, hi string, ok bool) {
	lo = strings.ToLower(p)
	b := []byte(lo)
	for i := len(b) - 1; i >= 0; i-- {
		if b[i] < 0x7f {
			b[i]++
			return lo, string(b[:i+1]), true
		}
	}
	return "", "", false
}

type jobRow struct {
	id, name, state string
	bytes           int64
	kind            string
}

func (s *Service) searchJobs(ctx context.Context, q string) ([]Result, error) {
	seen := map[string]bool{}
	var rows []jobRow
	add := func(rs *sql.Rows) error {
		defer func() { _ = rs.Close() }()
		for rs.Next() {
			var r jobRow
			if err := rs.Scan(&r.id, &r.name, &r.state, &r.bytes, &r.kind); err != nil {
				return err
			}
			if !seen[r.id] {
				seen[r.id] = true
				rows = append(rows, r)
			}
		}
		return rs.Err()
	}
	const cols = `id, name, state, bytes, kind`
	// A scoped actor sees only the jobs it owns: every query gets the owner as its last argument.
	me, scoped := owner.Scope(ctx)
	only := func(n int, args ...any) (string, []any) {
		if !scoped {
			return ``, args
		}
		return ` AND owner_id = ?` + strconv.Itoa(n), append(args, me)
	}
	// 1. Names that start with the query: an index range over all rows.
	if lo, hi, ok := prefixRange(q); ok {
		cond, args := only(4, lo, hi, 4*PerKind)
		//nolint:gosec // cond is a fixed fragment with a ? placeholder; the values are bound
		rs, err := s.DB.QueryContext(ctx,
			`SELECT `+cols+` FROM jobs WHERE name COLLATE NOCASE >= ?1 AND name COLLATE NOCASE < ?2`+cond+` LIMIT ?3`, args...)
		if err != nil {
			return nil, err
		}
		if err := add(rs); err != nil {
			return nil, err
		}
	}
	// 2. Names that contain it: the queue (small) and the most recent rows of
	// each finished state.
	pat := likePattern(q)
	for _, st := range active {
		cond, args := only(4, st, pat, 2*PerKind)
		//nolint:gosec // cond is a fixed fragment with a ? placeholder; the values are bound
		rs, err := s.DB.QueryContext(ctx,
			`SELECT `+cols+` FROM jobs WHERE state = ?1 AND name LIKE ?2 ESCAPE '\'`+cond+` LIMIT ?3`, args...)
		if err != nil {
			return nil, err
		}
		if err := add(rs); err != nil {
			return nil, err
		}
	}
	for _, st := range finished {
		cond, args := only(5, st, pat, Window, 2*PerKind)
		//nolint:gosec // cond is a fixed fragment with a ? placeholder; the values are bound
		rs, err := s.DB.QueryContext(ctx,
			`SELECT `+cols+` FROM (SELECT `+cols+` FROM jobs WHERE state = ?1`+cond+` ORDER BY updated_at DESC LIMIT ?3) WHERE name LIKE ?2 ESCAPE '\' LIMIT ?4`,
			args...)
		if err != nil {
			return nil, err
		}
		if err := add(rs); err != nil {
			return nil, err
		}
	}
	var out []Result
	for _, r := range rows {
		sc, ok := MatchScore(r.name, q)
		if !ok {
			continue
		}
		kind := KindJob
		if slices.Contains(finished, r.state) {
			kind = KindHistory
		}
		out = append(out, Result{
			Kind: kind, ID: "job:" + r.id, Title: r.name, Hint: stateLabel(r.state) + " · " + formatBytes(r.bytes),
			Icon: map[string]string{KindJob: "download", KindHistory: "history"}[kind], Href: "#/job/" + r.id, Score: sc, SourceKind: r.kind,
		})
	}
	return out, nil
}

var stateLabels = map[string]string{
	"submitted": "Submitted", "fetching_nzb": "Fetching NZB", "queued": "Queued", "downloading": "Downloading",
	"verifying": "Verifying", "repairing": "Repairing", "extracting": "Extracting", "finalizing": "Finalizing",
	"paused": "Paused", "waiting_for_space": "Waiting for space",
	"completed": "Completed", "failed": "Failed", "cancelled": "Cancelled",
}

func stateLabel(s string) string {
	if l, ok := stateLabels[s]; ok {
		return l
	}
	return s
}

func formatBytes(n int64) string {
	const unit = 1000
	if n < unit {
		return strconv.FormatInt(n, 10) + " B"
	}
	div, exp := int64(unit), 0
	for m := n / unit; m >= unit && exp < 4; m /= unit {
		div *= unit
		exp++
	}
	return strconv.FormatFloat(float64(n)/float64(div), 'f', 1, 64) + " " + string("kMGTP"[exp]) + "B"
}
