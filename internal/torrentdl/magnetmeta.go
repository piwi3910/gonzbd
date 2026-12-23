package torrentdl

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sync"
	"sync/atomic"
	"time"

	"github.com/anacrolix/torrent"
	"github.com/anacrolix/torrent/bencode"
	"github.com/anacrolix/torrent/metainfo"
	"github.com/anacrolix/torrent/storage"

	"github.com/piwi3910/gonzbd/internal/torrentmeta"
)

// The file list of a magnet link before a job exists (GONZBD-250). A person who adds a magnet link and
// wants to choose its files needs the metadata first, and the metadata comes from the swarm, so this
// is network traffic like a download and keeps to the same rules: it takes the client's session (so
// the route, the bound interface or SOCKS5 proxy and the kill switch apply, and a path that is down
// refuses it with a *HeldError before anything is opened), it asks for the metadata only, and it lets
// the swarm go when the metadata is there, the time is up or the caller gives up. No piece is ever
// requested: the torrent has no wanted file, and the storage it is given refuses payload anyway. The
// metadata is kept in memory for a while, so the job that the user confirms does not fetch it again.

// ErrNoMetadata means no tracker, peer or DHT node delivered the file list in time.
var ErrNoMetadata = errors.New("no metadata arrived")

// ErrBusy means too many file lists are being fetched at once.
var ErrBusy = errors.New("too many magnet links are being looked up at once")

// HeldError says the file list cannot be fetched now because the configured network path (a VPN or a
// proxy) is down; nothing was sent.
type HeldError struct{ Reason string }

func (e *HeldError) Error() string { return "the torrent network path is down: " + e.Reason }

// Preview is a magnet link's metadata.
type Preview struct {
	Summary torrentmeta.Summary
	// Torrent is the metainfo (a .torrent file's content, with the magnet link's trackers): a job made
	// from it does not wait for the swarm.
	Torrent []byte
}

const (
	metaTTL      = 15 * time.Minute
	metaKeep     = 32
	metaParallel = 4
)

type metaEntry struct {
	pv Preview
	at time.Time
}

type metaFlight struct {
	done chan struct{}
	pv   Preview
	err  error
}

// metaCache is the fetched metadata by info hash, and the lookups that are running.
type metaCache struct {
	mu      sync.Mutex
	entries map[string]metaEntry
	flights map[string]*metaFlight
	sem     chan struct{}
}

func (c *metaCache) init() {
	c.entries, c.flights, c.sem = map[string]metaEntry{}, map[string]*metaFlight{}, make(chan struct{}, metaParallel)
}

func (c *metaCache) get(ih string) (Preview, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[ih]
	if !ok || time.Since(e.at) > metaTTL {
		delete(c.entries, ih)
		return Preview{}, false
	}
	return e.pv, true
}

func (c *metaCache) put(ih string, pv Preview) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for k, e := range c.entries {
		if time.Since(e.at) > metaTTL {
			delete(c.entries, k)
		}
	}
	for len(c.entries) >= metaKeep {
		// The first entry is the start: a clock too coarse to tell two entries apart must still evict one.
		oldest, at, first := "", time.Time{}, true
		for k, e := range c.entries {
			if first || e.at.Before(at) {
				oldest, at, first = k, e.at, false
			}
		}
		delete(c.entries, oldest)
	}
	c.entries[ih] = metaEntry{pv: pv, at: time.Now()}
}

// CachedMetadata returns the metainfo fetched for the info hash (lower-case hex) by Metadata, if it is
// still kept. A job made from a magnet link takes it instead of fetching the metadata again.
func (d *Downloader) CachedMetadata(infoHash string) ([]byte, bool) {
	pv, ok := d.meta.get(infoHash)
	return pv.Torrent, ok
}

