package main

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/notify"
	"github.com/piwi3910/gonzbd/internal/owner"
	"github.com/piwi3910/gonzbd/internal/store"
)

// TestPushRoutedByOwner fails when a web push goes to a user about a job it does not own, or about
// something that is not a job at all, or when it stops reaching the admin's devices and the
// devices that subscribed before accounts had roles (GONZBD-241).
func TestPushRoutedByOwner(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "push.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	err = st.Tx(ctx, func(tx *sql.Tx) error {
		for _, u := range []struct {
			id   int64
			name string
			role string
		}{{1, "root", "admin"}, {2, "alice", "user"}, {3, "bob", "user"}, {4, "eve", "viewer"}} {
			if _, err := tx.ExecContext(ctx, `INSERT INTO users(id, username, password_hash, role, created_at, updated_at) VALUES (?, ?, 'h', ?, 'c', 'u')`, u.id, u.name, u.role); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	jobs := job.NewRepo(st)
	mk := func(by int64, name string) string {
		js, err := jobs.SubmitBatch(owner.With(ctx, owner.Actor{ID: by}), []job.NewJob{{Name: name, Bytes: 1, NZB: []byte("<nzb/>")}})
		if err != nil {
			t.Fatal(err)
		}
		return js[0].ID
	}
	aliceJob, bobJob := mk(2, "a"), mk(3, "b")
	visible := pushVisible(st, jobs)
	msg := func(id string) notify.Message {
		return notify.Message{Type: "job.completed", TargetType: "job", TargetID: id}
	}
	for _, c := range []struct {
		name string
		user int64
		msg  notify.Message
		want bool
	}{
		{"alice, her job", 2, msg(aliceJob), true},
		{"alice, bob's job", 2, msg(bobJob), false},
		{"alice, a server event", 2, notify.Message{Type: "server.down", TargetType: "server", TargetID: "s1"}, false},
		{"alice, an event about nothing", 2, notify.Message{Type: "storage.low"}, false},
		{"the admin, bob's job", 1, msg(bobJob), true},
		{"the admin, a server event", 1, notify.Message{Type: "server.down"}, true},
		{"a viewer, bob's job", 4, msg(bobJob), true},
		{"a device from before roles", 0, msg(bobJob), true},
		{"a device of a user that is gone", 99, msg(bobJob), false},
	} {
		if got := visible(ctx, c.user, c.msg); got != c.want {
			t.Errorf("%s: pushed = %v, want %v", c.name, got, c.want)
		}
	}
}
