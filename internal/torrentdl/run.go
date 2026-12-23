package torrentdl

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/anacrolix/torrent"
	"github.com/anacrolix/torrent/bencode"
	"github.com/anacrolix/torrent/metainfo"
	"github.com/anacrolix/torrent/types"
	"golang.org/x/time/rate"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/torrentmeta"
)

const tick = 250 * time.Millisecond

// run is the state of one Run.
type run struct {
	d         *Downloader
	sess      *session
	req       Request
	t         *torrent.Torrent
	js        *jobStorage
	comp      *completion
	statePath string
	src       job.TorrentSource

	sequential atomic.Bool

	// Known once the metadata is (set by setup, read by fileDone from the API goroutines).
	mu      sync.Mutex
	info    *metainfo.Info
	sum     torrentmeta.Summary
	sel     map[int]bool // selected file indexes
	wanted  []int64      // per piece: bytes of the selected files in it
	total   int64        // bytes of the selected files
	order   []int        // pieces of the selected files, ascending
	boosted map[int]bool // pieces the sequential mode raised

	pausedNow bool
	synced    map[int]int64 // per file index: verified bytes at the last fsync; -1 unknown
	lastRecv  int64
	lastSent  int64
	recvRun   int64
	usageSent int64
	limDown   *rate.Limiter
	limUp     *rate.Limiter
}

// sessionEnded is the error of a run whose client was closed by the kill switch or a change of the
// settings.
func (r *run) sessionEnded() error {
	var pe *pathError
	if errors.As(r.sess.why, &pe) {
		return pe
	}
	return &pathError{}
}

// progress sends the state to the caller. metadata is false while a magnet link waits.
func (r *run) progress(ctx context.Context, metadata bool) {
	if r.req.Progress == nil {
		return
	}
	p := Progress{Metadata: metadata}
	if metadata {
		p.FilesTotal = r.selected()
		r.mu.Lock()
		p.BytesTotal, p.Pieces = r.total, len(r.wanted)
		r.mu.Unlock()
		p.BytesDone, p.FilesDone = r.done()
		p.Verified = r.comp.verified()
	}
	st := r.t.Stats()
	p.Run, p.Peers, p.Seeds = r.recvRun, st.ActivePeers, st.ConnectedSeeders
	r.req.Progress(p)
}

// done returns the verified bytes of the selected files, and how many of those files are complete.
func (r *run) done() (bytes int64, files int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.info == nil {
		return 0, 0
	}
	pl := r.info.PieceLength
	r.comp.mu.Lock()
	state := r.comp.state
	for p, w := range r.wanted {
		if w > 0 && p < len(state) && state[p].Ok && state[p].Value {
			bytes += w
		}
	}
	r.comp.mu.Unlock()
	off := int64(0)
	for i, f := range r.info.UpvertedFiles() {
		if r.sel[i] && r.fileBytes(i, off, f.Length, pl) >= f.Length {
			files++
		}
		off += f.Length
	}
	return bytes, files
}

// selected is how many files are selected.
func (r *run) selected() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	n := 0
	for _, on := range r.sel {
		if on {
			n++
		}
	}
	return n
}

// fileBytes is the number of bytes of file i (at offset off, length n) that lie in verified pieces.
// The caller holds r.mu.
func (r *run) fileBytes(_ int, off, n, pl int64) int64 {
	if n == 0 {
		return 0
	}
	r.comp.mu.Lock()
	defer r.comp.mu.Unlock()
	var got int64
	for p := int(off / pl); int64(p)*pl < off+n; p++ {
		if p >= len(r.comp.state) || !r.comp.state[p].Ok || !r.comp.state[p].Value {
			continue
		}
		lo, hi := max(int64(p)*pl, off), min(int64(p+1)*pl, off+n)
		got += hi - lo
	}
	return got
}

// fileDone is the verified bytes of every file by index.
func (r *run) fileDone() map[int]int64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.info == nil {
		return nil
	}
	out := map[int]int64{}
	off := int64(0)
	for i, f := range r.info.UpvertedFiles() {
		out[i] = r.fileBytes(i, off, f.Length, r.info.PieceLength)
		off += f.Length
	}
	return out
}

// do waits for the metadata, selects the files and downloads until every selected piece is verified.
func (r *run) do(ctx context.Context, haveMeta bool) (Result, error) {
	if !haveMeta {
		if err := r.waitMetadata(ctx); err != nil {
			return Result{}, err
		}
	}
	if err := r.setup(ctx); err != nil {
		return Result{}, err
	}
	res, err := r.download(ctx)
	if err != nil {
		return Result{}, err
	}
	return res, nil
}

