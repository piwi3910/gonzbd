package settings

import (
	"context"
	"strconv"
	"sync"
	"time"
)

// KeySeedingPaused is the setting that holds whether uploading is paused at runtime (GONZBD-312):
// "true" while no torrent uploads. It is not the seeding switch (the seeding defaults): torrents
// keep their seeding records and their place, they only stop sending data, and the time they spend
// paused does not count toward the seed time goal. It is one setting, kept in backups with the
// rest, and it survives a restart. The downloads pause (KeyDownloadsPaused) is separate: it stops
// receiving, this stops sending.
const KeySeedingPaused = "seeding_paused"

// seedingPausedCacheTTL is how long hot paths may read a stale flag; a write through this store
// drops the cache at once.
const seedingPausedCacheTTL = time.Second

// flagCache is shared by the copies of a Store.
type flagCache struct {
	mu  sync.Mutex
	at  time.Time
	val bool
	ok  bool
}

// SeedingPaused reports whether uploading is paused.
func (st *Store) SeedingPaused(ctx context.Context) (bool, error) {
	return st.getBool(ctx, KeySeedingPaused)
}

// SeedingPausedCached is SeedingPaused for hot paths (the torrent client and the seeding manager
// ask every few hundred milliseconds): it reads the database at most once a second, and a write
// through SetSeedingPaused is seen at once. A read that fails keeps the last answer.
func (st *Store) SeedingPausedCached() bool {
	c := st.sp
	if c == nil {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.ok || time.Since(c.at) > seedingPausedCacheTTL {
		v, err := st.SeedingPaused(context.Background())
		if err == nil {
			c.val, c.at, c.ok = v, time.Now(), true
		}
	}
	return c.val
}

// SetSeedingPaused persists the flag.
func (st *Store) SetSeedingPaused(ctx context.Context, v bool) error {
	err := st.Set(ctx, KeySeedingPaused, strconv.FormatBool(v))
	if st.sp != nil {
		st.sp.mu.Lock()
		st.sp.ok = false
		st.sp.mu.Unlock()
	}
	return err
}
