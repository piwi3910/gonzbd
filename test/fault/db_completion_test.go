package fault

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// (h) the database is locked at the worst moment: the output was published
// and recording the completion fails. The job must not be stranded in
// finalizing (it was, before the post-processing run was retried); it
// completes once the lock is gone, and the output is published exactly once.
func faultDatabaseLockedAtCompletion(t *testing.T) {
	t.Parallel()
	e := plain("Db.Locked.At.Completion", 84, 1, 300_000, 30_000)
	srv, _ := news(t, 0, e.rel)
	s := newSite(t)
	marker := filepath.Join(t.TempDir(), "held")
	p := s.start("GONZBD_TEST_HOLD=after-publish", "GONZBD_TEST_HOLD_FOR=500ms", "GONZBD_TEST_HOLD_MARKER="+marker)
	p.c.addServer(srv.Addr(), "news", "primary", 0)
	id := p.c.submit(e.name, e.rel.NZB)

	waitFor(t, "publication", 30*time.Second, func() bool { _, err := os.Stat(marker); return err == nil })
	unlock := lockDB(t, s) // the write that would complete the job now fails
	// The write waits out the busy timeout (5s configured; how long that takes
	// in fact depends on the platform's timers) and then fails. Hold the lock
	// until that failure is logged, however long it takes, then release it.
	waitFor(t, "the failed completion to be logged (post-processing stopped)", 90*time.Second, func() bool {
		return strings.Contains(p.logs.String(), `"post-processing stopped"`)
	})
	unlock()
	p.c.awaitCompleted(id, 60*time.Second)
	verifyOutput(t, s.complete(), e)
}
