package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"
)

// The batching writer. Most of a job's database writes are
// small rows written one after the other by different goroutines: the state
// moves, the activity and notification logs, the forecast, the plugin claim.
// With Tx each one is a commit of its own and waits for its own WAL fsync, so
// on a pool where an fsync costs 30 ms the one writer connection serialises
// the jobs on the disk. The batching writer is one goroutine that takes the
// writes queued by every caller and commits them together:
//
//   - TxGroup is for a caller that must not go on before its write is durable
//     (an acknowledgement, a state change, a record other code relies on). It
//     returns once the batch holding the write has committed with the log
//     synced, and a batch starts at once when someone waits for it. Writes
//     that arrive while a batch commits share the next one, so concurrent
//     callers share an fsync instead of queueing for one each.
//   - TxAsync is for a write nobody waits on. It returns when the write is
//     queued (the queue is bounded, a full one makes the caller wait: that is
//     the backpressure) and the write rides the next batch, which starts at the
//     latest BatchInterval after the first write in it, or when it holds
//     BatchMax writes.
//
// Every batch is one ordinary commit (synchronous=FULL unless the store was
// opened with NORMAL). Nothing is lazy: a write is acknowledged to nobody
// before its batch is durable, and only a TxAsync write that nobody waits on
// can be lost to a crash within BatchInterval. Close commits what is queued.

const (
	// BatchInterval is how long a batch of writes nobody waits on is held back,
	// counted from the first write in it, so that more writes can join.
	BatchInterval = 50 * time.Millisecond
	// BatchMax is the most writes one batch holds.
	BatchMax = 256
	// batchQueue bounds the writes waiting for the writer. A caller beyond it waits.
	batchQueue = 1024
)

// ErrClosed is returned by a write queued on a closed Store.
var ErrClosed = errors.New("store: closed")

const (
	itemQueued int32 = iota
	itemTaken
	itemCancelled
)

type batchItem struct {
	ctx    context.Context
	fn     func(*sql.Tx) error
	urgent bool // a caller waits: do not hold the batch back
	state  atomic.Int32
	done   chan struct{} // closed once err (or panicked) is set
	err    error
	pan    any
	hasPan bool
	after  func(error) // run on the announcer once the batch has committed (or failed)
}

type batcher struct {
	startOnce sync.Once
	mu        sync.RWMutex // held for read by a sender, for write by Close
	closed    bool
	q         chan *batchItem
	stop      chan struct{}
	done      chan struct{}

	batches, rows atomic.Int64

	ann announcer
}

func (s *Store) batcherOn() *batcher {
	b := &s.bt
	b.startOnce.Do(func() {
		n := s.batchCap
		if n <= 0 {
			n = batchQueue
		}
		b.q = make(chan *batchItem, n)
		b.stop = make(chan struct{})
		b.done = make(chan struct{})
		b.ann.start()
		go s.batchLoop(b)
	})
	return b
}

// TxGroup runs fn in a write transaction shared with other queued writes and
// returns once it is committed and durable, or with the error fn returned
// (fn's own writes are then rolled back and the rest of the batch is not
// affected) or the commit's error (which every write of the batch gets). A
// panic in fn is re-raised here.
//
// fn runs on the writer goroutine. It must not call the Store's write methods,
// and its statements must use a context that is not cancelled, because an
// interrupted statement rolls the whole batch back: pass context.WithoutCancel
// of the caller's. If ctx is done before the writer has started fn, TxGroup
// returns ctx.Err() and fn does not run; after that it waits for the commit.
func (s *Store) TxGroup(ctx context.Context, fn func(*sql.Tx) error) error {
	it := &batchItem{ctx: ctx, fn: fn, urgent: true, done: make(chan struct{})}
	if err := s.enqueue(ctx, it); err != nil {
		return err
	}
	select {
	case <-it.done:
	case <-ctx.Done():
		if it.state.CompareAndSwap(itemQueued, itemCancelled) {
			return ctx.Err()
		}
		<-it.done
	}
	if it.hasPan {
		panic(it.pan)
	}
	return it.err
}

