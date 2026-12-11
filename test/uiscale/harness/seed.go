package harness

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/piwi3910/gonzbd/internal/backup"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/store"
)

// SeedSpec describes the jobs written to a fresh state directory before
// gonzbd starts.
type SeedSpec struct {
	// Lead is queued first, so it is the job the engine downloads.
	Lead *job.NewJob
	// Queued filler jobs follow the lead; they stay queued because the engine
	// downloads one job at a time.
	Queued int
	// PauseQueued pauses the filler jobs, so the engine ignores them and a
	// job submitted later runs at once.
	PauseQueued bool
	// History jobs are cancelled straight away so they show up in History.
	History int
}

// filler is a minimal valid NZB whose single article does not exist; it is
// never fetched because the lead job keeps the engine busy.
func filler(n int) []byte {
	return fmt.Appendf(nil, `<?xml version="1.0" encoding="UTF-8"?>
<nzb xmlns="http://www.newzbin.com/DTD/2003/nzb"><file poster="u" date="1700000000" subject="f%d yEnc (1/1)"><groups><group>alt.binaries.test</group></groups><segments><segment bytes="1000" number="1">filler-%d@uiscale</segment></segments></file></nzb>
`, n, n)
}

// FillerName gives job n a realistic, searchable release name.
func FillerName(prefix string, n int) string {
	return fmt.Sprintf("%s.S%02dE%04d.1080p.WEB-DL.DDP5.1.H.264-GRP", prefix, n%30+1, n)
}

// Seed writes the jobs of spec into the database under stateDir. gonzbd must
// not be running on that directory.
func Seed(ctx context.Context, stateDir string, spec SeedSpec) error {
	st, err := store.OpenWith(ctx, filepath.Join(stateDir, backup.DBFile), store.Options{Synchronous: "NORMAL"})
	if err != nil {
		return err
	}
	defer func() { _ = st.Close() }()
	repo := job.NewRepo(st)

	submit := func(prefix string, n int, bytes int64) ([]job.Job, error) {
		var all []job.Job
		for start := 0; start < n; start += 500 {
			var batch []job.NewJob
			for i := start; i < min(n, start+500); i++ {
				batch = append(batch, job.NewJob{
					Name: FillerName(prefix, i), Category: []string{"tv", "movies"}[i%2],
					Bytes: bytes + int64(i)*1_000_000, NZB: filler(i),
				})
			}
			js, err := repo.SubmitBatch(ctx, batch)
			if err != nil {
				return nil, err
			}
			all = append(all, js...)
		}
		return all, nil
	}

	if spec.Lead != nil {
		if _, err := repo.SubmitBatch(ctx, []job.NewJob{*spec.Lead}); err != nil {
			return err
		}
	}
	hist, err := submit("History.Show", spec.History, 800_000_000)
	if err != nil {
		return err
	}
	for _, j := range hist {
		if err := repo.Cancel(ctx, j.ID); err != nil {
			return err
		}
	}
	// Queue order is submission order, so these follow the lead job.
	queued, err := submit("Queued.Show", spec.Queued, 1_500_000_000)
	if err != nil {
		return err
	}
	if spec.PauseQueued {
		for _, j := range queued {
			if err := repo.Pause(ctx, j.ID); err != nil {
				return err
			}
		}
	}
	return nil
}
