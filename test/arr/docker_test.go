package arr

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// docker runs the docker CLI and returns trimmed combined output.
func docker(ctx context.Context, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "docker", args...) //nolint:gosec // fixed binary, arguments built by the test
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

func mustDocker(t *testing.T, args ...string) string {
	t.Helper()
	out, err := docker(context.Background(), args...)
	if err != nil {
		t.Fatalf("docker %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return out
}

// repoRoot finds the module root from the test's working directory.
func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found above the test directory")
		}
		dir = parent
	}
}

// sharedDir makes a directory that containers running as any user can write.
// The path is resolved through symlinks so Docker Desktop on macOS can mount it.
func sharedDir(t *testing.T, elem ...string) string {
	t.Helper()
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(append([]string{base}, elem...)...)
	if err := os.MkdirAll(dir, 0o777); err != nil { //nolint:gosec // must be writable by the container user
		t.Fatal(err)
	}
	// MkdirAll is subject to the umask: open every level explicitly.
	for d := dir; len(d) >= len(base); d = filepath.Dir(d) {
		if err := os.Chmod(d, 0o777); err != nil { //nolint:gosec // must be writable by the container user
			t.Fatal(err)
		}
		if d == base {
			break
		}
	}
	return dir
}

// container is a started container with its published host address.
type container struct {
	name string
	// ports maps a container port to the 127.0.0.1:port it is published on.
	ports map[string]string
}

// run starts a detached container on the test network. Ports are published on
// random loopback ports. The container is removed when the test ends, after
// its log has been saved under the output directory.
func (e *env) run(t *testing.T, name, alias string, publish []string, args ...string) *container {
	t.Helper()
	full := e.id + "-" + name
	a := []string{"run", "-d", "--name", full, "--network", e.network, "--network-alias", alias}
	for _, p := range publish {
		a = append(a, "-p", "127.0.0.1::"+p)
	}
	a = append(a, args...)
	mustDocker(t, a...)
	t.Cleanup(func() {
		e.saveLog(name, full)
		_, _ = docker(context.Background(), "rm", "-f", full)
	})
	c := &container{name: full, ports: map[string]string{}}
	for _, p := range publish {
		out := mustDocker(t, "port", full, p+"/tcp")
		first, _, _ := strings.Cut(out, "\n")
		c.ports[p] = "127.0.0.1:" + first[strings.LastIndex(first, ":")+1:]
	}
	return c
}

func (e *env) saveLog(name, container string) {
	out, _ := docker(context.Background(), "logs", container)
	_ = os.WriteFile(filepath.Join(e.out, name+".log"), []byte(out), 0o644) //nolint:gosec // CI artifact
}

// logs returns a container's combined output.
func (c *container) logs() string {
	out, _ := docker(context.Background(), "logs", c.name)
	return out
}

// running reports whether the container is still up.
func (c *container) running() bool {
	out, err := docker(context.Background(), "inspect", "-f", "{{.State.Running}}", c.name)
	return err == nil && out == "true"
}

// stopError makes poll give up at once instead of waiting for the deadline.
type stopError struct{ err error }

func (e *stopError) Error() string { return e.err.Error() }

// poll calls fn every interval until it returns true or the deadline passes.
// A non-nil error from fn is remembered and reported on timeout.
func poll(timeout, interval time.Duration, what string, fn func() (bool, error)) error {
	deadline := time.Now().Add(timeout)
	var last error
	for {
		ok, err := fn()
		if ok {
			return nil
		}
		var stop *stopError
		if errors.As(err, &stop) {
			return fmt.Errorf("while waiting for %s: %w", what, stop.err)
		}
		if err != nil {
			last = err
		}
		if time.Now().After(deadline) {
			if last != nil {
				return fmt.Errorf("timed out after %s waiting for %s: %w", timeout, what, last)
			}
			return fmt.Errorf("timed out after %s waiting for %s", timeout, what)
		}
		time.Sleep(interval)
	}
}

// httpJSON is a small JSON-over-HTTP client for the applications' APIs.
type httpJSON struct {
	base    string
	headers map[string]string
	hc      *http.Client
}

// do sends in (marshalled to JSON when non-nil) and decodes a 2xx response
// into out (when non-nil). Any other status is an error carrying the body.
func (c *httpJSON) do(method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(context.Background(), method, c.base+path, body)
	if err != nil {
		return err
	}
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range c.headers {
		req.Header.Set(k, v)
	}
	hc := c.hc
	if hc == nil {
		hc = &http.Client{Timeout: 60 * time.Second}
	}
	resp, err := hc.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return &statusError{method: method, path: path, code: resp.StatusCode, body: string(data)}
	}
	if out != nil && len(data) > 0 {
		if err := json.Unmarshal(data, out); err != nil {
			return fmt.Errorf("%s %s: decode: %w (%.200s)", method, path, err, data)
		}
	}
	return nil
}

type statusError struct {
	method, path string
	code         int
	body         string
}

func (e *statusError) Error() string {
	return fmt.Sprintf("%s %s: HTTP %d: %.600s", e.method, e.path, e.code, e.body)
}