// TxAsync queues fn to run in the next batch and returns without waiting for
// it. Use it only for a write whose loss in a crash within BatchInterval is
// harmless and that nobody was told about: a log row, a hint. An error of fn
// is dropped, so a caller that cares logs it inside fn. The rules for fn of
// TxGroup apply. It blocks while the queue is full, and returns ctx.Err() if
// ctx ends first.
func (s *Store) TxAsync(ctx context.Context, fn func(*sql.Tx) error) error {
	return s.enqueue(ctx, &batchItem{ctx: ctx, fn: fn, done: make(chan struct{})})
}

// TxAsyncAfter is TxAsync plus a callback for what the write is about to
// tell the world (a live update, a notification, a plugin call). after runs
// once the batch holding the write has committed and its log is synced, so
// nothing is announced before it is durable: with nil when the write was kept
// and committed, otherwise with the error (fn's, or the failed commit's), in
// which case the caller should announce nothing. Callbacks run one after the
// other in commit order on a goroutine of their own, never on the writer, so a
// callback may use the Store's write methods; it should not block for long
// because it delays the callbacks behind it. Close runs the callbacks of what
// it commits before it returns.
func (s *Store) TxAsyncAfter(ctx context.Context, fn func(*sql.Tx) error, after func(error)) error {
	return s.enqueue(ctx, &batchItem{ctx: ctx, fn: fn, done: make(chan struct{}), after: after})
}

// Flush returns once every write queued before it has been committed.
func (s *Store) Flush(ctx context.Context) error {
	return s.TxGroup(ctx, func(*sql.Tx) error { return nil })
}

