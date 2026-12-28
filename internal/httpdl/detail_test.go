package httpdl

import (
	"context"
	"strings"
	"testing"
	"time"
)

// TestDetail: the page of a web job reads what the first request learned and the mirrors of a Metalink, from
// the stored state when it does not run and from the run when it does; no address in it carries a secret.
func TestDetail(t *testing.T) {
	data := payload(2<<20+777, 21)
	a := newFileServer(t, data, true)
	b := newFileServer(t, data, true)
	e := newEnv(t, a)
	doc := meta4("big.iso", data, true, []testMirror{{a.URL + "/file.bin?token=SECRETMIRROR", 1}, {b.URL + "/file.bin", 2}})
	j, src := e.metaJob(parseOne(t, doc))
	d := New(e.opt)
	ctx := context.Background()

	t.Run("stored", func(t *testing.T) {
		before := d.Detail(ctx, j.ID, src)
		if before.Resume != nil || before.Live != nil || len(before.Mirrors) != 2 {
			t.Fatalf("before the first request: %+v", before)
		}
		if err := saveState(ctx, e.st, j.ID, state{Filename: "big.iso", Size: int64(len(data)), Ranges: true,
			Dropped: `[{"i":1,"why":"GET failed: https://m.example/f?token=LEAKED"}]`}, false); err != nil {
			t.Fatal(err)
		}
		got := d.Detail(ctx, j.ID, src)
		if got.Resume == nil || !*got.Resume || got.Filename != "big.iso" || got.Size != int64(len(data)) {
			t.Errorf("detail %+v", got)
		}
		if m := got.Mirrors; len(m) != 2 || m[0].Dropped || !m[1].Dropped || m[1].Priority != 2 {
			t.Errorf("mirrors %+v", m)
		}
		for _, m := range got.Mirrors {
			if strings.Contains(m.URL+m.Reason, "SECRETMIRROR") || strings.Contains(m.URL+m.Reason, "LEAKED") {
				t.Errorf("a secret is shown: %+v", m)
			}
		}
	})

	t.Run("running", func(t *testing.T) {
		a.set(func() { a.delay = 80 * time.Millisecond })
		rctx, cancel := context.WithCancel(ctx)
		done := make(chan struct{})
		go func() { defer close(done); _, _ = d.Run(rctx, e.request(j, src)) }()
		defer func() { cancel(); <-done }()
		deadline := time.Now().Add(10 * time.Second)
		for {
			// A mirror is in use for as long as a request goes to it, which the server's delay keeps open.
			got := d.Detail(ctx, j.ID, src)
			if got.Live != nil {
				for _, m := range got.Mirrors {
					if m.InUse {
						return
					}
				}
			}
			if time.Now().After(deadline) {
				t.Fatalf("the running download never showed a mirror in use: %+v", got)
			}
			time.Sleep(5 * time.Millisecond)
		}
	})
}
