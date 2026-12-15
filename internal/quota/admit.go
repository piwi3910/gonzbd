package quota

import (
	"fmt"
	"strings"

	"github.com/piwi3910/gonzbd/internal/engine"
	"github.com/piwi3910/gonzbd/internal/job"
)

// Hold kinds, as the engine's Admitter.Kind and the API's held_by.kind name them.
const (
	KindQuota     = "quota"
	KindUserLimit = "user_limit"
)

// Admitters are the quota's two predicates for the engine (Options.Admitters): the allowance and
// the limit of jobs at once. Both read memory only.
func (t *Tracker) Admitters() []engine.Admitter {
	return []engine.Admitter{allowance{t}, jobsAtOnce{t}}
}

// allowance holds the jobs of a user whose allowance is used up, and the queued job that would
// not fit in what is left. A job larger than the whole allowance can never fit, so it starts
// while some allowance is left and is stopped when the allowance is used up: it then continues
// in the next period from its checkpoints.
type allowance struct{ t *Tracker }

func (allowance) Kind() string { return KindQuota }

func (a allowance) Admit(j job.Job, _ *engine.AdmitSnapshot) (bool, string) {
	s := a.t.Status(j.OwnerID)
	if !s.Limited || s.Lifted {
		return true, ""
	}
	if s.Used >= s.Bytes {
		return false, usedUp(s)
	}
	if j.Bytes > 0 && j.Bytes <= s.Bytes && s.Used+j.Bytes > s.Bytes {
		return false, fmt.Sprintf("Would exceed the download allowance: %s of %s per %s left, the job is %s; it starts when the allowance renews",
			size(s.Remaining), size(s.Bytes), s.Period, size(j.Bytes))
	}
	return true, ""
}

func (a allowance) AdmitRunning(owner int64) (bool, string) {
	s := a.t.Status(owner)
	if s.Exceeded {
		return false, usedUp(s)
	}
	return true, ""
}

func usedUp(s Status) string {
	return fmt.Sprintf("Download allowance used up: %s per %s; it renews %s",
		size(s.Bytes), s.Period, s.ResetsAt.Format("2006-01-02 15:04"))
}

// jobsAtOnce makes a user's job wait while the user already has MaxJobs jobs downloading.
type jobsAtOnce struct{ t *Tracker }

func (jobsAtOnce) Kind() string { return KindUserLimit }

func (a jobsAtOnce) Admit(j job.Job, snap *engine.AdmitSnapshot) (bool, string) {
	s := a.t.Status(j.OwnerID)
	if s.MaxJobs > 0 && snap.RunningByOwner[j.OwnerID] >= s.MaxJobs {
		return false, fmt.Sprintf("Limit of %d jobs downloading at once for this user", s.MaxJobs)
	}
	return true, ""
}

// size writes a byte count with the unit of its size (powers of 1000, as the interface does).
func size(n int64) string {
	units := []string{"B", "kB", "MB", "GB", "TB", "PB"}
	f, i := float64(n), 0
	for f >= 1000 && i < len(units)-1 {
		f /= 1000
		i++
	}
	if i == 0 {
		return fmt.Sprintf("%d B", n)
	}
	return strings.TrimSuffix(fmt.Sprintf("%.1f", f), ".0") + " " + units[i]
}