// Metadata fetches the metadata of a magnet link: the file list, without downloading any of the files.
// It returns a *HeldError while the network path is down, ErrNoMetadata after the metadata timeout
// and the context's error when ctx ends first. The client runs only for as long as this takes (or as
// long as a torrent job keeps it).
func (d *Downloader) Metadata(ctx context.Context, magnet string) (Preview, error) {
	spec, err := torrent.TorrentSpecFromMagnetUri(magnet)
	if err != nil {
		return Preview{}, fmt.Errorf("the magnet link cannot be used: %w", err)
	}
	ih := spec.InfoHash.HexString()
	for {
		if pv, ok := d.meta.get(ih); ok {
			return pv, nil
		}
		d.meta.mu.Lock()
		f, running := d.meta.flights[ih]
		if !running {
			f = &metaFlight{done: make(chan struct{})}
			d.meta.flights[ih] = f
		}
		d.meta.mu.Unlock()
		if running { // somebody asks for the same list: wait for that lookup
			select {
			case <-f.done:
			case <-ctx.Done():
				return Preview{}, ctx.Err()
			}
			if f.err == nil {
				return f.pv, nil
			}
			if errors.Is(f.err, context.Canceled) && ctx.Err() == nil {
				continue // the first asker gave up, this one did not
			}
			return Preview{}, f.err
		}
		f.pv, f.err = d.fetchMetadata(ctx, spec)
		d.meta.mu.Lock()
		delete(d.meta.flights, ih)
		d.meta.mu.Unlock()
		if f.err == nil {
			d.meta.put(ih, f.pv)
		}
		close(f.done)
		return f.pv, f.err
	}
}

func (d *Downloader) fetchMetadata(ctx context.Context, spec *torrent.TorrentSpec) (Preview, error) {
	select {
	case d.meta.sem <- struct{}{}:
		defer func() { <-d.meta.sem }()
	default:
		return Preview{}, ErrBusy
	}
	sess, err := d.acquire(ctx)
	if err != nil {
		var pe *pathError
		if errors.As(err, &pe) && pe.down {
			return Preview{}, &HeldError{Reason: pe.reason}
		}
		return Preview{}, err
	}
	defer d.release(sess)

	spec.Webseeds, spec.Sources = nil, nil
	st := &previewStorage{lim: d.o.Limits, failed: make(chan error, 1)}
	spec.Storage = st
	t, added, err := sess.cl.AddTorrentSpec(spec)
	if err != nil {
		return Preview{}, fmt.Errorf("cannot add the torrent: %w", err)
	}
	if added {
		defer t.Drop()
	}
	timeout := time.NewTimer(d.o.MetadataTimeout)
	defer timeout.Stop()
	select {
	case <-t.GotInfo():
	case err := <-st.failed:
		return Preview{}, fmt.Errorf("the torrent cannot be used: %w", err)
	case <-timeout.C:
		return Preview{}, fmt.Errorf("%w within %s: no tracker, peer or DHT node delivered the torrent's file list",
			ErrNoMetadata, d.o.MetadataTimeout.Round(time.Second))
	case <-ctx.Done():
		return Preview{}, ctx.Err()
	case <-sess.dead:
		var pe *pathError
		if errors.As(sess.why, &pe) && pe.down {
			return Preview{}, &HeldError{Reason: pe.reason}
		}
		return Preview{}, errors.New("the torrent network settings changed: try again")
	}
	sum, err := torrentmeta.Check(t.Info(), t.InfoHash(), d.o.Limits)
	if err != nil {
		return Preview{}, fmt.Errorf("the torrent cannot be used: %w", err)
	}
	raw, err := bencode.Marshal(t.Metainfo())
	if err != nil {
		return Preview{}, fmt.Errorf("cannot keep the torrent's metadata: %w", err)
	}
	return Preview{Summary: sum, Torrent: raw}, nil
}

// previewStorage is the storage of a lookup: it checks the metadata like a job's storage does, and
// refuses every byte of payload, so a lookup can neither write a file nor claim a piece.
type previewStorage struct {
	lim    torrentmeta.Limits
	failed chan error
	writes atomic.Int64
}

func (s *previewStorage) OpenTorrent(_ context.Context, info *metainfo.Info, ih metainfo.Hash) (storage.TorrentImpl, error) {
	if _, err := torrentmeta.Check(info, ih, s.lim); err != nil {
		select {
		case s.failed <- err:
		default:
		}
		return storage.TorrentImpl{}, err
	}
	return storage.TorrentImpl{
		Piece:        func(metainfo.Piece) storage.PieceImpl { return refusedPiece{s} },
		Close:        func() error { return nil },
		CloseWriters: func() error { return nil },
	}, nil
}

type refusedPiece struct{ s *previewStorage }

func (refusedPiece) ReadAt([]byte, int64) (int, error) { return 0, io.EOF }
func (p refusedPiece) WriteAt([]byte, int64) (int, error) {
	p.s.writes.Add(1)
	return 0, errors.New("a lookup of the file list stores no data")
}
func (refusedPiece) MarkComplete() error    { return nil }
func (refusedPiece) MarkNotComplete() error { return nil }
func (refusedPiece) Completion() storage.Completion {
	return storage.Completion{Ok: true, Complete: false}
}
