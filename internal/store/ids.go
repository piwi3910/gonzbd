package store

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
)

// Reserved row ids. A row nobody waits on (an activity entry, a notification
// event) is queued with TxAsyncID: the caller gets the row's id at once and
// announces the row, with that id, from the callback that runs after the
// batch holding it has committed.
//
// The ids come from an in-memory counter per table, seeded on first use from
// the larger of the table's AUTOINCREMENT sequence and its highest id, so a
// number is never handed out twice, not even one a prune deleted. That is
// sound only if every insert into these tables goes through TxAsyncID and
// only the main process writes them, which is so. A row is queued in the
// order its id was taken, so commits keep the ids ascending; an id whose
// write failed is a gap, which AUTOINCREMENT tables have anyway.

// idTables are the tables whose ids are reserved.
var idTables = map[string]bool{"activity": true, "notification_events": true}

type idAllocator struct {
	mu   sync.Mutex
	last map[string]int64
}

// TxAsyncID queues fn, which inserts one row into table with the id it is
// given, to run in the next batch, and returns that id at once. after is as
// in TxAsyncAfter. It reports an error only when the write could not be
// queued (the store is closed, ctx ended while the queue was full); then no
// id was used and after does not run.
func (s *Store) TxAsyncID(ctx context.Context, table string, fn func(tx *sql.Tx, id int64) error, after func(id int64, err error)) (int64, error) {
	if !idTables[table] {
		return 0, fmt.Errorf("store: ids of %q are not reserved", table)
	}
	a := &s.ids
	a.mu.Lock()
	defer a.mu.Unlock() // held across the enqueue so that queue order is id order
	if a.last == nil {
		a.last = map[string]int64{}
	}
	last, ok := a.last[table]
	if !ok {
		var seq, top int64
		if err := s.read.QueryRowContext(ctx, `SELECT COALESCE((SELECT seq FROM sqlite_sequence WHERE name = ?), 0)`, table).Scan(&seq); err != nil {
			return 0, fmt.Errorf("store: seeding ids of %s: %w", table, err)
		}
		if err := s.read.QueryRowContext(ctx, `SELECT COALESCE(MAX(id), 0) FROM `+table).Scan(&top); err != nil {
			return 0, fmt.Errorf("store: seeding ids of %s: %w", table, err)
		}
		last = max(seq, top)
	}
	id := last + 1
	var cb func(error)
	if after != nil {
		cb = func(err error) { after(id, err) }
	}
	if err := s.TxAsyncAfter(ctx, func(tx *sql.Tx) error { return fn(tx, id) }, cb); err != nil {
		return 0, err
	}
	a.last[table] = id
	return id, nil
}
