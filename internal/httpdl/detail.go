package httpdl

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/redact"
)

// Detail is what the page of a web file job shows besides its source: what the first request learned about
// the server, the mirrors of a Metalink and how the running download is going. It is read, never stored.
type Detail struct {
	// Filename and Size are what the server told; "" and 0 until the first request was answered.
	Filename string
	Size     int64
	// Resume says whether the server serves byte ranges, so an interrupted download continues instead of
	// starting over; nil until the first request was answered.
	Resume *bool
	// ServedBy are the hosts that delivered a part of the file, and Retries how many requests had to be tried
	// again over every run of the job; both are recorded as the download goes, so a finished job has them.
	ServedBy []string
	Retries  int
	// Mirrors are the mirrors of a Metalink file, best priority first; empty for a plain address. The
	// addresses are redacted (no credentials, no secret query parameter).
	Mirrors []MirrorInfo
	// Live is the running download; nil while the job does not run.
	Live *LiveInfo
}

// MirrorInfo is one mirror of a Metalink file.
type MirrorInfo struct {
	Host     string
	URL      string
	Priority int
	// InUse says a request goes to the mirror now.
	InUse bool
	// Dropped says the mirror is out of the download; Reason says why (an error text, redacted).
	Dropped bool
	Reason  string
}

// LiveInfo is how the running download is going.
type LiveInfo struct {
	// Connections are the open requests now.
	Connections int
	// Retries counts the requests of this run that were tried again after a transient error.
	Retries int
	// Verifying says the finished file is being checked against its checksum.
	Verifying bool
}

// Detail returns the detail of job id, whose source is src.
func (d *Downloader) Detail(ctx context.Context, id string, src job.HTTPSource) Detail {
	var out Detail
	// The state the run recorded (the first request saves it); the run's own copy is not read from here.
	st, err := loadState(ctx, d.o.Store, id)
	if err != nil {
		st = state{}
	}
	d.mu.Lock()
	r := d.running[id]
	d.mu.Unlock()
	out.Filename = st.Filename
	out.Size = st.Size
	out.ServedBy, out.Retries = st.Used, st.Retries
	if st.Filename != "" || st.Size > 0 {
		v := st.Ranges
		out.Resume = &v
	}
	if r != nil {
		r.mmu.Lock()
		for _, m := range r.mirrors {
			if r.meta != nil {
				out.Mirrors = append(out.Mirrors, MirrorInfo{Host: m.label, URL: redact.URL(m.u.String()), Priority: m.prio,
					InUse: m.inflight > 0, Dropped: m.dropped, Reason: redact.String(m.why)})
			}
		}
		r.mmu.Unlock()
		out.ServedBy, out.Retries = r.usedHosts(), r.prior.Retries+int(r.retries.Load())
		out.Live = &LiveInfo{Connections: int(r.streams.Load()), Retries: int(r.retries.Load()), Verifying: r.verifying.Load()}
		return out
	}
	if src.Metalink == "" {
		return out
	}
	f, err := decodeMetalinkFile(src.Metalink)
	if err != nil {
		return out
	}
	var gone []droppedMirror
	if st.Dropped != "" {
		_ = json.Unmarshal([]byte(st.Dropped), &gone)
	}
	for i, m := range f.Mirrors {
		mi := MirrorInfo{URL: redact.URL(strings.TrimSpace(m.URL)), Priority: m.Priority}
		mi.Host = hostOf(m.URL)
		for _, g := range gone {
			if g.I == i {
				mi.Dropped, mi.Reason = true, redact.String(g.Why)
			}
		}
		out.Mirrors = append(out.Mirrors, mi)
	}
	return out
}

func hostOf(raw string) string { return job.HostOf(raw) }
