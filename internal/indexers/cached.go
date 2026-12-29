package indexers

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/piwi3910/gonzo/internal/debrid"
	"github.com/piwi3910/gonzo/internal/intake"
)

// Cached results (GONZBD-317): a torrent result says whether the chosen debrid account's service
// already holds it, so the Discover list can mark the instant ones. A search never waits for the
// service: every torrent starts as "unknown" (or with what an earlier check already found) and the
// answers come from CheckCached, which a client calls with the result ids it shows.

// Tuning of the cache checks; each can be changed through Options for tests.
const (
	// defaultCacheTTL is how long an answer of the service is kept: short, because a torrent that is
	// not cached today may be tomorrow.
	defaultCacheTTL = 10 * time.Minute
	// failedCacheTTL is how long a failed check is remembered, so that a service that is down is not
	// asked again by every search.
	failedCacheTTL = 30 * time.Second
	// defaultCacheCalls is how many requests to a service a minute Gonzo makes for cache checks per
	// account; a request carries up to maxCacheHashes hashes.
	defaultCacheCalls = 12
	// maxCacheHashes is how many hashes one request to the service carries (debrid.Manager.Cached
	// splits larger lists the same way).
	maxCacheHashes = 100
	// MaxCachedIDs bounds the result ids of one CheckCached call.
	MaxCachedIDs = MaxResults
	// defaultCacheTimeout bounds one CheckCached call.
	defaultCacheTimeout = 15 * time.Second
	// maxCacheEntries bounds the remembered answers.
	maxCacheEntries = 20000
)

// ErrNoDebridAccount is returned for an account id that does not exist.
var ErrNoDebridAccount = errors.New("the debrid account does not exist")

// DebridAccount is the account a cache check goes to. It carries no token.
type DebridAccount struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Service string `json:"service"`
	// CacheCheck says the service has a cache check; without one every result stays unknown.
	CacheCheck bool `json:"cache_check"`
}

// DebridChecker is what the cache marks need of the debrid side; cmd/gonzod wires it.
type DebridChecker interface {
	// Account returns the account with this id, or, with an empty id, the debrid account of the category
	// (the default category when category is empty). ok is false when the category has none.
	// ErrNoDebridAccount is returned for an id that does not exist.
	Account(ctx context.Context, id, category string) (acct DebridAccount, ok bool, err error)
	// Cached asks the service of an account which of the info hashes (lower case hex) it has cached.
	Cached(ctx context.Context, accountID string, hashes []string) (map[string]debrid.CacheState, error)
}

type cacheEntry struct {
	state debrid.CacheState
	exp   time.Time
}

// cacheMarks remembers the answers of the services and meters the requests made to them.
type cacheMarks struct {
	mu      sync.Mutex
	m       map[string]cacheEntry // account id + "/" + hash
	calls   map[string][]time.Time
	account map[string]*sync.Mutex // one check at a time per account: a second one finds the first one's answers
}

func newCacheMarks() *cacheMarks {
	return &cacheMarks{m: map[string]cacheEntry{}, calls: map[string][]time.Time{}, account: map[string]*sync.Mutex{}}
}

func (c *cacheMarks) get(acct, hash string, now time.Time) (debrid.CacheState, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.m[acct+"/"+hash]
	if !ok || !e.exp.After(now) {
		return "", false
	}
	return e.state, true
}

func (c *cacheMarks) put(acct, hash string, st debrid.CacheState, exp, now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.m) >= maxCacheEntries {
		for k, e := range c.m {
			if !e.exp.After(now) {
				delete(c.m, k)
			}
		}
		if len(c.m) >= maxCacheEntries {
			clear(c.m)
		}
	}
	c.m[acct+"/"+hash] = cacheEntry{st, exp}
}

func (c *cacheMarks) lock(acct string) *sync.Mutex {
	c.mu.Lock()
	defer c.mu.Unlock()
	l := c.account[acct]
	if l == nil {
		l = &sync.Mutex{}
		c.account[acct] = l
	}
	return l
}

// take reserves up to n requests of the account's budget for the last minute and returns how many it got.
func (c *cacheMarks) take(acct string, n, perMinute int, now time.Time) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	recent := c.calls[acct][:0]
	for _, t := range c.calls[acct] {
		if now.Sub(t) < time.Minute {
			recent = append(recent, t)
		}
	}
	n = max(min(n, perMinute-len(recent)), 0)
	for range n {
		recent = append(recent, now)
	}
	c.calls[acct] = recent
	return n
}

// debridFor resolves the account a search or a check is about; ok is false when there is none to
// check against.
func (s *Service) debridFor(ctx context.Context, id, category string) (DebridAccount, bool, error) {
	if s.o.Debrid == nil {
		if id != "" {
			return DebridAccount{}, false, ErrNoDebridAccount
		}
		return DebridAccount{}, false, nil
	}
	return s.o.Debrid.Account(ctx, id, category)
}

