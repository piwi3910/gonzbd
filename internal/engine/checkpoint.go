package engine

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/piwi3910/gonzo/internal/nzb"
	"github.com/piwi3910/gonzo/internal/storage"
)

// fileState is one output file of a running job.
type fileState struct {
	idx  int
	name string
	segs []*segState
	// date is when the file was posted, unix seconds, from the NZB's date
	// attribute; 0 when it has none. Server retention compares against it.
	date int64

	// size is the preallocated size from the yEnc headers, 0 until the first
	// part (or a validated checkpoint) tells it.
	size atomic.Int64
	// resumed means a validated checkpoint vouches for the existing file
	// contents, so opening must not truncate it.
	resumed bool
	// covered counts decoded bytes handed to the writer in this run; with
	// no resumed segments it must equal size, or the NZB lacks articles.
	covered atomic.Int64
	// absent is how many segment numbers the NZB skips for this file.
	absent int

	// PAR2 role of the file, from its name; blocks is the recovery block count
	// of a volume and bytes the NZB-declared size of all its segments.
	kind   fileKind
	blocks int
	bytes  int64
	// partSize is the decoded size of a non-final part, 0 until one is seen.
	partSize atomic.Int64

	// writes counts the writes the writers started on the file. An fsync that
	// saw it unchanged from before to after covers every byte written so far
	// (see durable).
	writes atomic.Uint64
	// wdone counts the writes that have returned. writes == wdone means no
	// write is in flight.
	wdone atomic.Uint64

	mu sync.Mutex
	f  *os.File
	w  io.WriterAt

	// claims are the byte ranges that segments of this file write: a segment
	// claims the range its =ypart header names before it writes, so an article
	// with a damaged header cannot write over another segment's data.
	cmu    sync.Mutex
	claims []claim

	// spans are the byte ranges known to be written and verified, sorted and
	// merged; irregular is set when a part did not lie where the others'
	// size puts it, so the size alone no longer says where a part is (see
	// boost.go). Guarded by jobRun.mu.
	spans     []span
	irregular bool
	geomPart  int64 // the decoded size of a non-final part, 0 until one is seen

	// Guarded by jobRun.mu.
	bitmap []byte
	// committed is the part of bitmap a checkpoint may record: the segments
	// whose bytes have been written for FsyncLag (or all of them without it).
	committed []byte
	ckptDirty bool
	nDone     int // segments written; OnFileComplete fires when it reaches len(segs)
}

func newFileState(idx int, name string, f nzb.File) *fileState {
	return &fileState{
		idx: idx, name: name, date: f.Date,
		bitmap: make([]byte, (len(f.Segments)+7)/8), committed: make([]byte, (len(f.Segments)+7)/8),
	}
}

// open creates (or reopens) the file at its final size. The first call fixes
// the size; later calls with a different size report corruption.
func (fs *fileState) open(dir string, size int64, wrap func(io.WriterAt) io.WriterAt) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	if size <= 0 {
		return fmt.Errorf("file %s: invalid size %d", fs.name, size)
	}
	if known := fs.size.Load(); known != 0 && known != size {
		return fmt.Errorf("file %s: article declares size %d, expected %d", fs.name, size, known)
	}
	if fs.f != nil {
		return nil
	}
	flags := os.O_RDWR | os.O_CREATE
	if !fs.resumed {
		flags |= os.O_TRUNC // stale bytes must not fill the gaps of missing segments
	}
	f, err := os.OpenFile(filepath.Join(dir, fs.name), flags, 0o644) //nolint:gosec // name is a sanitised base name; downloads are meant to be readable
	if err != nil {
		return err
	}
	if st, err := f.Stat(); err != nil || st.Size() != size {
		if err == nil {
			err = f.Truncate(size)
		}
		if err != nil {
			_ = f.Close()
			return err
		}
	}
	fs.f = f
	fs.w = f
	if wrap != nil {
		fs.w = wrap(f)
	}
	fs.size.Store(size)
	return nil
}

