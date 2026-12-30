package engine

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/piwi3910/gonzo/internal/par2"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/piwi3910/gonzo/internal/nzb"
)

// SegState is the state of one article of a running job, as Inspect reports
// it.
type SegState uint8

// Article states.
const (
	SegPending  SegState = iota // waiting for a server, or not routed yet
	SegInflight                 // owned by one connection
	SegDone                     // written to its file
	SegDead                     // no eligible server has it
	SegHeld                     // PAR2 recovery data not fetched unless needed
)

// InspectFile is one output file of a running job.
type InspectFile struct {
	Name string
	// Bytes is the NZB-declared size of all the file's articles.
	Bytes int64
	// Index and Volume tell the file's PAR2 role: the .par2 index, or a
	// recovery volume.
	Index, Volume bool
	// States holds one entry per article, in NZB order.
	States []SegState
}

// InspectServer is what one server delivered for a running job.
type InspectServer struct {
	ID       string
	Bytes    int64
	Articles int64
	Missing  int64
	Series   []SeriesPoint
}

// SeriesPoint is a cumulative sample: the bytes a server had delivered for
// the job at T (unix seconds).
type SeriesPoint struct {
	T     int64 `json:"t"`
	Bytes int64 `json:"b"`
}

// Inspection is a consistent copy of a running job's article state, taken
// under the run's lock: one byte per article, so its size is bounded by the
// NZB, and nothing in it aliases engine memory.
type Inspection struct {
	JobID string
	Files []InspectFile
	// Servers lists the servers that delivered or missed articles in this run.
	Servers []InspectServer
	// Recovery is how many PAR2 recovery blocks the NZB offers, as far as known.
	Recovery int
	// Waiting is set while no server is eligible.
	Waiting bool
}

// Inspect returns the live article state of a job the engine is downloading,
// or false when the job has no run (queued, paused, in post-processing or
// finished): its state is then in the checkpoints.
func (e *Engine) Inspect(jobID string) (Inspection, bool) {
	e.mu.Lock()
	var run *jobRun
	for r := range e.runs {
		if r.j.ID == jobID {
			run = r
			break
		}
	}
	e.mu.Unlock()
	if run == nil {
		return Inspection{}, false
	}
	return run.inspect(), true
}

func (r *jobRun) inspect() Inspection {
	in := Inspection{JobID: r.j.ID, Recovery: int(r.p2avail.Load()), Files: make([]InspectFile, 0, len(r.files))}
	r.mu.Lock()
	in.Waiting = len(r.snap) == 0
	for _, fs := range r.files {
		f := InspectFile{
			Name: fs.name, Bytes: fs.bytes, Index: fs.kind == kindIndex, Volume: fs.kind == kindVolume,
			States: make([]SegState, len(fs.segs)),
		}
		for i, s := range fs.segs {
			switch s.phase {
			case phInflight:
				f.States[i] = SegInflight
			case phDone:
				f.States[i] = SegDone
			case phDead:
				f.States[i] = SegDead
			case phHeld:
				f.States[i] = SegHeld
			}
		}
		in.Files = append(in.Files, f)
	}
	r.mu.Unlock()
	r.srvCnt.Range(func(k, v any) bool {
		c := v.(*srvCounter)
		in.Servers = append(in.Servers, InspectServer{
			ID: k.(string), Bytes: c.bytes.Load(), Articles: c.articles.Load(), Missing: c.missing.Load(),
			Series: r.series.points(k.(string)),
		})
		return true
	})
	return in
}

// srvCounter counts what one server did for one job's run.
type srvCounter struct {
	bytes, articles, missing atomic.Int64
	// pushedFailed and pushedMissing count articles this server failed or
	// answered missing that a fallback server then delivered (GONZBD-152).
	pushedFailed, pushedMissing atomic.Int64
	// saved is what the last persistServers call wrote; guarded by flushMu.
	savedBytes, savedArticles, savedMissing int64
	savedPushedFailed, savedPushedMissing   int64
}

func (r *jobRun) counter(serverID string) *srvCounter {
	c, ok := r.srvCnt.Load(serverID)
	if !ok {
		c, _ = r.srvCnt.LoadOrStore(serverID, new(srvCounter))
	}
	return c.(*srvCounter)
}

const (
	seriesMaxPoints = 240
	seriesFirstStep = 5 * time.Second
)

// seriesRec keeps a bounded cumulative-bytes series per server. It samples
// every step; when a series reaches seriesMaxPoints it drops every second
// point and doubles the step, so a job of any length keeps at most
// seriesMaxPoints points per server and the whole run stays covered.
type seriesRec struct {
	mu   sync.Mutex
	step time.Duration
	last time.Time
	pts  map[string][]SeriesPoint
}

// sample records the cumulative bytes of every server when a step passed.
func (s *seriesRec) sample(now time.Time, bytes map[string]int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.step == 0 {
		s.step = seriesFirstStep
	}
	if !s.last.IsZero() && now.Sub(s.last) < s.step {
		return
	}
	s.last = now
	if s.pts == nil {
		s.pts = map[string][]SeriesPoint{}
	}
	grew := false
	for id, b := range bytes {
		p := append(s.pts[id], SeriesPoint{T: now.Unix(), Bytes: b})
		if len(p) >= seriesMaxPoints {
			thin := p[:0]
			for i := 0; i < len(p); i += 2 {
				thin = append(thin, p[i])
			}
			p, grew = thin, true
		}
		s.pts[id] = p
	}
	if grew {
		s.step *= 2
	}
}

