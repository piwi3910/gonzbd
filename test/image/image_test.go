// Package image holds checks that run against a built container image.
package image

import (
	"archive/tar"
	"errors"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

const rootMessage = "refusing to run as root: set PUID and PGID or run with --user"

func imageName(t *testing.T) string {
	t.Helper()
	image := os.Getenv("GONZBD_IMAGE")
	if image == "" {
		t.Skip("GONZBD_IMAGE not set")
	}
	return image
}

// docker runs the docker CLI and returns trimmed combined output.
func docker(t *testing.T, args ...string) (string, error) {
	t.Helper()
	out, err := exec.Command("docker", args...).CombinedOutput() //nolint:gosec // fixed binary, arguments built by the test
	return strings.TrimSpace(string(out)), err
}

func mustDocker(t *testing.T, args ...string) string {
	t.Helper()
	out, err := docker(t, args...)
	if err != nil {
		t.Fatalf("docker %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return out
}

// sharedDir makes a host directory the container user can write to whatever
// its UID is: ownership is handed to uid when the test may chown, and the
// mode is opened up otherwise (unprivileged CI user, Docker Desktop).
func sharedDir(t *testing.T, uid int) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.Chown(dir, uid, uid); err != nil {
		t.Logf("chown to %d not permitted, relying on mode: %v", uid, err)
	}
	if err := os.Chmod(dir, 0o777); err != nil { //nolint:gosec // test dir must be writable by an arbitrary container UID
		t.Fatal(err)
	}
	return dir
}

// startServer runs the image detached and waits for /healthz/ready to be 200.
// It returns the container id.
func startServer(t *testing.T, image string, runArgs ...string) string {
	t.Helper()
	args := append([]string{"run", "-d", "-p", "127.0.0.1::8080"}, runArgs...)
	args = append(args, image)
	cid := mustDocker(t, args...)
	t.Cleanup(func() {
		if t.Failed() {
			logs, _ := docker(t, "logs", cid)
			t.Logf("container logs:\n%s", logs)
		}
		// Stop the app the way an operator does before removing the container:
		// it then removes its recovery socket, so the 0700 directory it made in
		// the state directory is empty and the host user's TempDir cleanup can
		// delete it. A killed container leaves the socket behind and that
		// cleanup fails with "permission denied".
		_, _ = docker(t, "stop", "-t", "30", cid)
		_, _ = docker(t, "rm", "-f", cid)
	})
	hostPort := strings.TrimSpace(mustDocker(t, "port", cid, "8080/tcp"))
	hostPort = hostPort[strings.LastIndex(hostPort, ":")+1:]
	url := "http://127.0.0.1:" + hostPort + "/healthz/ready"
	deadline := time.Now().Add(60 * time.Second)
	for time.Now().Before(deadline) {
		resp, err := http.Get(url) //nolint:gosec,noctx // local test URL
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return cid
			}
		}
		if state, _ := docker(t, "inspect", "-f", "{{.State.Running}}", cid); state != "true" {
			t.Fatalf("container exited before becoming ready")
		}
		time.Sleep(250 * time.Millisecond)
	}
	t.Fatalf("%s did not return 200 within 60s", url)
	return ""
}

