package notify

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/job"
)

// heldHooks is a webhook channel that records the messages it is sent.
type heldHooks struct {
	mu   sync.Mutex
	msgs []Message
	srv  *httptest.Server
}

func newHeldHooks(t *testing.T) *heldHooks {
	t.Helper()
	h := &heldHooks{}
	h.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		var m Message
		if json.Unmarshal(b, &m) == nil {
			h.mu.Lock()
			h.msgs = append(h.msgs, m)
			h.mu.Unlock()
		}
	}))
	t.Cleanup(h.srv.Close)
	return h
}

func (h *heldHooks) got() []Message {
	h.mu.Lock()
	defer h.mu.Unlock()
	return slices.Clone(h.msgs)
}

// heldDispatcher runs a dispatcher with a channel "held" that subscribes to job.held, one that
// does not, and a window of window.
func heldDispatcher(t *testing.T, window time.Duration) (*Dispatcher, *heldHooks, *heldHooks) {
	t.Helper()
	repo, _ := newRepo(t)
	yes, no := newHeldHooks(t), newHeldHooks(t)
	err := repo.Replace(t.Context(), []Channel{
		{ID: "yes", Kind: KindWebhook, Name: "Held", Enabled: true, Events: []string{EventJobHeld}, Config: Config{URL: yes.srv.URL}},
		{ID: "no", Kind: KindWebhook, Name: "Failed only", Enabled: true, Events: []string{EventJobFailed}, Config: Config{URL: no.srv.URL}},
	})
	if err != nil {
		t.Fatal(err)
	}
	d := NewDispatcher(Options{Repo: repo, HeldWindow: window, Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
	go func() { _ = d.Run(t.Context()) }()
	return d, yes, no
}

// TestJobHeldEvent fails if a held job is not sent once through the channels that subscribe to
// job.held, with the reason and the kind of hold, if a channel that does not subscribe hears of it,
// if the same hold is sent twice, or if a hold that is on purpose (a backup copy) is announced.
func TestJobHeldEvent(t *testing.T) {
	d, yes, no := heldDispatcher(t, 30*time.Millisecond)
	reason := "the archive needs a password (x.part01.rar); give the job its password, then resume the job"
	d.JobHeld(HeldJob{ID: "j1", Name: "Show.S01E01", Kind: HoldPassword, Reason: reason})
	d.JobHeld(HeldJob{ID: "j1", Name: "Show.S01E01", Kind: HoldPassword, Reason: reason}) // the same hold again
	d.JobHeld(HeldJob{ID: "j2", Name: "Backup copy", Kind: HoldBackup, Reason: "waits for its original"})
	waitFor(t, "the held job to be sent", func() bool { return len(yes.got()) == 1 })
	time.Sleep(100 * time.Millisecond)
	got := yes.got()
	if len(got) != 1 {
		t.Fatalf("%d messages, want 1: %+v", len(got), got)
	}
	m := got[0]
	if m.Type != EventJobHeld || m.Hold != HoldPassword || m.TargetType != "job" || m.TargetID != "j1" ||
		m.Title != "Show.S01E01 is held" || m.Detail != reason || m.Level != "warn" {
		t.Errorf("message = %+v", m)
	}
	if n := len(no.got()); n != 0 {
		t.Errorf("a channel that does not subscribe to job.held got %d messages", n)
	}

	// The next hold of the same job is a new hold (it was resumed and held again).
	d.JobHeld(HeldJob{ID: "j1", Name: "Show.S01E01", Kind: HoldPassword, Reason: reason})
	waitFor(t, "the second hold to be sent", func() bool { return len(yes.got()) == 2 })
}

// TestJobHeldBurstSummary fails if a burst of holds is sent as many messages, if the summary does
// not count the jobs and say why they are held, if holds past the bound are lost from the count,
// if the window is stretched by each hold (the message is never more than one window late), or if
// a hold after the window is swallowed by it.
func TestJobHeldBurstSummary(t *testing.T) {
	d, yes, _ := heldDispatcher(t, 120*time.Millisecond)
	start := time.Now()
	kinds := []string{HoldPassword, HoldPassword, HoldUnwanted, HoldDiskFull, HoldDiskFull, HoldDiskFull}
	for i, k := range kinds {
		d.JobHeld(HeldJob{ID: fmt.Sprintf("j%d", i), Name: fmt.Sprintf("Job%d", i), Kind: k, Reason: "because"})
		time.Sleep(15 * time.Millisecond) // holds keep arriving while the window is open
	}
	waitFor(t, "the summary", func() bool { return len(yes.got()) >= 1 })
	if took := time.Since(start); took > 120*time.Millisecond+400*time.Millisecond {
		t.Errorf("the summary came after %s: the window must not grow with each hold", took)
	}
	time.Sleep(250 * time.Millisecond)
	got := yes.got()
	if len(got) != 1 {
		t.Fatalf("%d messages for one burst, want 1: %+v", len(got), got)
	}
	m := got[0]
	if m.Title != "6 jobs are held" || m.TargetType != "" || m.TargetID != "" || m.Hold != "" {
		t.Errorf("summary = %+v", m)
	}
	for _, want := range []string{"Password needed: 2", "Unwanted file: 1", "Disk full: 3", "Job0", "and 3 more"} {
		if !strings.Contains(m.Detail, want) {
			t.Errorf("summary detail %q lacks %q", m.Detail, want)
		}
	}

	// A burst past the bound is still counted in full, and the list in memory stays bounded.
	for i := range MaxHeldBatch + 25 {
		d.JobHeld(HeldJob{ID: fmt.Sprintf("b%d", i), Name: "B", Kind: HoldQuota, Reason: "q"})
	}
	d.held.mu.Lock()
	kept, extra := len(d.held.pending), d.held.extra
	d.held.mu.Unlock()
	if kept != MaxHeldBatch || extra != 25 {
		t.Errorf("kept %d and counted %d beyond, want %d and 25", kept, extra, MaxHeldBatch)
	}
	waitFor(t, "the second summary", func() bool { return len(yes.got()) == 2 })
	if m := yes.got()[1]; m.Title != fmt.Sprintf("%d jobs are held", MaxHeldBatch+25) || !strings.Contains(m.Detail, "Quota reached: 50") {
		t.Errorf("second summary = %+v", m)
	}
}

// TestJobHeldPushActions fails if a held job's push offers Resume for a reason where resuming can
// lose data or go past a limit (a full disk, a quota, an unwanted file, a health check, a kind that
// is not in the table), if it leaves Resume off the reasons where it is safe, if a summary of
// several holds carries a button, or if a viewer or an unknown device is given one.
func TestJobHeldPushActions(t *testing.T) {
	d := &Dispatcher{o: Options{Logger: slog.New(slog.NewTextHandler(io.Discard, nil))}}
	d.SetActionIssuer(&fakeIssuer{})
	admin, viewer, legacy := PushSub{ID: "dev1", UserID: 1}, PushSub{ID: "dev2", UserID: 2}, PushSub{ID: "dev3"}
	names := func(b []byte) string {
		var s []string
		for _, a := range actionsOf(t, b) {
			s = append(s, a.Action)
		}
		return strings.Join(s, ",")
	}
	one := func(kind string) Message {
		return heldMessage([]HeldJob{{ID: "j1", Name: "X", Kind: kind, Reason: "r"}}, 0)
	}
	want := map[string]string{
		HoldPassword: "resume,open", HoldDuplicate: "resume,open",
		HoldDiskFull: "", HoldQuota: "", HoldUnwanted: "", HoldHealth: "", HoldBackup: "", "something-new": "",
	}
	for kind, w := range want {
		if got := names(d.pushPayload(t.Context(), one(kind), admin)); got != w {
			t.Errorf("hold %q: buttons = %q, want %q", kind, got, w)
		}
	}
	for _, r := range HoldReasons {
		if (r.Kind == HoldDiskFull || r.Kind == HoldQuota) && (r.Resume || HoldResumable(r.Kind)) {
			t.Errorf("a %s hold offers Resume", r.Kind)
		}
		if r.Why == "" || r.Label == "" {
			t.Errorf("the %s row has no label or reason", r.Kind)
		}
	}
	// The token is for the job.
	if got := actionsOf(t, d.pushPayload(t.Context(), one(HoldPassword), admin)); got[0].Token != "tok-resume-dev1" {
		t.Errorf("token = %q", got[0].Token)
	}
	if got := names(d.pushPayload(t.Context(), heldMessage([]HeldJob{{ID: "a", Kind: HoldPassword}, {ID: "b", Kind: HoldPassword}}, 0), admin)); got != "" {
		t.Errorf("a summary has buttons %q", got)
	}
	for _, p := range []PushSub{viewer, legacy} {
		if got := names(d.pushPayload(t.Context(), one(HoldPassword), p)); got != "" {
			t.Errorf("device %s has buttons %q", p.ID, got)
		}
	}
	if pm := PushFor(one(HoldPassword)); pm.URL != "#/job/j1" || pm.Tag != "job-j1" || pm.Event != EventJobHeld {
		t.Errorf("push = %+v", pm)
	}
	if pm := PushFor(heldMessage([]HeldJob{{ID: "a"}, {ID: "b"}}, 0)); pm.URL != "#/downloads" {
		t.Errorf("summary push = %+v", pm)
	}
}

// TestHoldTableCoversJobHolds fails when a hold kind the job store knows is missing from the table
// of reasons: a new kind must be decided, once, before it can ever offer Resume.
func TestHoldTableCoversJobHolds(t *testing.T) {
	for _, k := range []string{job.HoldEncrypted, job.HoldUnwanted, job.HoldDuplicate, job.HoldBackup, job.HoldHealth, job.HoldQuota} {
		if !slices.ContainsFunc(HoldReasons, func(r HoldReason) bool { return r.Kind == k }) {
			t.Errorf("hold %q has no row in HoldReasons", k)
		}
	}
	if r := HoldReasonOf("brand-new"); !r.Notify || r.Resume {
		t.Errorf("an unknown hold = %+v, want announced and Open only", r)
	}
}

// TestHeldForUser fails if a user's device is told about a job it does not own, in a message of its
// own or in a summary, or if an admin's device does not get the whole summary.
func TestHeldForUser(t *testing.T) {
	owner := map[string]int64{"a1": 10, "a2": 10, "b1": 11}
	d := &Dispatcher{o: Options{PushVisible: func(_ context.Context, uid int64, m Message) bool {
		return uid == 1 || owner[m.TargetID] == uid // user 1 is an admin
	}}}
	batch := []HeldJob{{ID: "a1", Name: "A1", Kind: HoldPassword}, {ID: "b1", Name: "B1", Kind: HoldQuota}, {ID: "a2", Name: "A2", Kind: HoldDiskFull}}
	full := heldMessage(batch, 0)
	if m, ok := d.heldFor(t.Context(), batch, 0, full, PushSub{UserID: 1}); !ok || m.Title != "3 jobs are held" {
		t.Errorf("admin = %+v %v", m, ok)
	}
	if m, ok := d.heldFor(t.Context(), batch, 0, full, PushSub{UserID: 10}); !ok || m.Title != "2 jobs are held" || strings.Contains(m.Detail, "B1") {
		t.Errorf("user 10 = %+v %v, want a summary of its own two jobs", m, ok)
	}
	if m, ok := d.heldFor(t.Context(), batch, 0, full, PushSub{UserID: 11}); !ok || m.TargetID != "b1" || m.Hold != HoldQuota {
		t.Errorf("user 11 = %+v %v, want the one job it owns", m, ok)
	}
	if _, ok := d.heldFor(t.Context(), batch, 0, full, PushSub{UserID: 12}); ok {
		t.Error("a user that owns none was told")
	}
}

// TestHeldObserver fails if a user's own pause is announced as a hold, if one hold is announced
// more than once, if a hold already in the queue at start is news, if a disk that comes and goes is
// announced at every swing, or if a job that is held again after a resume is not.
func TestHeldObserver(t *testing.T) {
	holds := map[string]string{}
	var told []HeldJob
	obs := NewHeldObserver(func(_ context.Context, id string) (string, error) { return holds[id], nil }, func(h HeldJob) { told = append(told, h) })
	now := time.Now()
	j := func(id string, st job.State, age time.Duration) job.Job {
		return job.Job{ID: id, Name: id, State: st, Explanation: "why " + id, UpdatedAt: now.Add(-age)}
	}

	obs(j("user", job.Paused, 0)) // paused by hand: no hold
	holds["pw"] = job.HoldEncrypted
	obs(j("pw", job.Paused, 0))
	obs(j("pw", job.Paused, 0)) // another change while held
	obs(j("old", job.Paused, time.Hour))
	holds["old"] = job.HoldUnwanted
	obs(j("old", job.Paused, time.Hour)) // already held before this start
	if len(told) != 1 || told[0].ID != "pw" || told[0].Kind != HoldPassword || told[0].Reason != "why pw" {
		t.Fatalf("told = %+v, want only pw", told)
	}
	obs(j("pw", job.Queued, 0)) // resumed
	obs(j("pw", job.Paused, 0)) // held again
	if len(told) != 2 {
		t.Fatalf("a hold after a resume was not told: %+v", told)
	}

	obs(j("d", job.WaitingForSpace, 0))
	obs(j("d", job.Downloading, 0))
	obs(j("d", job.WaitingForSpace, 0)) // swings back and forth
	if len(told) != 3 || told[2].Kind != HoldDiskFull {
		t.Fatalf("the disk swing was told %d times: %+v", len(told)-2, told)
	}
	// A hold a quota places goes through Repo.Hold with job.HoldQuota and so reaches the same observer.
	holds["q"] = job.HoldQuota
	obs(j("q", job.Paused, 0))
	if len(told) != 4 || told[3].Kind != HoldQuota {
		t.Fatalf("a quota hold was not told: %+v", told)
	}
}

// TestHeldObserverOnRepo runs the observer on a real job store: Repo.Hold (what the pipeline, the
// intake checks and a quota call) is announced with its kind and reason, a pause by hand is not.
func TestHeldObserverOnRepo(t *testing.T) {
	_, st := newRepo(t)
	jobs := job.NewRepo(st)
	var mu sync.Mutex
	var told []HeldJob
	jobs.OnChange(NewHeldObserver(jobs.HoldOf, func(h HeldJob) { mu.Lock(); told = append(told, h); mu.Unlock() }))
	ctx := t.Context()
	mk := func(name string) job.Job {
		j, err := jobs.Create(ctx, job.NewJob{Name: name, Bytes: 10, NZB: []byte("<nzb/>")})
		if err != nil {
			t.Fatal(err)
		}
		if err := jobs.Transition(ctx, j.ID, job.Queued, ""); err != nil {
			t.Fatal(err)
		}
		return j
	}
	byHand, held, quota := mk("by hand"), mk("held"), mk("quota")
	if err := jobs.Pause(ctx, byHand.ID); err != nil {
		t.Fatal(err)
	}
	if err := jobs.Hold(ctx, held.ID, job.HoldEncrypted, "the archive needs a password"); err != nil {
		t.Fatal(err)
	}
	if err := jobs.Hold(ctx, quota.ID, job.HoldQuota, "the daily allowance is used"); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(told) != 2 || told[0].Kind != HoldPassword || told[0].Reason != "the archive needs a password" || told[1].Kind != HoldQuota || told[1].Name != "quota" {
		t.Errorf("told = %+v", told)
	}
}

// TestHeldEventStored fails if the log forgets the kind of hold of an event (a delivery sent again
// from the log would then offer other buttons), or if web push does not have job.held on by default.
func TestHeldEventStored(t *testing.T) {
	_, st := newRepo(t)
	l := NewLog(st)
	id, err := l.RecordEvent(t.Context(), heldMessage([]HeldJob{{ID: "j1", Name: "X", Kind: HoldPassword, Reason: "r", At: time.Now()}}, 0), "X")
	if err != nil {
		t.Fatal(err)
	}
	m, ok, err := l.Event(t.Context(), id)
	if err != nil || !ok || m.Hold != HoldPassword || m.Type != EventJobHeld || m.TargetID != "j1" {
		t.Fatalf("event = %+v %v %v", m, ok, err)
	}
	s, err := NewPushRepo(st).Settings(t.Context())
	if err != nil || !slices.Contains(s.Events, EventJobHeld) || !slices.Contains(s.Events, EventJobFailed) {
		t.Errorf("push events = %v %v, want job.held on next to the others", s.Events, err)
	}
}
