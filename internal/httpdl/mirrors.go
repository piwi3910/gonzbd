package httpdl

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"sync"

	"github.com/piwi3910/gonzo/internal/job"
)

// maxWorkers bounds the connections one job opens over all its mirrors.
const maxWorkers = 32

// mirror is a place a file can be fetched from. A job of an address has one; a job of a Metalink
// file has several, ordered by priority.
type mirror struct {
	idx   int
	u     *url.URL
	host  string // lower case host:port, the key of the per-host limit and of the site credentials
	prio  int
	site  Site
	label string // the host, for messages (never the address: it may carry a token)

	noRange bool // the server cannot serve a first range

	// Guarded by run.mmu.
	valid    validator
	inflight int
	served   int // chunks (or the whole file) this mirror delivered
	dropped  bool
	why      string
	bad      bool // dropped because what it served was wrong (not because it could not be reached)
}

func (m *mirror) setValid(mu *sync.Mutex, v validator) {
	mu.Lock()
	m.valid = v
	mu.Unlock()
}

func (m *mirror) getValid(mu *sync.Mutex) validator {
	mu.Lock()
	defer mu.Unlock()
	return m.valid
}

func (m *mirror) learnETag(mu *sync.Mutex, etag string) {
	mu.Lock()
	if m.valid.etag == "" {
		m.valid.etag = etag
	}
	mu.Unlock()
}

// setupMirrors builds the mirrors of the run: the one address of the job, or the mirrors of its
// Metalink file (minus the ones an earlier run dropped for good).
func (r *run) setupMirrors(ctx context.Context, u *url.URL) error {
	add := func(raw string, idx, prio int) error {
		mu, err := url.Parse(strings.TrimSpace(raw))
		if err != nil {
			return fail("a mirror address cannot be parsed")
		}
		if err := checkScheme(mu); err != nil {
			return fail("%s", err)
		}
		m := &mirror{idx: idx, u: mu, host: strings.ToLower(mu.Host), prio: prio, label: strings.ToLower(mu.Host)}
		if s, ok := r.d.sites.Lookup(ctx, m.host); ok {
			m.site = s
		}
		r.mirrors = append(r.mirrors, m)
		return nil
	}
	if r.req.Source.Metalink == "" {
		if err := add(u.String(), 0, 1); err != nil {
			return err
		}
		r.primary = r.mirrors[0]
		return nil
	}
	f, err := decodeMetalinkFile(r.req.Source.Metalink)
	if err != nil {
		return fail("%s", err)
	}
	r.meta = &f
	for i, mi := range f.Mirrors {
		if err := add(mi.URL, i, mi.Priority); err != nil {
			return err
		}
	}
	var gone []droppedMirror
	if r.st.Dropped != "" {
		_ = json.Unmarshal([]byte(r.st.Dropped), &gone)
	}
	for _, g := range gone {
		if g.I >= 0 && g.I < len(r.mirrors) {
			m := r.mirrors[g.I]
			m.dropped, m.why, m.bad = true, g.Why, true
		}
	}
	if r.liveMirrors() == 0 {
		// Every mirror was dropped by the last run: this is a retry, give them another chance.
		for _, m := range r.mirrors {
			m.dropped, m.why, m.bad = false, "", false
		}
	}
	return nil
}

type droppedMirror struct {
	I   int    `json:"i"`
	Why string `json:"why"`
}

// droppedState is the mirrors dropped for good, as stored in the job's state. A mirror that was only
// unreachable is forgiven at the next run: the network may be back.
func (r *run) droppedState() string {
	if r.meta == nil {
		return ""
	}
	r.mmu.Lock()
	defer r.mmu.Unlock()
	var out []droppedMirror
	for _, m := range r.mirrors {
		if m.dropped && m.bad {
			out = append(out, droppedMirror{I: m.idx, Why: m.why})
		}
	}
	if len(out) == 0 {
		return ""
	}
	b, _ := json.Marshal(out)
	return string(b)
}

// drop takes a mirror out of the download. bad says it served wrong bytes or another file; the
// reason is kept for the failure message of a job that runs out of mirrors.
func (r *run) drop(m *mirror, why string, bad bool) {
	r.mmu.Lock()
	if m.dropped {
		r.mmu.Unlock()
		return
	}
	m.dropped, m.why, m.bad = true, why, bad
	r.mmu.Unlock()
	r.mu.Lock()
	r.dirty = true // the next checkpoint records it
	r.mu.Unlock()
	r.d.log.Warn("httpdl: mirror dropped", "job", r.req.JobID, "mirror", m.label, "reason", why)
}

