package engine

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/anacrolix/torrent"

	"github.com/piwi3910/gonzo/internal/debrid"
	"github.com/piwi3910/gonzo/internal/debrid/debridtest"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/outbound"
	"github.com/piwi3910/gonzo/internal/torrentdl"
	"github.com/piwi3910/gonzo/internal/torrentdl/torrenttest"
)

// remoteLog records the states the service reported while a job ran.
type remoteLog struct {
	mu   sync.Mutex
	seen []string
	pct  map[string]float64
}

func (l *remoteLog) Publish(_, _ string, data any) {
	p, ok := data.(Progress)
	if !ok || p.Remote == "" {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.pct == nil {
		l.pct = map[string]float64{}
	}
	if n := len(l.seen); n == 0 || l.seen[n-1] != p.Remote {
		l.seen = append(l.seen, p.Remote)
	}
	l.pct[p.Remote] = p.RemotePercent
}

func (l *remoteLog) states() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]string(nil), l.seen...)
}

// debridEnv adds an account of svc, backed by a fake, to the environment.
func (v *env) debridEnv(svc debrid.Service, fake *debridtest.Fake) (*debrid.Manager, string) {
	v.t.Helper()
	acc := debrid.NewAccounts(v.st)
	a, err := acc.Create(context.Background(), debrid.Account{Name: "acct", Service: svc, Token: debridtest.Token})
	if err != nil {
		v.t.Fatal(err)
	}
	return debrid.NewManager(debrid.Options{
		Accounts: acc,
		HTTP:     debrid.NewHTTPClient(outbound.Guard{AllowPrivate: func(context.Context) bool { return true }}, nil),
		BaseURL:  func(debrid.Service) string { return fake.BaseURL() },
	}), a.ID
}

func (v *env) debridOptions(m *debrid.Manager, ev *remoteLog) func(*Options) {
	return func(o *Options) {
		o.HTTP = v.httpDownloader()
		o.Debrid = m
		o.DebridPoll = 5 * time.Millisecond
		if ev != nil {
			o.Events = ev
		}
	}
}

func (v *env) submitDebrid(name string, src job.DebridSource) job.Job {
	v.t.Helper()
	js, err := v.repo.SubmitBatch(context.Background(), []job.NewJob{{Name: name, Kind: job.KindDebrid, Debrid: &src}})
	if err != nil {
		v.t.Fatal(err)
	}
	return js[0]
}

