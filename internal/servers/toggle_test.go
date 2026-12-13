package servers

import (
	"context"
	"testing"
)

// Fails if the schedule's switch does not store the enabled flag, does not
// reload the pool so the change takes effect, keeps the server's other
// settings (password included), or reports a deleted server as present.
func TestToggleEnablesAndDisables(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	s, err := e.m.repo.Create(ctx, Server{Name: "p", Host: "p", Port: 119, MaxConns: 2, Enabled: true, Password: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	tg := Toggle{Repo: e.m.repo, Manager: e.m}
	if err := e.m.Reload(ctx); err != nil {
		t.Fatal(err)
	}
	if on, found, err := tg.Enabled(ctx, s.ID); err != nil || !found || !on {
		t.Fatalf("Enabled = %v, %v, %v; want on", on, found, err)
	}
	if got := len(e.m.Eligible()); got != 1 {
		t.Fatalf("%d eligible servers, want 1", got)
	}
	if err := tg.SetEnabled(ctx, s.ID, false); err != nil {
		t.Fatal(err)
	}
	if on, _, _ := tg.Enabled(ctx, s.ID); on {
		t.Fatal("the server is still enabled")
	}
	if got := len(e.m.Eligible()); got != 0 {
		t.Fatalf("%d eligible servers after disabling, want 0: the pool was not reloaded", got)
	}
	cur, _ := e.m.repo.Get(ctx, s.ID)
	if cur.Password != "secret" || cur.MaxConns != 2 {
		t.Fatalf("other settings changed: %+v", cur)
	}
	if err := tg.SetEnabled(ctx, s.ID, true); err != nil {
		t.Fatal(err)
	}
	if got := len(e.m.Eligible()); got != 1 {
		t.Fatalf("%d eligible servers after enabling, want 1", got)
	}
	if err := e.m.repo.Delete(ctx, s.ID); err != nil {
		t.Fatal(err)
	}
	if _, found, err := tg.Enabled(ctx, s.ID); err != nil || found {
		t.Fatalf("a deleted server: found=%v err=%v", found, err)
	}
}
