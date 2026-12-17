package metrics

import (
	"context"
	"database/sql"
	"encoding/binary"
	"fmt"
	"log/slog"
	"math"
	"time"

	"github.com/piwi3910/gonzbd/internal/store"
)

// The series survives a restart (an upgrade used to blank every chart). The
// main process writes the finished ten-second slots to the series_slots table
// once a minute, in one transaction that also deletes what is older than the
// ring, and once more at shutdown. A lost minute after a power failure is
// acceptable, so the periodic write does not wait for the log (Store.TxLazy).
//
// Size: a slot is one row, 28 bytes of values for the global scope and 16 per
// server, so at most 8640 rows per scope (a day); with five servers roughly
// 52000 rows and 3 MB. Writes: 6 rows per scope a minute, one transaction.
const (
	// SeriesFlushEvery is how often finished slots are written.
	SeriesFlushEvery = time.Minute

	globalScope  = "global"
	serverPrefix = "s:"
)

// SeriesStore saves and loads a Series.
type SeriesStore struct {
	St  *store.Store
	Log *slog.Logger // optional
}

type slotRow struct {
	scope string
	slot  int64
	vals  []byte
}

func encodeSlot(r *ring, i int) ([]byte, bool) {
	b := make([]byte, r.k*4)
	any := false
	for c := 0; c < r.k; c++ {
		v := r.data[c*r.n+i]
		if v == v {
			any = true
		}
		binary.LittleEndian.PutUint32(b[c*4:], math.Float32bits(v))
	}
	return b, any
}

// pending returns the rows of the slots a ring has not saved yet, up to and
// including upto, and the slot to mark saved after they are written.
func (r *ring) pending(scope string, upto int64) (rows []slotRow, last int64) {
	if r.slot < 0 {
		return nil, -1
	}
	upto = min(upto, r.slot)
	from := max(r.saved+1, upto-int64(r.n)+1)
	n := int64(r.n)
	for s := from; s <= upto; s++ {
		if b, ok := encodeSlot(r, int(((s%n)+n)%n)); ok {
			rows = append(rows, slotRow{scope, s, b})
		}
	}
	return rows, upto
}

// load puts a stored slot into the ring; the gap between it and now stays NaN.
func (r *ring) load(slot int64, b []byte) {
	if len(b) != r.k*4 || slot < 0 || slot < r.slot-int64(r.n)+1 {
		return
	}
	n := int64(r.n)
	if slot > r.slot {
		r.slot = slot
	}
	i := int(((slot % n) + n) % n)
	for c := 0; c < r.k; c++ {
		r.data[c*r.n+i] = math.Float32frombits(binary.LittleEndian.Uint32(b[c*4:]))
	}
}

// Load fills s with the slots of the last 24 hours before now. Call it before
// the sampler starts. What is between the last stored slot and the first new
// sample stays a gap.
func (p *SeriesStore) Load(ctx context.Context, s *Series, now time.Time) error {
	cur := now.Unix() / slotSeconds
	rows, err := p.St.Read().QueryContext(ctx,
		`SELECT scope, slot, vals FROM series_slots WHERE slot > ? AND slot <= ? ORDER BY slot`,
		cur-int64(s.slots), cur)
	if err != nil {
		return fmt.Errorf("metrics: load series: %w", err)
	}
	defer func() { _ = rows.Close() }()
	s.mu.Lock()
	defer s.mu.Unlock()
	for rows.Next() {
		var scope string
		var slot int64
		var b []byte
		if err := rows.Scan(&scope, &slot, &b); err != nil {
			return fmt.Errorf("metrics: load series: %w", err)
		}
		var r *ring
		switch {
		case scope == globalScope:
			r = s.global
		case len(scope) > len(serverPrefix) && scope[:len(serverPrefix)] == serverPrefix:
			id := scope[len(serverPrefix):]
			if r = s.servers[id]; r == nil {
				r = newRing(serverChannels, s.slots)
				s.servers[id] = r
			}
		default:
			continue
		}
		r.load(slot, b)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("metrics: load series: %w", err)
	}
	// The newest slot is written again by the next flush: the new process may
	// carry on in it.
	s.global.saved = s.global.slot - 1
	for _, r := range s.servers {
		r.saved = r.slot - 1
	}
	return nil
}

// Flush writes the finished slots (with final, the one being filled too) and
// prunes what left the 24 hours, in one transaction. Rings of servers that no
// longer exist are dropped first.
func (p *SeriesStore) Flush(ctx context.Context, s *Series, final bool) error {
	keep, err := p.serverIDs(ctx)
	if err != nil {
		return err
	}
	s.mu.Lock()
	for id := range s.servers {
		if !keep[id] {
			delete(s.servers, id)
		}
	}
	var rows []slotRow
	type mark struct {
		r    *ring
		last int64
	}
	var marks []mark
	add := func(scope string, r *ring) {
		u := r.slot - 1
		if final {
			u = r.slot
		}
		rs, last := r.pending(scope, u)
		rows = append(rows, rs...)
		if last > r.saved {
			marks = append(marks, mark{r, last})
		}
	}
	add(globalScope, s.global)
	for id, r := range s.servers {
		add(serverPrefix+id, r)
	}
	newest := s.global.slot
	slots := int64(s.slots)
	s.mu.Unlock()
	if len(rows) == 0 && newest < 0 {
		return nil
	}
	err = p.St.TxLazy(ctx, func(tx *sql.Tx) error {
		for _, r := range rows {
			if _, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO series_slots (scope, slot, vals) VALUES (?, ?, ?)`, r.scope, r.slot, r.vals); err != nil {
				return err
			}
		}
		if newest >= 0 {
			_, err := tx.ExecContext(ctx, `DELETE FROM series_slots WHERE slot <= ?`, newest-slots)
			return err
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("metrics: save series: %w", err)
	}
	s.mu.Lock()
	for _, m := range marks {
		m.r.saved = max(m.r.saved, m.last)
	}
	s.mu.Unlock()
	return nil
}

func (p *SeriesStore) serverIDs(ctx context.Context) (map[string]bool, error) {
	rows, err := p.St.Read().QueryContext(ctx, `SELECT id FROM servers`)
	if err != nil {
		return nil, fmt.Errorf("metrics: list servers: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := map[string]bool{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}

// Run flushes every SeriesFlushEvery until ctx is done, then once more with
// the slot being filled. Start it after Load, with the sampler.
func (p *SeriesStore) Run(ctx context.Context, s *Series) {
	t := time.NewTicker(SeriesFlushEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			fctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer cancel()
			if err := p.Flush(fctx, s, true); err != nil {
				p.warn(err)
			}
			return
		case <-t.C:
			if err := p.Flush(ctx, s, false); err != nil && ctx.Err() == nil {
				p.warn(err)
			}
		}
	}
}

func (p *SeriesStore) warn(err error) {
	if p.Log != nil {
		p.Log.Warn("saving the chart history failed", "err", err)
	}
}