// TestDebridFlow: a magnet, a .torrent file and a hoster link sent to a debrid account are added at the
// service once, the service's progress shows while it works, the resulting files are downloaded by the
// HTTP downloader into the job folder and published, and only then is the item deleted at the service.
func TestDebridFlow(t *testing.T) {
	for _, svc := range debrid.Services {
		for _, input := range []string{job.DebridMagnet, job.DebridTorrent, job.DebridLink} {
			if input == job.DebridLink && svc == debrid.TorBox {
				continue // a hoster link at TorBox is a web download, covered by the client test
			}
			t.Run(string(svc)+"/"+input, func(t *testing.T) {
				v := newEnv(t)
				fake := debridtest.New(t, svc)
				a, b := httpData(300_000, 1), httpData(150_000, 2)
				fake.Files["a.bin"], fake.Files["b.bin"] = a, b
				fake.Hosters["https://hoster.example/f/1"] = "a.bin"
				fake.DownloadingPolls = 2
				m, acct := v.debridEnv(svc, fake)
				src := job.DebridSource{AccountID: acct, Input: input}
				switch input {
				case job.DebridMagnet:
					src.Magnet = "magnet:?xt=urn:btih:0123456789abcdef&tr=http%3A%2F%2Ftracker.example%2Fa%3Fpasskey%3DPASSKEY"
				case job.DebridTorrent:
					src.Torrent = []byte("d4:infod4:name1:xee")
				default:
					src.Magnet = "https://hoster.example/f/1"
				}
				j := v.submitDebrid("Release", src)
				ev := &remoteLog{}
				cleaner := debrid.NewCleaner(v.repo, m, slog.Default())
				v.repo.OnChange(cleaner.Observe)
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				go cleaner.Run(ctx)
				v.start(v.engine(v.debridOptions(m, ev)))

				done := v.waitState(j.ID, wait, job.Completed, job.Failed)
				if done.State != job.Completed {
					t.Fatalf("state %s: %s", done.State, done.Explanation)
				}
				want := map[string][]byte{"a.bin": a, "b.bin": b}
				if input == job.DebridLink {
					want = map[string][]byte{"a.bin": a}
				}
				for name, data := range want {
					got, err := os.ReadFile(filepath.Join(v.comp, "Release", name)) //nolint:gosec // test path
					if err != nil || string(got) != string(data) {
						t.Errorf("%s: %v, equal %v", name, err, string(got) == string(data))
					}
				}
				entries, _ := os.ReadDir(filepath.Join(v.comp, "Release"))
				if len(entries) != len(want) {
					t.Errorf("published %d files, want %d", len(entries), len(want))
				}

				added, _ := fake.Snapshot()
				if input != job.DebridLink && len(added) != 1 {
					t.Errorf("the item was added %d times: %v", len(added), added)
				}
				if input != job.DebridLink {
					states := ev.states()
					if len(states) < 3 || states[0] != "queued" || states[1] != "downloading" || states[len(states)-1] != "ready" {
						t.Errorf("service states shown: %v", states)
					}
				}
				if done.Bytes != int64(len(a))+func() int64 {
					if input == job.DebridLink {
						return 0
					}
					return int64(len(b))
				}() {
					t.Errorf("job size %d", done.Bytes)
				}

				// The item is deleted at the service after the job is published (a hoster link leaves
				// nothing there), never before: the job is completed by now.
				if input != job.DebridLink {
					deadline := time.Now().Add(wait)
					for {
						if _, deleted := fake.Snapshot(); len(deleted) == 1 {
							break
						}
						if time.Now().After(deadline) {
							t.Fatal("the item was not deleted at the service")
						}
						time.Sleep(10 * time.Millisecond)
					}
				}
				// No token or address is kept in what the job shows.
				full := v.state(j.ID)
				for _, text := range []string{full.Source, full.Explanation, full.Name} {
					if strings.Contains(text, "PASSKEY") || strings.Contains(text, debridtest.Token) {
						t.Errorf("a secret shows in %q", text)
					}
				}
			})
		}
	}
}

// TestDebridResumesAfterRestart: the id of the item is recorded before the first poll, so a restart
// continues polling it and does not add the torrent a second time.
func TestDebridResumesAfterRestart(t *testing.T) {
	v := newEnv(t)
	fake := debridtest.New(t, debrid.RealDebrid)
	fake.Files["a.bin"] = httpData(100_000, 3)
	fake.QueuedPolls, fake.DownloadingPolls = 1000, 0 // the service stays busy
	m, acct := v.debridEnv(debrid.RealDebrid, fake)
	j := v.submitDebrid("Resumed", job.DebridSource{AccountID: acct, Input: job.DebridMagnet, Magnet: "magnet:?xt=urn:btih:abc"})
	stop := v.start(v.engine(v.debridOptions(m, nil)))

	deadline := time.Now().Add(wait)
	for {
		if src, err := v.repo.DebridSource(context.Background(), j.ID); err == nil && src.RemoteID != "" && src.RemoteStatus != "" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the item id was not recorded")
		}
		time.Sleep(5 * time.Millisecond)
	}
	stop()

	// A new process: the service is ready now.
	fake.SetQueuedPolls(0)
	v.reopen()
	m2 := debrid.NewManager(debrid.Options{
		Accounts: debrid.NewAccounts(v.st),
		HTTP:     debrid.NewHTTPClient(outbound.Guard{AllowPrivate: func(context.Context) bool { return true }}, nil),
		BaseURL:  func(debrid.Service) string { return fake.BaseURL() },
	})
	e := v.engine(v.debridOptions(m2, nil))
	if _, err := e.Reconcile(context.Background()); err != nil {
		t.Fatal(err)
	}
	v.start(e)
	done := v.waitState(j.ID, wait, job.Completed, job.Failed)
	if done.State != job.Completed {
		t.Fatalf("state %s: %s", done.State, done.Explanation)
	}
	if added, _ := fake.Snapshot(); len(added) != 1 {
		t.Errorf("the magnet was added %d times", len(added))
	}
}