func (fs *fileState) sync(fn func(*os.File) error, dur *storage.DurableSet) error {
	fs.mu.Lock()
	f := fs.f
	fs.mu.Unlock()
	if f == nil {
		return nil
	}
	obs := fs.observe(dur)
	var err error
	if fn != nil {
		err = fn(f)
	} else {
		err = f.Sync()
	}
	if err == nil {
		fs.durable(dur, obs)
	}
	return err
}

// fsyncObs is what a file looked like before an fsync that is meant to cover it.
type fsyncObs struct {
	writes uint64
	o      storage.Observation
}

// observe is taken before the fsync of the file...
func (fs *fileState) observe(dur *storage.DurableSet) fsyncObs {
	if dur == nil {
		return fsyncObs{}
	}
	fs.mu.Lock()
	f := fs.f
	fs.mu.Unlock()
	// The engine proves what the margin otherwise stands in for. Read the
	// finished count first and the started count second: when they are equal,
	// no write was in flight at the second read, and durable then requires that
	// none began before the fsync ended. A write in flight keeps the margin.
	done := fs.wdone.Load()
	started := fs.writes.Load()
	if started == done {
		return fsyncObs{writes: started, o: dur.ObserveOwned(f)}
	}
	return fsyncObs{writes: started, o: dur.Observe(f)}
}

// durable records the file as durable once the fsync succeeded, if no write
// began on it meanwhile and its size and times did not move: then publishing
// it need not fsync it again (storage.DurableSet).
func (fs *fileState) durable(dur *storage.DurableSet, obs fsyncObs) {
	if dur == nil || fs.writes.Load() != obs.writes {
		return
	}
	fs.mu.Lock()
	f := fs.f
	fs.mu.Unlock()
	dur.Commit(f, obs.o)
}

// closeFile closes the file, creating an empty one if no part ever arrived
// (so the file is present in the output, empty, and the job fails visibly).
func (fs *fileState) closeFile(dir string) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	if fs.f == nil {
		f, err := os.OpenFile(filepath.Join(dir, fs.name), os.O_RDWR|os.O_CREATE, 0o644) //nolint:gosec // see open
		if err != nil {
			return err
		}
		fs.f = f
	}
	err := fs.f.Close()
	fs.f, fs.w = nil, nil
	return err
}

func bitSet(b []byte, i int) bool { return b[i>>3]&(1<<(i&7)) != 0 }
func setBit(b []byte, i int)      { b[i>>3] |= 1 << (i & 7) }

func popcount(b []byte) int {
	n := 0
	for _, x := range b {
		for ; x != 0; x &= x - 1 {
			n++
		}
	}
	return n
}

type ckptRow struct {
	idx      int
	name     string
	size     int64
	total    int
	bitmap   []byte
	partSize int64
	validate *fileState
}

