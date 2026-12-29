package indexers

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/piwi3910/gonzo/internal/debrid"
	"github.com/piwi3910/gonzo/internal/intake"
	"github.com/piwi3910/gonzo/internal/tlsverify"
)

// Search types.
const (
	TypeAny   = "search" // t=search
	TypeTV    = "tv"     // t=tvsearch
	TypeMovie = "movie"  // t=movie
)

// Limits of a search.
const (
	DefaultResults = 200
	MaxResults     = 500
	maxQueryLen    = 200
)

// Query is a search.
type Query struct {
	Type string // TypeAny, TypeTV or TypeMovie
	Q    string
	// Season and Episode narrow a TV search; 0 means not given (an episode 0
	// is not searched for).
	Season, Episode int
	IMDB            string // with or without the "tt"
	TVDB            string
	Categories      []int
	// IndexerIDs limits the search to some indexers; empty searches all enabled ones.
	IndexerIDs []string
	// MaxAge is in days; 0 is no limit. MinSize and MaxSize are bytes; 0 is no limit.
	MaxAge, MinSize, MaxSize int64
	Sort                     string
	Ascending                bool
	Limit                    int
	// Offset skips results; only a search through Prowlarr passes it on (Prowlarr's SearchResource.Offset).
	Offset int
	// Account is the debrid account whose cache the torrent results are marked for (GONZBD-317); empty
	// takes the account of Category, or of the default category when that is empty too.
	Account, Category string
}

// Validate checks and normalises the query.
func (q *Query) Validate() *FieldError {
	q.Q = strings.TrimSpace(q.Q)
	switch q.Type {
	case "", TypeAny:
		q.Type = TypeAny
	case TypeTV, TypeMovie:
	default:
		return &FieldError{"type", "the type is search, tv or movie"}
	}
	q.IMDB = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(q.IMDB)), "tt")
	q.TVDB = strings.TrimSpace(q.TVDB)
	for _, id := range []struct{ f, v string }{{"imdbid", q.IMDB}, {"tvdbid", q.TVDB}} {
		if _, err := strconv.ParseUint(id.v, 10, 64); id.v != "" && err != nil {
			return &FieldError{id.f, "an id is a number"}
		}
	}
	switch {
	case len(q.Q) > maxQueryLen:
		return &FieldError{"q", "the search text is too long"}
	case q.Season < 0 || q.Episode < 0 || q.Season > 9999 || q.Episode > 9999:
		return &FieldError{"season", "the season and episode are numbers up to 9999"}
	case q.Q == "" && q.IMDB == "" && q.TVDB == "":
		return &FieldError{"q", "enter what to search for, or an IMDb or TVDB id"}
	case q.MaxAge < 0 || q.MinSize < 0 || q.MaxSize < 0:
		return &FieldError{"max_age", "an age or a size cannot be negative"}
	case q.MaxSize > 0 && q.MinSize > q.MaxSize:
		return &FieldError{"max_size", "the largest size is below the smallest"}
	}
	switch q.Sort {
	case "", SortAge, SortSize, SortGrabs, SortTitle, SortSeeders, SortPopularity:
	default:
		return &FieldError{"sort", "sort by age, size, popularity, grabs, seeders or title"}
	}
	if q.Limit <= 0 {
		q.Limit = DefaultResults
	}
	q.Limit = min(q.Limit, MaxResults)
	if q.Offset < 0 || q.Offset > 1<<20 {
		return &FieldError{"offset", "the offset is a whole number"}
	}
	return nil
}

