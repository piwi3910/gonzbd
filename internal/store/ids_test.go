package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

var idMigs = []migration{{1, "t", `CREATE TABLE activity (id INTEGER PRIMARY KEY AUTOINCREMENT, v TEXT);
CREATE TABLE notification_events (id INTEGER PRIMARY KEY AUTOINCREMENT, v TEXT);
CREATE TABLE p (id INTEGER PRIMARY KEY); CREATE TABLE c (id INTEGER PRIMARY KEY, p INTEGER REFERENCES p(id))`}}

func openIDStore(t *testing.T, path string) *Store {
	t.Helper()
	s, err := open(context.Background(), path, idMigs, "FULL")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func insertAt(table, v string) func(*sql.Tx, int64) error {
	return func(tx *sql.Tx, id int64) error {
		_, err := tx.Exec(`INSERT INTO `+table+`(id, v) VALUES (?, ?)`, id, v) //nolint:gosec // test: table is a literal of the test
		return err
	}
}

// Fails if two writers get the same id, an id goes down within or across batches, or a restart
// starts again from a number already used (also when the highest rows were deleted).
func TestReservedIDsAreUniqueAndMonotonic(t *testing.T) {
	path := filepath.Join(t.TempDir(), "i.db")
	ctx := context.Background()
	s := openIDStore(t, path)
	seen := map[int64]bool{}
	var last int64
	var mu sync.Mutex
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 40 {
				id, err := s.TxAsyncID(ctx, "activity", insertAt("activity", "x"), nil)
				if err != nil {
					t.Error(err)
					return
				}
				mu.Lock()
				if seen[id] {
					t.Errorf("id %d handed out twice", id)
				}
				seen[id] = true
				last = max(last, id)
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	if err := s.Settle(ctx); err != nil {
		t.Fatal(err)
	}
	var n int
	var top int64
	_ = s.Read().QueryRow(`SELECT COUNT(*), MAX(id) FROM activity`).Scan(&n, &top)
	if n != 320 || top != last {
		t.Fatalf("rows = %d top = %d, reserved %d ids up to %d", n, top, len(seen), last)
	}
	// Rows pruned from the top must not bring their ids back after a restart.
	if err := s.Tx(ctx, func(tx *sql.Tx) error { _, err := tx.Exec(`DELETE FROM activity`); return err }); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s2 := openIDStore(t, path)
	id, err := s2.TxAsyncID(ctx, "activity", insertAt("activity", "y"), nil)
	if err != nil || id <= last {
		t.Fatalf("id after a restart = %d, %v; want above %d", id, err, last)
	}
	// Another table has its own counter.
	if id, _ := s2.TxAsyncID(ctx, "notification_events", insertAt("notification_events", "z"), nil); id != 1 {
		t.Fatalf("first id of the other table = %d", id)
	}
	if _, err := s2.TxAsyncID(ctx, "p", nil, nil); err == nil {
		t.Fatal("ids of a table that is not reserved were handed out")
	}
	if err := s2.Settle(ctx); err != nil {
		t.Fatal(err)
	}
	// What AUTOINCREMENT picks later goes on above the reserved ids.
	var next int64
	if err := s2.Tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.Exec(`INSERT INTO activity(v) VALUES ('plain')`)
		next, _ = res.LastInsertId()
		return err
	}); err != nil || next != id+1 {
		t.Fatalf("next plain id = %d, %v; want %d", next, err, id+1)
	}
}

