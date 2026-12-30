package main

import (
	"context"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/passwordsrc"
	"github.com/piwi3910/gonzo/internal/settings"
	"github.com/piwi3910/gonzo/internal/stages"
)

// subscribedEnv is the real pipeline with the hand-kept list and one
// subscribed list, put together the way the app does (withSubscribedPasswords).
func subscribedEnv(t *testing.T, hand, subscribed []string, attempts int) (*ppEnv, *passwordsrc.Service) {
	t.Helper()
	var svc *passwordsrc.Service // set once the environment's database exists
	base := func(context.Context, job.Job) stages.Policy {
		return stages.Policy{Passwords: hand, PasswordAttempts: attempts, EncryptedAction: settings.EncryptedFail}
	}
	pol := withSubscribedPasswords(base, func() *passwordsrc.Service { return svc }, slog.Default())
	e := newPPEnv(t, func(o *stages.Options) { o.Policy = pol })
	svc = passwordsrc.New(passwordsrc.Options{Repo: passwordsrc.NewRepo(e.st), Settings: settings.New(e.st), ConfigDir: t.TempDir()})
	ctx := context.Background()
	s, err := svc.Repo().Create(ctx, passwordsrc.Source{Name: "list", Kind: passwordsrc.KindURL, URL: "https://lists.example/pw.txt",
		Interval: passwordsrc.IntervalDaily, Enabled: true}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Repo().SaveCopy(ctx, s.ID, subscribed, time.Now()); err != nil {
		t.Fatal(err)
	}
	svc.Invalidate()
	return e, svc
}

// GONZBD-235.4 (TestPasswordSourcesTried). An encrypted archive is tried with
// the hand-kept list, then the subscribed lists; the tries-per-archive limit
// counts all of them; the password that opens an archive is remembered and
// comes first in its list next time; no password reaches a log.
// Fails if a subscribed password is tried before the hand-kept list, the limit
// leaves out the subscribed passwords, the opening password is not remembered,
// or a candidate is logged.
func TestPasswordSourcesTried(t *testing.T) {
	t.Parallel() // its own server, state and ports; the hooks it relies on are the same for every test (hooks_test.go)
	ctx := context.Background()
	hand := []string{"hand wrong"}
	sub := []string{"sub wrong one", "sub wrong two", listRight, "sub never"}
	all := append(slices.Clone(hand), sub...)

	t.Run("hand-kept first, then subscribed, and the opening password is remembered", func(t *testing.T) {
		e, svc := subscribedEnv(t, hand, sub, 10)
		if got, err := svc.Passwords(ctx, hand); err != nil || !slices.Equal(got, all) {
			t.Fatalf("order = %q, %v", got, err)
		}
		j := e.addJob("Sub.Tried", "", nil, fixtureFiles(t, "rar5-enc-data.rar"))
		got := e.process(j)
		if got.State != job.Completed || got.Password != listRight {
			t.Fatalf("state %s password %q: %s", got.State, got.Password, got.Explanation)
		}
		log := e.stageLog(j.ID, "extract")
		if !strings.Contains(log, "password 4 from the password list opened") || strings.Contains(log, "trying password 5") {
			t.Fatalf("the lists were not tried hand-kept first, then subscribed, up to the opening password:\n%s", log)
		}
		noLeak(t, e, j, got, all...)
		after, err := svc.Passwords(ctx, hand)
		if err != nil || !slices.Equal(after, []string{"hand wrong", listRight, "sub wrong one", "sub wrong two", "sub never"}) {
			t.Fatalf("the password that opened the archive did not move up in its list: %q, %v", after, err)
		}
		// The next job needs one attempt less than the first.
		j2 := e.addJob("Sub.Second", "", nil, fixtureFiles(t, "rar5-enc-data.rar"))
		got = e.process(j2)
		if got.State != job.Completed || !strings.Contains(e.stageLog(j2.ID, "extract"), "password 2 from the password list opened") {
			t.Fatalf("second job: %s\n%s", got.State, e.stageLog(j2.ID, "extract"))
		}
	})

	t.Run("the attempt limit counts the subscribed lists", func(t *testing.T) {
		e, _ := subscribedEnv(t, hand, sub, 2)
		j := e.addJob("Sub.Limit", "", nil, fixtureFiles(t, "rar5-enc-data.rar"))
		got := e.process(j)
		if got.State != job.Failed || e.failureCode(j.ID) != "encrypted_no_password" {
			t.Fatalf("state %s code %q: %s", got.State, e.failureCode(j.ID), got.Explanation)
		}
		log := e.stageLog(j.ID, "extract")
		if strings.Contains(log, "trying password 3") || !strings.Contains(log, "trying password 2") || !strings.Contains(got.Explanation, "after 2 from the password list") {
			t.Fatalf("a limit of 2 was not kept across the lists:\n%s\n%s", got.Explanation, log)
		}
		noLeak(t, e, j, got, all...)
	})

	t.Run("the job's own password comes before both lists", func(t *testing.T) {
		e, _ := subscribedEnv(t, hand, sub, 10)
		j := e.addJob("Own.First", listRight, nil, fixtureFiles(t, "rar5-enc-data.rar"))
		if got := e.process(j); got.State != job.Completed || strings.Contains(e.stageLog(j.ID, "extract"), "from the password list") {
			t.Fatalf("state %s: %s\n%s", got.State, got.Explanation, e.stageLog(j.ID, "extract"))
		}
	})
}
