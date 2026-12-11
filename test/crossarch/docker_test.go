package crossarch

import (
	"context"
	"io"
	"net"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// label marks every container and volume the test creates, so a CI step can
// sweep leftovers if the test binary itself is killed.
const label = "gonzbd-crossarch=1"

func dockerCtx(ctx context.Context, args ...string) (string, error) {
	// Only stdout is returned as the value: docker prints platform warnings
	// on stderr, which must not end up in container ids or ports. stderr is
	// appended on failure.
	var stderr strings.Builder
	cmd := exec.CommandContext(ctx, "docker", args...) //nolint:gosec // fixed binary, arguments built by the test
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	res := strings.TrimSpace(string(out))
	if err != nil {
		res += "\n" + strings.TrimSpace(stderr.String())
	}
	return strings.TrimSpace(res), err
}

func docker(t *testing.T, args ...string) (string, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	return dockerCtx(ctx, args...)
}

func mustDocker(t *testing.T, args ...string) string {
	t.Helper()
	out, err := docker(t, args...)
	if err != nil {
		t.Fatalf("docker %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return out
}

// volumes are the two named volumes a gonzbd container keeps its state in.
// Named volumes are seeded with the image user's ownership, so the default
// non-root user can write them without any chown.
type volumes struct{ config, downloads string }

func newVolumes(t *testing.T, tag string) volumes {
	t.Helper()
	suffix := strconv.FormatInt(time.Now().UnixNano(), 36)
	v := volumes{"gonzbd-xa-cfg-" + tag + "-" + suffix, "gonzbd-xa-dl-" + tag + "-" + suffix}
	for _, n := range []string{v.config, v.downloads} {
		mustDocker(t, "volume", "create", "--label", label, n)
	}
	t.Cleanup(func() {
		// Registered before the containers' cleanups, so it runs after
		// them and the volumes are no longer in use.
		_, _ = docker(t, "volume", "rm", "-f", v.config, v.downloads)
	})
	return v
}

// container is one running gonzbd container.
type container struct {
	t    *testing.T
	id   string
	base string // http://127.0.0.1:<published port>
}

// run starts the image read-only as its default non-root user on the given
// volumes. The container is removed when the test ends, with its logs dumped
// first if the test failed.
func run(t *testing.T, image string, v volumes) *container {
	t.Helper()
	id := mustDocker(t, "run", "-d", "--label", label, "--platform", imageArch(t, image),
		"--read-only",
		"--add-host", "host.docker.internal:host-gateway",
		"-p", "127.0.0.1::8080",
		"-v", v.config+":/config", "-v", v.downloads+":/downloads",
		image)
	c := &container{t: t, id: id}
	t.Cleanup(func() {
		if t.Failed() {
			logs, _ := docker(t, "logs", "--tail", "200", id)
			t.Logf("container %.12s logs:\n%s", id, logs)
		}
		_, _ = docker(t, "rm", "-f", "-v", id)
	})
	addr := mustDocker(t, "port", id, "8080/tcp")
	// "127.0.0.1:49153", possibly followed by an IPv6 line.
	addr = strings.SplitN(addr, "\n", 2)[0]
	c.base = "http://127.0.0.1:" + addr[strings.LastIndex(addr, ":")+1:]
	return c
}

func (c *container) running() bool {
	out, _ := docker(c.t, "inspect", "-f", "{{.State.Running}}", c.id)
	return out == "true"
}

// kill sends SIGKILL, as an OOM kill or power loss would, and waits until the
// container is dead. Nothing gets a chance to flush.
func (c *container) kill() {
	c.t.Helper()
	mustDocker(c.t, "kill", "-s", "KILL", c.id)
	deadline := time.Now().Add(30 * time.Second)
	for c.running() {
		if time.Now().After(deadline) {
			c.t.Fatalf("container %.12s still running 30s after SIGKILL", c.id)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// copyOut copies a directory of the container's filesystem (running or not)
// to a fresh host directory. The image has no shell, so docker cp is the way
// to read the volumes.
func (c *container) copyOut(path string) string {
	c.t.Helper()
	dst := c.t.TempDir()
	mustDocker(c.t, "cp", c.id+":"+path+"/.", dst)
	return dst
}

func imageArch(t *testing.T, image string) string {
	t.Helper()
	return mustDocker(t, "image", "inspect", "--format", "{{.Os}}/{{.Architecture}}", image)
}

// forward accepts on all interfaces, which the container reaches as
// host.docker.internal, and relays every connection to the loopback-only
// fixtures server. It stops when the test ends.
func forward(t *testing.T, target string) (port int) {
	t.Helper()
	ln, err := net.Listen("tcp", "0.0.0.0:0") //nolint:gosec // the container reaches the host over the docker bridge, not loopback
	if err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	conns := map[net.Conn]struct{}{}
	closed := false
	track := func(c net.Conn) bool {
		mu.Lock()
		defer mu.Unlock()
		if closed {
			return false
		}
		conns[c] = struct{}{}
		return true
	}
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			in, err := ln.Accept()
			if err != nil {
				return
			}
			out, err := net.Dial("tcp", target)
			if err != nil {
				_ = in.Close()
				continue
			}
			if !track(in) || !track(out) {
				_ = in.Close()
				_ = out.Close()
				continue
			}
			wg.Add(2)
			go func() { defer wg.Done(); _, _ = io.Copy(out, in); _ = out.Close() }()
			go func() { defer wg.Done(); _, _ = io.Copy(in, out); _ = in.Close() }()
		}
	}()
	t.Cleanup(func() {
		_ = ln.Close()
		mu.Lock()
		closed = true
		for c := range conns {
			_ = c.Close()
		}
		mu.Unlock()
		wg.Wait()
	})
	return ln.Addr().(*net.TCPAddr).Port
}

func imageRef(t *testing.T) string {
	t.Helper()
	image := os.Getenv("GONZBD_CROSSARCH_IMAGE")
	if image == "" {
		t.Skip("GONZBD_CROSSARCH_IMAGE not set")
	}
	return image
}
