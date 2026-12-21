package store

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func openBatchStore(t *testing.T, mode string) *Store {
	t.Helper()
	s, err := open(context.Background(), filepath.Join(t.TempDir(), "b.db"), []migration{
		{1, "t", `CREATE TABLE p (id INTEGER PRIMARY KEY); CREATE TABLE c (id INTEGER PRIMARY KEY, p INTEGER REFERENCES p(id)); CREATE TABLE r (v TEXT)`},
	}, mode)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func rows(t *testing.T, s *Store) int {
	t.Helper()
	var n int
	if err := s.Read().QueryRow(`SELECT COUNT(*) FROM r`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func insertR(v string) func(*sql.Tx) error {
	return func(tx *sql.Tx) error {
		_, err := tx.Exec(`INSERT INTO r(v) VALUES (?)`, v)
		return err
	}
}

// Fails if a waiter is released before the batch holding its write has committed: the row would
// not be visible to a reader yet, or the writer would return while fn is still running.
func TestTxGroupReturnsAfterCommit(t *testing.T) {
	s := openBatchStore(t, "FULL")
	ctx := context.Background()
	in, release := make(chan struct{}), make(chan struct{})
	res := make(chan error, 1)
	go func() {
		res <- s.TxGroup(ctx, func(tx *sql.Tx) error {
			close(in)
			<-release
			return insertR("a")(tx)
		})
	}()
	<-in
	select {
	case err := <-res:
		t.Fatalf("TxGroup returned %v while its write was still running", err)
	case <-time.After(100 * time.Millisecond):
	}
	if n := rows(t, s); n != 0 {
		t.Fatalf("row visible before the commit: %d", n)
	}
	close(release)
	if err := <-res; err != nil {
		t.Fatal(err)
	}
	if n := rows(t, s); n != 1 {
		t.Fatalf("row not visible after TxGroup returned: %d", n)
	}
}

// Fails if concurrent waiters each pay a commit: the writes that arrive while a batch commits
// must share the next one.
func TestTxGroupSharesCommits(t *testing.T) {
	s := openBatchStore(t, "FULL")
	ctx := context.Background()
	in, release := make(chan struct{}), make(chan struct{})
	var wg sync.WaitGroup
	wg.Go(func() {
		_ = s.TxGroup(ctx, func(tx *sql.Tx) error { close(in); <-release; return insertR("first")(tx) })
	})
	<-in
	const n = 20
	for i := range n {
		wg.Go(func() {
			if err := s.TxGroup(ctx, insertR("w")); err != nil {
				t.Error(err)
			}
			_ = i
		})
	}
	for len(s.bt.q) < n { // all queued behind the running batch
		time.Sleep(time.Millisecond)
	}
	before, _ := s.Commits()
	close(release)
	wg.Wait()
	after, _ := s.Commits()
	if got := after - before; got > 2 {
		t.Fatalf("%d writers took %d commits, want them to share", n+1, got)
	}
	if got := rows(t, s); got != n+1 {
		t.Fatalf("rows = %d, want %d", got, n+1)
	}
}

// Fails if one failing write rolls back the others of its batch, or if its error is lost.
func TestTxGroupFailureStaysWithItsWrite(t *testing.T) {
	s := openBatchStore(t, "FULL")
	ctx := context.Background()
	in, release := make(chan struct{}), make(chan struct{})
	var wg sync.WaitGroup
	wg.Go(func() { _ = s.TxGroup(ctx, func(tx *sql.Tx) error { close(in); <-release; return nil }) })
	<-in
	boom := errors.New("boom")
	var okErr, badErr error
	wg.Go(func() { okErr = s.TxGroup(ctx, insertR("ok")) })
	wg.Go(func() {
		badErr = s.TxGroup(ctx, func(tx *sql.Tx) error {
			if err := insertR("half")(tx); err != nil {
				return err
			}
			return boom
		})
	})
	for len(s.bt.q) < 2 {
		time.Sleep(time.Millisecond)
	}
	close(release)
	wg.Wait()
	if okErr != nil || !errors.Is(badErr, boom) {
		t.Fatalf("ok write: %v, failing write: %v", okErr, badErr)
	}
	if n := rows(t, s); n != 1 {
		t.Fatalf("rows = %d, want only the write that succeeded", n)
	}
}

// Fails if a commit that does not go through is reported to some of the batch only: every write
// that was waiting for it must see the error, and none of them may be kept.
func TestTxGroupCommitFailureReachesEveryWaiter(t *testing.T) {
	s := openBatchStore(t, "FULL")
	ctx := context.Background()
	in, release := make(chan struct{}), make(chan struct{})
	var wg sync.WaitGroup
	wg.Go(func() { _ = s.TxGroup(ctx, func(*sql.Tx) error { close(in); <-release; return nil }) })
	<-in
	wg.Go(func() {
		// A deferred foreign key violation only shows when the transaction commits.
		_ = s.TxGroup(ctx, func(tx *sql.Tx) error {
			if _, err := tx.Exec(`PRAGMA defer_foreign_keys = ON`); err != nil {
				return err
			}
			_, err := tx.Exec(`INSERT INTO c(id, p) VALUES (1, 99)`)
			return err
		})
	})
	const n = 5
	errs := make([]error, n)
	for i := range n {
		wg.Go(func() { errs[i] = s.TxGroup(ctx, insertR("x")) })
	}
	for len(s.bt.q) < n+1 {
		time.Sleep(time.Millisecond)
	}
	close(release)
	wg.Wait()
	for i, err := range errs {
		if err == nil || !strings.Contains(err.Error(), "commit") {
			t.Fatalf("waiter %d got %v, want the commit error", i, err)
		}
	}
	if got := rows(t, s); got != 0 {
		t.Fatalf("%d rows kept from a batch that did not commit", got)
	}
	// The writer carries on.
	if err := s.TxGroup(ctx, insertR("after")); err != nil {
		t.Fatal(err)
	}
}

// Fails if a write nobody waits on is committed straight away (no batching) or never.
func TestTxAsyncRidesTheNextBatch(t *testing.T) {
	s := openBatchStore(t, "FULL")
	ctx := context.Background()
	before, _ := s.Commits()
	const n = 30
	for range n {
		if err := s.TxAsync(ctx, insertR("a")); err != nil {
			t.Fatal(err)
		}
	}
	deadline := time.Now().Add(5 * time.Second)
	for rows(t, s) < n {
		if time.Now().After(deadline) {
			t.Fatalf("only %d of %d async rows were committed", rows(t, s), n)
		}
		time.Sleep(5 * time.Millisecond)
	}
	after, _ := s.Commits()
	if after-before > 3 {
		t.Fatalf("%d async writes took %d commits", n, after-before)
	}
}

// Fails if Close drops the writes that are queued: a clean shutdown must lose nothing.
func TestCloseFlushesTheBatch(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "c.db")
	migs := []migration{{1, "t", `CREATE TABLE r (v TEXT)`}}
	s, err := open(ctx, path, migs, "FULL")
	if err != nil {
		t.Fatal(err)
	}
	for range 10 {
		if err := s.TxAsync(ctx, insertR("a")); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Close(); err != nil { // well inside BatchInterval
		t.Fatal(err)
	}
	s, err = open(ctx, path, migs, "FULL")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	var n int
	if err := s.Read().QueryRow(`SELECT COUNT(*) FROM r`).Scan(&n); err != nil || n != 10 {
		t.Fatalf("rows after reopen = %d (%v), want 10", n, err)
	}
	if err := s.TxAsync(ctx, insertR("x")); err != nil {
		t.Fatal(err) // a fresh store works
	}
}

// Fails if a write queued after Close is accepted (and then lost) instead of refused.
func TestWriteAfterCloseIsRefused(t *testing.T) {
	s := openBatchStore(t, "FULL")
	if err := s.TxGroup(context.Background(), insertR("a")); err != nil {
		t.Fatal(err)
	}
	_ = s.Close()
	if err := s.TxAsync(context.Background(), insertR("b")); !errors.Is(err, ErrClosed) {
		t.Fatalf("TxAsync after Close = %v, want ErrClosed", err)
	}
	if err := s.TxGroup(context.Background(), insertR("b")); !errors.Is(err, ErrClosed) {
		t.Fatalf("TxGroup after Close = %v, want ErrClosed", err)
	}
}

// Fails if a full queue lets writers through without bound (no backpressure) or never lets
// them through again once the writer catches up.
func TestBatchQueueAppliesBackpressure(t *testing.T) {
	s := openBatchStore(t, "FULL")
	s.batchCap = 2
	ctx := context.Background()
	in, release := make(chan struct{}), make(chan struct{})
	go func() { _ = s.TxGroup(ctx, func(*sql.Tx) error { close(in); <-release; return nil }) }()
	<-in // the writer is busy: the next writes queue up
	for range 2 {
		if err := s.TxAsync(ctx, insertR("q")); err != nil {
			t.Fatal(err)
		}
	}
	short, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()
	if err := s.TxAsync(short, insertR("overflow")); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("a write beyond the queue returned %v, want it to wait", err)
	}
	blocked := make(chan error, 1)
	go func() { blocked <- s.TxAsync(ctx, insertR("late")) }()
	select {
	case err := <-blocked:
		t.Fatalf("queue full but the write returned %v", err)
	case <-time.After(50 * time.Millisecond):
	}
	close(release)
	if err := <-blocked; err != nil {
		t.Fatal(err)
	}
	if err := s.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	if n := rows(t, s); n != 3 {
		t.Fatalf("rows = %d, want the 3 that were accepted", n)
	}
}

// Fails if a caller whose context ends before its write ran still gets the write executed or
// is left waiting.
func TestTxGroupCancelledBeforeItRuns(t *testing.T) {
	s := openBatchStore(t, "FULL")
	ctx := context.Background()
	in, release := make(chan struct{}), make(chan struct{})
	go func() { _ = s.TxGroup(ctx, func(*sql.Tx) error { close(in); <-release; return nil }) }()
	<-in
	c, cancel := context.WithCancel(ctx)
	res := make(chan error, 1)
	go func() { res <- s.TxGroup(c, insertR("gone")) }()
	for len(s.bt.q) < 1 {
		time.Sleep(time.Millisecond)
	}
	cancel()
	if err := <-res; !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want context.Canceled", err)
	}
	close(release)
	if err := s.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	if n := rows(t, s); n != 0 {
		t.Fatalf("a cancelled write ran: %d rows", n)
	}
}

// Fails if a panic in a write is swallowed or leaves the writer unusable.
func TestTxGroupPanicReachesTheCaller(t *testing.T) {
	s := openBatchStore(t, "FULL")
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("panic did not reach the caller")
			}
		}()
		_ = s.TxGroup(context.Background(), func(*sql.Tx) error { panic("x") })
	}()
	if err := s.TxGroup(context.Background(), insertR("after")); err != nil {
		t.Fatal(err)
	}
}