func (s *seriesRec) points(id string) []SeriesPoint {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]SeriesPoint(nil), s.pts[id]...)
}

// sampleSeries feeds the series from the per-server counters.
func (r *jobRun) sampleSeries(now time.Time) {
	var m map[string]int64
	r.srvCnt.Range(func(k, v any) bool {
		if m == nil {
			m = map[string]int64{}
		}
		m[k.(string)] = v.(*srvCounter).bytes.Load()
		return true
	})
	if m != nil {
		r.series.sample(now, m)
	}
}

// srvRow is what one server did since the last save, with the counter values
// to mark as saved once the row is committed.
type srvRow struct {
	id                 string
	bytes, art, miss   int64
	pf, pm             int64
	series             string
	counter            *srvCounter
	nbytes, nart, nmis int64
	npf, npm           int64
}

// pendingServers collects what the servers did since the last save. Callers
// hold flushMu.
func (r *jobRun) pendingServers() []srvRow {
	var rows []srvRow
	r.srvCnt.Range(func(k, v any) bool {
		c := v.(*srvCounter)
		b, a, m := c.bytes.Load(), c.articles.Load(), c.missing.Load()
		pf, pm := c.pushedFailed.Load(), c.pushedMissing.Load()
		if b == c.savedBytes && a == c.savedArticles && m == c.savedMissing && pf == c.savedPushedFailed && pm == c.savedPushedMissing {
			return true
		}
		id := k.(string)
		rw := srvRow{id: id, bytes: b - c.savedBytes, art: a - c.savedArticles, miss: m - c.savedMissing,
			pf: pf - c.savedPushedFailed, pm: pm - c.savedPushedMissing,
			counter: c, nbytes: b, nart: a, nmis: m, npf: pf, npm: pm}
		if pts := r.series.points(id); len(pts) > 0 {
			if j, err := json.Marshal(pts); err == nil {
				rw.series = string(j)
			}
		}
		rows = append(rows, rw)
		return true
	})
	return rows
}

// writeServers adds the rows to the job's job_servers rows and replaces their
// series, inside the caller's transaction.
func (r *jobRun) writeServers(ctx context.Context, tx *sql.Tx, rows []srvRow, now string) error {
	for _, w := range rows {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO job_servers(job_id, server_id, bytes, articles, missing, pushed_failed, pushed_missing, series, updated_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
			 ON CONFLICT(job_id, server_id) DO UPDATE SET
			   bytes = bytes + excluded.bytes, articles = articles + excluded.articles,
			   missing = missing + excluded.missing,
			   pushed_failed = pushed_failed + excluded.pushed_failed,
			   pushed_missing = pushed_missing + excluded.pushed_missing,
			   series = CASE WHEN excluded.series = '' THEN series ELSE excluded.series END,
			   updated_at = excluded.updated_at`,
			r.j.ID, w.id, w.bytes, w.art, w.miss, w.pf, w.pm, w.series, now); err != nil {
			return err
		}
	}
	return nil
}

// markServersSaved records that the rows are committed. Callers hold flushMu.
func markServersSaved(rows []srvRow) {
	for _, w := range rows {
		w.counter.savedBytes, w.counter.savedArticles, w.counter.savedMissing = w.nbytes, w.nart, w.nmis
		w.counter.savedPushedFailed, w.counter.savedPushedMissing = w.npf, w.npm
	}
}

// LayoutFile is one output file an NZB produces, named the way the engine
// names it.
type LayoutFile struct {
	Name          string
	File          nzb.File
	Index, Volume bool
	// Blocks is the recovery block count of a volume.
	Blocks int
	// UnknownBlocks marks a recovery volume whose name does not say how many
	// blocks it holds ("x.vol-01.par2"): it offers some, of a number only its
	// content tells. It counts as an index file otherwise.
	UnknownBlocks bool
}

// Layout lists the files the engine writes for the NZB documents of a job,
// in order, with the names the engine gives them: files without articles are
// skipped, an unnamed file is "unnamed" and a repeated name gets a "N."
// prefix. The engine's prepare uses it too, so a view built from the NZB
// agrees with the files a run writes.
func Layout(docs []*nzb.NZB) []LayoutFile {
	var out []LayoutFile
	seen := map[string]int{}
	for _, d := range docs {
		for _, f := range d.Files {
			if len(f.Segments) == 0 {
				continue
			}
			name := f.Filename
			if name == "" {
				name = "unnamed"
			}
			// Two files never share a name in one job (compared without case,
			// as a case-insensitive disk would): a repeat gets "2.", "3." ...
			// in front, and a prefix that is itself taken is skipped, so the
			// names depend only on the NZB's order.
			key := strings.ToLower(name)
			if seen[key] > 0 {
				base := name
				for n := seen[key] + 1; ; n++ {
					name = fmt.Sprintf("%d.%s", n, base)
					if seen[strings.ToLower(name)] == 0 {
						seen[key] = n
						break
					}
				}
				key = strings.ToLower(name)
			}
			seen[key] = max(seen[key], 1)
			kind, blocks := classify(name)
			out = append(out, LayoutFile{Name: name, File: f, Index: kind == kindIndex, Volume: kind == kindVolume, Blocks: blocks,
				UnknownBlocks: kind == kindIndex && par2.IsVolumeName(name)})
		}
	}
	return out
}