// Fails if the image runs as root, breaks on a read-only rootfs, or ships node/postgres/nats.
func TestImageHardening(t *testing.T) {
	image := imageName(t)

	// Fails if the Dockerfile builds for the wrong platform (e.g. a hard-coded GOARCH or --platform).
	t.Run("architecture matches runner", func(t *testing.T) {
		got := mustDocker(t, "image", "inspect", "--format", "{{.Os}}/{{.Architecture}}", image)
		if want := "linux/" + runtime.GOARCH; got != want {
			t.Fatalf("image platform %s, want %s", got, want)
		}
	})

	// Fails if USER is removed from the Dockerfile or set to root.
	t.Run("default user is 65532", func(t *testing.T) {
		if got := mustDocker(t, "image", "inspect", "--format", "{{.Config.User}}", image); got != "65532:65532" {
			t.Fatalf("image user %q, want 65532:65532", got)
		}
	})

	// Fails if the image's own checks (read-only version run, forbidden binaries) regress.
	t.Run("image-check script", func(t *testing.T) {
		out, err := exec.Command("bash", "../../scripts/image-check.sh", image).CombinedOutput() //nolint:gosec // image name comes from the test environment
		t.Logf("%s", out)
		if err != nil {
			t.Fatalf("image-check.sh: %v", err)
		}
	})

	// Fails if the image gains node, postgres, nats or an external archive/PAR2 tool.
	t.Run("no forbidden binaries", func(t *testing.T) {
		forbidden := map[string]bool{}
		for _, n := range strings.Fields("node nodejs postgres psql nats-server unrar rar 7z 7za 7zz par2 par2cmdline unzip") {
			forbidden[n] = true
		}
		cid := mustDocker(t, "create", image)
		t.Cleanup(func() { _, _ = docker(t, "rm", "-f", cid) })
		cmd := exec.Command("docker", "export", cid) //nolint:gosec // id comes from docker create
		stdout, err := cmd.StdoutPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		n := 0
		tr := tar.NewReader(stdout)
		for {
			h, err := tr.Next()
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				t.Fatal(err)
			}
			n++
			if h.Typeflag != tar.TypeDir && forbidden[path.Base(h.Name)] {
				t.Errorf("forbidden binary in image: %s", h.Name)
			}
		}
		if err := cmd.Wait(); err != nil {
			t.Fatal(err)
		}
		if n < 10 {
			t.Fatalf("walked only %d entries, export looks wrong", n)
		}
	})

	// Fails if the app writes outside /config and /downloads (e.g. the default temp dir moves back to /tmp) or the volumes stop being usable.
	t.Run("read-only with documented volumes", func(t *testing.T) {
		cid := startServer(t, image, "--read-only",
			"-v", sharedDir(t, 65532)+":/config", "-v", sharedDir(t, 65532)+":/downloads")
		if got := mustDocker(t, "inspect", "-f", "{{.HostConfig.ReadonlyRootfs}}", cid); got != "true" {
			t.Fatalf("rootfs not read-only: %s", got)
		}
	})

	// Fails if fresh named volumes stop being seeded with the image user's ownership (mount points not created/chowned in the Dockerfile).
	t.Run("read-only with fresh named volumes", func(t *testing.T) {
		suffix := strconv.FormatInt(time.Now().UnixNano(), 36)
		cfg, dl := "gonzbd-test-config-"+suffix, "gonzbd-test-downloads-"+suffix
		t.Cleanup(func() { _, _ = docker(t, "volume", "rm", "-f", cfg, dl) })
		startServer(t, image, "--read-only", "-v", cfg+":/config", "-v", dl+":/downloads")
	})

	// Fails if the app needs more than /tmp scratch space it is documented to get, or the tmpfs variant stops working.
	t.Run("read-only with tmpfs temp dir", func(t *testing.T) {
		startServer(t, image, "--read-only", "--tmpfs", "/tmp", "-e", "GONZBD_TEMP_DIR=/tmp/gonzbd",
			"-v", sharedDir(t, 65532)+":/config", "-v", sharedDir(t, 65532)+":/downloads")
	})

	// Fails if the image stops honouring an explicit --user (e.g. a chown/USER assumption on 65532).
	t.Run("--user 1000:1000 with host dirs owned by 1000", func(t *testing.T) {
		cfg := sharedDir(t, 1000)
		cid := startServer(t, image, "--read-only", "--user", "1000:1000",
			"-v", cfg+":/config", "-v", sharedDir(t, 1000)+":/downloads")
		assertProcessIDs(t, cid, "1000", "1000")
		assertOwner(t, cfg+"/gonzbd.db", 1000)
	})

	// Fails if privdrop.Apply stops dropping root to PUID/PGID (or is no longer called first in serve).
	t.Run("root with PUID/PGID drops to 1000:1000", func(t *testing.T) {
		cfg := sharedDir(t, 1000)
		cid := startServer(t, image, "--read-only", "--user", "0:0", "-e", "PUID=1000", "-e", "PGID=1000",
			"-v", cfg+":/config", "-v", sharedDir(t, 1000)+":/downloads")
		assertProcessIDs(t, cid, "1000", "1000")
		assertOwner(t, cfg+"/gonzbd.db", 1000)
	})

	// Fails if root is ever kept: a root start without PUID/PGID must exit non-zero with the message.
	t.Run("root without PUID/PGID refuses to start", func(t *testing.T) {
		out, err := docker(t, "run", "--rm", "--read-only", "--user", "0:0", image, "serve")
		var ee *exec.ExitError
		if !errors.As(err, &ee) || ee.ExitCode() == 0 {
			t.Fatalf("want non-zero exit, got err=%v\n%s", err, out)
		}
		if !strings.Contains(out, rootMessage) {
			t.Fatalf("output lacks %q:\n%s", rootMessage, out)
		}
	})

	// Fails if PUID=0/PGID=0 become acceptable while running as root.
	t.Run("root with PUID=0 refuses to start", func(t *testing.T) {
		out, err := docker(t, "run", "--rm", "--user", "0:0", "-e", "PUID=0", "-e", "PGID=0", image, "serve")
		if err == nil || !strings.Contains(out, "must not be 0") {
			t.Fatalf("want refusal naming 0, got err=%v\n%s", err, out)
		}
	})
}

// assertProcessIDs checks the uid and gid of the container's processes via docker top.
func assertProcessIDs(t *testing.T, cid, uid, gid string) {
	t.Helper()
	out := mustDocker(t, "top", cid, "-o", "pid,uid,gid")
	lines := strings.Split(out, "\n")
	if len(lines) < 2 {
		t.Fatalf("docker top shows no process:\n%s", out)
	}
	for _, l := range lines[1:] {
		if f := strings.Fields(l); len(f) != 3 || f[1] != uid || f[2] != gid {
			t.Fatalf("process ids %q, want %s %s\n%s", l, uid, gid, out)
		}
	}
}

// assertOwner checks the owner of a file the container created. Docker
// Desktop maps ownership on bind mounts, so this runs on Linux only.
func assertOwner(t *testing.T, file string, uid int) {
	t.Helper()
	if runtime.GOOS != "linux" {
		return
	}
	fi, err := os.Stat(file)
	if err != nil {
		t.Fatal(err)
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		t.Fatal("no stat info")
	}
	if int(st.Uid) != uid {
		t.Fatalf("%s owned by %d, want %d", file, st.Uid, uid)
	}
}
