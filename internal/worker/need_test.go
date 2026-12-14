package worker_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/worker"
)

func needTask(names ...string) worker.Task {
	return worker.Task{Kind: "extract", Payload: testTask{Mode: "need", Names: names}}
}

// TestWorkerNeedProvideProtocol covers the need/provide extension: answers
// reach the child in order, an error answer fails the child's request, a
// parent callback that is still blocked when the task is cancelled is
// released through its ctx, and a task without OnNeed fails a request
// instead of hanging.
// Fails if: the supervisor does not keep stdin open for OnNeed tasks, does not
// answer needs on the child's stdin, does not cancel the OnNeed ctx on
// cancel, or the child's Need blocks after stdin closed.
func TestWorkerNeedProvideProtocol(t *testing.T) {
	t.Run("provide", func(t *testing.T) {
		sup := newSup(t, worker.Options{})
		var asked []string
		task := needTask("a", "b")
		task.OnNeed = func(_ context.Context, name string) (string, error) {
			asked = append(asked, name)
			time.Sleep(50 * time.Millisecond) // the volume "arrives" late
			return "/got/" + name, nil
		}
		res, err := sup.Run(context.Background(), task)
		if err != nil || !res.OK {
			t.Fatalf("run: err=%v res=%+v log=%s", err, res, res.Log)
		}
		var out struct{ Got []string }
		if err := json.Unmarshal(res.Outcome, &out); err != nil {
			t.Fatal(err)
		}
		if strings.Join(out.Got, ",") != "/got/a,/got/b" || strings.Join(asked, ",") != "a,b" {
			t.Fatalf("got %v asked %v", out.Got, asked)
		}
	})
	t.Run("error answer", func(t *testing.T) {
		sup := newSup(t, worker.Options{})
		task := needTask("a")
		task.OnNeed = func(context.Context, string) (string, error) { return "", errors.New("never coming") }
		res, err := sup.Run(context.Background(), task)
		if err != nil || res.OK || !strings.Contains(res.Err, "never coming") {
			t.Fatalf("err=%v res=%+v", err, res)
		}
	})
	t.Run("cancel while blocked", func(t *testing.T) {
		sup := newSup(t, worker.Options{})
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		entered := make(chan struct{})
		released := make(chan struct{})
		task := needTask("a")
		task.OnNeed = func(ctx context.Context, _ string) (string, error) {
			close(entered)
			<-ctx.Done()
			close(released)
			return "", ctx.Err()
		}
		go func() {
			<-entered
			cancel()
		}()
		res, err := sup.Run(ctx, task)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("err=%v res=%+v", err, res)
		}
		select {
		case <-released:
		case <-time.After(5 * time.Second):
			t.Fatal("OnNeed was not released by cancellation")
		}
		// The group is killed before Run returns, but its members are only
		// gone once their new parent has reaped them.
		waitGone(t, res.PID, nil)
	})
	t.Run("no OnNeed", func(t *testing.T) {
		sup := newSup(t, worker.Options{})
		res, err := sup.Run(context.Background(), needTask("a"))
		if err != nil || res.OK {
			t.Fatalf("err=%v res=%+v", err, res)
		}
	})
}
