// Package jobview builds the read-only views of one job behind the job detail
// screen: its files, an article map, what each server delivered, why it runs
// at its speed, and a health check against the servers.
//
// The source of truth depends on the job. A job the engine is downloading is
// read from the run itself (engine.Inspect), which knows every article's
// state. Any other job is rebuilt from what is persisted: the NZB for the
// file layout (parsed once and kept in a small LRU of file summaries, never
// the whole NZB) and the download checkpoints (one bit per article) for what
// was written.
package jobview

import (
	"bytes"
	"container/list"
	"context"
	"errors"
	"sync"
	"time"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/engine"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nzb"
	"github.com/piwi3910/gonzbd/internal/par2state"
	"github.com/piwi3910/gonzbd/internal/servers"
	"github.com/piwi3910/gonzbd/internal/store"
)

// Live is the engine's view of a running job (*engine.Engine implements it).
type Live interface {
	Inspect(jobID string) (engine.Inspection, bool)
}

// Servers is what the views need from the server manager
// (*servers.Manager implements it).
type Servers interface {
	Snapshots() []servers.Snapshot
	Eligible() []dl.Server
}

// Options configure a Service. Jobs and Store are required.
type Options struct {
	Jobs    *job.Repo
	Store   *store.Store
	Live    Live    // nil: every job is read from its checkpoints
	Servers Servers // nil: server names fall back to ids and health checks are unavailable
	// CacheJobs bounds how many jobs' file layouts are kept; default 16.
	CacheJobs int
	Now       func() time.Time
}

// Service serves the job views.
type Service struct {
	o    Options
	par2 *par2state.Repo
	now  func() time.Time

	mu    sync.Mutex
	order *list.List // of *cacheEntry, most recent first
	byID  map[string]*list.Element
}

// New returns a Service.
func New(o Options) *Service {
	if o.CacheJobs <= 0 {
		o.CacheJobs = 16
	}
	s := &Service{o: o, par2: par2state.NewRepo(o.Store), now: o.Now, order: list.New(), byID: map[string]*list.Element{}}
	if s.now == nil {
		s.now = time.Now
	}
	return s
}

// fileMeta is what the views keep of one NZB file.
type fileMeta struct {
	Name          string
	Bytes         int64
	Segs          int
	Index, Volume bool
	Blocks        int
}

type cacheEntry struct {
	id    string
	files []fileMeta
}