func (r *run) waitMetadata(ctx context.Context) error {
	start := time.Now()
	timeout := time.NewTimer(r.d.o.MetadataTimeout)
	defer timeout.Stop()
	prog := time.NewTicker(r.interval())
	defer prog.Stop()
	for {
		select {
		case <-r.t.GotInfo():
			return nil
		case err := <-r.js.failed:
			return fail("the torrent cannot be used: %s", err)
		case <-timeout.C:
			st := r.t.Stats()
			return fail("no metadata arrived within %s: no tracker, peer or DHT node delivered the torrent's file list (peers seen: %d)",
				time.Since(start).Round(time.Second), st.TotalPeers)
		case <-ctx.Done():
			return ctx.Err()
		case <-r.sess.dead:
			return r.sessionEnded()
		case <-prog.C:
			r.progress(ctx, false)
		}
	}
}

func (r *run) interval() time.Duration {
	if r.req.ProgressInterval > 0 {
		return r.req.ProgressInterval
	}
	return 500 * time.Millisecond
}

// setup validates the metadata, records the file list, and tells the library which pieces to fetch.
func (r *run) setup(ctx context.Context) error {
	info := r.t.Info()
	ih := r.t.InfoHash()
	sum, err := torrentmeta.Check(info, ih, r.d.o.Limits)
	if err != nil {
		return fail("the torrent cannot be used: %s", err)
	}
	if err := checkSelection(r.src.Selected, &sum); err != nil {
		return err
	}
	if err := r.applyUnwanted(ctx, &sum); err != nil {
		return err
	}
	files := r.t.Files()
	sel := map[int]bool{}
	for _, f := range sum.Files {
		sel[f.Index] = r.src.Selected == nil
	}
	for _, i := range r.src.Selected {
		sel[i] = true
	}
	pl := info.PieceLength
	wanted := make([]int64, info.NumPieces())
	var total int64
	var order []int
	infos := info.UpvertedFiles()
	for i, fi := range infos {
		if !sel[i] || fi.Length == 0 {
			continue
		}
		total += fi.Length
		off := files[i].Offset()
		for p := int(off / pl); int64(p)*pl < off+fi.Length; p++ {
			lo, hi := max(int64(p)*pl, off), min(int64(p+1)*pl, off+fi.Length)
			if len(order) == 0 || order[len(order)-1] != p {
				order = append(order, p)
			}
			wanted[p] += hi - lo
		}
	}
	// Selection to the library: nothing is fetched unless a selected file needs it.
	for i, f := range files {
		switch {
		case sel[i]:
			f.Download()
		default:
			f.SetPriority(types.PiecePriorityNone)
		}
	}
	r.mu.Lock()
	r.info, r.sum, r.sel, r.wanted, r.total, r.order = info, sum, sel, wanted, total, order
	r.boosted = map[int]bool{}
	r.mu.Unlock()
	r.synced = map[int]int64{}

	var raw []byte
	if len(r.src.Torrent) == 0 {
		if raw, err = bencode.Marshal(r.t.Metainfo()); err != nil {
			return fail("cannot record the torrent's metadata: %s", err)
		}
	}
	list := make([]job.TorrentFileInfo, len(sum.Files))
	for i, f := range sum.Files {
		list[i] = job.TorrentFileInfo{Index: f.Index, Path: f.Path, Size: f.Size}
	}
	if err := r.d.o.Jobs.SetTorrentMeta(ctx, r.req.JobID, ih.HexString(), raw, list); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fail("cannot record the torrent's files: %s", err)
	}
	if err := r.d.o.Jobs.SetBytes(ctx, r.req.JobID, total); err != nil && ctx.Err() == nil {
		r.d.log.Warn("torrentdl: recording the size", "job", r.req.JobID, "err", err)
	}
	return nil
}

// applyUnwanted narrows a job that names no files to the files the unwanted-extension rules do not
// refuse, and records the choice, so a restart and the job's detail see the same files. A job that
// names its files is left as it is: the person who chose them has decided.
func (r *run) applyUnwanted(ctx context.Context, sum *torrentmeta.Summary) error {
	if r.src.Selected != nil || r.d.o.Unwanted == nil {
		return nil
	}
	test := r.d.o.Unwanted(ctx)
	if test == nil {
		return nil
	}
	sel, skipped := torrentmeta.Wanted(sum.Files, test)
	if len(skipped) == 0 {
		return nil
	}
	if len(sel) == 0 {
		return fail("every file of the torrent is unwanted by the file extension rules")
	}
	if err := r.d.o.Jobs.SetTorrentSelected(ctx, r.req.JobID, sel); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fail("cannot record the files chosen: %s", err)
	}
	r.src.Selected = sel
	r.d.log.Info("torrentdl: files left out by the unwanted-extension rules", "job", r.req.JobID, "files", len(skipped))
	return nil
}

