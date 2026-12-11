package crossarch

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"testing"
	"time"
)

const (
	adminUser = "admin"
	adminPass = "correct horse"
)

// api is a client for one container's HTTP API.
type api struct {
	t    *testing.T
	base string
	hc   *http.Client
	csrf string
}

func newAPI(t *testing.T, base string) *api {
	t.Helper()
	jar, _ := cookiejar.New(nil)
	return &api{t: t, base: base, hc: &http.Client{Jar: jar, Timeout: 15 * time.Second}}
}

// do performs a request and returns the status code, or 0 on a transport
// error (the caller decides whether that is fatal).
func (a *api) do(method, path, contentType string, body io.Reader, out any) int {
	a.t.Helper()
	req, err := http.NewRequest(method, a.base+path, body) //nolint:noctx // bounded by the client timeout
	if err != nil {
		a.t.Fatal(err)
	}
	req.Header.Set("Origin", a.base)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if a.csrf != "" {
		req.Header.Set("X-CSRF-Token", a.csrf)
	}
	resp, err := a.hc.Do(req)
	if err != nil {
		return 0
	}
	defer func() { _ = resp.Body.Close() }()
	b, _ := io.ReadAll(resp.Body)
	if out != nil && resp.StatusCode < 300 {
		if err := json.Unmarshal(b, out); err != nil {
			a.t.Fatalf("%s %s: decode %q: %v", method, path, b, err)
		}
	}
	return resp.StatusCode
}

func (a *api) json(method, path string, in, out any) int {
	a.t.Helper()
	b, _ := json.Marshal(in)
	return a.do(method, path, "application/json", bytes.NewReader(b), out)
}

func (a *api) refreshCSRF() {
	a.t.Helper()
	var sess struct {
		CSRFToken string `json:"csrfToken"`
	}
	if code := a.do("GET", "/api/v1/auth/session", "", nil, &sess); code != http.StatusOK {
		a.t.Fatalf("session = %d", code)
	}
	a.csrf = sess.CSRFToken
}

// waitReady polls /healthz/ready, which is 200 once startup reconciliation
// has finished.
func (a *api) waitReady(c *container) {
	a.t.Helper()
	deadline := time.Now().Add(90 * time.Second)
	for time.Now().Before(deadline) {
		if a.do("GET", "/healthz/ready", "", nil, nil) == http.StatusOK {
			return
		}
		if !c.running() {
			a.t.Fatalf("container %.12s exited before becoming ready", c.id)
		}
		time.Sleep(250 * time.Millisecond)
	}
	a.t.Fatalf("%s/healthz/ready not 200 within 90s", a.base)
}

func (a *api) setup() {
	a.t.Helper()
	if code := a.json("POST", "/api/v1/auth/setup", map[string]string{"username": adminUser, "password": adminPass}, nil); code >= 300 || code == 0 {
		a.t.Fatalf("first-run setup = %d", code)
	}
	a.refreshCSRF()
}

func (a *api) login() {
	a.t.Helper()
	if code := a.json("POST", "/api/v1/auth/login", map[string]string{"username": adminUser, "password": adminPass}, nil); code != http.StatusOK {
		a.t.Fatalf("login = %d", code)
	}
	a.refreshCSRF()
}

// addServer registers the fixtures news server, reached from inside the
// container as host.docker.internal.
func (a *api) addServer(port, maxConns int) {
	a.t.Helper()
	body := map[string]any{"name": "fixtures", "host": "host.docker.internal", "port": port, "username": "u", "password": "p",
		"max_conns": maxConns, "pipeline_depth": 2, "enabled": true, "role": "primary"}
	if code := a.json("POST", "/api/v1/servers", body, nil); code != http.StatusCreated && code != http.StatusOK {
		a.t.Fatalf("create server = %d", code)
	}
}

func (a *api) submit(name string, nzb []byte) string {
	a.t.Helper()
	var mp bytes.Buffer
	w := multipart.NewWriter(&mp)
	fw, _ := w.CreateFormFile("nzb", name+".nzb")
	_, _ = fw.Write(nzb)
	_ = w.Close()
	var sub struct {
		IDs []string `json:"ids"`
	}
	if code := a.do("POST", "/api/v1/jobs", w.FormDataContentType(), &mp, &sub); code != http.StatusCreated || len(sub.IDs) != 1 {
		a.t.Fatalf("submit = %d %v", code, sub.IDs)
	}
	return sub.IDs[0]
}

type jobState struct {
	State       string `json:"state"`
	Explanation string `json:"explanation"`
}

func (a *api) job(id string) jobState {
	a.t.Helper()
	var d struct {
		Job jobState `json:"job"`
	}
	if code := a.do("GET", "/api/v1/jobs/"+id, "", nil, &d); code != http.StatusOK {
		return jobState{State: "unreachable"}
	}
	return d.Job
}

// waitTerminal waits for the job to complete or fail. It tolerates the API
// being briefly unreachable.
func (a *api) waitTerminal(id string, limit time.Duration) jobState {
	a.t.Helper()
	deadline := time.Now().Add(limit)
	var js jobState
	for time.Now().Before(deadline) {
		js = a.job(id)
		if js.State == "completed" || js.State == "failed" {
			return js
		}
		time.Sleep(300 * time.Millisecond)
	}
	a.t.Fatalf("job %s not finished within %s (last state %q)", id, limit, js.State)
	return js
}

type jobList struct {
	Total int `json:"total"`
	Jobs  []struct {
		ID    string `json:"id"`
		State string `json:"state"`
	} `json:"jobs"`
}

func (a *api) list(path string) jobList {
	a.t.Helper()
	var l jobList
	if code := a.do("GET", path, "", nil, &l); code != http.StatusOK {
		a.t.Fatalf("GET %s = %d", path, code)
	}
	return l
}
