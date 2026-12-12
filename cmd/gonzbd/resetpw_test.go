package main

import (
	"bytes"
	"net/http"
	"net/http/cookiejar"
	"os"
	"strings"
	"testing"
	"time"
)

// TestResetPassword: GONZBD-138. Fails if `gonzbd reset-password` cannot get
// an admin back in, both while an instance runs (through the recovery socket)
// and offline, or if the old password or the old sessions survive, or if the
// command takes the password from anywhere but the terminal or standard input.
func TestResetPassword(t *testing.T) {
	// A unix socket path is short-limited: use a short state directory.
	state, err := os.MkdirTemp("/tmp", "gz")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(state) })
	r := startServe(t, "GONZBD_STATE_DIR="+state)
	waitFor(t, "ready", 10*time.Second, func() bool { return probe(r.addr, "ready") == http.StatusOK })
	jar, _ := cookiejar.New(nil)
	c := &client{t: t, base: "http://" + r.addr, hc: &http.Client{Jar: jar, Timeout: 10 * time.Second}}
	var sess struct{ CSRFToken string }
	if code := c.json("POST", "/api/v1/auth/setup", map[string]string{"username": "pascal", "password": "first password 1"}, &sess); code != 200 {
		t.Fatalf("setup = %d", code)
	}
	c.csrf = sess.CSRFToken
	if code := c.do("GET", "/api/v1/queue", "", nil, nil); code != 200 {
		t.Fatalf("signed in = %d", code)
	}

	env := []string{"GONZBD_STATE_DIR=" + state}
	run := func(stdin string, args ...string) (int, string) {
		t.Helper()
		pr, pw, _ := os.Pipe()
		_, _ = pw.WriteString(stdin)
		_ = pw.Close()
		for _, e := range env {
			k, v, _ := strings.Cut(e, "=")
			t.Setenv(k, v)
		}
		var out, errb bytes.Buffer
		code := resetPasswordCmd(args, pr, &out, &errb)
		_ = pr.Close()
		return code, out.String() + errb.String()
	}

	// A short password is refused and nothing changes.
	if code, out := run("short\n"); code != 1 || !strings.Contains(out, "at least 8") {
		t.Fatalf("short password = %d %s", code, out)
	}
	// Through the running instance.
	if code, out := run("second password 2\n"); code != 0 || !strings.Contains(out, "pascal") || strings.Contains(out, "second password") {
		t.Fatalf("reset = %d %s", code, out)
	}
	if code := c.do("GET", "/api/v1/queue", "", nil, nil); code != http.StatusUnauthorized {
		t.Fatalf("old session after the reset = %d, want 401", code)
	}
	login := func(pw string) int {
		return c.json("POST", "/api/v1/auth/login", map[string]string{"username": "pascal", "password": pw}, nil)
	}
	if code := login("first password 1"); code != 401 {
		t.Fatalf("old password = %d", code)
	}
	if code := login("second password 2"); code != 200 {
		t.Fatalf("new password = %d", code)
	}
	// An unknown user is refused.
	if code, out := run("whatever password\n", "-user", "nobody"); code != 1 || !strings.Contains(out, "no such user") {
		t.Fatalf("unknown user = %d %s", code, out)
	}

	// Offline, with the instance stopped.
	r.stop()
	if code, out := run("third password 3\n", "-user", "PASCAL"); code != 0 {
		t.Fatalf("offline reset = %d %s", code, out)
	}
	r2 := startServe(t, "GONZBD_STATE_DIR="+state)
	waitFor(t, "ready", 10*time.Second, func() bool { return probe(r2.addr, "ready") == http.StatusOK })
	c.base = "http://" + r2.addr
	if code := login("third password 3"); code != 200 {
		t.Fatalf("offline-reset password = %d", code)
	}
}
