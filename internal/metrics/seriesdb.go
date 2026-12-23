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
// Three tiers are kept (see series.go): the ten-second slots in series_slots
// (24 hours) and the one-minute (7 days) and ten-minute (31 days) rollups in
// series_rollups. The rollups are computed in memory when their slot is
// complete and written by the same transaction, which prunes every tier.
//
// Size: a slot is one row, 36 bytes of values for the global scope and 24 per
// server. A scope holds at most 8640 + 10080 + 4464 = 23184 rows, so with five
// servers and the global scope about 139000 rows and, at roughly 60 bytes a row
// with its key, 8 MB. Writes per minute and scope: 6 slot rows and 1 rollup
// row (one more every ten minutes), one transaction.
const (
	// SeriesFlushEvery is how often finished slots are written.
	SeriesFlushEvery = time.Minute

	globalScope  = "global"
	serverPrefix = "s:"
	// protocolPrefix is the scope of a protocol's history (GONZBD-223): "p:nzb".
	protocolPrefix = "p:"
)

// SeriesStore saves and loads a Series.
type SeriesStore struct {
	St  *store.Store
	Log *slog.Logger // optional
}

type slotRow struct {
	tier  int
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
func (r *ring) pending(tier int, scope string, upto int64) (rows []slotRow, last int64) {
	if r.slot < 0 {
		return nil, -1
	}
	upto = min(upto, r.slot)
	from := max(r.saved+1, upto-int64(r.n)+1)
	n := int64(r.n)
	for s := from; s <= upto; s++ {
		if b, ok := encodeSlot(r, int(((s%n)+n)%n)); ok {
			rows = append(rows, slotRow{tier, scope, s, b})
		}
	}
	return rows, upto
}

// load puts a stored slot into the ring; the gap between it and now stays NaN.
func (r *ring) load(slot int64, b []byte) {
	if len(b) == 0 || len(b)%4 != 0 || len(b) > r.k*4 || slot < 0 || slot < r.slot-int64(r.n)+1 {
		return
	}
	n := int64(r.n)
	if slot > r.slot {
		r.slot = slot
	}
	i := int(((slot % n) + n) % n)
	for c := 0; c < r.k; c++ {
		v := float32(math.NaN()) // a row from before the byte channels existed
		if c*4 < len(b) {
			v = math.Float32frombits(binary.LittleEndian.Uint32(b[c*4:]))
		}
		r.data[c*r.n+i] = v
	}
}

// Load fills s with the stored slots of every tier before now. Call it before
// the sampler starts. What is between the last stored slot and the first new
// sample stays a gap.
func (p *SeriesStore) Load(ctx context.Context, s *Series, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for tier := 0; tier < numTiers; tier++ {
		cur := now.Unix() / tierSpecs[tier].seconds
		n := int64(tierSpecs[tier].slots)
		if tier == 0 {
			n = int64(s.slots)
		}
		q := `SELECT scope, slot, vals FROM series_slots WHERE slot > ? AND slot <= ? ORDER BY slot`
		args := []any{cur - n, cur}
		if tier > 0 {
			q = `SELECT scope, slot, vals FROM series_rollups WHERE tier = ? AND slot > ? AND slot <= ? ORDER BY slot`
			args = []any{tier, cur - n, cur}
		}
		if err := p.loadTier(ctx, s, tier, q, args); err != nil {
			return err
		}
	}
	// The newest slot of each tier is written again by the next flush: the new
	// process may carry on in it.
	for i := range s.global.r {
		s.global.r[i].saved = s.global.r[i].slot - 1
	}
	for _, t := range s.servers {
		for i := range t.r {
			t.r[i].saved = t.r[i].slot - 1
		}
	}
	for _, t := range s.protocols {
		for i := range t.r {
			t.r[i].saved = t.r[i].slot - 1
		}
	}
	return nil
}

func (p *SeriesStore) loadTier(ctx context.Context, s *Series, tier int, q string, args []any) error {
	rows, err := p.St.Read().QueryContext(ctx, q, args...)
	if err != nil {
		return fmt.Errorf("metrics: load series: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var scope string
		var slot int64
		var b []byte
		if err := rows.Scan(&scope, &slot, &b); err != nil {
			return fmt.Errorf("metrics: load series: %w", err)
		}
		var t *tiered
		switch {
		case scope == globalScope:
			t = s.global
		case len(scope) > len(serverPrefix) && scope[:len(serverPrefix)] == serverPrefix:
			id := scope[len(serverPrefix):]
			if t = s.servers[id]; t == nil {
				t = newTiered(serverChannels, s.slots, serverSumFrom)
				s.servers[id] = t
			}
		case len(scope) > len(protocolPrefix) && scope[:len(protocolPrefix)] == protocolPrefix:
			name := scope[len(protocolPrefix):]
			if t = s.protocols[name]; t == nil {
				t = newTiered(protocolChannels, s.slots, protocolSumFrom)
				s.protocols[name] = t
			}
		default:
			continue
		}
		t.r[tier].load(slot, b)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("metrics: load series: %w", err)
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
	add := func(scope string, t *tiered) {
		for tier, r := range t.r {
			u := r.slot // a rollup slot is finished when it exists
			if tier == 0 && !final {
				u = r.slot - 1
			}
			rs, last := r.pending(tier, scope, u)
			rows = append(rows, rs...)
			if last > r.saved {
				marks = append(marks, mark{r, last})
			}
		}
	}
	add(globalScope, s.global)
	for id, r := range s.servers {
		add(serverPrefix+id, r)
	}
	for name, r := range s.protocols {
		add(protocolPrefix+name, r)
	}
	var newest [numTiers]int64
	var keepSlots [numTiers]int64
	for i, r := range s.global.r {
		newest[i], keepSlots[i] = r.slot, int64(r.n)
	}
	s.mu.Unlock()
	if len(rows) == 0 && newest[0] < 0 {
		return nil
	}
	err = p.St.TxLazy(ctx, func(tx *sql.Tx) error {
		for _, r := range rows {
			var err error
			if r.tier == 0 {
				_, err = tx.ExecContext(ctx, `INSERT OR REPLACE INTO series_slots (scope, slot, vals) VALUES (?, ?, ?)`, r.scope, r.slot, r.vals)
			} else {
				_, err = tx.ExecContext(ctx, `INSERT OR REPLACE INTO series_rollups (tier, scope, slot, vals) VALUES (?, ?, ?, ?)`, r.tier, r.scope, r.slot, r.vals)
			}
			if err != nil {
				return err
			}
		}
		if newest[0] >= 0 {
			if _, err := tx.ExecContext(ctx, `DELETE FROM series_slots WHERE slot <= ?`, newest[0]-keepSlots[0]); err != nil {
				return err
			}
		}
		for tier := 1; tier < numTiers; tier++ {
			if newest[tier] < 0 {
				continue
			}
			if _, err := tx.ExecContext(ctx, `DELETE FROM series_rollups WHERE tier = ? AND slot <= ?`, tier, newest[tier]-keepSlots[tier]); err != nil {
				return err
			}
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