func (r *run) liveMirrors() int {
	r.mmu.Lock()
	defer r.mmu.Unlock()
	n := 0
	for _, m := range r.mirrors {
		if !m.dropped {
			n++
		}
	}
	return n
}

// hostCount is how many hosts the live mirrors of the best priority are on: the connections that
// can be used at once are that many times the per-host limit.
func (r *run) hostCount() int {
	r.mmu.Lock()
	defer r.mmu.Unlock()
	hosts := map[string]bool{}
	best := 0
	for _, m := range r.mirrors {
		if !m.dropped && (best == 0 || m.prio < best) {
			best = m.prio
		}
	}
	for _, m := range r.mirrors {
		if !m.dropped && m.prio == best {
			hosts[m.host] = true
		}
	}
	return max(len(hosts), 1)
}

// allFailedLocked is the failure of a download that has no mirror left, with the reason of each. A job
// whose mirrors all served wrong bytes fails as a checksum mismatch.
func (r *run) allFailedLocked() error {
	parts := make([]string, 0, len(r.mirrors))
	allBad := true
	for _, m := range r.mirrors {
		parts = append(parts, m.label+": "+m.why)
		allBad = allBad && m.bad
	}
	e := &FailError{Reason: job.ReasonDownloadFailed, Msg: "every mirror failed (" + strings.Join(parts, "; ") + ")"}
	if allBad {
		e.Reason = job.ReasonChecksumMismatch
	}
	return e
}

// pick chooses the mirror for the next request: among the live mirrors of the best priority the one
// this job uses least (the lowest index among equals), so ranges are spread over equal mirrors and a
// worse priority is used only when every better one is dropped. release gives its slot back.
func (r *run) pick() (m *mirror, release func(), err error) {
	r.mmu.Lock()
	defer r.mmu.Unlock()
	for _, c := range r.mirrors {
		if c.dropped {
			continue
		}
		if m == nil || c.prio < m.prio || (c.prio == m.prio && c.inflight < m.inflight) {
			m = c
		}
	}
	if m == nil {
		return nil, nil, r.allFailedLocked()
	}
	m.inflight++
	return m, func() { r.mmu.Lock(); m.inflight--; r.mmu.Unlock() }, nil
}

// probeAny sends the first request of an attempt: to the mirror of an address, or, for a Metalink,
// to the best live mirror that answers with the size the Metalink states; the others are dropped.
func (r *run) probeAny(ctx context.Context, resume bool) (*probeResult, error) {
	if r.meta == nil {
		p, err := r.probe(ctx, r.primary, resume)
		return p, err
	}
	for {
		m, release, err := r.pick()
		if err != nil {
			return nil, err
		}
		p, err := r.probe(ctx, m, resume)
		release()
		if err == nil {
			if r.meta.Size > 0 && p.total >= 0 && p.total != r.meta.Size {
				p.close()
				r.drop(m, fmt.Sprintf("serves a file of %d bytes, the Metalink says %d", p.total, r.meta.Size), true)
				continue
			}
			r.primary = m
			return p, nil
		}
		if ctx.Err() != nil || isLocal(err) {
			return nil, err
		}
		r.drop(m, mirrorReason(err), errors.Is(err, errSourceChanged))
	}
}

// isLocal says the error is about this host (the disk, the policy of the job), not about a mirror.
func isLocal(err error) bool {
	var fe *FailError
	return errors.As(err, &fe) && fe.local
}

func mirrorReason(err error) string {
	var fe *FailError
	if errors.As(err, &fe) {
		return fe.Msg
	}
	var t *transient
	if errors.As(err, &t) {
		return t.err.Error()
	}
	return err.Error()
}

func isMismatch(err error) bool {
	var fe *FailError
	return errors.As(err, &fe) && fe.Reason == job.ReasonChecksumMismatch
}