// Fails if the callback runs before the commit that holds the row (the row is not visible to a
// reader yet), or if callbacks run out of commit order.
func TestAfterCommitRunsAfterTheCommitAndInOrder(t *testing.T) {
	s := openIDStore(t, filepath.Join(t.TempDir(), "i.db"))
	ctx := context.Background()
	in, release := make(chan struct{}), make(chan struct{})
	go func() { _ = s.TxAsync(ctx, func(*sql.Tx) error { close(in); <-release; return nil }) }()
	<-in // the writer is inside a batch
	var mu sync.Mutex
	var order []int64
	visible := true
	const n = 20
	for range n {
		_, err := s.TxAsyncID(ctx, "activity", insertAt("activity", "x"), func(id int64, err error) {
			var c int
			if e := s.Read().QueryRow(`SELECT COUNT(*) FROM activity WHERE id = ?`, id).Scan(&c); e != nil || c != 1 || err != nil {
				mu.Lock()
				visible = false
				mu.Unlock()
			}
			mu.Lock()
			order = append(order, id)
			mu.Unlock()
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	time.Sleep(60 * time.Millisecond)
	mu.Lock()
	early := len(order)
	mu.Unlock()
	if early != 0 {
		t.Fatalf("%d callbacks ran before the commit", early)
	}
	close(release)
	if err := s.Settle(ctx); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(order) != n || !visible {
		t.Fatalf("%d callbacks of %d, row visible in each: %v", len(order), n, visible)
	}
	for i := 1; i < len(order); i++ {
		if order[i] != order[i-1]+1 {
			t.Fatalf("callbacks out of order: %v", order)
		}
	}
}

// Fails if a write whose commit failed, or whose own statement failed, is announced as stored.
func TestAfterCommitFailureAnnouncesNothing(t *testing.T) {
	s := openIDStore(t, filepath.Join(t.TempDir(), "i.db"))
	ctx := context.Background()
	in, release := make(chan struct{}), make(chan struct{})
	go func() { _ = s.TxAsync(ctx, func(*sql.Tx) error { close(in); <-release; return nil }) }()
	<-in
	var mu sync.Mutex
	var errs []error
	record := func(_ int64, err error) { mu.Lock(); errs = append(errs, err); mu.Unlock() }
	_, _ = s.TxAsyncID(ctx, "activity", insertAt("activity", "ok"), record)
	// A deferred foreign key violation only shows when the transaction commits.
	_ = s.TxAsync(ctx, func(tx *sql.Tx) error {
		if _, err := tx.Exec(`PRAGMA defer_foreign_keys = ON`); err != nil {
			return err
		}
		_, err := tx.Exec(`INSERT INTO c(id, p) VALUES (1, 99)`)
		return err
	})
	close(release)
	_ = s.Settle(ctx) // its Flush shares the batch that fails
	if err := s.Settle(ctx); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	if len(errs) != 1 || errs[0] == nil || !strings.Contains(errs[0].Error(), "commit") {
		t.Fatalf("callback got %v, want the commit error", errs)
	}
	mu.Unlock()
	var n int
	_ = s.Read().QueryRow(`SELECT COUNT(*) FROM activity`).Scan(&n)
	if n != 0 {
		t.Fatalf("%d rows kept from a batch that did not commit", n)
	}
	// A failing statement is reported to its own callback only.
	errs = nil
	_, _ = s.TxAsyncID(ctx, "activity", func(*sql.Tx, int64) error { return sql.ErrConnDone }, record)
	_, _ = s.TxAsyncID(ctx, "activity", insertAt("activity", "good"), record)
	if err := s.Settle(ctx); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(errs) != 2 || errs[0] == nil || errs[1] != nil {
		t.Fatalf("callbacks got %v, want the error then nil", errs)
	}
}

// Fails if Close drops the callbacks of the rows it commits.
func TestCloseRunsTheCallbacks(t *testing.T) {
	s := openIDStore(t, filepath.Join(t.TempDir(), "i.db"))
	var got atomicCounter
	for range 5 {
		_, _ = s.TxAsyncID(context.Background(), "activity", insertAt("activity", "x"), func(int64, error) { got.add() })
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if got.n() != 5 {
		t.Fatalf("%d callbacks ran by Close, want 5", got.n())
	}
}

type atomicCounter struct {
	mu sync.Mutex
	c  int
}

func (a *atomicCounter) add() { a.mu.Lock(); a.c++; a.mu.Unlock() }
func (a *atomicCounter) n() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.c
}
