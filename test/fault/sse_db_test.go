package fault

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/store"
)

// ---- server-sent events ----

type sseFrame struct{ event, id, data string }

// stream is an open /api/v1/events connection.
type stream struct {
	cancel context.CancelFunc
	frames chan sseFrame // closed when the connection ends
}

// events connects to the live-update stream the way a browser does, with the
// session cookie and, when lastID is not empty, Last-Event-ID.
func (c *client) events(t *testing.T, lastID string) *stream {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	req, err := http.NewRequestWithContext(ctx, "GET", c.base+"/api/v1/events", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Accept", "text/event-stream")
	if lastID != "" {
		req.Header.Set("Last-Event-ID", lastID)
	}
	hc := &http.Client{Jar: c.hc.Jar} // no overall timeout: the stream is long-lived
	resp, err := hc.Do(req)
	if err != nil {
		cancel()
		t.Fatalf("connect to events: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		cancel()
		t.Fatalf("events = %d", resp.StatusCode)
	}
	st := &stream{cancel: cancel, frames: make(chan sseFrame, 256)}
	t.Cleanup(cancel)
	go func() {
		defer close(st.frames)
		defer func() { _ = resp.Body.Close() }()
		sc := bufio.NewScanner(resp.Body)
		sc.Buffer(make([]byte, 1<<20), 1<<20)
		var f sseFrame
		for sc.Scan() {
			line := sc.Text()
			switch {
			case line == "":
				if f.event != "" {
					st.frames <- f
				}
				f = sseFrame{}
			case strings.HasPrefix(line, "event: "):
				f.event = line[len("event: "):]
			case strings.HasPrefix(line, "id: "):
				f.id = line[len("id: "):]
			case strings.HasPrefix(line, "data: "):
				f.data = line[len("data: "):]
			}
		}
	}()
	return st
}

type hello struct {
	Seq uint64 `json:"seq"`
	Gap bool   `json:"gap"`
}

// next returns the next frame or fails after d.
func (st *stream) next(t *testing.T, d time.Duration) (sseFrame, bool) {
	t.Helper()
	select {
	case f, ok := <-st.frames:
		return f, ok
	case <-time.After(d):
		t.Fatalf("no event within %s", d)
		return sseFrame{}, false
	}
}

func (st *stream) hello(t *testing.T) hello {
	t.Helper()
	f, ok := st.next(t, 10*time.Second)
	if !ok || f.event != "hello" {
		t.Fatalf("first frame = %+v (open=%v), want hello", f, ok)
	}
	var h hello
	if err := json.Unmarshal([]byte(f.data), &h); err != nil {
		t.Fatal(err)
	}
	return h
}

// jobStates returns the (job id -> state) items of a batch frame.
func jobStates(f sseFrame) map[string]string {
	var b struct {
		Items []struct {
			Topic, Key string
			Data       struct{ State string }
		}
	}
	out := map[string]string{}
	if json.Unmarshal([]byte(f.data), &b) == nil {
		for _, it := range b.Items {
			if it.Topic == "jobs" {
				out[it.Key] = it.Data.State
			}
		}
	}
	return out
}

// (g) the client's connection drops while a job runs and the job finishes
// during the outage: the reconnect (with Last-Event-ID) is told the stream
// moved on, and the state fetch it triggers shows the terminal state.
func faultSSEClientDrop(t *testing.T) {
	t.Parallel()
	e := plain("Sse.Client.Drop", 71, 1, 2_400_000, 30_000)
	srv, _ := news(t, 20*time.Millisecond, e.rel)
	total := len(e.rel.Articles)
	s := newSite(t)
	p := s.start()
	p.c.addServer(srv.Addr(), "news", "primary", 0)
	st := p.c.events(t, "")
	h0 := st.hello(t)
	id := p.c.submit(e.name, e.rel.NZB)

	var last uint64
	waitFor(t, "a batch event while the job runs", 30*time.Second, func() bool {
		for {
			select {
			case f := <-st.frames:
				if f.event == "batch" {
					n, _ := strconv.ParseUint(f.id, 10, 64)
					last = n
				}
			default:
				return last > h0.Seq
			}
		}
	})
	if bodyRequests(srv) >= total {
		t.Fatal("the job finished before the connection dropped")
	}
	st.cancel() // the network drops the connection

	p.c.awaitCompleted(id, 60*time.Second) // finishes while nobody listens
	time.Sleep(time.Second)                // the terminal batch has been published and lost

	re := p.c.events(t, strconv.FormatUint(last, 10))
	h := re.hello(t)
	if !h.Gap || h.Seq <= last {
		t.Errorf("hello after reconnect = %+v, want gap=true and a sequence beyond %d", h, last)
	}
	// What a client does on hello: reload state. It must see the terminal state.
	if got := p.c.state(id); got != "completed" {
		t.Fatalf("state after reconnect = %s, want completed", got)
	}
	verifyOutput(t, s.complete(), e)
	// A client that is current (Last-Event-ID == seq) is told so.
	cur := p.c.events(t, strconv.FormatUint(h.Seq, 10))
	if hc := cur.hello(t); hc.Seq == h.Seq && hc.Gap {
		t.Errorf("gap reported to a client that is current: %+v", hc)
	}
}

// (g) the server is killed and restarted while a client is connected and a
// job runs: the client sees its stream end, reconnects to the new process,
// gets hello first (so it reloads state) and then the job's terminal state.
func faultSSEServerRestart(t *testing.T) {
	t.Parallel()
	e := plain("Sse.Server.Restart", 72, 1, 2_400_000, 30_000)
	srv, _ := news(t, 20*time.Millisecond, e.rel)
	total := len(e.rel.Articles)
	s := newSite(t)
	p := s.start()
	p.c.addServer(srv.Addr(), "news", "primary", 0)
	st := p.c.events(t, "")
	st.hello(t)
	id := p.c.submit(e.name, e.rel.NZB)
	var last string
	waitFor(t, "a batch event while the job runs", 30*time.Second, func() bool {
		for {
			select {
			case f := <-st.frames:
				if f.event == "batch" {
					last = f.id
				}
			default:
				return last != ""
			}
		}
	})
	waitFor(t, "download to be half done", 30*time.Second, func() bool { return bodyRequests(srv) >= total/2 })
	p.kill9()
	for ok := true; ok; { // the stream must end, not hang
		_, ok = st.next(t, 10*time.Second)
	}

	p = s.start()
	re := p.c.events(t, last)
	re.hello(t) // the first frame; the client reloads state now
	deadline := time.After(60 * time.Second)
	for done := false; !done; {
		select {
		case f, ok := <-re.frames:
			if !ok {
				t.Fatal("stream ended before the job's terminal state")
			}
			done = f.event == "batch" && jobStates(f)[id] == "completed"
		case <-deadline:
			t.Fatal("no completed event for the job after the restart")
		}
	}
	if got := p.c.state(id); got != "completed" {
		t.Fatalf("state = %s, want completed", got)
	}
	verifyOutput(t, s.complete(), e)
}

// ---- database ----

// lockDB takes the SQLite write lock from outside gonzbd, as a stuck
// backup tool or a runaway sqlite3 shell would, and returns the release. It
// opens the database through internal/store (the only package that may import
// the driver); store transactions begin IMMEDIATE, so the lock is held from
// the start of the transaction.
func lockDB(t *testing.T, s *site) func() {
	t.Helper()
	st, err := store.Open(context.Background(), filepath.Join(s.dir, "state", "gonzbd.db"))
	if err != nil {
		t.Fatal(err)
	}
	held, release, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		_ = st.Tx(context.Background(), func(*sql.Tx) error {
			close(held)
			<-release
			return nil
		})
	}()
	<-held
	return func() {
		close(release)
		<-done
		_ = st.Close()
	}
}

// (h) the database is write-locked by another process: reads keep working,
// writes wait (busy timeout) and then proceed, a lock longer than the
// timeout makes a submission fail loudly (never acknowledged and lost), and
// a download in flight still completes byte-identical.
func faultDatabaseLocked(t *testing.T) {
	t.Parallel()
	a := plain("Db.Locked.A", 81, 1, 6_000_000, 30_000)
	b := plain("Db.Locked.B", 82, 1, 90_000, 30_000)
	c := plain("Db.Locked.C", 83, 1, 90_000, 30_000)
	srv, store := news(t, 20*time.Millisecond, a.rel)
	store.add(b.rel)
	store.add(c.rel)
	s := newSite(t)
	p := s.start()
	p.c.addServer(srv.Addr(), "news", "primary", 0)
	idA := p.c.submit(a.name, a.rel.NZB)
	waitFor(t, "download A to start", 30*time.Second, func() bool { return bodyRequests(srv) >= 3 })

	// Short lock: a submission waits for it and succeeds; reads are not blocked.
	unlock := lockDB(t, s)
	subDone := make(chan string, 1)
	go func() {
		id, _, _ := p.c.submitNZB(b.name, b.rel.NZB)
		subDone <- id
	}()
	t0 := time.Now()
	if _, err := p.c.job(idA); err != nil || time.Since(t0) > 2*time.Second {
		t.Errorf("reading a job during the write lock: err=%v after %s", err, time.Since(t0))
	}
	time.Sleep(1500 * time.Millisecond)
	unlock()
	var idB string
	select {
	case idB = <-subDone:
	case <-time.After(20 * time.Second):
		t.Fatal("the submission never returned")
	}
	if idB == "" {
		t.Fatal("a submission that only waited out a 1.5s lock failed")
	}

	// Long lock (beyond the 5s busy timeout): the submission must not be
	// acknowledged unless it was recorded.
	unlock = lockDB(t, s)
	idC, code, err := p.c.submitNZB(c.name, c.rel.NZB)
	time.Sleep(time.Second)
	unlock()
	if !p.running() {
		t.Fatalf("gonzbd died under a locked database:\n%s", p.logs)
	}
	defer func() {
		if t.Failed() { // goroutine dump of the stuck process, into its logs
			_ = p.cmd.Process.Signal(syscall.SIGQUIT)
			time.Sleep(time.Second)
		}
	}()
	p.c.awaitCompleted(idA, 30*time.Second)
	p.c.awaitCompleted(idB, 30*time.Second)
	want := []expected{a, b}
	if idC != "" {
		p.c.awaitCompleted(idC, 90*time.Second)
		want = append(want, c)
	} else {
		t.Logf("submission during the long lock was refused (code %d, err %v), as intended", code, err)
		var d struct {
			Total int `json:"total"`
		}
		p.c.do("GET", "/api/v1/queue?q="+c.name, "", nil, &d)
		var h struct {
			Total int `json:"total"`
		}
		p.c.do("GET", "/api/v1/history?q="+c.name, "", nil, &h)
		if d.Total+h.Total != 0 {
			t.Errorf("a refused submission left a job behind (queue %d, history %d)", d.Total, h.Total)
		}
	}
	verifyOutput(t, s.complete(), want...)
}