// layout returns the job's files from the cache, parsing the stored NZB on a
// miss. A job without an NZB (still being fetched) has an empty layout that
// is not cached.
func (s *Service) layout(ctx context.Context, id string) ([]fileMeta, error) {
	s.mu.Lock()
	if el, ok := s.byID[id]; ok {
		s.order.MoveToFront(el)
		f := el.Value.(*cacheEntry).files
		s.mu.Unlock()
		return f, nil
	}
	s.mu.Unlock()
	data, err := s.o.Jobs.NZB(ctx, id)
	if err != nil || len(data) == 0 {
		return nil, err
	}
	docs, err := nzb.Open(id+".nzb", bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	var files []fileMeta
	for _, lf := range engine.Layout(docs) {
		files = append(files, fileMeta{
			Name: lf.Name, Bytes: segBytes(lf.File), Segs: len(lf.File.Segments),
			Index: lf.Index, Volume: lf.Volume, Blocks: lf.Blocks,
		})
	}
	s.mu.Lock()
	if _, ok := s.byID[id]; !ok {
		s.byID[id] = s.order.PushFront(&cacheEntry{id: id, files: files})
		for s.order.Len() > s.o.CacheJobs {
			last := s.order.Back()
			delete(s.byID, last.Value.(*cacheEntry).id)
			s.order.Remove(last)
		}
	}
	s.mu.Unlock()
	return files, nil
}

// segBytes is the NZB-declared size of the file's articles, which is what
// the engine counts as the file's bytes.
func segBytes(f nzb.File) int64 {
	var n int64
	for _, sg := range f.Segments {
		n += sg.Bytes
	}
	return n
}

// Forget drops a job's cached layout (call when its NZB can change).
func (s *Service) Forget(id string) {
	s.mu.Lock()
	if el, ok := s.byID[id]; ok {
		s.order.Remove(el)
		delete(s.byID, id)
	}
	s.mu.Unlock()
}

// fileState is one file with the state of each of its articles.
type fileState struct {
	meta   fileMeta
	states []engine.SegState
}

// snapshot is the article state of a whole job.
type snapshot struct {
	files []fileState
	// live is set when the engine is downloading the job right now.
	live bool
	// recovery is the PAR2 recovery blocks the NZB offers, 0 when unknown.
	recovery int
	insp     *engine.Inspection
}

// snapshot reads the job's article state, from the run when there is one and
// from the NZB layout and checkpoints otherwise.
func (s *Service) snapshot(ctx context.Context, j job.Job) (snapshot, error) {
	if s.o.Live != nil {
		if in, ok := s.o.Live.Inspect(j.ID); ok {
			sn := snapshot{live: true, recovery: in.Recovery, insp: &in, files: make([]fileState, len(in.Files))}
			for i, f := range in.Files {
				sn.files[i] = fileState{
					meta:   fileMeta{Name: f.Name, Bytes: f.Bytes, Segs: len(f.States), Index: f.Index, Volume: f.Volume},
					states: f.States,
				}
			}
			return sn, nil
		}
	}
	metas, err := s.layout(ctx, j.ID)
	if err != nil {
		return snapshot{}, err
	}
	rows, err := s.checkpoints(ctx, j.ID)
	if err != nil {
		return snapshot{}, err
	}
	p2, err := s.par2.Load(ctx, j.ID)
	if err != nil && !errors.Is(err, par2state.ErrNotFound) {
		return snapshot{}, err
	}
	sn := snapshot{recovery: p2.RecoveryAvailable, files: make([]fileState, len(metas))}
	if sn.recovery == 0 {
		for _, m := range metas {
			sn.recovery += m.Blocks
		}
	}
	// Past the download every article is either written or was missing.
	afterDownload := j.State == job.Verifying || j.State == job.Repairing || j.State == job.Extracting ||
		j.State == job.Finalizing || j.State == job.Completed
	deadIfUndone := afterDownload || j.State == job.Failed
	for i, m := range metas {
		st := make([]engine.SegState, m.Segs)
		row, have := rows[rowKey{i, m.Name, m.Segs}]
		switch {
		case have:
			for k := range st {
				switch {
				case k>>3 < len(row) && row[k>>3]&(1<<(k&7)) != 0:
					st[k] = engine.SegDone
				case deadIfUndone:
					st[k] = engine.SegDead
				}
			}
		case m.Volume && (j.State != job.Completed || p2.RecoveryFetched == 0):
			for k := range st {
				st[k] = engine.SegHeld
			}
		case afterDownload:
			for k := range st {
				st[k] = engine.SegDone
			}
		}
		sn.files[i] = fileState{meta: m, states: st}
	}
	return sn, nil
}

type rowKey struct {
	idx   int
	name  string
	total int
}

// checkpoints reads the job's download checkpoints, keyed so that a row only
// matches the NZB file it was written for.
func (s *Service) checkpoints(ctx context.Context, id string) (map[rowKey][]byte, error) {
	rows, err := s.o.Store.Read().QueryContext(ctx,
		`SELECT idx, name, total_segments, bitmap FROM download_files WHERE job_id = ?`, id)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := map[rowKey][]byte{}
	for rows.Next() {
		var k rowKey
		var b []byte
		if err := rows.Scan(&k.idx, &k.name, &k.total, &b); err != nil {
			return nil, err
		}
		out[k] = b
	}
	return out, rows.Err()
}
