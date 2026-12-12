package jobview

import (
	"context"
	"sort"

	"github.com/piwi3910/gonzbd/internal/engine"
	"github.com/piwi3910/gonzbd/internal/job"
)

// File statuses.
const (
	FileDone        = "done"
	FileDownloading = "downloading"
	FileQueued      = "queued"
	FileHeldBack    = "held_back"
	// FileMissing means nothing is left to fetch and some articles are
	// missing on every server.
	FileMissing = "missing"
)

// File is one output file of a job.
type File struct {
	Name string `json:"name"`
	// Size is the NZB-declared size of the file's articles, and BytesDone the
	// share of it written (articles done / articles).
	Size      int64 `json:"size"`
	BytesDone int64 `json:"bytes_done"`
	// Segments counts the file's articles, SegmentsDone those written.
	Segments        int    `json:"segments"`
	SegmentsDone    int    `json:"segments_done"`
	MissingArticles int    `json:"missing_articles"`
	Status          string `json:"status"`
	IsPar2          bool   `json:"is_par2"`
	// HeldBack is set for PAR2 recovery volumes that are not fetched unless
	// verification needs them.
	HeldBack bool `json:"held_back"`
}

// Files is the response of the files view.
type Files struct {
	JobID string `json:"job_id"`
	// Live is set when the numbers come from a running download rather than
	// from checkpoints.
	Live   bool   `json:"live"`
	Total  int    `json:"total"`
	Offset int    `json:"offset"`
	Limit  int    `json:"limit"`
	Files  []File `json:"files"`
}

// counts tallies the article states of one file.
type counts struct {
	done, inflight, dead, held, pending int
}

func tally(st []engine.SegState) counts {
	var c counts
	for _, s := range st {
		switch s {
		case engine.SegDone:
			c.done++
		case engine.SegInflight:
			c.inflight++
		case engine.SegDead:
			c.dead++
		case engine.SegHeld:
			c.held++
		default:
			c.pending++
		}
	}
	return c
}

func statusOf(c counts, n int, live bool) string {
	switch {
	case n > 0 && c.held == n:
		return FileHeldBack
	case c.done == n:
		return FileDone
	case c.inflight > 0, live && c.done > 0 && c.pending > 0:
		return FileDownloading
	case c.pending == 0 && c.dead > 0:
		return FileMissing
	}
	return FileQueued
}

// Files lists the job's files in NZB order, offset and limit selecting a window.
func (s *Service) Files(ctx context.Context, j job.Job, offset, limit int) (Files, error) {
	sn, err := s.snapshot(ctx, j)
	if err != nil {
		return Files{}, err
	}
	out := Files{JobID: j.ID, Live: sn.live, Total: len(sn.files), Offset: offset, Limit: limit, Files: []File{}}
	for i := offset; i < len(sn.files) && len(out.Files) < limit; i++ {
		f := sn.files[i]
		c := tally(f.states)
		n := len(f.states)
		file := File{
			Name: f.meta.Name, Size: f.meta.Bytes, Segments: n, SegmentsDone: c.done, MissingArticles: c.dead,
			Status: statusOf(c, n, sn.live), IsPar2: f.meta.Index || f.meta.Volume, HeldBack: n > 0 && c.held == n,
		}
		if n > 0 {
			file.BytesDone = f.meta.Bytes * int64(c.done) / int64(n)
		}
		out.Files = append(out.Files, file)
	}
	return out, nil
}

// Cell is one bucket of the article map.
type Cell struct {
	Done               int `json:"done"`
	InFlight           int `json:"in_flight"`
	MissingRecoverable int `json:"missing_recoverable"`
	Missing            int `json:"missing"`
	Pending            int `json:"pending"`
}

// MissingFile names a file that has missing articles.
type MissingFile struct {
	Name    string `json:"name"`
	Missing int    `json:"missing"`
}

// ArticleMap is the response of the article map view: the job's articles in
// file order, split into Buckets fixed buckets. PAR2 recovery articles that
// are held back are not counted.
type ArticleMap struct {
	JobID string `json:"job_id"`
	Live  bool   `json:"live"`
	// TotalArticles is the number of articles in the map and PerBucket how
	// many articles a bucket holds (the last ones may hold one fewer).
	TotalArticles int    `json:"total_articles"`
	Buckets       int    `json:"buckets"`
	PerBucket     int    `json:"per_bucket"`
	Totals        Cell   `json:"totals"`
	Cells         []Cell `json:"cells"`
	// RecoveryBlocks is how many PAR2 recovery blocks the NZB offers, as far
	// as known; articles missing on every server count as recoverable up to
	// that many (one block per article, an estimate).
	RecoveryBlocks int `json:"recovery_blocks"`
	// WorstFiles lists up to three files with the most missing articles.
	WorstFiles []MissingFile `json:"worst_files"`
}

// Bucket limits of GET /jobs/{id}/articles.
const (
	DefaultBuckets = 480
	MaxBuckets     = 2000
)

// Articles builds the article map with the given number of buckets.
func (s *Service) Articles(ctx context.Context, j job.Job, buckets int) (ArticleMap, error) {
	sn, err := s.snapshot(ctx, j)
	if err != nil {
		return ArticleMap{}, err
	}
	return buildMap(j.ID, sn, buckets), nil
}

func buildMap(id string, sn snapshot, buckets int) ArticleMap {
	total := 0
	for _, f := range sn.files {
		for _, st := range f.states {
			if st != engine.SegHeld {
				total++
			}
		}
	}
	m := ArticleMap{JobID: id, Live: sn.live, TotalArticles: total, RecoveryBlocks: sn.recovery, Cells: []Cell{}, WorstFiles: []MissingFile{}}
	if total == 0 || buckets < 1 {
		return m
	}
	n := min(buckets, total)
	m.Buckets, m.PerBucket = n, (total+n-1)/n
	m.Cells = make([]Cell, n)
	g, deadSeen := 0, 0
	for _, f := range sn.files {
		fileDead := 0
		for _, st := range f.states {
			if st == engine.SegHeld {
				continue
			}
			c := &m.Cells[int(int64(g)*int64(n)/int64(total))]
			g++
			switch st {
			case engine.SegDone:
				c.Done++
			case engine.SegInflight:
				c.InFlight++
			case engine.SegDead:
				fileDead++
				if deadSeen < sn.recovery {
					c.MissingRecoverable++
				} else {
					c.Missing++
				}
				deadSeen++
			default:
				c.Pending++
			}
		}
		if fileDead > 0 {
			m.WorstFiles = append(m.WorstFiles, MissingFile{Name: f.meta.Name, Missing: fileDead})
		}
	}
	for _, c := range m.Cells {
		m.Totals.Done += c.Done
		m.Totals.InFlight += c.InFlight
		m.Totals.MissingRecoverable += c.MissingRecoverable
		m.Totals.Missing += c.Missing
		m.Totals.Pending += c.Pending
	}
	sort.SliceStable(m.WorstFiles, func(a, b int) bool { return m.WorstFiles[a].Missing > m.WorstFiles[b].Missing })
	m.WorstFiles = m.WorstFiles[:min(len(m.WorstFiles), 3)]
	return m
}
