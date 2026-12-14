package plugins

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// statsFlushEvery bounds how often a plugin's counters are written to the database.
const statsFlushEvery = 30 * time.Second

// Stats is the resource use of a plugin over its life, for the plugin manager.
type Stats struct {
	// Calls and Failures count invocations and the ones that failed.
	Calls    int64 `json:"calls"`
	Failures int64 `json:"failures"`
	// TotalMS is the time spent in calls and MaxMS the longest call.
	TotalMS int64 `json:"total_ms"`
	MaxMS   int64 `json:"max_ms"`
	// MemoryHighBytes is the highest memory use sampled in a call. A remote
	// plugin is its own process: gonzbd does not see its memory and says 0.
	MemoryHighBytes int64 `json:"memory_high_bytes"`
	// StorageBytes is what the plugin's key-value store and its files take.
	StorageBytes int64 `json:"storage_bytes"`
	// KVBytes and FileBytes split StorageBytes.
	KVBytes   int64 `json:"kv_bytes"`
	KVKeys    int64 `json:"kv_keys"`
	FileBytes int64 `json:"file_bytes"`
}

// pluginStats is the in-memory counters of one plugin; they start from what was stored.
type pluginStats struct {
	mu       sync.Mutex
	s        Stats
	dirty    bool
	lastSave time.Time
	loaded   bool
}

func (ps *pluginStats) add(d time.Duration, failed bool, mem uint64) (flush bool) {
	ms := d.Milliseconds()
	ps.mu.Lock()
	defer ps.mu.Unlock()
	ps.s.Calls++
	if failed {
		ps.s.Failures++
	}
	ps.s.TotalMS += ms
	ps.s.MaxMS = max(ps.s.MaxMS, ms)
	ps.s.MemoryHighBytes = max(ps.s.MemoryHighBytes, int64(min(mem, 1<<62))) //nolint:gosec // clamped
	ps.dirty = true
	return time.Since(ps.lastSave) >= statsFlushEvery
}

func (ps *pluginStats) snapshot() Stats {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	return ps.s
}

// take returns the counters to write, or false when nothing changed.
func (ps *pluginStats) take(force bool) (Stats, bool) {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	if !ps.dirty || (!force && time.Since(ps.lastSave) < statsFlushEvery) {
		return Stats{}, false
	}
	ps.dirty, ps.lastSave = false, time.Now()
	return ps.s, true
}

func (r repo) loadStats(ctx context.Context, id string) (Stats, error) {
	var s Stats
	err := r.st.Read().QueryRowContext(ctx, `SELECT calls, failures, total_ms, max_ms, mem_high_bytes FROM plugin_stats WHERE plugin_id = ?`, id).
		Scan(&s.Calls, &s.Failures, &s.TotalMS, &s.MaxMS, &s.MemoryHighBytes)
	if errors.Is(err, sql.ErrNoRows) {
		return Stats{}, nil
	}
	return s, err
}

func (r repo) saveStats(ctx context.Context, id string, s Stats) error {
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO plugin_stats(plugin_id, calls, failures, total_ms, max_ms, mem_high_bytes, updated_at) VALUES (?,?,?,?,?,?,?)
ON CONFLICT(plugin_id) DO UPDATE SET calls = excluded.calls, failures = excluded.failures, total_ms = excluded.total_ms, max_ms = excluded.max_ms,
 mem_high_bytes = excluded.mem_high_bytes, updated_at = excluded.updated_at`, id, s.Calls, s.Failures, s.TotalMS, s.MaxMS, s.MemoryHighBytes, ts(time.Now()))
		return err
	})
}

// kvUsage returns the keys and bytes of a plugin's key-value store.
func (r repo) kvUsage(ctx context.Context, id string) (keys, size int64, err error) {
	err = r.st.Read().QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(length(key) + length(value)), 0) FROM plugin_kv WHERE plugin_id = ?`, id).Scan(&keys, &size)
	return keys, size, err
}

// dirSize adds up the regular files under dir.
func dirSize(dir string) int64 {
	var n int64
	_ = filepath.WalkDir(dir, func(_ string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.Type().IsRegular() {
			if info, ierr := d.Info(); ierr == nil {
				n += info.Size()
			}
		}
		return nil
	})
	return n
}

// ensureStats loads the stored counters once.
func (m *Manager) ensureStats(ctx context.Context, p *plugin) {
	p.stats.mu.Lock()
	defer p.stats.mu.Unlock()
	if p.stats.loaded {
		return
	}
	p.stats.loaded = true
	if s, err := m.repo.loadStats(ctx, p.manifest.ID); err == nil {
		p.stats.s = s
	}
	p.stats.lastSave = time.Now()
}

// flushStats writes the counters of p when they are due (or force).
func (m *Manager) flushStats(p *plugin, force bool) {
	if s, ok := p.stats.take(force); ok {
		if err := m.repo.saveStats(context.Background(), p.manifest.ID, s); err != nil {
			m.log.Warn("plugins: saving the resource use", "plugin", p.manifest.ID, "err", err)
		}
	}
}

// usage returns the stats of p with its storage measured now.
func (m *Manager) usage(ctx context.Context, p *plugin) Stats {
	m.ensureStats(ctx, p)
	s := p.stats.snapshot()
	if keys, size, err := m.repo.kvUsage(ctx, p.manifest.ID); err == nil {
		s.KVKeys, s.KVBytes = keys, size
	}
	s.FileBytes = dirSize(p.dir)
	s.StorageBytes = s.KVBytes + s.FileBytes
	return s
}
