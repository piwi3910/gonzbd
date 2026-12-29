package crossretry

import (
	"context"
	"errors"
	"slices"

	"github.com/piwi3910/gonzo/internal/categories"
	"github.com/piwi3910/gonzo/internal/job"
)

// Codes of a Verdict: why a job is, or is not, eligible. They are stable and the interface
// translates them.
const (
	CodeEligible        = "eligible"
	CodeOff             = "off"              // the setting is off
	CodeNotFailed       = "not_failed"       // paused, cancelled, running or done
	CodeNotForGood      = "not_for_good"     // failed, but not in a way another release answers
	CodeUserRetried     = "user_retried"     // someone took it out of the failed state before
	CodeCompatJob       = "compat_job"       // added through a compatible API; the setting does not include those
	CodeCategoryOff     = "category_off"     // its category switched the retry off
	CodeProtocolNotSet  = "protocol_not_set" // its protocol is not in From, or nothing else to look in
	CodeAttemptsReached = "attempts_reached" // max_attempts others were tried already
)

// Verdict is the decision for one job.
type Verdict struct {
	Eligible bool
	Code     string
	// Targets are the protocols to look in; set when Eligible.
	Targets []string
}

// FailedForGood says a failure reason is one another release answers: the job cannot complete
// (hopeless), articles are missing beyond what repair covers, or the source was refused (an unusable
// NZB). A failure of Gonzo's own (a full disk, a plugin, an interruption), a wrong password or a
// transient one (servers down, a login refused) is not: another release would fail the same way, or
// the same release would succeed later.
func FailedForGood(c job.ReasonCode) bool {
	switch c {
	case job.ReasonHealthCheck, job.ReasonCannotComplete, // hopeless
		job.ReasonArticlesMissing, job.ReasonRepairShort, job.ReasonNZBGaps, job.ReasonPastRetention, // missing beyond repair
		job.ReasonNZBInvalid, job.ReasonNZBEmpty, job.ReasonNZBTooLarge: // a refused source
		return true
	}
	return false
}

// Subject is what the rules look at: the job and what was recorded about it.
type Subject struct {
	State  job.State
	Kind   job.Kind
	Reason job.ReasonCode
	// Origin is the compatible API that added the job, "" for any other way in.
	Origin string
	// LeftFailed says the job was taken out of the failed state before.
	LeftFailed bool
	// CategoryOff says the job's category switched the retry off.
	CategoryOff bool
	// Attempts is how many other releases were tried for the download so far.
	Attempts int
}

// Evaluate decides whether the subject is eligible under the setting. It is pure.
func Evaluate(s Settings, sub Subject) Verdict {
	no := func(code string) Verdict { return Verdict{Code: code} }
	switch {
	case !s.Enabled:
		return no(CodeOff)
	case sub.State != job.Failed:
		return no(CodeNotFailed)
	case !FailedForGood(sub.Reason):
		return no(CodeNotForGood)
	case sub.LeftFailed:
		return no(CodeUserRetried)
	case sub.CategoryOff:
		return no(CodeCategoryOff)
	case sub.Origin != "" && !s.CompatJobs:
		return no(CodeCompatJob)
	}
	targets := s.Targets(string(sub.Kind))
	if len(targets) == 0 {
		return no(CodeProtocolNotSet)
	}
	if sub.Attempts >= s.MaxAttempts {
		return no(CodeAttemptsReached)
	}
	return Verdict{Eligible: true, Code: CodeEligible, Targets: slices.Clone(targets)}
}

// Jobs reads a job and what was recorded about it.
type Jobs interface {
	Get(ctx context.Context, id string) (job.Job, error)
	Origin(ctx context.Context, id string) (string, error)
	LeftFailed(ctx context.Context, id string) (bool, error)
}

// Categories reads a category.
type Categories interface {
	Get(ctx context.Context, name string) (categories.Category, error)
}

// Service decides eligibility from the stored setting and the stored job. It writes nothing, so
// with the setting off a failing job goes through exactly the path it did before.
type Service struct {
	KV         KV
	Jobs       Jobs
	Categories Categories
}

// Check decides whether job id qualifies now. attempts is how many other releases were tried for
// the download already (the retry chain, GONZBD-320, keeps that count).
func (v *Service) Check(ctx context.Context, id string, attempts int) (Verdict, error) {
	s, err := Load(ctx, v.KV)
	if err != nil {
		return Verdict{}, err
	}
	if !s.Enabled {
		return Verdict{Code: CodeOff}, nil // nothing else is read
	}
	j, err := v.Jobs.Get(ctx, id)
	if err != nil {
		return Verdict{}, err
	}
	sub := Subject{State: j.State, Kind: j.Kind, Reason: j.Reason.Code, Attempts: attempts}
	if sub.Kind == "" {
		sub.Kind = job.KindNZB
	}
	if j.State == job.Failed {
		if sub.Origin, err = v.Jobs.Origin(ctx, id); err != nil {
			return Verdict{}, err
		}
		if sub.LeftFailed, err = v.Jobs.LeftFailed(ctx, id); err != nil {
			return Verdict{}, err
		}
		c, err := v.Categories.Get(ctx, j.Category)
		switch {
		case err == nil:
			sub.CategoryOff = c.CrossRetryOff
		case errors.Is(err, categories.ErrNotFound):
		default:
			return Verdict{}, err
		}
	}
	return Evaluate(s, sub), nil
}