// download runs the loop: limits, pause, sequential order, progress, checkpoints, and the end.
func (r *run) download(ctx context.Context) (Result, error) {
	every := r.interval()
	ckEvery := r.req.CheckpointInterval
	if ckEvery <= 0 {
		ckEvery = 5 * time.Second
	}
	r.limDown, r.limUp = rate.NewLimiter(rate.Inf, 1<<20), rate.NewLimiter(rate.Inf, 1<<20)
	r.t.SetRateLimiters(r.limDown, r.limUp)
	lastProgress, lastCk := time.Time{}, time.Now()
	tk := time.NewTicker(tick)
	defer tk.Stop()
	for {
		r.applyLimits()
		r.applyPause()
		r.applySequential()
		done, files := r.done()
		r.account()
		select {
		case err := <-r.js.failed:
			return Result{}, fail("the torrent cannot be used: %s", err)
		default:
		}
		if time.Since(lastProgress) >= every || done >= r.total {
			lastProgress = time.Now()
			p := Progress{BytesDone: done, BytesTotal: r.total, Run: r.recvRun, FilesDone: files, FilesTotal: r.selected(), Metadata: true,
				Verified: r.comp.verified(), Pieces: len(r.wanted)}
			st := r.t.Stats()
			p.Peers, p.Seeds = st.ActivePeers, st.ConnectedSeeders
			if r.req.Progress != nil {
				r.req.Progress(p)
			}
			r.reportUsage()
		}
		if done >= r.total {
			break
		}
		if time.Since(lastCk) >= ckEvery && r.comp.isDirty() {
			if err := r.checkpoint(); err != nil {
				r.d.log.Warn("torrentdl: checkpoint failed, will retry", "job", r.req.JobID, "err", err)
			}
			lastCk = time.Now()
		}
		select {
		case <-ctx.Done():
			// Persist what is verified so the next run continues from it.
			if err := r.checkpoint(); err != nil {
				r.d.log.Warn("torrentdl: final checkpoint failed", "job", r.req.JobID, "err", err)
			}
			r.reportUsage()
			return Result{}, ctx.Err()
		case <-r.sess.dead:
			// The client was closed under us (the path went down, or the settings changed): what is
			// verified is kept, and Run continues in a new client when the path allows.
			if err := r.checkpoint(); err != nil {
				r.d.log.Warn("torrentdl: checkpoint after the client closed failed", "job", r.req.JobID, "err", err)
			}
			r.reportUsage()
			return Result{}, r.sessionEnded()
		case <-tk.C:
		}
	}
	r.t.DisallowDataDownload()
	if err := r.checkpoint(); err != nil {
		return Result{}, fail("cannot make the downloaded files durable: %s", err)
	}
	r.reportUsage()
	r.t.Drop() // closes the files before they are looked at and moved
	if err := r.finish(); err != nil {
		return Result{}, err
	}
	if !r.req.KeepState {
		_ = removeRecord(r.statePath)
	}
	return Result{Size: r.total, Files: r.selected(), InfoHash: r.t.InfoHash().HexString()}, nil
}

// account adds the bytes received since the last call to the downloader's counter.
func (r *run) account() {
	st := r.t.Stats()
	n := st.BytesReadUsefulData.Int64()
	if n > r.lastRecv {
		r.d.bytes.Add(n - r.lastRecv)
		r.recvRun += n - r.lastRecv
	}
	r.lastRecv = n
	if u := st.BytesWrittenData.Int64(); u > r.lastSent {
		r.d.sent.Add(u - r.lastSent)
		r.lastSent = u
	}
}

func (r *run) reportUsage() {
	if r.req.Usage == nil {
		return
	}
	if n := r.recvRun - r.usageSent; n > 0 {
		r.usageSent = r.recvRun
		r.req.Usage(n)
	}
}

func (r *run) applyLimits() {
	var l Limits
	if r.req.Limits != nil {
		l = r.req.Limits()
	}
	setLimit(r.limDown, l.Down)
	setLimit(r.limUp, 0)
	r.d.applyClientLimits(l.ClientDown, l.ClientUp)
}

func (r *run) applyPause() {
	paused := r.req.Paused != nil && r.req.Paused()
	switch {
	case paused && !r.pausedNow:
		r.t.DisallowDataDownload()
	case !paused && r.pausedNow:
		r.t.AllowDataDownload()
	}
	r.pausedNow = paused
}

