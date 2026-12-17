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

	"github.com/piwi3910/gonzbd/internal/nzb"
	"github.com/piwi3910/gonzbd/internal/yenc"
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
	bitmap    []byte
	ckptDirty bool
	// durable is the bitmap of segments known to be on disk (a full-file
	// fsync finished after they were written); pend lists the segments done
	// since the last checkpoint, whose place and CRC the next one records.
	durable []byte
	pend    []segRec
	nDone   int // segments written; OnFileComplete fires when it reaches len(segs)
}

func newFileState(idx int, name string, f nzb.File) *fileState {
	return &fileState{
		idx: idx, name: name, date: f.Date,
		bitmap: make([]byte, (len(f.Segments)+7)/8),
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

func (fs *fileState) sync(fn func(*os.File) error) error {
	fs.mu.Lock()
	f := fs.f
	fs.mu.Unlock()
	if f == nil {
		return nil
	}
	if fn != nil {
		return fn(f)
	}
	return f.Sync()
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

// segRec is what a checkpoint records of a finished segment: where its
// decoded bytes lie in the file and their CRC32 (GONZBD-ADR-21).
type segRec struct {
	seg    int
	off, n int64
	crc    uint32
}

// unsynced reports whether the bitmap has a segment that is not known durable.
func unsynced(bitmap, durable []byte) bool {
	for i, b := range bitmap {
		var d byte
		if i < len(durable) {
			d = durable[i]
		}
		if b&^d != 0 {
			return true
		}
	}
	return false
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
	// durable is the stored durable bitmap on load; on a final checkpoint it
	// is the bitmap the file sync made durable.
	durable []byte
	segs    []segRec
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
//
// A checkpoint does not wait for the disk (GONZBD-ADR-21), so a committed
// segment may have stale or zero bytes after a crash. Every segment the row
// does not mark durable is read back and compared with the CRC32 recorded for
// it; one that is short, beyond the end of the file or fails the CRC is
// cleared from the bitmap and downloaded again. Segments a later full-file
// fsync made durable are not read.
func (r *jobRun) loadCheckpoints(ctx context.Context) error {
	rows, err := r.e.o.Store.Read().QueryContext(ctx,
		`SELECT idx, name, size, total_segments, bitmap, part_size, durable FROM download_files WHERE job_id = ?`, r.j.ID)
	if err != nil {
		return fmt.Errorf("load checkpoints: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var stale []int
	var ok []ckptRow
	for rows.Next() {
		var c ckptRow
		if err := rows.Scan(&c.idx, &c.name, &c.size, &c.total, &c.bitmap, &c.partSize, &c.durable); err != nil {
			return fmt.Errorf("load checkpoints: %w", err)
		}
		if reason := r.validate(c); reason != "" {
			r.e.log.Warn("engine: discarding checkpoint", "job", r.j.ID, "file", c.name, "reason", reason)
			stale = append(stale, c.idx)
			continue
		}
		ok = append(ok, c)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("load checkpoints: %w", err)
	}
	_ = rows.Close()
	for _, c := range ok {
		fs := r.files[c.idx]
		cleared, err := r.verifyResumed(ctx, &c)
		if err != nil {
			return err
		}
		fs.size.Store(c.size)
		fs.resumed = true
		copy(fs.bitmap, c.bitmap)
		if len(c.durable) == len(fs.bitmap) {
			fs.durable = append([]byte(nil), c.durable...)
			for i := range fs.durable {
				fs.durable[i] &= fs.bitmap[i]
			}
		}
		fs.ckptDirty = cleared > 0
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
	for _, idx := range stale {
		if err := r.e.deleteCheckpointRow(ctx, r.j.ID, idx); err != nil {
			return err
		}
	}
	return nil
}

// maxVerifySeg bounds the size of a segment read back for its CRC; a record
// larger than any article is distrusted instead.
const maxVerifySeg = 64 << 20

// verifyResumed reads back every segment of c that is committed but not known
// durable and clears from c.bitmap those whose bytes do not match the CRC32
// recorded for them. It returns how many it cleared.
func (r *jobRun) verifyResumed(ctx context.Context, c *ckptRow) (cleared int, err error) {
	if !unsynced(c.bitmap, c.durable) {
		return 0, nil
	}
	recs, err := r.e.o.Store.Read().QueryContext(ctx,
		`SELECT seg, off, len, crc FROM download_segments WHERE job_id = ? AND idx = ? ORDER BY seg`, r.j.ID, c.idx)
	if err != nil {
		return 0, fmt.Errorf("load segment checksums: %w", err)
	}
	defer func() { _ = recs.Close() }()
	have := map[int]segRec{}
	for recs.Next() {
		var g segRec
		var crc int64
		if err := recs.Scan(&g.seg, &g.off, &g.n, &crc); err != nil {
			return 0, fmt.Errorf("load segment checksums: %w", err)
		}
		g.crc = uint32(crc) //nolint:gosec // stored from a uint32
		have[g.seg] = g
	}
	if err := recs.Err(); err != nil {
		return 0, fmt.Errorf("load segment checksums: %w", err)
	}
	_ = recs.Close()
	f, err := os.Open(filepath.Join(r.dir, c.name))
	if err != nil {
		return 0, fmt.Errorf("verify %s: %w", c.name, err)
	}
	defer func() { _ = f.Close() }()
	var buf []byte
	var read int64
	for i := range r.files[c.idx].segs {
		durable := i/8 < len(c.durable) && bitSet(c.durable, i)
		if durable || !bitSet(c.bitmap, i) {
			continue
		}
		if err := ctx.Err(); err != nil {
			return cleared, err
		}
		g, known := have[i]
		good := known && g.off >= 0 && g.n > 0 && g.n <= maxVerifySeg && g.off+g.n <= c.size
		if good {
			if int64(cap(buf)) < g.n {
				buf = make([]byte, g.n)
			}
			b := buf[:g.n]
			n, rerr := f.ReadAt(b, g.off)
			good = int64(n) == g.n && (rerr == nil || errors.Is(rerr, io.EOF)) && yenc.CRC32(b) == g.crc
			read += int64(n)
		}
		if !good {
			c.bitmap[i>>3] &^= 1 << (i & 7)
			cleared++
		}
	}
	if cleared > 0 {
		r.e.log.Warn("engine: committed segments failed their checksum, downloading them again",
			"job", r.j.ID, "file", c.name, "segments", cleared)
		r.e.resumeCleared.Add(int64(cleared))
	}
	r.e.resumeReadBytes.Add(read)
	return cleared, nil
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

// flush writes the bitmaps of files that changed since the last flush, with
// the place and CRC32 of each segment finished since (GONZBD-ADR-21). A
// periodic flush does not wait for the disk. The final flush (final is set:
// the download ends or is paused) first fsyncs every file with segments not
// known durable, then records them as durable, so a restart reads back only
// what was written after the last full sync.
func (r *jobRun) flush(ctx context.Context, final bool) error {
	r.flushMu.Lock()
	defer r.flushMu.Unlock()
	r.countUsage()
	r.mu.Lock()
	var rows []ckptRow
	for _, fs := range r.files {
		needed := fs.ckptDirty || (final && unsynced(fs.bitmap, fs.durable))
		if !needed {
			continue
		}
		fs.ckptDirty = false
		rows = append(rows, ckptRow{
			idx: fs.idx, name: fs.name, size: fs.size.Load(), total: len(fs.segs),
			bitmap: append([]byte(nil), fs.bitmap...), partSize: fs.checkpointPartSize(), validate: fs,
			segs: fs.pend,
		})
		fs.pend = nil
	}
	r.unflushed = 0
	r.unflushedBytes = 0
	close(r.drained)
	r.drained = make(chan struct{})
	r.mu.Unlock()
	if err := r.persistServers(ctx); err != nil {
		r.e.log.Warn("engine: saving server totals failed", "job", r.j.ID, "err", err)
	}
	if len(rows) == 0 {
		return nil
	}
	tc := r.e.st.start()
	err := r.writeCheckpoints(ctx, rows, final)
	if !r.e.st.off {
		r.e.st.checkpointDur.Observe(time.Since(tc))
	}
	r.mu.Lock()
	for _, c := range rows {
		fs := c.validate
		if err != nil {
			fs.ckptDirty = true
			fs.pend = append(c.segs, fs.pend...)
		} else if final {
			fs.durable = c.bitmap
		}
	}
	r.mu.Unlock()
	if err != nil {
		return err
	}
	r.e.ckptWrites.Add(1)
	return nil
}

func (r *jobRun) writeCheckpoints(ctx context.Context, rows []ckptRow, final bool) error {
	if final {
		if err := r.syncRows(rows); err != nil {
			return err
		}
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	return r.e.o.Store.Tx(ctx, func(tx *sql.Tx) error {
		for _, c := range rows {
			// durable is the bitmap a final sync made durable; otherwise a
			// row keeps what it had, minus segments no longer in the bitmap.
			dur := []byte{}
			if final {
				dur = c.bitmap
			}
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO download_files(job_id, idx, name, size, total_segments, bitmap, part_size, updated_at, durable)
				 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
				 ON CONFLICT(job_id, idx) DO UPDATE SET
				   name = excluded.name, size = excluded.size, total_segments = excluded.total_segments,
				   bitmap = excluded.bitmap, part_size = excluded.part_size, updated_at = excluded.updated_at,
				   durable = CASE WHEN ? THEN excluded.durable ELSE download_files.durable END`,
				r.j.ID, c.idx, c.name, c.size, c.total, c.bitmap, c.partSize, now, dur, final); err != nil {
				return err
			}
			for _, g := range c.segs {
				if _, err := tx.ExecContext(ctx,
					`INSERT OR REPLACE INTO download_segments(job_id, idx, seg, off, len, crc) VALUES (?, ?, ?, ?, ?, ?)`,
					r.j.ID, c.idx, g.seg, g.off, g.n, int64(g.crc)); err != nil {
					return err
				}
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
	if len(rows) >= syncfsMinFiles && r.e.o.SyncFile == nil && r.syncWholeFS(rows) {
		r.e.syncfsCalls.Add(1)
		return nil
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
		if err := c.validate.sync(r.e.o.SyncFile); err != nil {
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
				if err := rows[i].validate.sync(r.e.o.SyncFile); err != nil {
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

func (e *Engine) deleteCheckpoints(ctx context.Context, jobID string) error {
	return e.o.Store.Tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM download_segments WHERE job_id = ?`, jobID); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `DELETE FROM download_files WHERE job_id = ?`, jobID)
		return err
	})
}

func (e *Engine) deleteCheckpointRow(ctx context.Context, jobID string, idx int) error {
	return e.o.Store.Tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM download_segments WHERE job_id = ? AND idx = ?`, jobID, idx); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `DELETE FROM download_files WHERE job_id = ? AND idx = ?`, jobID, idx)
		return err
	})
}