// loadCheckpoints marks segments done from checkpoints that still describe
// the files on disk.
//
// Validation rule, per file: the checkpoint row must match the NZB (same
// file name at that index, same segment count, bitmap of the right length),
// the file must exist in the job's directory and its size must equal the
// size recorded at checkpoint time. Anything else (missing, truncated,
// extended, renamed) discards the row and the file is downloaded again from
// scratch. Modification time is deliberately not compared: the engine keeps
// writing after a checkpoint, so a valid file is normally newer than its row.
// Durability instead comes from ordering: the engine fsyncs a file before it
// commits a bitmap that covers its writes, so a checkpointed segment is on
// disk. Content is not re-hashed; a file altered in place without changing
// its size is out of scope.
func (r *jobRun) loadCheckpoints(ctx context.Context) error {
	rows, err := r.e.o.Store.Read().QueryContext(ctx,
		`SELECT idx, name, size, total_segments, bitmap, part_size FROM download_files WHERE job_id = ?`, r.j.ID)
	if err != nil {
		return fmt.Errorf("load checkpoints: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var stale []int
	for rows.Next() {
		var c ckptRow
		if err := rows.Scan(&c.idx, &c.name, &c.size, &c.total, &c.bitmap, &c.partSize); err != nil {
			return fmt.Errorf("load checkpoints: %w", err)
		}
		if reason := r.validate(c); reason != "" {
			r.e.log.Warn("engine: discarding checkpoint", "job", r.j.ID, "file", c.name, "reason", reason)
			stale = append(stale, c.idx)
			continue
		}
		fs := r.files[c.idx]
		fs.size.Store(c.size)
		fs.resumed = true
		copy(fs.bitmap, c.bitmap)
		copy(fs.committed, c.bitmap)
		if c.partSize > 0 && fs.absent == 0 {
			fs.geomPart = c.partSize
		}
		for i, s := range fs.segs {
			if bitSet(fs.bitmap, i) {
				r.setPhase(s, phDone)
				r.bytesDone += s.seg.Bytes
				fs.nDone++
				r.noteResumed(fs, s)
			}
		}
		if fs.nDone == len(fs.segs) {
			// Completed before the restart: report it now so direct unpack
			// sees it like any other finished file.
			r.fileComplete(fs)
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("load checkpoints: %w", err)
	}
	_ = rows.Close()
	for _, idx := range stale {
		if err := r.e.deleteCheckpointRow(ctx, r.j.ID, idx); err != nil {
			return err
		}
	}
	return nil
}

func (r *jobRun) validate(c ckptRow) string {
	if c.idx < 0 || c.idx >= len(r.files) {
		return "file index not in NZB"
	}
	fs := r.files[c.idx]
	switch {
	case fs.name != c.name:
		return "file name differs from NZB"
	case c.total != len(fs.segs):
		return "segment count differs from NZB"
	case len(c.bitmap) != len(fs.bitmap):
		return "bitmap length mismatch"
	case c.size <= 0:
		return "no recorded size"
	}
	st, err := os.Stat(filepath.Join(r.dir, fs.name))
	switch {
	case errors.Is(err, os.ErrNotExist):
		return "file missing"
	case err != nil:
		return "stat: " + err.Error()
	case !st.Mode().IsRegular():
		return "not a regular file"
	case st.Size() != c.size:
		return fmt.Sprintf("size %d differs from checkpointed %d", st.Size(), c.size)
	}
	return ""
}

// flush writes the bitmaps of files that changed since the last flush. The
// bitmaps are copied first and the files fsynced afterwards, so every
// segment a committed bitmap names is already durable.
func (r *jobRun) flush(ctx context.Context, final bool) error {
	if h := r.e.beforeFlush; h != nil {
		h()
	}
	r.flushMu.Lock()
	defer r.flushMu.Unlock()
	r.countUsage()
	r.mu.Lock()
	before := r.dirtyBytes
	r.commitLagged(final)
	// The bytes this flush takes over are not durable until its fsyncs return:
	// they keep counting against the dirty bound meanwhile.
	moved := before - r.dirtyBytes
	r.syncingBytes += moved
	defer func() {
		r.mu.Lock()
		r.syncingBytes -= moved
		close(r.drained)
		r.drained = make(chan struct{})
		r.mu.Unlock()
	}()
	var rows []ckptRow
	for _, fs := range r.files {
		if !fs.ckptDirty {
			continue
		}
		fs.ckptDirty = false
		rows = append(rows, ckptRow{
			idx: fs.idx, name: fs.name, size: fs.size.Load(), total: len(fs.segs),
			bitmap: append([]byte(nil), fs.committed...), partSize: fs.checkpointPartSize(), validate: fs,
		})
	}
	r.unflushed = 0
	r.unflushedBytes = 0
	close(r.drained)
	r.drained = make(chan struct{})
	r.mu.Unlock()
	srv := r.pendingServers()
	if len(rows) == 0 && len(srv) == 0 {
		return nil
	}
	tc := r.e.st.start()
	err := r.writeCheckpoints(ctx, rows, srv)
	if !r.e.st.off {
		r.e.st.checkpointDur.Observe(time.Since(tc))
	}
	if err != nil {
		r.mu.Lock()
		for _, c := range rows {
			c.validate.ckptDirty = true
		}
		r.mu.Unlock()
		return err
	}
	markServersSaved(srv)
	if len(rows) > 0 {
		r.e.ckptWrites.Add(1)
	}
	return nil
}

// writeCheckpoints makes the files of rows durable, then commits their
// bitmaps together with the server totals in one transaction: one WAL commit
// per flush, not one for each.
func (r *jobRun) writeCheckpoints(ctx context.Context, rows []ckptRow, srv []srvRow) error {
	if len(rows) > 0 {
		if err := r.syncRows(rows); err != nil {
			return err
		}
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	// A checkpoint commits without waiting for the WAL, the final one too: the
	// files are already durable and the bitmap is only a hint. The next commit
	// that is not lazy syncs the log behind it: the one that records the
	// destination before the output is published, or the move into post
	// processing. A power failure before that costs the segments that bitmap
	// recorded, which a restart downloads again.
	return r.e.o.Store.TxLazy(ctx, func(tx *sql.Tx) error {
		if err := r.writeServers(ctx, tx, srv, now); err != nil {
			return err
		}
		for _, c := range rows {
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO download_files(job_id, idx, name, size, total_segments, bitmap, part_size, updated_at)
				 VALUES (?, ?, ?, ?, ?, ?, ?, ?)
				 ON CONFLICT(job_id, idx) DO UPDATE SET
				   name = excluded.name, size = excluded.size, total_segments = excluded.total_segments,
				   bitmap = excluded.bitmap, part_size = excluded.part_size, updated_at = excluded.updated_at`,
				r.j.ID, c.idx, c.name, c.size, c.total, c.bitmap, c.partSize, now); err != nil {
				return err
			}
		}
		return nil
	})
}

// syncFanout bounds the fsyncs of one checkpoint that are in flight together.
const syncFanout = 16

// syncfsMinFiles is the number of files in one checkpoint from which a single
// syncfs replaces the fsync of each file. Below it every fsync goes out in the
// first wave of syncFanout and costs about one commit; above it the files need
// several waves (a job of two thousand small files needs 125 of them), while
// syncfs commits them all at once.
const syncfsMinFiles = syncFanout

// syncRows makes the files of rows durable. They go out together, not one
// after the other: on a file system whose fsync is a log commit (ZFS without a
// separate log device, a network share) a thousand files fsynced in turn cost
// a thousand commits, while fsyncs in flight together share them. A checkpoint
// of many files takes one syncfs of their file system instead, and falls back
// to the fsyncs when that fails (an old kernel, a file system without it, a
// write error of another file on the same file system). Every file is durable
// when it returns, which is what a committed bitmap relies on.
func (r *jobRun) syncRows(rows []ckptRow) error {
	if len(rows) >= syncfsMinFiles && r.e.o.SyncFile == nil {
		dur := r.e.o.Publish.Durable
		obs := make([]fsyncObs, len(rows))
		for i, c := range rows {
			obs[i] = c.validate.observe(dur)
		}
		if r.syncWholeFS(rows) {
			for i, c := range rows {
				c.validate.durable(dur, obs[i])
			}
			r.e.syncfsCalls.Add(1)
			return nil
		}
	}
	return r.syncEach(rows)
}

// syncWholeFS syncs the file system of the first open file of rows.
func (r *jobRun) syncWholeFS(rows []ckptRow) bool {
	for _, c := range rows {
		fs := c.validate
		fs.mu.Lock()
		f := fs.f
		fs.mu.Unlock()
		if f != nil {
			return syncFilesystem(f) == nil
		}
	}
	return false
}

func (r *jobRun) syncEach(rows []ckptRow) error {
	if len(rows) == 1 {
		c := rows[0]
		if err := c.validate.sync(r.e.o.SyncFile, r.e.o.Publish.Durable); err != nil {
			return fmt.Errorf("sync %s: %w", c.name, err)
		}
		return nil
	}
	var (
		wg    sync.WaitGroup
		mu    sync.Mutex
		first error
		next  atomic.Int64
	)
	for range min(syncFanout, len(rows)) {
		wg.Go(func() {
			for {
				i := int(next.Add(1)) - 1
				if i >= len(rows) {
					return
				}
				mu.Lock()
				stop := first != nil
				mu.Unlock()
				if stop {
					return
				}
				if err := rows[i].validate.sync(r.e.o.SyncFile, r.e.o.Publish.Durable); err != nil {
					mu.Lock()
					if first == nil {
						first = fmt.Errorf("sync %s: %w", rows[i].name, err)
					}
					mu.Unlock()
				}
			}
		})
	}
	wg.Wait()
	return first
}

// countUsage tells the engine's owner usage (the download quota) what this run
// decoded since the last time. It reads one atomic counter and calls out once
// per checkpoint, never per article. flushMu is held.
func (r *jobRun) countUsage() {
	if r.e.o.OwnerUsage == nil {
		return
	}
	d := r.decoded.Load()
	if n := d - r.counted; n > 0 {
		r.counted = d
		r.e.o.OwnerUsage(r.j.OwnerID, n)
	}
}

// checkpointLoop flushes every CheckpointInterval and as soon as
// CheckpointBatch segments completed since the last flush.
func (r *jobRun) checkpointLoop(ctx context.Context) {
	t := time.NewTicker(r.e.o.CheckpointInterval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		case <-r.ckptKick:
		}
		if err := r.flush(ctx, false); err != nil && ctx.Err() == nil {
			r.e.log.Warn("engine: checkpoint failed", "job", r.j.ID, "err", err)
		}
	}
}

// deleteCheckpoints drops the rows of a published job. The commit is lazy: the
// completion that follows is not, and a row that survives a power failure
// before it is removed again by startup reconciliation (cleanPublished).
func (e *Engine) deleteCheckpoints(ctx context.Context, jobID string) error {
	if e.o.Torrent != nil {
		// A torrent job's verified pieces are a file in the state directory (GONZBD-228).
		if err := e.o.Torrent.Forget(jobID); err != nil {
			e.log.Warn("engine: removing the torrent state", "job", jobID, "err", err)
		}
	}
	return e.o.Store.TxLazy(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM download_files WHERE job_id = ?`, jobID); err != nil {
			return err
		}
		// An http job keeps its chunk bitmap in job_http (GONZBD-224).
		_, err := tx.ExecContext(ctx,
			`UPDATE job_http SET filename = '', size = 0, etag = '', last_modified = '', ranges = 0, chunk_size = 0, done = x'', mirror_state = '' WHERE job_id = ?`, jobID)
		return err
	})
}

func (e *Engine) deleteCheckpointRow(ctx context.Context, jobID string, idx int) error {
	return e.o.Store.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `DELETE FROM download_files WHERE job_id = ? AND idx = ?`, jobID, idx)
		return err
	})
}

// lag is how long a finished segment waits before a checkpoint may record it:
// its bytes get that long to reach the disk through the file system's own
// write-back, so the fsync that must precede the record finds little left to
// force out. It is zero when the lag is off.
func (r *jobRun) lag() time.Duration { return max(r.e.o.FsyncLag, 0) }

// commitLagged moves the segments whose lag is over, or all of them in the
// final flush, into the committed bitmaps; so does a backlog beyond
// FsyncLagBytes, oldest first. Their files are fsynced before the bitmaps are
// written, as for any checkpoint (r.mu held).
func (r *jobRun) commitLagged(final bool) {
	lag, now := r.lag(), time.Now()
	for r.lagHead < len(r.lagQ) {
		s := r.lagQ[r.lagHead]
		if !final && now.Sub(s.doneAt) < lag && r.dirtyBytes <= r.e.o.FsyncLagBytes {
			break
		}
		setBit(s.file.committed, s.idx)
		s.file.ckptDirty = true
		r.dirtyBytes -= s.lagN
		r.lagQ[r.lagHead] = nil
		r.lagHead++
	}
	if r.lagHead > 1024 && r.lagHead*2 > len(r.lagQ) {
		r.lagQ = append(r.lagQ[:0], r.lagQ[r.lagHead:]...)
		r.lagHead = 0
	}
}