// applySequential raises the next pieces in order while the job downloads sequentially, and puts
// them back when it stops.
func (r *run) applySequential() {
	r.mu.Lock()
	defer r.mu.Unlock()
	var want []int
	if r.sequential.Load() {
		have := r.comp.verifiedPieces()
		want = sequentialPlan(r.order, func(p int) bool { return p < len(have) && have[p] }, window(r.info.PieceLength))
	}
	next := map[int]bool{}
	for i, p := range want {
		prio := types.PiecePriorityReadahead
		if i == 0 {
			prio = types.PiecePriorityNext
		}
		next[p] = true
		r.t.Piece(p).SetPriority(prio)
	}
	for p := range r.boosted {
		if !next[p] {
			r.t.Piece(p).SetPriority(types.PiecePriorityNone)
		}
	}
	r.boosted = next
}

// window is how many pieces ahead a sequential download works on: about 32 MiB, between 4 and 256.
func window(pieceLength int64) int {
	if pieceLength <= 0 {
		return 4
	}
	return int(min(max((32<<20)/pieceLength, 4), 256))
}

// sequentialPlan returns the first n pieces of order that are not verified, in order.
func sequentialPlan(order []int, verified func(int) bool, n int) []int {
	var out []int
	for _, p := range order {
		if verified(p) {
			continue
		}
		out = append(out, p)
		if len(out) == n {
			break
		}
	}
	return out
}

// checkpoint makes what is verified durable: the files that gained verified bytes are fsynced, then
// the state file is written (atomically). The order is the one of the other downloaders: bytes
// first, progress after.
func (r *run) checkpoint() error {
	r.mu.Lock()
	if r.info == nil {
		r.mu.Unlock()
		return nil
	}
	info := r.info
	r.mu.Unlock()
	infos := info.UpvertedFiles()
	var errs []error
	var off int64
	toSync := map[int]string{}
	cur := map[int]int64{}
	r.mu.Lock()
	for i := range infos {
		f := infos[i]
		if f.Length > 0 && !strings.ContainsRune(f.Attr, 'p') {
			got := r.fileBytes(i, off, f.Length, info.PieceLength)
			cur[i] = got
			if prev, ok := r.synced[i]; (!ok || prev != got) && got > 0 {
				if rel, err := torrentmeta.RelPath(info, &f); err == nil {
					toSync[i] = filepath.Join(r.req.Dir, filepath.FromSlash(rel))
				}
			}
		}
		off += f.Length
	}
	r.mu.Unlock()
	idx := make([]int, 0, len(toSync))
	for i := range toSync {
		idx = append(idx, i)
	}
	sort.Ints(idx)
	for _, i := range idx {
		if err := r.syncFile(toSync[i]); err != nil && !errors.Is(err, fs.ErrNotExist) {
			errs = append(errs, err)
		}
	}
	if len(errs) > 0 {
		r.comp.markDirty()
		return errors.Join(errs...)
	}
	if err := writeRecord(r.statePath, r.comp.snapshot(info.NumPieces())); err != nil {
		r.comp.markDirty()
		return err
	}
	r.mu.Lock()
	for _, i := range idx {
		r.synced[i] = cur[i]
	}
	r.mu.Unlock()
	return nil
}

func (r *run) syncFile(path string) error {
	if r.d.o.SyncFile != nil {
		return r.d.o.SyncFile(path)
	}
	f, err := os.Open(path) //nolint:gosec // a file below the job's folder, named by a checked path
	if err != nil {
		return err
	}
	err = f.Sync()
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

// finish checks every selected file is on disk at its size, makes the empty ones, and removes what
// belongs to files that were not selected (the library writes the part of a piece that lies in
// them).
func (r *run) finish() error {
	infos := r.info.UpvertedFiles()
	for i := range infos {
		f := infos[i]
		if strings.ContainsRune(f.Attr, 'p') {
			continue
		}
		rel, err := torrentmeta.RelPath(r.info, &f)
		if err != nil {
			return fail("the torrent cannot be used: %s", err)
		}
		p := filepath.Join(r.req.Dir, filepath.FromSlash(rel))
		if !r.sel[i] {
			_ = os.Remove(p)
			pruneEmpty(r.req.Dir, filepath.Dir(p))
			continue
		}
		if f.Length == 0 {
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil { //nolint:gosec // downloads are meant to be readable
				return fail("cannot create %q: %s", rel, err)
			}
			if h, err := os.OpenFile(p, os.O_CREATE|os.O_WRONLY, 0o644); err == nil { //nolint:gosec // downloads are meant to be readable
				_ = h.Close()
			}
		}
		fi, err := os.Lstat(p)
		if err != nil || !fi.Mode().IsRegular() || fi.Size() != f.Length {
			return fail("%q is not on disk at its size of %d bytes after the download", rel, f.Length)
		}
	}
	return nil
}

// pruneEmpty removes empty folders from dir up to, not including, root.
func pruneEmpty(root, dir string) {
	for dir != root && strings.HasPrefix(dir, root) {
		if os.Remove(dir) != nil {
			return
		}
		dir = filepath.Dir(dir)
	}
}