// Result is a release as the API shows it. The NZB's address, the .torrent address and the magnet link are not part of it.
type Result struct {
	ID    string `json:"id"` // the token to add it by
	Title string `json:"title"`
	// Protocol is "usenet" or "torrent". A torrent shows its swarm when the indexer says it: Seeders, and Peers
	// (seeders and leechers together, as Torznab counts them); both are absent for a usenet result.
	Protocol string `json:"protocol"`
	// Kind is what the Discover list shows beside the others: "nzb" or "torrent" (GONZBD-316). Protocol keeps
	// the older spelling ("usenet").
	Kind string `json:"kind"`
	// AgeSeconds is how old the release was when the search ran; absent when the indexer gave no date.
	AgeSeconds *int64 `json:"age_seconds,omitempty"`
	// Popularity is the one number the list sorts on: grabs of an NZB, seeders of a torrent; absent when the
	// indexer does not report it.
	Popularity *Popularity `json:"popularity,omitempty"`
	// Health is the last health check of this release, when one was made in the last 45 minutes; a search never
	// makes one.
	Health *ResultHealth `json:"health,omitempty"`
	// Cached says whether the debrid account's service has the torrent: cached, not_cached or unknown
	// (GONZBD-317). Only a torrent has it. A search answers what an earlier check found, else unknown;
	// GET /indexers/results/cached fills in the rest.
	Cached     debrid.CacheState `json:"cached,omitempty"`
	Seeders    *int              `json:"seeders,omitempty"`
	Peers      *int              `json:"peers,omitempty"`
	Size       int64             `json:"size"`
	Grabs      int               `json:"grabs"`
	Files      int               `json:"files,omitempty"`
	Published  time.Time         `json:"published,omitzero"`
	Indexers   []IndexerRef      `json:"indexers"`
	Categories []ResultCategory  `json:"categories"`
	Details    string            `json:"details_url,omitempty"` // the indexer's own page for it, key removed
	Season     string            `json:"season,omitempty"`
	Episode    string            `json:"episode,omitempty"`
	IMDB       string            `json:"imdb,omitempty"`
	TVDB       string            `json:"tvdb,omitempty"`
}

// Popularity kinds.
const (
	PopularityGrabs = "grabs"
	PopularitySeeds = "seeds"
)

// Popularity is how wanted a release is: Kind "grabs" for an NZB, "seeds" for a torrent.
type Popularity struct {
	Kind  string `json:"kind"`
	Value int    `json:"value"`
}

// Kinds of a result.
const (
	KindNZB     = "nzb"
	KindTorrent = "torrent"
)

// popularityOf is the popularity a release reports, nil when it reports none.
func popularityOf(r Release) *Popularity {
	if r.Protocol == ProtocolTorrent {
		if r.Seeders == nil {
			return nil
		}
		return &Popularity{Kind: PopularitySeeds, Value: *r.Seeders}
	}
	if r.Grabs <= 0 {
		return nil
	}
	return &Popularity{Kind: PopularityGrabs, Value: r.Grabs}
}

// fill sets the fields that tell an NZB from a torrent and make the two comparable: kind, age and popularity,
// and the health a check already found.
func (s *Service) fill(r *Result, h Hit) {
	r.Kind = KindNZB
	if h.Protocol == ProtocolTorrent {
		r.Kind = KindTorrent
	}
	if !h.Published.IsZero() {
		age := max(int64(s.o.Now().Sub(h.Published).Seconds()), 0)
		r.AgeSeconds = &age
	}
	r.Popularity = popularityOf(h.Release)
	r.Health = s.health.get(h.Title, h.Size, h.InfoHash, s.o.Now())
}

// ResultCategory is a category of a result.
type ResultCategory struct {
	ID   int    `json:"id,omitempty"`
	Name string `json:"name"`
}

// Per-indexer states of a search.
const (
	StatusOK      = "ok"
	StatusError   = "error"
	StatusLimit   = "limit"   // its API limit, or the limit set here, is used up
	StatusSkipped = "skipped" // it cannot answer this search
)

// Codes of an indexer that did not answer (IndexerStatus.Code).
const (
	CodeTimeout      = "timeout"               // params: seconds
	CodeRateLimit    = "rate_limit"            // params: retry_at when known
	CodeHTTPStatus   = "http_status"           // params: status
	CodeIndexerError = "indexer_error"         // the indexer's own error answer; params: code
	CodeTLSUntrusted = tlsverify.CodeUntrusted // params: fingerprint (SHA-256 of the certificate it presented)
	CodeNoSearch     = "search_unsupported"
	CodeNoCategories = "categories_unsupported"
	CodeFailed       = "failed"
)

