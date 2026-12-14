package plugins

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/notify"
)

type remoteCall struct {
	body    string
	sig     string
	event   string
	plugin  string
	deliver string
}

type remoteServer struct {
	*httptest.Server
	mu    sync.Mutex
	calls []remoteCall
	reply func(w http.ResponseWriter, r *http.Request)
}

func newRemote(t *testing.T) *remoteServer {
	t.Helper()
	rs := &remoteServer{}
	rs.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		rs.mu.Lock()
		rs.calls = append(rs.calls, remoteCall{string(b), r.Header.Get(notify.SignatureHeader), r.Header.Get("X-Gonzbd-Event"), r.Header.Get("X-Gonzbd-Plugin"), r.Header.Get("X-Gonzbd-Delivery")})
		reply := rs.reply
		rs.mu.Unlock()
		if reply != nil {
			reply(w, r)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(rs.Close)
	return rs
}

func (rs *remoteServer) got() []remoteCall {
	rs.mu.Lock()
	defer rs.mu.Unlock()
	return append([]remoteCall(nil), rs.calls...)
}

func remoteManifest(rs *remoteServer, caps ...Capability) Manifest {
	host := strings.TrimPrefix(rs.URL, "http://")
	return Manifest{Kind: KindRemote, Entry: rs.URL + "/events", Capabilities: caps, Hosts: []string{host},
		Hooks: []string{HookJobAdded, HookJobCompleted}, Limits: Limits{TimeoutMS: 400}}
}

// TestPluginRemoteEvents fails if an event does not reach a remote service
// signed like a custom webhook, a reply is not read within the bounded wait
// and applied, a slow or failing service holds the job or changes it, or an
// event that is told after the fact can change the job.
func TestPluginRemoteEvents(t *testing.T) {
	rs := newRemote(t)
	e := newEnv(t)
	e.write("remote-x", remoteManifest(rs, CapEvents, CapJobRead, CapJobWrite), map[string][]byte{})
	_, creds := e.enable("remote-x")
	if creds == nil || !strings.HasPrefix(creds.APIKey, KeyPrefix) || creds.SigningSecret == "" {
		t.Fatalf("credentials = %+v", creds)
	}
	// Enabling again does not make new ones.
	if _, again, err := e.mgr.Enable(context.Background(), "remote-x"); err != nil || again != nil {
		t.Fatalf("second enable: %v %v", err, again)
	}

	rs.mu.Lock()
	rs.reply = func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"change":{"category":"audiobooks","priority":1}}`)
	}
	rs.mu.Unlock()
	if why := e.mgr.RunSync(context.Background(), HookJobAdded, e.job()); why != "" {
		t.Fatal("failed the job")
	}
	calls := rs.got()
	if len(calls) != 1 {
		t.Fatalf("calls = %d", len(calls))
	}
	c := calls[0]
	if c.sig != notify.Sign(creds.SigningSecret, []byte(c.body)) || !strings.HasPrefix(c.sig, "sha256=") {
		t.Fatalf("signature %q does not match the body", c.sig)
	}
	if c.event != HookJobAdded || c.plugin != "remote-x" || c.deliver == "" || !strings.Contains(c.body, `"reply":true`) || !strings.Contains(c.body, `"name":"Show.S01E01.PROPER"`) {
		t.Fatalf("call = %+v", c)
	}
	if j := e.job(); j.Category != "audiobooks" || j.Priority != 1 {
		t.Fatalf("the reply did not reach the job: %+v", j)
	}

	// A service that is too slow: the wait is bounded and the job goes on unchanged.
	rs.mu.Lock()
	rs.reply = func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(3 * time.Second):
		case <-r.Context().Done():
		}
		_, _ = io.WriteString(w, `{"change":{"name":"too late"}}`)
	}
	rs.mu.Unlock()
	start := time.Now()
	e.mgr.RunSync(context.Background(), HookJobAdded, e.job())
	if d := time.Since(start); d > 2*time.Second || e.job().Name != "Show.S01E01.PROPER" {
		t.Fatalf("slow service: %v, job %q", d, e.job().Name)
	}
	if i, _ := e.mgr.Get(context.Background(), "remote-x"); i.Failures != 1 || !strings.Contains(i.LastError, "time limit") {
		t.Fatalf("the timeout was not counted: %+v", i)
	}

	// A service that errors, then one that answers junk: skipped, counted.
	rs.mu.Lock()
	rs.reply = func(w http.ResponseWriter, _ *http.Request) { http.Error(w, "no", http.StatusInternalServerError) }
	rs.mu.Unlock()
	e.mgr.RunSync(context.Background(), HookJobAdded, e.job())
	rs.mu.Lock()
	rs.reply = func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"change":{"name":"x"},"extra":1}`)
	}
	rs.mu.Unlock()
	e.mgr.RunSync(context.Background(), HookJobAdded, e.job())
	if i, _ := e.mgr.Get(context.Background(), "remote-x"); i.Failures != 3 || e.job().Name != "Show.S01E01.PROPER" {
		t.Fatalf("after errors: %+v job %q", i, e.job().Name)
	}
	// A good answer ends the streak.
	rs.mu.Lock()
	rs.reply = nil
	rs.mu.Unlock()
	e.mgr.RunSync(context.Background(), HookJobAdded, e.job())
	if i, _ := e.mgr.Get(context.Background(), "remote-x"); i.Failures != 0 {
		t.Fatalf("a success did not end the streak: %+v", i)
	}

	// An event after the fact is delivered without a reply wait and cannot change the job.
	rs.mu.Lock()
	rs.reply = func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, `{"change":{"name":"sneaky"}}`) }
	rs.mu.Unlock()
	before := len(rs.got())
	e.mgr.enqueue(e.mgr.get("remote-x"), Event{ID: "d1", Type: HookJobCompleted, Job: &JobInfo{ID: "j1"}})
	waitFor(t, "the completed event", func() bool { return len(rs.got()) > before })
	time.Sleep(50 * time.Millisecond)
	if got := rs.got()[before]; got.event != HookJobCompleted || strings.Contains(got.body, `"reply":true`) {
		t.Fatalf("after-the-fact event: %+v", got)
	}
	if e.job().Name != "Show.S01E01.PROPER" {
		t.Fatalf("an event after the fact changed the job: %q", e.job().Name)
	}

	// The entry host must be declared, and a redirect is not followed.
	if _, err := ParseManifest([]byte(`{"id":"r2","name":"r","version":"1.0.0","kind":"remote","entry":"http://elsewhere.example/ev","capabilities":["events"],"hooks":["job.added"]}`)); err == nil {
		t.Fatal("a remote entry host that is not in hosts was accepted")
	}
}
