package engine

import (
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nntptest"
)

func bodyRequests(s *nntptest.Server) int {
	n := 0
	for _, c := range s.Stats().BodyRequests {
		n += c
	}
	return n
}

// TestRetentionSkip: with the option on, a server is not asked for articles
// older than its retention, not even when no other server has them (they are
// then missing and the job fails); with it off, the default, the same server
// is still asked as the last resort, as before.
// Fails if: the option is ignored, it also skips articles within retention, or
// the default stopped asking a server that is the only one with the articles.
func TestRetentionSkip(t *testing.T) {
	old := time.Now().AddDate(0, 0, -400).Unix()
	cases := []struct {
		name      string
		skip      bool
		date      int64
		retention int
		wantAsked bool
	}{
		{"on, older than retention: not asked", true, old, 100, false},
		{"on, within retention: asked", true, old, 1000, true},
		{"on, no retention: asked", true, old, 0, true},
		{"on, no date: asked", true, 0, 100, true},
		{"off, older than retention: asked as the last resort", false, old, 100, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			v := newEnv(t)
			rel := dated(smallRelease(81), tc.date)
			only := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
			v.servers.set(dl.Server{
				ID: "s1", Name: "Only", Slots: 2, RetentionDays: tc.retention, SkipPastRetention: tc.skip,
				Fetcher: newConnFetcher(t, only.Addr(), 2),
			})
			// A second, unrelated server that skips everything keeps the job from
			// failing early, so the test sees the routing and not the early check.
			other := nntptest.NewServer(t, nntptest.Options{})
			v.servers.set(append(v.servers.Eligible(), dl.Server{
				ID: "s2", Name: "Other", Slots: 1, Fallback: true,
				Fetcher: newConnFetcher(t, other.Addr(), 1),
			})...)
			j := v.submit("Skip", rel)
			v.start(v.engine(nil))
			d := v.waitState(j.ID, wait, job.Completed, job.Failed)
			asked := bodyRequests(only)
			if tc.wantAsked {
				if asked == 0 {
					t.Fatal("the server was never asked")
				}
				if d.State != job.Completed {
					t.Fatalf("state %s: %s", d.State, d.Explanation)
				}
				return
			}
			if asked != 0 {
				t.Fatalf("the server was asked for %d articles older than its retention", asked)
			}
		})
	}
}

// TestPastRetentionFailsEarly: a job whose files are all older than the
// retention of every server, each set to skip such articles, fails at once
// with the code past_retention and requests nothing. One server that can be
// asked, or one file that can, lets the job run.
// Fails if: the job downloads anyway, fails with another code, asks a server,
// or fails although some server (or file) can still be asked.
func TestPastRetentionFailsEarly(t *testing.T) {
	old := time.Now().AddDate(0, 0, -400).Unix()
	t.Run("every server skips", func(t *testing.T) {
		v := newEnv(t)
		rel := dated(smallRelease(82), old)
		a := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
		b := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
		v.servers.set(
			dl.Server{ID: "s1", Name: "A", Slots: 2, RetentionDays: 100, SkipPastRetention: true, Fetcher: newConnFetcher(t, a.Addr(), 2)},
			dl.Server{ID: "s2", Name: "B", Slots: 2, Fallback: true, RetentionDays: 200, SkipPastRetention: true, Fetcher: newConnFetcher(t, b.Addr(), 2)},
		)
		j := v.submit("Too old", rel)
		v.start(v.engine(nil))
		d := v.waitState(j.ID, wait, job.Completed, job.Failed)
		if d.State != job.Failed {
			t.Fatalf("state %s, want failed", d.State)
		}
		var code string
		if err := v.st.Read().QueryRowContext(t.Context(), `SELECT failure_code FROM jobs WHERE id = ?`, j.ID).Scan(&code); err != nil {
			t.Fatal(err)
		}
		if code != string(job.CodePastRetention) {
			t.Fatalf("failure code %q, want past_retention (%s)", code, d.Explanation)
		}
		if n := bodyRequests(a) + bodyRequests(b); n != 0 {
			t.Fatalf("%d articles were requested", n)
		}
	})
	t.Run("a server without the option runs the job", func(t *testing.T) {
		v := newEnv(t)
		rel := dated(smallRelease(83), old)
		a := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
		b := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
		v.servers.set(
			dl.Server{ID: "s1", Name: "A", Slots: 2, RetentionDays: 100, SkipPastRetention: true, Fetcher: newConnFetcher(t, a.Addr(), 2)},
			dl.Server{ID: "s2", Name: "B", Slots: 2, Fallback: true, RetentionDays: 100, Fetcher: newConnFetcher(t, b.Addr(), 2)},
		)
		j := v.submit("Last resort", rel)
		v.start(v.engine(nil))
		if d := v.waitState(j.ID, wait, job.Completed, job.Failed); d.State != job.Completed {
			t.Fatalf("state %s: %s", d.State, d.Explanation)
		}
		if n := bodyRequests(a); n != 0 {
			t.Fatalf("the skipping server was asked for %d articles", n)
		}
	})
}
