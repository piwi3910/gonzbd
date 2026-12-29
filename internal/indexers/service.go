package indexers

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/piwi3910/gonzo/internal/intake"
	"github.com/piwi3910/gonzo/internal/tlsverify"
)

// Fetcher is what the service needs from the intake service: a GET through
// the outbound proxy, under the address policy of a URL submission.
type Fetcher interface {
	FetchFeed(ctx context.Context, req intake.FeedRequest) (intake.FeedResponse, error)
}

// Options configure a Service.
type Options struct {
	Repo    *Repo
	Fetcher Fetcher
	Logger  *slog.Logger
	// Now is the clock; default time.Now.
	Now func() time.Time
	// Timeout bounds the requests to one indexer in a search; default 20 s.
	Timeout time.Duration
	// BlockFor is how long an indexer that said its limit is used up is left
	// alone; default 15 minutes.
	BlockFor time.Duration
	// MaxBody caps an indexer's answer; default 8 MiB.
	MaxBody int64
	// Prowlarrs lists the saved Prowlarr integrations (GONZBD-245); nil when there are none to read.
	Prowlarrs func(ctx context.Context) ([]ProwlarrConfig, error)
	// OnProwlarrSync is told how a sync went, so the integration can show it; optional.
	OnProwlarrSync func(ctx context.Context, c ProwlarrConfig, res SyncResult, err error, scheduled bool)
	// Debrid says which debrid account a search marks cached torrents for and asks its service (GONZBD-317);
	// nil marks every torrent unknown.
	Debrid DebridChecker
	// CacheTTL is how long an answer of the service is kept (default 10 minutes), CacheCalls the requests a
	// minute one account's service is asked (default 12) and CacheTimeout the time one check may take
	// (default 15 s).
	CacheTTL     time.Duration
	CacheCalls   int
	CacheTimeout time.Duration
}

// Service reads caps and searches the indexers.
type Service struct {
	o   Options
	log *slog.Logger

	mu      sync.Mutex
	blocked map[string]time.Time // indexer id -> left alone until
	syncMu  sync.Mutex           // one Prowlarr sync at a time: a scheduled one, one on save and Sync now never overlap
	down    map[string]bool      // Prowlarr address -> it did not answer the last time (logged once per outage)
	refs    *refStore
	health  *healthStore
	cache   *cacheMarks
}

// New returns a Service.
func New(o Options) *Service {
	if o.Logger == nil {
		o.Logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Timeout <= 0 {
		o.Timeout = 20 * time.Second
	}
	if o.BlockFor <= 0 {
		o.BlockFor = 15 * time.Minute
	}
	if o.MaxBody <= 0 {
		o.MaxBody = 8 << 20
	}
	return &Service{o: o, log: o.Logger, blocked: map[string]time.Time{}, down: map[string]bool{}, refs: newRefStore(o.Now), health: newHealthStore(), cache: newCacheMarks()}
}

// Repo returns the repository.
func (s *Service) Repo() *Repo { return s.o.Repo }

// ---- requests ----

// LimitError says a request was not made, or was refused, because a limit is used up.
type LimitError struct {
	Detail string
	// Until is when a request may be made again, when known.
	Until time.Time
}

func (e *LimitError) Error() string { return e.Detail }

// trustOf returns the host:port of an indexer or Prowlarr address an admin
// saved (or typed into an admin-only form): requests to exactly that host and
// port may reach a private address without the global switch (see
// intake.WithTrustedHosts). Another host, such as a redirect target, may not.
func trustOf(raw string) []string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Hostname() == "" {
		return nil
	}
	return []string{intake.HostPort(u)}
}