// codeOf classifies why an indexer did not answer.
func codeOf(err error) (string, map[string]any) {
	var le *LimitError
	var ie *Error
	var se *skipError
	switch {
	case errors.As(err, &se):
		return se.code, nil
	case errors.As(err, &le):
		p := map[string]any{}
		if !le.Until.IsZero() {
			p["retry_at"] = le.Until.UTC().Format(time.RFC3339)
		}
		return CodeRateLimit, p
	case errors.As(err, &ie):
		switch {
		case ie.TLS != nil:
			return CodeTLSUntrusted, ie.TLS.Params()
		case ie.Timeout:
			return CodeTimeout, map[string]any{"seconds": ie.Seconds}
		case ie.Limit:
			return CodeRateLimit, map[string]any{}
		case ie.Status > 0:
			return CodeHTTPStatus, map[string]any{"status": ie.Status}
		case ie.Code != 0:
			return CodeIndexerError, map[string]any{"code": ie.Code}
		}
	case errors.Is(err, context.DeadlineExceeded):
		return CodeTimeout, map[string]any{}
	}
	return CodeFailed, map[string]any{}
}

// IndexerStatus is how one indexer fared in a search.
type IndexerStatus struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Status    string `json:"status"`
	Count     int    `json:"count"`
	Error     string `json:"error,omitempty"`
	ElapsedMS int64  `json:"elapsed_ms"`
	// Code says why it did not answer, for the app to word in the user's language; Params fill it in. Error
	// keeps the English text of older clients. Both are absent when the indexer answered.
	Code   string         `json:"code,omitempty"`
	Params map[string]any `json:"params,omitempty"`
	// RetryAt is when a limit lifts, when known.
	RetryAt time.Time `json:"retry_at,omitzero"`
}

// Outcome is the answer to a search.
type Outcome struct {
	Results  []Result        `json:"results"`
	Indexers []IndexerStatus `json:"indexers"`
	// Total is how many results the indexers returned before the list was cut to the limit.
	Total int `json:"total"`
	// Debrid is the account the cached marks are for (GONZBD-317); absent when there is none.
	Debrid *DebridAccount `json:"debrid_account,omitempty"`
}

// Search asks the enabled indexers in parallel, each under its own limits and
// timeout, merges and sorts what comes back and cuts it to q.Limit. An
// indexer that fails or has used up its limit is reported in Indexers; the
// others still answer.
func (s *Service) Search(ctx context.Context, q Query) (Outcome, error) {
	acct, ok, err := s.debridFor(ctx, strings.TrimSpace(q.Account), q.Category)
	if err != nil {
		if errors.Is(err, ErrNoDebridAccount) {
			return Outcome{}, &FieldError{"account", "the debrid account does not exist"}
		}
		s.log.Warn("indexers: reading the debrid account for cache marks", "err", intake.RedactText(err.Error()))
		ok = false
	}
	out, err := s.search(ctx, q)
	if err != nil {
		return out, err
	}
	s.markCached(acct, ok, &out)
	return out, nil
}