// Settle returns once every write queued before it has been committed and the
// callbacks of TxAsyncAfter that follow those commits have run. A callback that
// queues a write of its own is not waited for: call Settle again for it.
func (s *Store) Settle(ctx context.Context) error {
	if err := s.Flush(ctx); err != nil {
		return err
	}
	done := make(chan struct{})
	s.bt.ann.push(func(error) { close(done) }, nil)
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// BatchStats returns how many batches the writer committed and how many writes
// they held.
func (s *Store) BatchStats() (batches, writes int64) {
	return s.bt.batches.Load(), s.bt.rows.Load()
}

func (s *Store) enqueue(ctx context.Context, it *batchItem) error {
	b := s.batcherOn()
	b.mu.RLock()
	defer b.mu.RUnlock()
	if b.closed {
		return ErrClosed
	}
	select {
	case b.q <- it:
		return nil
	default:
	}
	select {
	case b.q <- it:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// closeBatcher stops the writer after it has committed everything queued.
func (s *Store) closeBatcher() {
	b := s.batcherOn()
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		<-b.done
		return
	}
	b.closed = true
	b.mu.Unlock()
	close(b.stop)
	<-b.done
	b.ann.stop() // after the writer: it queued the last callbacks
}

func (s *Store) batchLoop(b *batcher) {
	defer close(b.done)
	for {
		var first *batchItem
		select {
		case first = <-b.q:
		case <-b.stop:
			s.drainBatches(b)
			return
		}
		batch := append(make([]*batchItem, 0, 16), first)
		urgent := first.urgent
		var timer *time.Timer
	fill:
		for len(batch) < BatchMax {
			select {
			case it := <-b.q:
				batch = append(batch, it)
				urgent = urgent || it.urgent
				continue
			default:
			}
			if urgent {
				break
			}
			if timer == nil {
				timer = time.NewTimer(BatchInterval)
			}
			select {
			case it := <-b.q:
				batch = append(batch, it)
				urgent = urgent || it.urgent
			case <-timer.C:
				timer = nil
				break fill
			case <-b.stop:
				break fill
			}
		}
		if timer != nil {
			timer.Stop()
		}
		s.commitBatch(batch)
	}
}

// drainBatches commits what is still queued when the store closes.
func (s *Store) drainBatches(b *batcher) {
	for {
		var batch []*batchItem
	take:
		for len(batch) < BatchMax {
			select {
			case it := <-b.q:
				batch = append(batch, it)
			default:
				break take
			}
		}
		if len(batch) == 0 {
			return
		}
		s.commitBatch(batch)
	}
}

// commitBatch runs the writes of batch in one transaction, each in a savepoint
// so that one failing write does not take the others with it, and commits.
func (s *Store) commitBatch(batch []*batchItem) {
	ctx := context.Background()
	live := batch[:0:0]
	for _, it := range batch {
		if it.state.CompareAndSwap(itemQueued, itemTaken) {
			live = append(live, it)
		} else {
			close(it.done) // cancelled before it ran: its caller has gone
		}
	}
	if len(live) == 0 {
		return
	}
	fail := func(err error) {
		for _, it := range live {
			if it.err == nil && !it.hasPan {
				it.err = err
			}
			close(it.done)
			if it.after != nil {
				s.bt.ann.push(it.after, it.err)
			}
		}
	}
	conn, err := s.write.Conn(ctx)
	if err != nil {
		fail(fmt.Errorf("store: conn: %w", err))
		return
	}
	defer func() { _ = conn.Close() }()
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		fail(fmt.Errorf("store: begin: %w", err))
		return
	}
	ok := 0
	for _, it := range live {
		if err := it.ctx.Err(); err != nil && it.urgent {
			it.err = err
			continue
		}
		if runSaved(ctx, tx, it) {
			ok++
		}
	}
	if ok == 0 {
		_ = tx.Rollback()
		fail(nil)
		return
	}
	if err := tx.Commit(); err != nil {
		cerr := fmt.Errorf("store: commit: %w", err)
		for _, it := range live {
			if it.err == nil && !it.hasPan {
				it.err = cerr
			}
		}
		fail(cerr)
		return
	}
	s.commits.Add(1)
	s.bt.batches.Add(1)
	s.bt.rows.Add(int64(len(live)))
	fail(nil)
	for _, it := range live {
		if it.hasPan && !it.urgent {
			panic(it.pan) // nobody waits to receive it: a bug must not pass unseen
		}
	}
}

// runSaved runs one write in a savepoint and reports whether it kept its
// writes.
func runSaved(ctx context.Context, tx *sql.Tx, it *batchItem) (ok bool) {
	if _, err := tx.ExecContext(ctx, `SAVEPOINT w`); err != nil {
		it.err = fmt.Errorf("store: savepoint: %w", err)
		return false
	}
	func() {
		defer func() {
			if p := recover(); p != nil {
				it.pan, it.hasPan = p, true
			}
		}()
		it.err = it.fn(tx)
	}()
	if it.err != nil || it.hasPan {
		_, _ = tx.ExecContext(ctx, `ROLLBACK TO w`)
		_, _ = tx.ExecContext(ctx, `RELEASE w`)
		return false
	}
	if _, err := tx.ExecContext(ctx, `RELEASE w`); err != nil {
		it.err = fmt.Errorf("store: release: %w", err)
		return false
	}
	return true
}

// announcer runs the after-commit callbacks of TxAsyncAfter, one at a time in
// the order they were queued (the order of the commits). The writer only
// appends to the list, so it never waits for a callback.
type announcer struct {
	mu      sync.Mutex
	q       []announcement
	wake    chan struct{}
	stopped bool
	done    chan struct{}
}

type announcement struct {
	f   func(error)
	err error
}

func (a *announcer) start() {
	a.wake = make(chan struct{}, 1)
	a.done = make(chan struct{})
	go a.run()
}

func (a *announcer) push(f func(error), err error) {
	a.mu.Lock()
	a.q = append(a.q, announcement{f, err})
	a.mu.Unlock()
	select {
	case a.wake <- struct{}{}:
	default:
	}
}

// stop returns once every queued callback has run.
func (a *announcer) stop() {
	a.mu.Lock()
	a.stopped = true
	a.mu.Unlock()
	select {
	case a.wake <- struct{}{}:
	default:
	}
	<-a.done
}

func (a *announcer) run() {
	defer close(a.done)
	for {
		a.mu.Lock()
		batch, stopped := a.q, a.stopped
		a.q = nil
		a.mu.Unlock()
		for _, x := range batch {
			call(x)
		}
		if len(batch) > 0 {
			continue
		}
		if stopped {
			return
		}
		<-a.wake
	}
}

func call(x announcement) {
	defer func() {
		if p := recover(); p != nil {
			slog.Error("store: a callback after a commit panicked", "panic", p)
		}
	}()
	x.f(x.err)
}
