package engine

// Failing hopeless jobs early (SABnzbd's fail_hopeless_jobs, on by default).
//
// A job whose articles are gone from every server only wastes the time and
// the connections that the next job could use: the download phase ends in a
// failure whatever the rest brings. When the articles that every eligible
// server answered "missing" for exceed what the job can lose, the engine
// stops downloading and fails the job with download.cannot_complete.
//
// SABnzbd decides in nzb/object.py (NzbObject.remove_article):
//
//	if not success and job_can_succeed and not self.reuse and cfg.fail_hopeless_jobs():
//	    job_can_succeed, _ = self.check_availability_ratio()
//
// and check_availability_ratio lets a job lose up to MAX_BAD_ARTICLES = 5
// articles before the byte ratio of what is missing against what PAR2 can
// repair (req_completion_rate 100.2 %) decides. gonzbd applies the same
// tolerance and uses its own, exact measure of what PAR2 repairs: an article
// of a file that PAR2 covers is never counted here, because the recovery
// bookkeeping (par2.go, par2Step) stops the job when the damaged blocks exceed
// the recovery blocks the NZB offers. Every other article that is missing on
// every server stays missing, and the finished download would fail the job on
// it (failureReason), so stopping at the sixth of them loses nothing.
//
// Only articles the servers said are not there count (allMissing): errors,
// servers that are down and corrupt articles are not "gone", and never stop a
// job. The source files stay where they are, so a retry (for instance after
// adding a server) resumes from them.

import (
	"fmt"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
)

// hopelessTolerance is how many articles a job without recovery data may lose
// before it is hopeless: SABnzbd's MAX_BAD_ARTICLES.
const hopelessTolerance = 5

// hopelessEvery bounds how often the segments are counted.
const hopelessEvery = 250 * time.Millisecond

// failHopeless reports whether the setting is on; without an Options hook it
// is, as in SABnzbd.
func (e *Engine) failHopeless() bool {
	return e.o.FailHopeless == nil || e.o.FailHopeless()
}

// hopelessStep runs once per scheduler iteration. It stops the job when the
// articles missing on every server cannot be made up for.
func (r *jobRun) hopelessStep() {
	if !r.hopeDirty.Load() || time.Since(r.hopeAt) < hopelessEvery || !r.e.failHopeless() {
		return
	}
	if p := r.p2; p != nil && !p.off.Load() && !p.gateOpen.Load() {
		return // which files PAR2 covers is not known yet
	}
	r.hopeDirty.Store(false)
	r.hopeAt = time.Now()
	lost := r.lostArticles()
	if lost <= hopelessTolerance {
		return
	}
	why := fmt.Sprintf("%d of %d articles are missing on every server and the job cannot be completed; stopped early", lost, r.total)
	r.failWhy, r.failReason = why, job.NewReason(job.ReasonCannotComplete, "missing", lost, "total", r.total)
	r.fail(fmt.Errorf("%s", why))
}

// lostArticles counts the articles missing on every server whose absence PAR2
// cannot make up for.
func (r *jobRun) lostArticles() int {
	n := 0
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, s := range r.segs {
		if s.phase == phDead && allMissing(s) && !r.par2Covers(s.file) {
			n++
		}
	}
	return n
}
