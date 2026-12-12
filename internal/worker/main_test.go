package worker_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/worker"
)

const childEnv = "GONZBD_WORKER_TEST_CHILD=1"

// testTask is the payload of the test handlers registered for the real kinds.
type testTask struct {
	Mode string `json:"mode"`
	Text string `json:"text,omitempty"`
	// count mode
	Dir     string `json:"dir,omitempty"`
	MaxFile string `json:"max_file,omitempty"`
	HoldMS  int    `json:"hold_ms,omitempty"`
	// prio mode
	WantNice int `json:"want_nice,omitempty"`
	// spew mode
	Lines int `json:"lines,omitempty"`
	// need mode
	Names []string `json:"names,omitempty"`
	// spawn mode
	IgnoreTerm bool `json:"ignore_term,omitempty"`
}

func init() {
	worker.Register("repair", testHandler)
	worker.Register("extract", testHandler)
}

// TestMain lets the test binary act as the gonzbd binary: the supervisor
// re-executes it with childEnv set and the kind as argv[1].
func TestMain(m *testing.M) {
	if os.Getenv("GONZBD_WORKER_TEST_CHILD") == "1" {
		ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM)
		defer stop()
		code := worker.Serve(ctx, os.Args[1], os.Stdin, os.Stdout)
		stop()
		os.Exit(code)
	}
	os.Exit(m.Run())
}

func testHandler(ctx context.Context, raw json.RawMessage, emit worker.Emitter) (any, error) {
	var t testTask
	if err := json.Unmarshal(raw, &t); err != nil {
		return nil, err
	}
	switch t.Mode {
	case "echo":
		for i := 1; i <= 3; i++ {
			emit.Progress(int64(i), 3, fmt.Sprintf("step %d", i))
		}
		emit.Log("hello from worker")
		fmt.Fprintln(os.Stderr, "raw stderr line")
		return map[string]any{"echo": t.Text, "pid": os.Getpid()}, nil
	case "fail":
		emit.Log("about to fail")
		return nil, fmt.Errorf("deliberate failure: %s", t.Text)
	case "panic":
		panic("boom")
	case "crash":
		emit.Log("about to crash")
		os.Exit(3)
	case "badversion":
		fmt.Fprintln(os.Stdout, `{"v":2,"type":"result","ok":true}`)
		return map[string]any{}, nil
	case "count":
		return nil, countMode(t, emit)
	case "prio":
		deadline := time.Now().Add(3 * time.Second)
		for time.Now().Before(deadline) {
			if p, err := worker.Priority(0); err == nil && p == t.WantNice {
				break
			}
			time.Sleep(5 * time.Millisecond)
		}
		p, err := worker.Priority(0)
		return map[string]any{"nice": p}, err
	case "spew":
		emit.Log("HEAD-MARK")
		pad := strings.Repeat("x", 90)
		for i := 0; i < t.Lines; i++ {
			emit.Log(fmt.Sprintf("line %06d %s", i, pad))
			fmt.Fprintf(os.Stderr, "err %06d %s\n", i, pad)
		}
		emit.Log("TAIL-MARK")
		return map[string]any{"lines": t.Lines}, nil
	case "need":
		nd, ok := emit.(worker.Needer)
		if !ok {
			return nil, fmt.Errorf("emitter cannot request files")
		}
		var got []string
		for _, n := range t.Names {
			p, err := nd.Need(ctx, n)
			if err != nil {
				return map[string]any{"got": got}, fmt.Errorf("need %s: %w", n, err)
			}
			got = append(got, p)
		}
		return map[string]any{"got": got}, nil
	case "flood":
		// A hot loop reporting progress as fast as it can for HoldMS.
		end := time.Now().Add(time.Duration(t.HoldMS) * time.Millisecond)
		var n int64
		for time.Now().Before(end) {
			n++
			emit.Progress(n, 1<<40, "")
		}
		emit.Progress(n, n, "") // the end is always reported
		return map[string]any{"calls": n}, nil
	case "sleep":
		emit.Progress(0, 0, "ready")
		<-ctx.Done()
		return nil, ctx.Err()
	case "spawn":
		return nil, spawnMode(ctx, t, emit)
	case "leak":
		// Exit successfully but leave a descendant running in the group.
		c := exec.Command("sleep", "1000")
		if err := c.Start(); err != nil {
			return nil, err
		}
		emit.Log(fmt.Sprintf("pid %d", c.Process.Pid))
		return map[string]any{}, nil
	}
	return nil, fmt.Errorf("unknown test mode %q", t.Mode)
}

func countMode(t testTask, emit worker.Emitter) error {
	me := filepath.Join(t.Dir, fmt.Sprint(os.Getpid()))
	if err := os.WriteFile(me, nil, 0o600); err != nil {
		return err
	}
	ents, err := os.ReadDir(t.Dir)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(t.MaxFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(f, "%d\n", len(ents)); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	time.Sleep(time.Duration(t.HoldMS) * time.Millisecond)
	return os.Remove(me)
}

func spawnMode(ctx context.Context, t testTask, emit worker.Emitter) error {
	if t.IgnoreTerm {
		signal.Ignore(syscall.SIGTERM)
	}
	for i := 0; i < 2; i++ {
		c := exec.Command("sleep", "1000")
		if err := c.Start(); err != nil {
			return err
		}
		emit.Log(fmt.Sprintf("pid %d", c.Process.Pid))
	}
	sh := exec.Command("sh", "-c", "sleep 1000 & echo $! ; wait")
	out, err := sh.StdoutPipe()
	if err != nil {
		return err
	}
	if err := sh.Start(); err != nil {
		return err
	}
	emit.Log(fmt.Sprintf("pid %d", sh.Process.Pid))
	buf := make([]byte, 32)
	n, _ := out.Read(buf)
	emit.Log("pid " + strings.TrimSpace(string(buf[:n])))
	// A nested re-exec of the worker binary, also in this group.
	nested := exec.Command(os.Args[0], "extract") //nolint:gosec // re-exec of the test binary
	nested.Env = append(os.Environ(), childEnv)
	nested.Stdin = strings.NewReader(`{"v":1,"type":"task","kind":"extract","task":{"mode":"sleep"}}` + "\n")
	if err := nested.Start(); err != nil {
		return err
	}
	emit.Log(fmt.Sprintf("pid %d", nested.Process.Pid))
	emit.Progress(0, 0, "ready")
	<-ctx.Done()
	if t.IgnoreTerm {
		select {} // survive until SIGKILL
	}
	return ctx.Err()
}