func (s *Service) search(ctx context.Context, q Query) (Outcome, error) {
	if cfg, ok := s.searchConfig(ctx); ok {
		return s.searchProwlarr(ctx, cfg, q)
	}
	all, err := s.o.Repo.List(ctx)
	if err != nil {
		return Outcome{}, err
	}
	var use []Indexer
	for _, ix := range all {
		if !ix.Enabled {
			continue
		}
		if len(q.IndexerIDs) > 0 && !slices.Contains(q.IndexerIDs, ix.ID) {
			continue
		}
		use = append(use, ix)
	}
	type answer struct {
		st    IndexerStatus
		found []Found
	}
	answers := make([]answer, len(use))
	var wg sync.WaitGroup
	for i, ix := range use {
		wg.Add(1)
		go func() {
			defer wg.Done()
			start := s.o.Now()
			rels, err := s.searchOne(ctx, ix, q)
			st := IndexerStatus{ID: ix.ID, Name: ix.Name, Status: StatusOK, ElapsedMS: s.o.Now().Sub(start).Milliseconds()}
			var le *LimitError
			var ie *Error
			var se *skipError
			switch {
			case err == nil:
			case errors.As(err, &se):
				st.Status, st.Error = StatusSkipped, se.Error()
			case errors.As(err, &le):
				st.Status, st.Error, st.RetryAt = StatusLimit, le.Detail, le.Until
			case errors.As(err, &ie) && ie.Limit:
				st.Status, st.Error = StatusLimit, ie.Message
			default:
				st.Status, st.Error = StatusError, clip(err.Error(), 300)
			}
			if err != nil {
				st.Code, st.Params = codeOf(err)
			}
			st.Count = len(rels)
			ref := IndexerRef{ID: ix.ID, Name: ix.Name}
			found := make([]Found, len(rels))
			for k, r := range rels {
				found[k] = Found{Release: r, From: ref}
			}
			answers[i] = answer{st, found}
		}()
	}
	wg.Wait()
	var out Outcome
	out.Indexers = []IndexerStatus{}
	var found []Found
	for _, a := range answers {
		out.Indexers = append(out.Indexers, a.st)
		found = append(found, a.found...)
	}
	capsOf := map[string]Caps{}
	if fresh, err := s.o.Repo.List(ctx); err == nil { // the caps a first search just read
		for _, ix := range fresh {
			if ix.Caps != nil {
				capsOf[ix.ID] = *ix.Caps
			}
		}
	}
	cutoff := time.Time{}
	if q.MaxAge > 0 {
		cutoff = s.o.Now().Add(-time.Duration(q.MaxAge) * 24 * time.Hour)
	}
	kept := found[:0]
	for _, f := range found {
		switch {
		case q.MinSize > 0 && f.Size < q.MinSize, q.MaxSize > 0 && f.Size > q.MaxSize:
			continue
		case !cutoff.IsZero() && !f.Published.IsZero() && f.Published.Before(cutoff):
			continue
		}
		kept = append(kept, f)
	}
	hits := Merge(kept)
	Sort(hits, q.Sort, q.Ascending)
	out.Total = len(hits)
	if len(hits) > q.Limit {
		hits = hits[:q.Limit]
	}
	trust := map[string][]string{}
	for _, ix := range use {
		trust[ix.ID] = trustOf(ix.URL)
	}
	out.Results = make([]Result, len(hits))
	for i, h := range hits {
		caps := capsOf[h.Indexers[0].ID]
		r := Result{Title: h.Title, Protocol: h.Protocol, Seeders: h.Seeders, Peers: h.Peers, Size: h.Size, Grabs: h.Grabs, Files: h.Files,
			Published: h.Published, Indexers: h.Indexers, Season: h.Season, Episode: h.Episode, IMDB: h.IMDB, TVDB: h.TVDB, Categories: []ResultCategory{}}
		var names []string
		for _, id := range h.Categories {
			n := caps.CategoryName(id)
			r.Categories = append(r.Categories, ResultCategory{ID: id, Name: n})
			names = append(names, n)
		}
		if len(r.Categories) == 0 {
			for _, n := range h.CatNames {
				r.Categories = append(r.Categories, ResultCategory{Name: n})
			}
		}
		for _, n := range h.CatNames {
			if !slices.Contains(names, n) {
				names = append(names, n)
			}
		}
		if h.Details != "" {
			r.Details = intake.RedactURL(h.Details)
		}
		s.fill(&r, h)
		r.ID = s.refs.put(Ref{IndexerID: h.Indexers[0].ID, Indexer: h.Indexers[0].Name, Link: h.Link, TrustHosts: trust[h.Indexers[0].ID], Title: h.Title,
			Size: h.Size, Categories: names, Protocol: h.Protocol, Magnet: h.Magnet, InfoHash: h.InfoHash})
		out.Results[i] = r
	}
	return out, nil
}

type skipError struct{ msg, code string }

func (e *skipError) Error() string { return e.msg }

// plan is the request an indexer gets for a query: the function (t=) and its parameters.
type plan struct {
	fn     string
	params url.Values
}

