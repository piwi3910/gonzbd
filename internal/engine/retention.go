package engine

import (
	"fmt"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
)

// checkRetention fails a job early when none of its files can be asked of any
// server: every eligible server has SkipPastRetention on and every file is
// older than that server's retention (GONZBD-180). Nothing is requested then,
// and the failure says why, with the code past_retention, so your media
// manager looks for another release.
//
// It decides only from options the user set. A server without the option, one
// without a retention, a file without a date, or no eligible server at all
// leaves the job to download as usual, since a retention is a figure the user
// typed and providers often keep articles longer.
func (e *Engine) checkRetention(files []*fileState) error {
	srvs := e.eligible()
	if len(srvs) == 0 || len(files) == 0 {
		return nil
	}
	var newest int64 // the newest file's date: the youngest article of the job
	for _, fs := range files {
		for i := range srvs {
			if !srvs[i].SkipPastRetention || !datedBeyond(fs.date, &srvs[i]) {
				return nil // some server may be asked for this file
			}
		}
		newest = max(newest, fs.date)
	}
	days := int(time.Since(time.Unix(newest, 0)).Hours() / 24)
	longest := 0
	for i := range srvs {
		longest = max(longest, srvs[i].RetentionDays)
	}
	return job.WithCode(job.CodePastRetention, fmt.Errorf(
		"every article is older than the retention of every server: the newest is %d days old, the longest retention is %d days, and each server is set to not be asked for older articles",
		days, longest))
}
