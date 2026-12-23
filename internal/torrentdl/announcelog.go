package torrentdl

import (
	"context"
	"log/slog"
	"strings"
	"sync"
	"time"

	anatracker "github.com/anacrolix/torrent/tracker"
	"github.com/anacrolix/torrent/types/infohash"
)

// What became of the announces to a tracker (GONZBD-249). The torrent library keeps the outcome of an
// announce in private fields and prints it only on a status page whose last lines are read without the
// lock their writer holds (a data race the race detector reports). It also says it, for every announce,
// to the logger it was configured with: "announcing" when one starts and "announced" with the tracker's
// answer (seeders, leechers, the peers) or the error. announceLog is that logger. It keeps the latest of
// each in memory, per torrent and tracker, and writes nothing anywhere: a tracker address can carry a
// passkey, and so can the error of a request, which is why the library's log was never kept. The records
// are redacted when they are read (torrentmeta.RedactText).
//
// The logger the library is given is disabled except for the loggers it makes for an announce (they
// carry the tracker's address and the torrent's short info hash), so nothing else the library says is
// even built.
type announceLog struct {
	mu   sync.Mutex
	recs map[annKey]annRec
}

type annKey struct {
	hash string // info hash, lower-case hex
	url  string // the address as the library has it: a udp address is announced to as udp4 and udp6
}

type annRec struct {
	started, done time.Time
	err           string
	seeds, leech  int
	peers         int
}

func newAnnounceLog() *announceLog { return &announceLog{recs: map[annKey]annRec{}} }

// forget drops what is known about a torrent.
func (l *announceLog) forget(hash string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for k := range l.recs {
		if k.hash == hash {
			delete(l.recs, k)
		}
	}
}

// line returns the state of the tracker of the torrent as the user sees it. An address over udp is
// announced to once per address family, and the better state of the two is the tracker's.
func (l *announceLog) line(hash, addr string) (trackerLine, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	var best trackerLine
	found := false
	for _, u := range variants(addr) {
		rec, ok := l.recs[annKey{hash, u}]
		if !ok {
			continue
		}
		ln := rec.line()
		if !found || rank(ln.status) > rank(best.status) {
			best, found = ln, true
		}
	}
	return best, found
}

// variants are the addresses the library announces to for one tracker address.
func variants(addr string) []string {
	n := normaliseTracker(addr)
	if strings.HasPrefix(n, "udp://") {
		rest := strings.TrimPrefix(n, "udp://")
		return []string{"udp4://" + rest, "udp6://" + rest}
	}
	return []string{n}
}

func rank(s TrackerStatus) int {
	switch s {
	case TrackerWorking:
		return 3
	case TrackerUpdating:
		return 2
	case TrackerError:
		return 1
	}
	return 0
}

func (rec annRec) line() trackerLine {
	ln := trackerLine{peers: -1, seeds: -1, leeches: -1}
	switch {
	case rec.started.After(rec.done):
		ln.status = TrackerUpdating
	case rec.done.IsZero():
		ln.status = TrackerNotContacted
	case rec.err != "":
		ln.status, ln.message = TrackerError, rec.err
	default:
		ln.status = TrackerWorking
		ln.peers, ln.seeds, ln.leeches = rec.peers, rec.seeds, rec.leech
	}
	return ln
}

// handler is the logger handler the library is configured with.
func (l *announceLog) handler() slog.Handler { return &annBase{log: l} }

// annBase is the handler of the library's own logger: it logs nothing.
type annBase struct{ log *announceLog }

func (*annBase) Enabled(context.Context, slog.Level) bool  { return false }
func (*annBase) Handle(context.Context, slog.Record) error { return nil }
func (h *annBase) WithGroup(string) slog.Handler           { return h }

// WithAttrs recognises the logger the library makes for one announce, which has the tracker's address and
// the short info hash of the torrent, and answers a handler that keeps what it is told.
func (h *annBase) WithAttrs(attrs []slog.Attr) slog.Handler {
	var a annHandler
	for _, at := range attrs {
		switch at.Key {
		case "url":
			a.url = at.Value.String()
		case "short infohash":
			if ih, ok := at.Value.Any().(infohash.T); ok {
				a.hash = ih.HexString()
			}
		}
	}
	if a.url == "" || a.hash == "" {
		return h
	}
	a.log = h.log
	return &a
}

type annHandler struct {
	log       *announceLog
	url, hash string
}

func (*annHandler) Enabled(context.Context, slog.Level) bool { return true }
func (h *annHandler) WithGroup(string) slog.Handler          { return h }
func (h *annHandler) WithAttrs([]slog.Attr) slog.Handler     { return h }

func (h *annHandler) Handle(_ context.Context, r slog.Record) error {
	key := annKey{h.hash, h.url}
	l := h.log
	switch r.Message {
	case "announcing":
		l.mu.Lock()
		rec := l.recs[key]
		rec.started = r.Time
		if rec.started.IsZero() {
			rec.started = time.Now()
		}
		l.recs[key] = rec
		l.mu.Unlock()
	case "announced":
		var resp anatracker.AnnounceResponse
		var err error
		r.Attrs(func(a slog.Attr) bool {
			switch a.Key {
			case "resp":
				if v, ok := a.Value.Any().(anatracker.AnnounceResponse); ok {
					resp = v
				}
			case "err":
				if e, ok := a.Value.Any().(error); ok {
					err = e
				}
			}
			return true
		})
		done := r.Time
		if done.IsZero() {
			done = time.Now()
		}
		l.mu.Lock()
		rec := annRec{started: l.recs[key].started, done: done}
		if err != nil {
			rec.err = strings.TrimSpace(err.Error())
		} else {
			rec.peers, rec.seeds, rec.leech = len(resp.Peers), int(resp.Seeders), int(resp.Leechers)
		}
		l.recs[key] = rec
		l.mu.Unlock()
	}
	return nil
}