// TestDebridServiceErrorFailsClearly: an item the service gives up on fails the job with the service's
// reason, a refused token fails it with a text that names the account, and a link the service cannot
// handle fails it too.
func TestDebridServiceErrorFailsClearly(t *testing.T) {
	v := newEnv(t)
	fake := debridtest.New(t, debrid.AllDebrid)
	fake.Files["a.bin"] = []byte("x")
	fake.FailItems = true
	m, acct := v.debridEnv(debrid.AllDebrid, fake)
	j := v.submitDebrid("Dead", job.DebridSource{AccountID: acct, Input: job.DebridMagnet, Magnet: "magnet:?xt=urn:btih:abc"})
	bad := v.submitDebrid("Unknown hoster", job.DebridSource{AccountID: acct, Input: job.DebridLink, Magnet: "https://hoster.example/none"})
	v.start(v.engine(v.debridOptions(m, nil)))
	done := v.waitState(j.ID, wait, job.Completed, job.Failed)
	if done.State != job.Failed || !strings.Contains(done.Explanation, "no peers") {
		t.Errorf("dead item: %s %q", done.State, done.Explanation)
	}
	if src, _ := v.repo.DebridSource(context.Background(), j.ID); src.RemoteID != "" {
		t.Errorf("a failed item is remembered (%q): a retry would poll a dead item", src.RemoteID)
	}
	if _, deleted := fake.Snapshot(); len(deleted) != 1 {
		t.Errorf("the failed item was not deleted at the service: %v", deleted)
	}
	d2 := v.waitState(bad.ID, wait, job.Completed, job.Failed)
	if d2.State != job.Failed || !strings.Contains(d2.Explanation, "not supported") {
		t.Errorf("unsupported link: %s %q", d2.State, d2.Explanation)
	}
}

type failoverLog struct {
	mu     sync.Mutex
	events []string
}

func (l *failoverLog) record(_ job.Job, from, to, reason string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.events = append(l.events, from+" -> "+to+": "+reason)
}

func (l *failoverLog) list() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]string(nil), l.events...)
}