// buildURL returns the request address: the indexer's, with the key and the parameters.
func buildURL(ix Indexer, params url.Values) (string, error) {
	u, err := url.Parse(strings.TrimSpace(ix.URL))
	if err != nil {
		return "", errors.New("the indexer's address cannot be parsed")
	}
	q := u.Query()
	for k, vs := range params {
		q[k] = vs
	}
	if ix.APIKey != "" {
		q.Set("apikey", ix.APIKey)
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

// checkLimits applies the indexer's own per-hour and per-day limits and a
// block set after the indexer said its limit was used up.
func (s *Service) checkLimits(ctx context.Context, ix Indexer) error {
	now := s.o.Now()
	s.mu.Lock()
	until, blocked := s.blocked[ix.ID]
	if blocked && !now.Before(until) {
		delete(s.blocked, ix.ID)
		blocked = false
	}
	s.mu.Unlock()
	if blocked {
		return &LimitError{Detail: "the indexer said its request limit is used up; it is left alone until " + until.Local().Format("15:04"), Until: until}
	}
	if ix.LimitHour == 0 && ix.LimitDay == 0 {
		return nil
	}
	hour, day, oldH, oldD, err := s.o.Repo.Hits(ctx, ix.ID, now)
	if err != nil {
		return err
	}
	if ix.LimitHour > 0 && hour >= ix.LimitHour {
		return &LimitError{Detail: fmt.Sprintf("the limit of %d requests per hour is used up", ix.LimitHour), Until: oldH.Add(time.Hour)}
	}
	if ix.LimitDay > 0 && day >= ix.LimitDay {
		return &LimitError{Detail: fmt.Sprintf("the limit of %d requests per day is used up", ix.LimitDay), Until: oldD.Add(24 * time.Hour)}
	}
	return nil
}

func (s *Service) block(id string) {
	s.mu.Lock()
	s.blocked[id] = s.o.Now().Add(s.o.BlockFor)
	s.mu.Unlock()
}

// get makes one request to the indexer: it counts against the limits, goes
// through the outbound proxy and returns the body. The indexer is not told
// about errors: callers record them.
func (s *Service) get(ctx context.Context, ix Indexer, params url.Values, counted bool) ([]byte, error) {
	if counted {
		if err := s.checkLimits(ctx, ix); err != nil {
			return nil, err
		}
	}
	raw, err := buildURL(ix, params)
	if err != nil {
		return nil, err
	}
	if counted && ix.ID != "" {
		if err := s.o.Repo.AddHit(ctx, ix.ID, s.o.Now()); err != nil {
			return nil, err
		}
	}
	ctx, cancel := context.WithTimeout(ctx, s.o.Timeout)
	defer cancel()
	resp, err := s.o.Fetcher.FetchFeed(ctx, intake.FeedRequest{URL: raw, MaxBytes: s.o.MaxBody, TrustHosts: trustOf(ix.URL), TLSClass: tlsverify.Indexers})
	if err != nil {
		// The message is free of the address (FetchFeed redacts it); the key is never added.
		msg := intake.RedactText(strings.ReplaceAll(err.Error(), ix.APIKey, intake.Redacted))
		if ix.APIKey == "" {
			msg = intake.RedactText(err.Error())
		}
		e := &Error{Message: msg}
		var te *tlsverify.Error
		if errors.As(err, &te) {
			e.TLS = te // the certificate was not trusted: the code and the fingerprint reach the API
		}
		// The status the server answered (intake: "the server answered 429 Too Many Requests"), not any
		// 429 in the message: a port such as 42913 in a refusal would be taken for a limit.
		if strings.Contains(msg, "answered 429") {
			e.Limit, e.Message = true, "the indexer answered 429 Too Many Requests"
		}
		if m := answeredStatus.FindStringSubmatch(msg); m != nil {
			e.Status, _ = strconv.Atoi(m[1])
		}
		if errors.Is(err, context.DeadlineExceeded) || strings.Contains(msg, "deadline exceeded") {
			e.Timeout, e.Seconds = true, int(s.o.Timeout.Seconds())
			e.Message = fmt.Sprintf("the indexer did not answer within %d seconds", e.Seconds)
		}
		return nil, e
	}
	return resp.Body, nil
}

// answeredStatus finds the HTTP status in intake's "the server answered 503 Service Unavailable".
var answeredStatus = regexp.MustCompile(`answered ([1-5][0-9]{2})\b`)

// Test reads t=caps of an indexer that need not be saved (id may be empty). A
// test counts against the limits of a saved indexer.
func (s *Service) Test(ctx context.Context, ix Indexer) (Caps, error) {
	body, err := s.get(ctx, ix, url.Values{"t": {"caps"}}, ix.ID != "")
	if err != nil {
		s.noteFailure(ctx, ix, err)
		return Caps{}, err
	}
	caps, err := ParseCaps(body)
	if err != nil {
		s.noteFailure(ctx, ix, err)
		return Caps{}, err
	}
	caps.ReadAt = s.o.Now().UTC()
	if ix.ID != "" {
		if err := s.o.Repo.SaveCaps(ctx, ix.ID, caps, caps.ReadAt); err != nil {
			return Caps{}, err
		}
		_ = s.o.Repo.RecordRequest(ctx, ix.ID, caps.ReadAt, "")
	}
	return caps, nil
}

// noteFailure stores why a request of a saved indexer failed, and leaves an
// indexer alone that said its limit is used up.
func (s *Service) noteFailure(ctx context.Context, ix Indexer, err error) {
	var ie *Error
	var le *LimitError
	switch {
	case errors.As(err, &ie) && ie.Limit:
		s.block(ix.ID)
	case errors.As(err, &le):
		return // nothing was asked; the last answer stays
	}
	if ix.ID != "" {
		_ = s.o.Repo.RecordRequest(context.WithoutCancel(ctx), ix.ID, s.o.Now(), clip(err.Error(), 300))
	}
}

// ---- result references ----

// Ref is what a search result stands for: the NZB's address stays in the
// process, the API hands out only the token of it.
type Ref struct {
	Token     string
	IndexerID string
	Indexer   string
	Link      string
	// TrustHosts is the host:port of the indexer that returned the result; an
	// NZB link on that host (Prowlarr proxies its downloads) may be private.
	TrustHosts []string
	Title      string
	Size       int64
	Categories []string // names, for the category guess
	// Protocol is ProtocolUsenet or ProtocolTorrent. For a torrent, Magnet is its magnet link (when the indexer
	// gives one), Link the address of its .torrent file (or of a download that Prowlarr redirects to a magnet
	// link), and InfoHash its info hash when known.
	Protocol string
	Magnet   string
	InfoHash string
}

type refStore struct {
	now func() time.Time
	mu  sync.Mutex
	m   map[string]refEntry
	q   []string // tokens in the order they were made
}

type refEntry struct {
	Ref
	exp time.Time
}

const (
	refTTL = 45 * time.Minute
	refMax = 5000
)

func newRefStore(now func() time.Time) *refStore {
	return &refStore{now: now, m: map[string]refEntry{}}
}

func (r *refStore) put(x Ref) string {
	var b [12]byte
	_, _ = rand.Read(b[:])
	x.Token = hex.EncodeToString(b[:])
	r.mu.Lock()
	defer r.mu.Unlock()
	now := r.now()
	for len(r.q) > 0 && (len(r.q) >= refMax || r.m[r.q[0]].exp.Before(now)) {
		delete(r.m, r.q[0])
		r.q = r.q[1:]
	}
	r.m[x.Token] = refEntry{Ref: x, exp: now.Add(refTTL)}
	r.q = append(r.q, x.Token)
	return x.Token
}

// Ref returns what a token stands for; false when it is unknown or expired.
func (s *Service) Ref(token string) (Ref, bool) {
	s.refs.mu.Lock()
	defer s.refs.mu.Unlock()
	e, ok := s.refs.m[token]
	if !ok || e.exp.Before(s.o.Now()) {
		return Ref{}, false
	}
	return e.Ref, true
}

// ---- Prowlarr ----

// ProwlarrIndexer is a usenet or torrent indexer Prowlarr lists.
type ProwlarrIndexer struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	Enabled        bool   `json:"enabled"`
	Implementation string `json:"implementation"`
	// Protocol is "usenet" or "torrent"; Gonzo reads the first as Newznab and the second as Torznab.
	Protocol string `json:"protocol"`
	// Imported says an indexer of Gonzo already points at it.
	Imported bool `json:"imported"`
}

// ProwlarrBase cleans the address of a Prowlarr: no trailing slash, no query.
func ProwlarrBase(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return "", &FieldError{"url", "enter the address of Prowlarr, for example http://prowlarr:9696"}
	}
	if u.User != nil {
		return "", &FieldError{"url", "put the API key in the API key field, not in the address"}
	}
	u.RawQuery, u.Fragment = "", ""
	u.Path = strings.TrimRight(u.Path, "/")
	return u.String(), nil
}

// ProwlarrProxyURL is the Newznab or Torznab address of one Prowlarr indexer: Prowlarr
// serves every indexer, usenet or torrent, as a Newznab or Torznab API at {prowlarr}/{id}/api (its
// NewznabController routes "{id:int}/api"), asked with Prowlarr's own API key.
func ProwlarrProxyURL(base string, id int) string { return base + "/" + strconv.Itoa(id) + "/api" }

// TrustedHosts returns the host:port of every saved indexer and Prowlarr integration: the hosts an admin has
// trusted (see intake.WithTrustedHosts). A link list that holds download links of those hosts (a Prowlarr link,
// say) may reach them on a private address like a search result may; any other host stays under the address policy.
func (s *Service) TrustedHosts(ctx context.Context) []string {
	var out []string
	if s.o.Repo != nil {
		if list, err := s.o.Repo.List(ctx); err == nil {
			for _, ix := range list {
				out = append(out, trustOf(ix.URL)...)
			}
		}
	}
	if list, err := s.prowlarrConfigs(ctx); err == nil {
		for _, c := range list {
			out = append(out, trustOf(c.URL)...)
		}
	}
	return out
}