// markCached sets the cached field of the torrent results of out from what is already known; it asks
// the service nothing. out.Debrid says which account the marks are for.
func (s *Service) markCached(acct DebridAccount, ok bool, out *Outcome) {
	if ok {
		a := acct
		out.Debrid = &a
	}
	now := s.o.Now()
	for i := range out.Results {
		r := &out.Results[i]
		if r.Kind != KindTorrent {
			continue
		}
		r.Cached = debrid.CacheUnknown
		if out.Debrid == nil || !out.Debrid.CacheCheck {
			continue
		}
		if ref, ok := s.Ref(r.ID); ok && ref.InfoHash != "" {
			if st, known := s.cache.get(acct.ID, strings.ToLower(ref.InfoHash), now); known {
				r.Cached = st
			}
		}
	}
}

// CachedAnswer is the answer to CheckCached.
type CachedAnswer struct {
	// Debrid is the account that was asked; nil when there is none.
	Debrid *DebridAccount `json:"debrid_account,omitempty"`
	// Results maps each result id to cached, not_cached or unknown. An id that has expired, is not a
	// torrent or has no info hash is unknown.
	Results map[string]debrid.CacheState `json:"results"`
}

// CheckCached asks the service of the account (the category's account when account is empty) which of
// the torrents behind the result ids it has cached. The hashes go out in batches of at most 100 per
// request, answers are remembered for ten minutes, and an account gets at most 12 requests a minute;
// what cannot be asked, or fails, stays unknown. The error text of a failed check is logged redacted.
func (s *Service) CheckCached(ctx context.Context, account, category string, ids []string) (CachedAnswer, error) {
	ans := CachedAnswer{Results: make(map[string]debrid.CacheState, len(ids))}
	if len(ids) > MaxCachedIDs {
		return ans, &FieldError{"ids", "too many results at once"}
	}
	acct, ok, err := s.debridFor(ctx, strings.TrimSpace(account), category)
	if err != nil {
		if errors.Is(err, ErrNoDebridAccount) {
			return ans, &FieldError{"account", "the debrid account does not exist"}
		}
		s.log.Warn("indexers: reading the debrid account for cache checks", "err", intake.RedactText(err.Error()))
		ok = false
	}
	hashOf := map[string]string{} // result id -> hash
	for _, id := range ids {
		ans.Results[id] = debrid.CacheUnknown
		if ref, found := s.Ref(id); found && ref.Protocol == ProtocolTorrent && ref.InfoHash != "" {
			hashOf[id] = strings.ToLower(ref.InfoHash)
		}
	}
	if !ok {
		return ans, nil
	}
	ans.Debrid = &acct
	if !acct.CacheCheck || len(hashOf) == 0 {
		return ans, nil
	}
	timeout := s.o.CacheTimeout
	if timeout <= 0 {
		timeout = defaultCacheTimeout
	}
	cctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	lk := s.cache.lock(acct.ID)
	lk.Lock()
	states := s.checkHashes(cctx, acct, uniqueHashes(hashOf))
	lk.Unlock()
	for id, h := range hashOf {
		if st, ok := states[h]; ok {
			ans.Results[id] = st
		}
	}
	return ans, nil
}

func uniqueHashes(hashOf map[string]string) []string {
	var out []string
	for _, h := range hashOf {
		if !slices.Contains(out, h) {
			out = append(out, h)
		}
	}
	slices.Sort(out)
	return out
}

// checkHashes returns the state of each hash it knows: from memory, else from the service within the
// account's request budget.
func (s *Service) checkHashes(ctx context.Context, acct DebridAccount, hashes []string) map[string]debrid.CacheState {
	now := s.o.Now()
	states := map[string]debrid.CacheState{}
	var ask []string
	for _, h := range hashes {
		if st, ok := s.cache.get(acct.ID, h, now); ok {
			states[h] = st
		} else {
			ask = append(ask, h)
		}
	}
	if len(ask) == 0 || s.o.Debrid == nil {
		return states
	}
	perMinute := s.o.CacheCalls
	if perMinute <= 0 {
		perMinute = defaultCacheCalls
	}
	batches := (len(ask) + maxCacheHashes - 1) / maxCacheHashes
	got := s.cache.take(acct.ID, batches, perMinute, now)
	ttl := s.o.CacheTTL
	if ttl <= 0 {
		ttl = defaultCacheTTL
	}
	for b := range got {
		batch := ask[b*maxCacheHashes : min((b+1)*maxCacheHashes, len(ask))]
		res, err := s.o.Debrid.Cached(ctx, acct.ID, batch)
		now = s.o.Now()
		if err != nil {
			// The error text may quote the service's answer; it never has the token (the client keeps it
			// in a header) but is redacted all the same.
			s.log.Warn("indexers: debrid cache check failed", "service", acct.Service, "err", intake.RedactText(err.Error()))
			for _, h := range batch {
				s.cache.put(acct.ID, h, debrid.CacheUnknown, now.Add(failedCacheTTL), now)
			}
			if ctx.Err() != nil {
				break
			}
			continue
		}
		for _, h := range batch {
			st := res[h]
			if st == "" {
				st = debrid.CacheUnknown
			}
			exp := ttl
			if st == debrid.CacheUnknown {
				exp = failedCacheTTL
			}
			s.cache.put(acct.ID, h, st, now.Add(exp), now)
			states[h] = st
		}
	}
	return states
}
