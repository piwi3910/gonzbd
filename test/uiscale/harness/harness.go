// Package harness starts a real Gonzo binary in a temporary state directory
// and drives it over HTTP, the way a browser or an *arr client would.
package harness

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// Admin credentials used for the first-run setup of every instance.
const (
	Username = "admin"
	Password = "correct horse battery"
)

// ModuleRoot returns the directory of the Gonzo Go module.
func ModuleRoot() (string, error) {
	out, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}").Output()
	if err != nil {
		return "", fmt.Errorf("go list -m: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

// Build compiles cmd/gonzod into dir and returns the binary path. The binary
// embeds internal/web/dist, so run `make web` first for a usable UI.
func Build(dir string) (string, error) {
	root, err := ModuleRoot()
	if err != nil {
		return "", err
	}
	bin := filepath.Join(dir, "gonzo")
	cmd := exec.Command("go", "build", "-o", bin, "./cmd/gonzod") //nolint:gosec // fixed arguments
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("go build: %w\n%s", err, out)
	}
	return bin, nil
}

// FreeAddr returns a loopback address that was free a moment ago.
func FreeAddr() (string, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	defer func() { _ = ln.Close() }()
	return ln.Addr().String(), nil
}

// Options configures Start.
type Options struct {
	Binary string
	// Dir holds state/, incomplete/, complete/ and tmp/ (created by Gonzo).
	Dir string
	// Listen is the address Gonzo serves on; empty picks a free one.
	Listen string
	// Env adds GONZO_* variables.
	Env []string
	// Log receives the server's stderr; nil discards it.
	Log io.Writer
	// SameProcessGroup keeps Gonzo in the caller's process group, so whoever
	// kills the caller's group (a test runner on a timeout) kills Gonzo too.
	// By default Gonzo gets its own group, which Stop and Kill signal as a
	// whole, workers included.
	SameProcessGroup bool
}

// Instance is a running gonzod serve process.
type Instance struct {
	Addr string
	Dir  string
	cmd  *exec.Cmd
	done chan error
	own  bool // Gonzo leads its own process group
}

// StateDir is where the database lives.
func StateDir(dir string) string { return filepath.Join(dir, "state") }

// Start launches gonzod serve in its own process group and waits until it is
// ready.
func Start(o Options) (*Instance, error) {
	addr := o.Listen
	if addr == "" {
		a, err := FreeAddr()
		if err != nil {
			return nil, err
		}
		addr = a
	}
	cmd := exec.Command(o.Binary, "serve") //nolint:gosec // the binary was built by Build
	cmd.Env = append(os.Environ(),
		"GONZO_LISTEN="+addr,
		"GONZO_STATE_DIR="+StateDir(o.Dir),
		"GONZO_TEMP_DIR="+filepath.Join(o.Dir, "tmp"),
		"GONZO_INCOMPLETE_DIR="+filepath.Join(o.Dir, "incomplete"),
		"GONZO_COMPLETE_DIR="+filepath.Join(o.Dir, "complete"),
		"GONZO_LOG_LEVEL=warn",
	)
	cmd.Env = append(cmd.Env, o.Env...)
	cmd.Stderr = o.Log
	if !o.SameProcessGroup {
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	i := &Instance{Addr: addr, Dir: o.Dir, cmd: cmd, done: make(chan error, 1), own: !o.SameProcessGroup}
	go func() { i.done <- cmd.Wait() }()
	deadline := time.Now().Add(60 * time.Second)
	for {
		resp, err := http.Get("http://" + addr + "/healthz/ready") //nolint:noctx // loopback readiness poll
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return i, nil
			}
		}
		select {
		case err := <-i.done:
			return nil, fmt.Errorf("the Gonzo process exited before it was ready: %w", err)
		default:
		}
		if time.Now().After(deadline) {
			i.Kill()
			return nil, errors.New("the Gonzo process was not ready within 60s")
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// BaseURL is the http origin of the instance.
func (i *Instance) BaseURL() string { return "http://" + i.Addr }

// Stop asks Gonzo to shut down (SIGTERM) and waits for it, killing its whole
// process group if it takes longer than 30 s.
func (i *Instance) Stop() error {
	i.signal(syscall.SIGTERM)
	select {
	case err := <-i.done:
		i.done <- err
		return nil
	case <-time.After(30 * time.Second):
		i.Kill()
		return errors.New("the Gonzo process did not stop within 30s; killed")
	}
}

// Kill terminates the process group immediately.
func (i *Instance) Kill() { i.signal(syscall.SIGKILL) }

func (i *Instance) signal(sig syscall.Signal) {
	if i.own {
		_ = syscall.Kill(-i.cmd.Process.Pid, sig)
		return
	}
	_ = i.cmd.Process.Signal(sig)
}

// Client is a browser-like API client: cookie jar, CSRF header and Origin.
type Client struct {
	Base string
	HTTP *http.Client
	csrf string
}

// NewClient returns a client for base (http://host:port).
func NewClient(base string) *Client {
	jar, _ := cookiejar.New(nil)
	return &Client{Base: base, HTTP: &http.Client{Jar: jar, Timeout: 30 * time.Second}}
}

// Do sends a request and decodes a JSON response into out (if not nil). It
// returns the status code.
func (c *Client) Do(method, path, contentType string, body io.Reader, out any) (int, error) {
	req, err := http.NewRequest(method, c.Base+path, body) //nolint:noctx // test client with its own timeout
	if err != nil {
		return 0, err
	}
	req.Header.Set("Origin", c.Base)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if c.csrf != "" {
		req.Header.Set("X-CSRF-Token", c.csrf)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return 0, err
	}
	defer func() { _ = resp.Body.Close() }()
	b, _ := io.ReadAll(resp.Body)
	if out != nil && resp.StatusCode < 300 {
		if err := json.Unmarshal(b, out); err != nil {
			return resp.StatusCode, fmt.Errorf("%s %s: decode: %w", method, path, err)
		}
	}
	if resp.StatusCode >= 300 {
		return resp.StatusCode, fmt.Errorf("%s %s: %d %s", method, path, resp.StatusCode, bytes.TrimSpace(b))
	}
	return resp.StatusCode, nil
}

// JSON sends in as a JSON body.
func (c *Client) JSON(method, path string, in, out any) (int, error) {
	b, _ := json.Marshal(in)
	return c.Do(method, path, "application/json", bytes.NewReader(b), out)
}

// Setup performs the first-run setup and keeps the resulting session.
func (c *Client) Setup() error {
	if _, err := c.JSON("POST", "/api/v1/auth/setup", map[string]string{"username": Username, "password": Password}, nil); err != nil {
		return err
	}
	var sess struct {
		CSRFToken string `json:"csrfToken"`
	}
	if _, err := c.Do("GET", "/api/v1/auth/session", "", nil, &sess); err != nil {
		return err
	}
	c.csrf = sess.CSRFToken
	return nil
}

// AddServer registers a news server and returns its id.
func (c *Client) AddServer(host string, port, maxConns int) (string, error) {
	var out struct {
		ID string `json:"id"`
	}
	_, err := c.JSON("POST", "/api/v1/servers", map[string]any{
		"name": "uiscale", "host": host, "port": port, "username": "u", "password": "p",
		"max_conns": maxConns, "pipeline_depth": 2, "enabled": true, "role": "primary",
	}, &out)
	return out.ID, err
}

// WaitContext polls f every 100 ms until it returns true or ctx ends.
func WaitContext(ctx context.Context, what string, f func() bool) error {
	for !f() {
		select {
		case <-ctx.Done():
			return fmt.Errorf("timed out waiting for %s", what)
		case <-time.After(100 * time.Millisecond):
		}
	}
	return nil
}
