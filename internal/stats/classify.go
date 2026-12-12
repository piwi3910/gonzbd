package stats

import (
	"strings"

	"github.com/piwi3910/gonzbd/internal/job"
)

// Failure reason codes. The explanation of a failed job is free text, so the
// code is derived from it; unknown text is ReasonOther.
const (
	ReasonMissingArticles = "missing_articles"
	ReasonPassword        = "password"
	ReasonNZBFetch        = "nzb_fetch"
	ReasonNoSpace         = "no_space"
	ReasonRepairFailed    = "repair_failed"
	ReasonExtractFailed   = "extract_failed"
	ReasonInterrupted     = "interrupted"
	ReasonCancelled       = "cancelled"
	ReasonOther           = "other"
)

// Classify maps a terminal job's state and explanation to a reason code.
func Classify(state job.State, explanation string) string {
	if state == job.Cancelled {
		return ReasonCancelled
	}
	e := strings.ToLower(explanation)
	has := func(subs ...string) bool {
		for _, s := range subs {
			if strings.Contains(e, s) {
				return true
			}
		}
		return false
	}
	switch {
	case strings.HasPrefix(e, "fetching nzb"):
		return ReasonNZBFetch
	case has("password"):
		return ReasonPassword
	case has("no space", " free on ", "disk full"):
		return ReasonNoSpace
	case has("missing", "recovery blocks", "could not be fetched", "unrepairable", "not repairable"):
		return ReasonMissingArticles
	case has("interrupted"):
		return ReasonInterrupted
	case has("extract", "unrar", "archive"):
		return ReasonExtractFailed
	case has("par2", "repair", "verify", "verification"):
		return ReasonRepairFailed
	}
	return ReasonOther
}