// planFor chooses the search function from the indexer's caps and adds the
// parameters it supports. A TV or movie search uses t=tvsearch or t=movie with
// the season, episode and ids the caps list; an indexer that has no such
// function gets t=search with the text. A search by id only that an indexer
// cannot answer is skipped, not sent as an empty search.
func planFor(ix Indexer, caps Caps, q Query) (plan, error) {
	p := plan{fn: "search", params: url.Values{}}
	text := q.Q
	switch q.Type {
	case TypeTV:
		canSeason, canEp := caps.TV.Supports("season"), caps.TV.Supports("ep")
		if !caps.TV.Available {
			canSeason, canEp = false, false
		} else {
			p.fn = "tvsearch"
		}
		switch {
		case q.Season > 0 && q.Episode > 0 && canSeason && canEp:
			p.params.Set("season", strconv.Itoa(q.Season))
			p.params.Set("ep", strconv.Itoa(q.Episode))
		case q.Season > 0 && q.Episode > 0: // without both parameters the text carries them
			text = joinText(text, fmt.Sprintf("S%02dE%02d", q.Season, q.Episode))
		case q.Season > 0 && canSeason:
			p.params.Set("season", strconv.Itoa(q.Season))
		case q.Season > 0:
			text = joinText(text, fmt.Sprintf("S%02d", q.Season))
		case q.Episode > 0 && canEp:
			p.params.Set("ep", strconv.Itoa(q.Episode))
		}
		if p.fn == "tvsearch" {
			if q.IMDB != "" && caps.TV.Supports("imdbid") {
				p.params.Set("imdbid", q.IMDB)
			}
			if q.TVDB != "" && caps.TV.Supports("tvdbid") {
				p.params.Set("tvdbid", q.TVDB)
			}
		}
	case TypeMovie:
		if caps.Movie.Available {
			p.fn = "movie"
			if q.IMDB != "" && caps.Movie.Supports("imdbid") {
				p.params.Set("imdbid", q.IMDB)
			}
		}
	}
	if text != "" {
		p.params.Set("q", text)
	}
	if p.params.Get("q") == "" && p.params.Get("imdbid") == "" && p.params.Get("tvdbid") == "" {
		return plan{}, &skipError{"it cannot search by this id (its capabilities do not list it); enter a title as well", CodeNoSearch}
	}
	return p, nil
}

func joinText(a, b string) string {
	if a == "" {
		return b
	}
	return a + " " + b
}

// catsFor returns the categories to send: the ones asked for, within those enabled on the indexer.
// ok is false when none of the categories asked for is searched on it.
func catsFor(enabled, asked []int) (out []int, ok bool) {
	switch {
	case len(asked) == 0:
		return enabled, true
	case len(enabled) == 0:
		return asked, true
	}
	for _, a := range asked {
		for _, e := range enabled {
			switch {
			case a == e:
				out = append(out, a)
			case a%1000 == 0 && e/1000 == a/1000: // a parent asked for: its enabled children
				out = append(out, e)
			case e%1000 == 0 && a/1000 == e/1000: // a child asked for under an enabled parent
				out = append(out, a)
			}
		}
	}
	slices.Sort(out)
	return slices.Compact(out), len(out) > 0
}

func (s *Service) searchOne(ctx context.Context, ix Indexer, q Query) ([]Release, error) {
	caps := ix.Caps
	if caps == nil {
		c, err := s.Test(ctx, ix)
		if err != nil {
			return nil, err
		}
		caps = &c
		ix.Caps = caps
	}
	p, err := planFor(ix, *caps, q)
	if err != nil {
		return nil, err
	}
	cats, ok := catsFor(ix.Categories, q.Categories)
	if !ok {
		return nil, &skipError{"none of the categories asked for is searched on this indexer", CodeNoCategories}
	}
	if len(cats) > 0 {
		parts := make([]string, len(cats))
		for i, c := range cats {
			parts[i] = strconv.Itoa(c)
		}
		p.params.Set("cat", strings.Join(parts, ","))
	}
	limit := q.Limit
	if caps.LimitMax > 0 {
		limit = min(limit, caps.LimitMax)
	}
	p.params.Set("limit", strconv.Itoa(limit))
	p.params.Set("extended", "1")
	if q.MaxAge > 0 {
		p.params.Set("maxage", strconv.FormatInt(q.MaxAge, 10))
	}
	p.params.Set("t", p.fn)
	body, err := s.get(ctx, ix, p.params, true)
	if err != nil {
		s.noteFailure(ctx, ix, err)
		return nil, err
	}
	page, err := ParseResults(body)
	if err != nil {
		s.noteFailure(ctx, ix, err)
		return nil, err
	}
	if page.APIMax > 0 && page.APICurrent >= page.APIMax {
		s.block(ix.ID) // its own count says the next request is refused
	}
	_ = s.o.Repo.RecordRequest(context.WithoutCancel(ctx), ix.ID, s.o.Now(), "")
	if ix.Type == TypeTorznab {
		for i := range page.Releases {
			page.Releases[i].Protocol = ProtocolTorrent // whatever its attributes say, a Torznab indexer lists torrents
		}
	}
	return page.Releases, nil
}