// TestDebridFailover: a job whose account fails before its transfer starts (the token is refused, the
// service fails the item) moves to the next account of its group, with the reason reported, and
// finishes there; every account is tried once, so a group that fails everywhere fails the job. A job
// whose transfer already started stays on its account: it fails (or resumes) by the usual rules, and
// a job without a group never moves.
func TestDebridFailover(t *testing.T) {
	data := httpData(120_000, 7)
	magnet := "magnet:?xt=urn:btih:0123456789abcdef"
	setup := func(t *testing.T, mainToken string, mainFake, backupFake *debridtest.Fake) (*env, *debrid.Manager, []string, *failoverLog) {
		t.Helper()
		v := newEnv(t)
		acc := debrid.NewAccounts(v.st)
		urls := map[debrid.Service]string{mainFake.Svc: mainFake.BaseURL(), backupFake.Svc: backupFake.BaseURL()}
		var ids []string
		for _, a := range []debrid.Account{
			{Name: "main", Service: mainFake.Svc, Token: mainToken},
			{Name: "backup", Service: backupFake.Svc, Token: debridtest.Token},
		} {
			got, err := acc.Create(context.Background(), a)
			if err != nil {
				t.Fatal(err)
			}
			ids = append(ids, got.ID)
		}
		m := debrid.NewManager(debrid.Options{
			Accounts: acc,
			HTTP:     debrid.NewHTTPClient(outbound.Guard{AllowPrivate: func(context.Context) bool { return true }}, nil),
			BaseURL:  func(s debrid.Service) string { return urls[s] },
		})
		return v, m, ids, &failoverLog{}
	}
	run := func(v *env, m *debrid.Manager, fl *failoverLog) {
		v.start(v.engine(func(o *Options) {
			v.debridOptions(m, nil)(o)
			o.OnDebridFailover = fl.record
		}))
	}

	t.Run("refused token", func(t *testing.T) {
		rd, ad := debridtest.New(t, debrid.RealDebrid), debridtest.New(t, debrid.AllDebrid)
		ad.Files["a.bin"] = data
		v, m, ids, fl := setup(t, "wrong-token", rd, ad)
		j := v.submitDebrid("Moves", job.DebridSource{AccountID: ids[0], Group: ids, Input: job.DebridMagnet, Magnet: magnet})
		run(v, m, fl)
		done := v.waitState(j.ID, wait, job.Completed, job.Failed)
		if done.State != job.Completed {
			t.Fatalf("state %s: %s", done.State, done.Explanation)
		}
		got, err := os.ReadFile(filepath.Join(v.comp, "Moves", "a.bin")) //nolint:gosec // test path
		if err != nil || string(got) != string(data) {
			t.Errorf("the file at the second account: %v", err)
		}
		ev := fl.list()
		if len(ev) != 1 || !strings.Contains(ev[0], "main -> backup") || !strings.Contains(ev[0], "refused the API token") {
			t.Errorf("failover events = %v", ev)
		}
		if added, _ := ad.Snapshot(); len(added) != 1 {
			t.Errorf("the second account was given the item %d times", len(added))
		}
		if added, _ := rd.Snapshot(); len(added) != 0 {
			t.Errorf("the refused account was given the item: %v", added)
		}
		src, _ := v.repo.DebridSource(context.Background(), j.ID)
		if src.AccountID != ids[1] || len(src.Tried) != 1 || src.Tried[0] != ids[0] {
			t.Errorf("recorded account %s tried %v, want %s after %s", src.AccountID, src.Tried, ids[1], ids[0])
		}
	})

	t.Run("item failed at the service", func(t *testing.T) {
		rd, ad := debridtest.New(t, debrid.RealDebrid), debridtest.New(t, debrid.AllDebrid)
		rd.FailItems = true
		ad.Files["a.bin"] = data
		v, m, ids, fl := setup(t, debridtest.Token, rd, ad)
		j := v.submitDebrid("Dead there", job.DebridSource{AccountID: ids[0], Group: ids, Input: job.DebridMagnet, Magnet: magnet})
		run(v, m, fl)
		if done := v.waitState(j.ID, wait, job.Completed, job.Failed); done.State != job.Completed {
			t.Fatalf("state %s: %s", done.State, done.Explanation)
		}
		if ev := fl.list(); len(ev) != 1 {
			t.Errorf("failover events = %v", ev)
		}
		if _, deleted := rd.Snapshot(); len(deleted) != 1 {
			t.Errorf("the failed item was not deleted at the first service: %v", deleted)
		}
	})

	t.Run("every account fails", func(t *testing.T) {
		rd, ad := debridtest.New(t, debrid.RealDebrid), debridtest.New(t, debrid.AllDebrid)
		rd.FailItems, ad.FailItems = true, true
		v, m, ids, fl := setup(t, debridtest.Token, rd, ad)
		j := v.submitDebrid("Nowhere", job.DebridSource{AccountID: ids[0], Group: ids, Input: job.DebridMagnet, Magnet: magnet})
		run(v, m, fl)
		done := v.waitState(j.ID, wait, job.Completed, job.Failed)
		if done.State != job.Failed {
			t.Fatalf("state %s", done.State)
		}
		if ev := fl.list(); len(ev) != 1 {
			t.Errorf("each account is tried once, so one move: %v", ev)
		}
	})

	t.Run("no group", func(t *testing.T) {
		rd, ad := debridtest.New(t, debrid.RealDebrid), debridtest.New(t, debrid.AllDebrid)
		ad.Files["a.bin"] = data
		v, m, ids, fl := setup(t, "wrong-token", rd, ad)
		j := v.submitDebrid("Alone", job.DebridSource{AccountID: ids[0], Input: job.DebridMagnet, Magnet: magnet})
		run(v, m, fl)
		if done := v.waitState(j.ID, wait, job.Completed, job.Failed); done.State != job.Failed {
			t.Fatalf("state %s", done.State)
		}
		if ev := fl.list(); len(ev) != 0 {
			t.Errorf("a job without a group moved: %v", ev)
		}
	})

	t.Run("started before a restart", func(t *testing.T) {
		// The transfer began in an earlier run (the first file's address was handed to the downloader);
		// when the account fails now the job does not move: the usual retry rules apply.
		rd, ad := debridtest.New(t, debrid.RealDebrid), debridtest.New(t, debrid.AllDebrid)
		ad.Files["a.bin"] = data
		v, m, ids, fl := setup(t, "wrong-token", rd, ad)
		j := v.submitDebrid("Began", job.DebridSource{AccountID: ids[0], Group: ids, Input: job.DebridMagnet, Magnet: magnet})
		if err := v.repo.SetDebridFileURL(context.Background(), j.ID, "https://files.example/a.bin"); err != nil {
			t.Fatal(err)
		}
		run(v, m, fl)
		if done := v.waitState(j.ID, wait, job.Completed, job.Failed); done.State != job.Failed {
			t.Fatalf("state %s", done.State)
		}
		if ev := fl.list(); len(ev) != 0 {
			t.Errorf("a started job moved: %v", ev)
		}
	})

	t.Run("mid-transfer", func(t *testing.T) {
		rd, ad := debridtest.New(t, debrid.RealDebrid), debridtest.New(t, debrid.AllDebrid)
		rd.Files["a.bin"], ad.Files["a.bin"] = data, data
		rd.SetDownloadStatus(404) // the files cannot be fetched once the service hands out the addresses
		v, m, ids, fl := setup(t, debridtest.Token, rd, ad)
		j := v.submitDebrid("Stays", job.DebridSource{AccountID: ids[0], Group: ids, Input: job.DebridMagnet, Magnet: magnet})
		run(v, m, fl)
		done := v.waitState(j.ID, wait, job.Completed, job.Failed)
		if done.State != job.Failed {
			t.Fatalf("state %s: %s", done.State, done.Explanation)
		}
		if ev := fl.list(); len(ev) != 0 {
			t.Errorf("a job moved after its transfer started: %v", ev)
		}
		if added, _ := ad.Snapshot(); len(added) != 0 {
			t.Errorf("the second account was used: %v", added)
		}
		src, _ := v.repo.DebridSource(context.Background(), j.ID)
		if !src.Started || src.AccountID != ids[0] {
			t.Errorf("started %v on %s, want started on %s", src.Started, src.AccountID, ids[0])
		}
		if err := v.repo.SetDebridAccount(context.Background(), j.ID, ids[1], nil); !errors.Is(err, job.ErrDebridStarted) {
			t.Errorf("moving a started job: %v", err)
		}
	})
}