// chunkFetch downloads chunk i and marks it finished once it is on disk and, for a Metalink, its
// pieces matched their hashes. For an address that is one fetch from its server. For a Metalink a
// mirror that fails (errors, a status, a different file, a piece that does not match) is dropped
// and the chunk is fetched again from the next one, until no mirror is left.
func (r *run) chunkFetch(ctx context.Context, i int, primed *probeResult) error {
	if r.meta == nil {
		if _, err := r.fetchChunkBytes(ctx, i, r.primary, primed); err != nil {
			return err
		}
		r.chunkDone(i, r.chunkLen(i))
		r.markServed(r.primary)
		return nil
	}
	for {
		var m *mirror
		var release func()
		if primed != nil {
			// The first chunk came with the probe, from the mirror that answered it.
			m = r.primary
			r.mmu.Lock()
			m.inflight++
			r.mmu.Unlock()
			release = func() { r.mmu.Lock(); m.inflight--; r.mmu.Unlock() }
		} else {
			var err error
			if m, release, err = r.pick(); err != nil {
				return err
			}
		}
		got, err := r.fetchChunkBytes(ctx, i, m, primed)
		primed = nil
		release()
		if err != nil {
			r.partial.Add(-got)
			switch {
			case ctx.Err() != nil:
				return ctx.Err()
			case isLocal(err):
				return err
			}
			r.drop(m, mirrorReason(err), errors.Is(err, errSourceChanged))
			continue
		}
		start := int64(i) * r.chunk
		bad, perr := r.verifyPieces(ctx, start, start+r.chunkLen(i))
		if perr != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return diskError("cannot read the file to check its pieces", perr)
		}
		if bad >= 0 {
			r.partial.Add(-got)
			r.drop(m, fmt.Sprintf("served bytes that do not match the pieces of the Metalink (piece %d)", bad), true)
			continue
		}
		r.chunkDone(i, got)
		r.markServed(m)
		return nil
	}
}

func (r *run) markServed(m *mirror) {
	r.mmu.Lock()
	m.served++
	r.mmu.Unlock()
}

// usedHosts are the hosts that delivered a part of the file, in the order of the mirrors, with the ones an
// earlier run recorded.
func (r *run) usedHosts() []string {
	r.mmu.Lock()
	defer r.mmu.Unlock()
	seen := map[string]bool{}
	var out []string
	add := func(h string) {
		if h != "" && !seen[h] {
			seen[h] = true
			out = append(out, h)
		}
	}
	for _, h := range r.prior.Used {
		add(h)
	}
	for _, m := range r.mirrors {
		if m.served > 0 {
			add(m.label)
		}
	}
	return out
}

// withFacts adds to s what the job's history reports: the dropped mirrors, the hosts that served the file and
// the requests that were tried again over every run.
func (r *run) withFacts(s state) state {
	s.Dropped = r.droppedState()
	s.Used = r.usedHosts()
	s.Retries = r.prior.Retries + int(r.retries.Load())
	return s
}

// chunkDone records that chunk i is on disk and verified.
func (r *run) chunkDone(i int, n int64) {
	r.partial.Add(-n)
	r.mu.Lock()
	setBit(r.done, i)
	r.dirty = true
	r.doneBytes += r.chunkLen(i)
	r.mu.Unlock()
}

// verifyPieces checks the pieces of the file that lie in [from, to) (from is a multiple of the
// piece length) and returns the index of the first piece that does not match, or -1. A Metalink
// without piece hashes has nothing to check here: the hash of the whole file is checked at the end.
func (r *run) verifyPieces(ctx context.Context, from, to int64) (int, error) {
	if r.meta == nil || len(r.meta.Pieces) == 0 {
		return -1, nil
	}
	pl := r.meta.PieceLength
	want := Sum{Algo: r.meta.PieceType}
	buf := make([]byte, 256<<10)
	for first := from / pl; first*pl < to; first++ {
		if err := ctx.Err(); err != nil {
			return -1, err
		}
		off, end := first*pl, min(first*pl+pl, r.size)
		h := want.newHash()
		for off < end {
			n, err := r.f.ReadAt(buf[:min(int64(len(buf)), end-off)], off)
			if n > 0 {
				_, _ = h.Write(buf[:n])
				off += int64(n)
			}
			if err != nil && off < end {
				return -1, err
			}
		}
		if fmt.Sprintf("%x", h.Sum(nil)) != r.meta.Pieces[first] {
			return int(first), nil
		}
	}
	return -1, nil
}
