package torrentdl

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/anacrolix/torrent"
	"github.com/anacrolix/torrent/types"

	"github.com/piwi3910/gonzo/internal/job"
)

// Seeding (GONZBD-229, GONZBD-ADR-19). A finished torrent keeps uploading from the files it
// downloaded, which stay in the job's own folder: post-processing and the publish work on links or
// copies of them, so the files keep matching the torrent's hashes. Seed adds the torrent to the
// client again (the one the download dropped before the files were published), trusts the state of
// the verified pieces the download left in the state directory when the files are still as they were,
// hashes the pieces again when it is missing, and uploads until its caller says to stop.

// SeedRequest is one run of seeding for a job.
type SeedRequest struct {
	JobID string
	// Dir is the job's folder, where the downloaded files are.
	Dir string
	// Uploaded is the bytes uploaded before this run (from the record of the job); SeedStats counts
	// from it, so the ratio survives a restart.
	Uploaded int64
	// Limits returns the limits that apply; only the upload side counts while seeding.
	Limits func() Limits
	// Interval is how often Tick is called (default 5s).
	Interval time.Duration
	// Tick receives the state; it returns true to stop seeding.
	Tick func(SeedStats) bool
}

// SeedStats is the state of a torrent that seeds.
type SeedStats struct {
	// Uploaded is the payload bytes uploaded in total, the bytes before this run included.
	Uploaded int64
	// Size is the bytes of the selected files.
	Size  int64
	Peers int // peers connected
	// Checking is true while the pieces are still being verified against the files on disk.
	Checking bool
}

// SeedResult is how seeding ended.
type SeedResult struct {
	// Uploaded is the payload bytes uploaded in total.
	Uploaded int64
}

// selectedSize returns the bytes of the selected files and checks each one is on disk at its size.
func selectedSize(dir string, src job.TorrentSource) (int64, error) {
	var total int64
	for _, f := range src.Files {
		if src.Selected != nil && !slices.Contains(src.Selected, f.Index) {
			continue
		}
		rel := f.Path
		if !filepath.IsLocal(filepath.FromSlash(rel)) {
			return 0, fail("the torrent cannot be used: %q is not a path below the job's folder", rel)
		}
		fi, err := os.Lstat(filepath.Join(dir, filepath.FromSlash(rel)))
		if err != nil || !fi.Mode().IsRegular() || fi.Size() != f.Size {
			return 0, fail("%q is not on disk at its size of %d bytes: the files to seed are gone", rel, f.Size)
		}
		total += f.Size
	}
	return total, nil
}

// Seed uploads the files of a finished torrent job until req.Tick returns true (the result's error is
// nil), ctx ends (the context's error) or the files are gone (a *FailError). Whatever the way it ends,
// the result carries what was uploaded in total. The state of the verified pieces stays in the state
// directory; Forget removes it once the job is done with.
//
// Seeding follows the network path like a download does (GONZBD-230): when the kill switch closes the
// client, or the settings change and the client is made again, the torrent stops uploading with it, and
// Seed waits for the path and continues in the next client by itself. Nothing uploads over another route.
func (d *Downloader) Seed(ctx context.Context, req SeedRequest) (SeedResult, error) {
	total := SeedResult{Uploaded: req.Uploaded}
	for {
		r := req
		r.Uploaded = total.Uploaded
		res, err := d.seedOnce(ctx, r)
		total = res
		var pe *pathError
		if !errors.As(err, &pe) {
			return total, err
		}
		if pe.down {
			if err := d.hold(ctx, nil, &Progress{}, pe.reason, req.Interval); err != nil {
				return total, err
			}
		}
	}
}

func (d *Downloader) seedOnce(ctx context.Context, req SeedRequest) (res SeedResult, _ error) {
	res = SeedResult{Uploaded: req.Uploaded}
	src, err := d.o.Jobs.TorrentSource(ctx, req.JobID)
	if err != nil {
		return res, err
	}
	if len(src.Torrent) == 0 {
		return res, fail("the torrent's metadata was never recorded, so it cannot seed")
	}
	spec, _, _, err := d.spec(src)
	if err != nil {
		return res, err
	}
	if src.Trackers != nil {
		spec.Trackers = src.Trackers
	}
	size, err := selectedSize(req.Dir, src)
	if err != nil {
		return res, err
	}
	comp := newCompletion()
	comp.load(d.statePath(req.JobID))
	js := newJobStorage(req.Dir, comp, d.o.Limits)
	spec.Storage = js

	sess, err := d.acquire(ctx)
	if err != nil {
		return res, err
	}
	defer d.release(sess)
	t, added, err := sess.cl.AddTorrentSpec(spec)
	if err != nil {
		return res, fail("cannot add the torrent: %s", err)
	}
	if !added {
		return res, fail("this torrent is already in the client for another job")
	}
	lt := d.register(req.JobID, t, sess, src.UpLimit, src.MaxPeers)
	defer func() { d.unregister(lt); d.ann.forget(t.InfoHash().HexString()); t.Drop() }()
	lt.applyUploadPause(d.uploadPaused()) // a seed that starts while uploads are paused never uploads
	select {
	case <-t.GotInfo():
	case err := <-js.failed:
		return res, fail("the torrent cannot be used: %s", err)
	case <-ctx.Done():
		return res, ctx.Err()
	case <-sess.dead:
		return res, sessionErr(sess)
	}
	// Seeding never fetches: pieces that fail the check stay missing.
	t.DisallowDataDownload()
	for _, f := range t.Files() {
		f.SetPriority(types.PiecePriorityNone)
	}

	every := req.Interval
	if every <= 0 {
		every = 5 * time.Second
	}
	var lastSent int64
	account := func() {
		st := t.Stats()
		u := st.BytesWrittenData.Int64()
		if u > lastSent {
			d.sent.Add(u - lastSent)
			lastSent = u
		}
		res.Uploaded = req.Uploaded + lastSent
	}
	defer account()
	lastTick := time.Time{}
	tk := time.NewTicker(tick)
	defer tk.Stop()
	for {
		var l Limits
		if req.Limits != nil {
			l = req.Limits()
		}
		lt.apply(l)
		lt.applyUploadPause(d.uploadPaused())
		d.applyClientLimits(l.ClientDown, l.ClientUp)
		account()
		if time.Since(lastTick) >= every {
			lastTick = time.Now()
			if req.Tick != nil && req.Tick(SeedStats{Uploaded: res.Uploaded, Size: size, Peers: t.Stats().ActivePeers, Checking: checking(t)}) {
				return res, nil
			}
		}
		select {
		case <-ctx.Done():
			return res, ctx.Err()
		case <-sess.dead:
			return res, sessionErr(sess)
		case err := <-js.failed:
			return res, fail("the torrent cannot be used: %s", err)
		case <-tk.C:
		}
	}
}

// checking reports whether any piece is still being verified against the files on disk.
func checking(t *torrent.Torrent) bool {
	for _, r := range t.PieceStateRuns() {
		if r.Checking {
			return true
		}
	}
	return false
}

// sessionErr is the error of a seed whose client was closed by the kill switch or a settings change.
func sessionErr(s *session) error {
	var pe *pathError
	if errors.As(s.why, &pe) {
		return pe
	}
	return &pathError{}
}
