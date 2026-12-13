package engine

import (
	"fmt"
	"sync"
	"time"

	"github.com/piwi3910/gonzbd/internal/storage"
)

// spaceGuard caches free-space readings so checking before every assignment
// costs one statfs per directory per interval, not one per article.
type spaceGuard struct {
	fn  func(string) (uint64, error)
	ttl time.Duration

	mu sync.Mutex
	m  map[string]spaceReading
	// tm caches the size of a volume, which only a percentage threshold needs.
	tm map[string]spaceReading
}

type spaceReading struct {
	at   time.Time
	free uint64
	err  error
}

func newSpaceGuard(fn func(string) (uint64, error), ttl time.Duration) *spaceGuard {
	return &spaceGuard{fn: fn, ttl: ttl, m: map[string]spaceReading{}, tm: map[string]spaceReading{}}
}

func (g *spaceGuard) free(dir string) (uint64, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if r, ok := g.m[dir]; ok && time.Since(r.at) < g.ttl {
		return r.free, r.err
	}
	free, err := g.fn(dir)
	g.m[dir] = spaceReading{at: time.Now(), free: free, err: err}
	return free, err
}

// total returns the size of the volume holding dir, cached like free.
func (g *spaceGuard) total(dir string) (uint64, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if r, ok := g.tm[dir]; ok && time.Since(r.at) < g.ttl {
		return r.free, r.err
	}
	n, err := storage.TotalSpace(dir)
	g.tm[dir] = spaceReading{at: time.Now(), free: n, err: err}
	return n, err
}

// invalidate drops cached readings, for example after a write hit ENOSPC.
func (g *spaceGuard) invalidate() {
	g.mu.Lock()
	clear(g.m)
	clear(g.tm)
	g.mu.Unlock()
}

func (e *Engine) spaceInterval() time.Duration { return e.o.SpaceCheckInterval }

// lowSpace reports whether dir has less than floor bytes free, with the
// explanation shown to the user. A floor of 0 disables the check, and a
// failing statfs counts as "enough": the write path reports real errors.
func (e *Engine) lowSpace(dir string, floor int64) (bool, string) {
	if floor <= 0 {
		return false, ""
	}
	free, err := e.space.free(dir)
	if err != nil {
		e.log.Warn("engine: free space check failed", "dir", dir, "err", err)
		return false, ""
	}
	if free >= uint64(floor) {
		return false, ""
	}
	return true, fmt.Sprintf("only %s free on %s, need %s; waiting",
		storage.FormatBytes(free), dir, storage.FormatBytes(uint64(floor)))
}