// TestDebridUncachedWaitLimit (GONZBD-294): a job that was sent to the service for an item that is not
// cached waits for it only as long as its limit says. Then the item is deleted at the service and the job
// takes the next step of its route list: the BitTorrent client (the job becomes a torrent job, goes on
// and completes, and its route says why), or it fails with a reason that names the service and the limit
// when no step is left. A job without a limit keeps waiting.
// Fails if the job waits for ever, is moved before its limit, keeps its item at the service, is lost when
// the next step is the torrent client, or fails without saying so.
func TestDebridUncachedWaitLimit(t *testing.T) {
	t.Run("moves on to the BitTorrent client", func(t *testing.T) {
		v := newEnv(t)
		files := map[string][]byte{"ep1.mkv": remoteData(120_000, 51)}
		sw := torrenttest.New(t, "Show", files, 32<<10)
		fake := debridtest.New(t, debrid.TorBox)
		fake.QueuedPolls = 100000 // the service never gets there
		m, acct := v.debridEnv(debrid.TorBox, fake)
		dl := v.torrentDownloader(func(o *torrentdl.Options) { o.Client = func(c *torrent.ClientConfig) { c.DisableIPv6 = true } })
		start := time.Now()
		js, err := v.repo.SubmitBatch(context.Background(), []job.NewJob{{
			Name: "Show", Kind: job.KindDebrid,
			Debrid: &job.DebridSource{AccountID: acct, Input: job.DebridTorrent, Torrent: sw.Torrent, UncachedWait: 1, After: []string{"torrent"}},
			Route:  &job.Route{Route: "debrid", Cache: "not_cached", Code: "not_cached", Reason: "sent anyway", Service: "TorBox", RuleID: "rule_a", RuleName: "Big packs"},
		}})
		if err != nil {
			t.Fatal(err)
		}
		eng := v.engine(func(o *Options) {
			v.debridOptions(m, nil)(o)
			o.Torrent = dl
			o.Limits = func() SpeedLimits { return SpeedLimits{} }
		})
		v.start(eng)
		done := v.waitState(js[0].ID, 30*time.Second, job.Completed, job.Failed)
		if done.State != job.Completed {
			t.Fatalf("state %s: %s", done.State, done.Explanation)
		}
		if took := time.Since(start); took < time.Second {
			t.Errorf("the job moved on after %s, before its limit of 1s", took)
		}
		got, err := v.repo.Get(context.Background(), js[0].ID)
		if err != nil || got.Kind != job.KindTorrent {
			t.Errorf("the job is %s (%v), want a torrent job", got.Kind, err)
		}
		rt, ok, _ := v.repo.Route(context.Background(), js[0].ID)
		if !ok || rt.Route != "torrent" || rt.Code != debrid.ReasonUncachedWaitExpired || rt.RuleName != "Big packs" || !strings.Contains(rt.Reason, "1s") {
			t.Errorf("route %+v", rt)
		}
		if _, deleted := fake.Snapshot(); len(deleted) != 1 {
			t.Errorf("the item at the service was not deleted: %v", deleted)
		}
		if _, err := v.repo.DebridSource(context.Background(), js[0].ID); !errors.Is(err, job.ErrNoDebridSource) {
			t.Errorf("the moved job still has a debrid source: %v", err)
		}
		if b, err := os.ReadFile(filepath.Join(v.comp, "Show", "ep1.mkv")); err != nil || !bytes.Equal(b, files["ep1.mkv"]) {
			t.Errorf("published file: %v", err)
		}
	})
	t.Run("fails clearly when no step is left", func(t *testing.T) {
		v := newEnv(t)
		fake := debridtest.New(t, debrid.TorBox)
		fake.QueuedPolls = 100000
		m, acct := v.debridEnv(debrid.TorBox, fake)
		j := v.submitDebrid("Stuck", job.DebridSource{AccountID: acct, Input: job.DebridMagnet, Magnet: "magnet:?xt=urn:btih:abc", UncachedWait: 1, After: []string{"refuse"}})
		v.start(v.engine(v.debridOptions(m, nil)))
		done := v.waitState(j.ID, 30*time.Second, job.Completed, job.Failed)
		if done.State != job.Failed || !strings.Contains(done.Explanation, "TorBox") || !strings.Contains(done.Explanation, "1s") || !strings.Contains(done.Explanation, "route list") {
			t.Errorf("state %s: %q", done.State, done.Explanation)
		}
		if _, deleted := fake.Snapshot(); len(deleted) != 1 {
			t.Errorf("the item at the service was not deleted: %v", deleted)
		}
	})
	t.Run("no limit keeps waiting", func(t *testing.T) {
		v := newEnv(t)
		fake := debridtest.New(t, debrid.TorBox)
		fake.QueuedPolls = 100000
		m, acct := v.debridEnv(debrid.TorBox, fake)
		j := v.submitDebrid("Patient", job.DebridSource{AccountID: acct, Input: job.DebridMagnet, Magnet: "magnet:?xt=urn:btih:abc", After: []string{"refuse"}})
		v.start(v.engine(v.debridOptions(m, nil)))
		time.Sleep(1500 * time.Millisecond)
		if got, _ := v.repo.Get(context.Background(), j.ID); got.State == job.Failed || got.State == job.Completed {
			t.Errorf("a job without a limit ended: %s %q", got.State, got.Explanation)
		}
	})
}
