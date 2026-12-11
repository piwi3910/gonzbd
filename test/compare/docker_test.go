package compare

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/test/compare/results"
)

// dk runs the docker CLI and returns trimmed combined output.
func dk(ctx context.Context, args ...string) (string, error) {
	return dkIn(ctx, nil, args...)
}

func dkIn(ctx context.Context, stdin []byte, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "docker", args...) //nolint:gosec // fixed binary, arguments built by the harness
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	out, err := cmd.CombinedOutput()
	s := strings.TrimSpace(string(out))
	if err != nil {
		return s, fmt.Errorf("docker %s: %w: %.400s", strings.Join(args, " "), err, s)
	}
	return s, nil
}

// dkOut is dk without folding stderr into the result.
func dkOut(ctx context.Context, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "docker", args...) //nolint:gosec // fixed binary, arguments built by the harness
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("docker %s: %w: %.400s", strings.Join(args, " "), err, stderr.String())
	}
	return strings.TrimSpace(string(out)), nil
}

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

func gitSHA(t *testing.T, root string) string {
	t.Helper()
	cmd := exec.Command("git", "rev-parse", "--short", "HEAD") //nolint:gosec // fixed command
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return "unknown"
	}
	return strings.TrimSpace(string(out))
}

// ---- timed HTTP ----

// latencies records the response time of every API request the harness makes
// to the client under test (completion polling and job submission).
type latencies struct {
	mu sync.Mutex
	ms []float64
}

func (l *latencies) add(d time.Duration) {
	l.mu.Lock()
	l.ms = append(l.ms, float64(d.Microseconds())/1000)
	l.mu.Unlock()
}

func (l *latencies) snapshot() []float64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]float64(nil), l.ms...)
}

// httpC is a small HTTP client that times its requests.
type httpC struct {
	base    string
	headers map[string]string
	hc      *http.Client
	lat     *latencies
}

func (c *httpC) do(ctx context.Context, method, path string, body io.Reader, ctype string, out any) error {
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, body)
	if err != nil {
		return err
	}
	if ctype != "" {
		req.Header.Set("Content-Type", ctype)
	}
	for k, v := range c.headers {
		req.Header.Set(k, v)
	}
	hc := c.hc
	if hc == nil {
		hc = &http.Client{Timeout: 60 * time.Second}
	}
	start := time.Now()
	resp, err := hc.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if c.lat != nil && err == nil {
		c.lat.add(time.Since(start))
	}
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("%s %s: HTTP %d: %.300s", method, path, resp.StatusCode, data)
	}
	if out != nil && len(data) > 0 {
		if err := json.Unmarshal(data, out); err != nil {
			return fmt.Errorf("%s %s: decode: %w (%.200s)", method, path, err, data)
		}
	}
	return nil
}

func (c *httpC) json(ctx context.Context, method, path string, in, out any) error {
	var body io.Reader
	ct := ""
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body, ct = bytes.NewReader(b), "application/json"
	}
	return c.do(ctx, method, path, body, ct, out)
}

// pollUntil calls fn every interval until it reports true, the deadline passes
// or ctx ends. An error from fn is remembered and reported on timeout.
func pollUntil(ctx context.Context, timeout, interval time.Duration, what string, fn func() (bool, error)) error {
	deadline := time.Now().Add(timeout)
	var last error
	for {
		ok, err := fn()
		if ok {
			return nil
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
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(interval):
		}
	}
}

// ---- host description ----

func sh(name string, args ...string) string {
	out, err := exec.Command(name, args...).Output() //nolint:gosec // fixed host inspection commands
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func loadAvg() [3]float64 {
	var out [3]float64
	s := ""
	if b, err := os.ReadFile("/proc/loadavg"); err == nil {
		s = string(b)
	} else {
		s = strings.Trim(sh("sysctl", "-n", "vm.loadavg"), "{} \n")
	}
	f := strings.Fields(s)
	for i := 0; i < 3 && i < len(f); i++ {
		out[i], _ = strconv.ParseFloat(f[i], 64)
	}
	return out
}

func hostHardware() results.Hardware {
	hw := results.Hardware{Cores: runtime.NumCPU(), Arch: runtime.GOARCH, OS: runtime.GOOS}
	switch runtime.GOOS {
	case "darwin":
		hw.Host = sh("sysctl", "-n", "hw.model")
		hw.CPUModel = sh("sysctl", "-n", "machdep.cpu.brand_string")
		hw.RAMBytes, _ = strconv.ParseInt(sh("sysctl", "-n", "hw.memsize"), 10, 64)
		hw.OS = "macOS " + sh("sw_vers", "-productVersion") + " (" + sh("sw_vers", "-buildVersion") + ")"
		var model, capacity, fsName string
		for _, l := range strings.Split(sh("system_profiler", "SPNVMeDataType"), "\n") {
			k, v, ok := strings.Cut(strings.TrimSpace(l), ":")
			switch {
			case ok && k == "Model" && model == "":
				model = strings.TrimSpace(v)
			case ok && k == "Capacity" && capacity == "":
				capacity, _, _ = strings.Cut(strings.TrimSpace(v), " (")
			}
		}
		for _, l := range strings.Split(sh("diskutil", "info", "/"), "\n") {
			if k, v, ok := strings.Cut(l, ":"); ok && strings.TrimSpace(k) == "File System Personality" {
				fsName = strings.TrimSpace(v)
			}
		}
		hw.Disk = strings.TrimSpace(model + " " + capacity + " " + fsName)
	case "linux":
		hw.Host = strings.TrimSpace(readFile("/sys/devices/virtual/dmi/id/product_name"))
		for _, l := range strings.Split(readFile("/proc/cpuinfo"), "\n") {
			if k, v, ok := strings.Cut(l, ":"); ok && strings.TrimSpace(k) == "model name" {
				hw.CPUModel = strings.TrimSpace(v)
				break
			}
		}
		for _, l := range strings.Split(readFile("/proc/meminfo"), "\n") {
			if f := strings.Fields(l); len(f) >= 2 && f[0] == "MemTotal:" {
				kb, _ := strconv.ParseInt(f[1], 10, 64)
				hw.RAMBytes = kb * 1024
			}
		}
		hw.Disk = sh("sh", "-c", "lsblk -dno MODEL 2>/dev/null | head -n1")
		for _, l := range strings.Split(readFile("/etc/os-release"), "\n") {
			if v, ok := strings.CutPrefix(l, "PRETTY_NAME="); ok {
				hw.OS = strings.Trim(v, `"`)
			}
		}
	}
	for _, p := range []*string{&hw.Host, &hw.CPUModel, &hw.Disk} {
		if *p == "" {
			*p = "unknown"
		}
	}
	return hw
}

func readFile(p string) string {
	b, _ := os.ReadFile(p) //nolint:gosec // fixed system paths
	return string(b)
}
