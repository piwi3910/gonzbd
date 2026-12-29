package debrid

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
)

// CacheState says whether a service already holds a torrent, so that adding it needs no download on
// the service's side (GONZBD-293).
type CacheState string

// The answers of a cache check.
const (
	// CacheCached means the service has the torrent: it is ready at once.
	CacheCached CacheState = "cached"
	// CacheNotCached means the service answered and does not have it.
	CacheNotCached CacheState = "not_cached"
	// CacheUnknown means no answer: the service has no cache check, the check failed, or the item
	// has no info hash.
	CacheUnknown CacheState = "unknown"
)

// ErrNoCacheCheck is what Client.Cached returns for a service that has no cache check.
var ErrNoCacheCheck = errors.New("the service has no cache check")

// CacheCheck reports whether the service has a documented cache or instant-availability call that
// Gonzo uses. Real-Debrid took /torrents/instantAvailability out of its API (its documentation keeps
// it only in a comment) and AllDebrid documents no such call, so both count as "unknown".
func (s Service) CacheCheck() bool { return s == Premiumize || s == TorBox }

// maxCacheBatch is how many hashes one cache request carries.
const maxCacheBatch = 100

func lowerHashes(hashes []string) []string {
	out := make([]string, 0, len(hashes))
	seen := map[string]bool{}
	for _, h := range hashes {
		h = strings.ToLower(strings.TrimSpace(h))
		if h != "" && !seen[h] {
			seen[h] = true
			out = append(out, h)
		}
	}
	return out
}

// Cached is not offered by Real-Debrid (see Service.CacheCheck).
func (c *realDebrid) Cached(context.Context, []string) (map[string]CacheState, error) {
	return nil, ErrNoCacheCheck
}

// Cached is not offered by AllDebrid (see Service.CacheCheck).
func (c *allDebrid) Cached(context.Context, []string) (map[string]CacheState, error) {
	return nil, ErrNoCacheCheck
}

// Cached asks POST /api/cache/check (items[] = links; a magnet link of the hash is one). The answer
// is a list of booleans in the order of the request.
func (c *premiumize) Cached(ctx context.Context, hashes []string) (map[string]CacheState, error) {
	hashes = lowerHashes(hashes)
	out := make(map[string]CacheState, len(hashes))
	for start := 0; start < len(hashes); start += maxCacheBatch {
		batch := hashes[start:min(start+maxCacheBatch, len(hashes))]
		items := make([]string, len(batch))
		for i, h := range batch {
			items[i] = "magnet:?xt=urn:btih:" + h
		}
		var r struct {
			Response []bool `json:"response"`
		}
		if err := c.call(ctx, http.MethodPost, "/cache/check", reqOpts{form: url.Values{"items[]": items}}, &r); err != nil {
			return nil, err
		}
		if len(r.Response) != len(batch) {
			return nil, &APIError{Service: Premiumize, Message: "the cache check answered a different number of items than asked"}
		}
		for i, h := range batch {
			out[h] = cacheOf(r.Response[i])
		}
	}
	return out, nil
}

// Cached asks POST /v1/api/torrents/checkcached with format=list: the answer lists the torrents the
// service has, so a hash that is not in it is not cached.
func (c *torBox) Cached(ctx context.Context, hashes []string) (map[string]CacheState, error) {
	hashes = lowerHashes(hashes)
	out := make(map[string]CacheState, len(hashes))
	for start := 0; start < len(hashes); start += maxCacheBatch {
		batch := hashes[start:min(start+maxCacheBatch, len(hashes))]
		var raw json.RawMessage
		o := reqOpts{query: url.Values{"format": {"list"}}, json: map[string]any{"hashes": batch}}
		if err := c.call(ctx, http.MethodPost, "/torrents/checkcached", o, &raw); err != nil {
			return nil, err
		}
		have := map[string]bool{}
		// The data is a list of {name, size, hash}; null, false or an empty object mean none.
		var list []struct {
			Hash string `json:"hash"`
		}
		if json.Unmarshal(raw, &list) == nil {
			for _, e := range list {
				have[strings.ToLower(e.Hash)] = true
			}
		} else {
			var obj map[string]json.RawMessage
			if json.Unmarshal(raw, &obj) == nil {
				for k := range obj {
					have[strings.ToLower(k)] = true
				}
			}
		}
		for _, h := range batch {
			out[h] = cacheOf(have[h])
		}
	}
	return out, nil
}

func cacheOf(cached bool) CacheState {
	if cached {
		return CacheCached
	}
	return CacheNotCached
}
