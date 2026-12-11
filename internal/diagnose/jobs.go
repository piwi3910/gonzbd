package diagnose

import (
	"bytes"
	"context"
	"fmt"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nzb"
)

// JobArticles draws the articles to fetch from the NZB of an active job, or
// failing that the most recently updated job that has one. Old jobs may have
// expired from the provider; the run reports that rather than guessing.
func JobArticles(jobs *job.Repo) ArticleSource {
	return func(ctx context.Context) ([]string, string, error) {
		recent, err := jobs.List(ctx, job.ListFilter{NewestFirst: true, Limit: 25})
		if err != nil {
			return nil, "", err
		}
		var ordered []job.Job
		for _, j := range recent {
			if j.State == job.Downloading {
				ordered = append(ordered, j)
			}
		}
		for _, j := range recent {
			if j.State != job.Downloading {
				ordered = append(ordered, j)
			}
		}
		for _, j := range ordered {
			raw, err := jobs.NZB(ctx, j.ID)
			if err != nil || len(raw) == 0 {
				continue
			}
			nzbs, err := nzb.Open(j.Name+".nzb", bytes.NewReader(raw))
			if err != nil {
				continue
			}
			if ids := SegmentIDs(nzbs, maxSampleIDs); len(ids) > 0 {
				return ids, fmt.Sprintf("job %q (%s)", j.Name, j.State), nil
			}
		}
		return nil, "", ErrNoArticles
	}
}
